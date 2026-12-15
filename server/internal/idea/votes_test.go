package idea_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/challenge"
	"github.com/kl3inIT/tech-fast-track/server/internal/guest"
	"github.com/kl3inIT/tech-fast-track/server/internal/idea"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform/platformtest"
)

func newVoteTestServices(t *testing.T, pool *pgxpool.Pool) (*idea.Service, *guest.Service) {
	t.Helper()

	logger := platformtest.Logger()
	trail := audit.NewService(pool, logger)

	guests, err := guest.NewService(pool, make([]byte, 32), logger)
	if err != nil {
		t.Fatal(err)
	}

	accounts, err := identity.NewService(pool, nil, trail, identity.Config{CodeKey: make([]byte, 32)}, logger)
	if err != nil {
		t.Fatal(err)
	}

	challenges := challenge.NewService(pool, trail, logger)
	svc := idea.NewService(
		pool, guests, accounts, challenges, trail,
		idea.Config{Limits: platform.Limits{IdeasPerHour: 1000, CommentsPerHour: 1000, VotesPerHour: 1000}},
		logger,
	)

	return svc, guests
}

func guestContext(t *testing.T, guests *guest.Service) (context.Context, uuid.UUID) {
	t.Helper()

	g, cookies, err := guests.Ensure(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)
	for _, c := range cookies {
		req.AddCookie(&c)
	}

	ch := make(chan context.Context, 1)

	guests.Identify(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		ch <- r.Context()
	})).ServeHTTP(httptest.NewRecorder(), req)

	return <-ch, g.ID
}

func waitForBlockedLock(t *testing.T, pool *pgxpool.Pool, query string, done <-chan struct{}) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-done:
			return
		default:
		}

		var blocked int
		if err := pool.QueryRow(t.Context(), query).Scan(&blocked); err != nil {
			t.Fatal(err)
		}

		if blocked > 0 {
			return
		}

		time.Sleep(5 * time.Millisecond)
	}

	t.Fatalf("timed out waiting for lock: %s", query)
}

func assertVoteCountsMatch(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	var mismatched int
	if err := pool.QueryRow(t.Context(), `
		SELECT count(*) FROM idea_ideas i
		WHERE vote_count <> (SELECT count(*) FROM idea_votes v WHERE v.idea_id = i.id)
	`).Scan(&mismatched); err != nil {
		t.Fatal(err)
	}

	if mismatched != 0 {
		t.Fatalf("%d ideas have stored vote_count different from idea_votes rows", mismatched)
	}
}

// TestMergeGuestVotesConcurrentGuestVote checks that a guest upvote arriving
// from the same browser while MergeGuestVotes runs never fails the sign-in
// with a unique violation (23505) and leaves stored vote counts exact.
func TestMergeGuestVotesConcurrentGuestVote(t *testing.T) {
	t.Parallel()

	pool := platformtest.StartPostgres(t)
	svc, guests := newVoteTestServices(t, pool)

	author, _ := guestContext(t, guests)
	accountID := uuid.New()
	accountCtx := platform.WithCaller(t.Context(), platform.Caller{
		AccountID: accountID,
		Role:      platform.RoleMember,
		Label:     "voter@example.com",
	})

	first, _, err := svc.Create(author, idea.Draft{Title: "Ý tưởng đầu tiên"})
	if err != nil {
		t.Fatal(err)
	}

	second, _, err := svc.Create(author, idea.Draft{Title: "Ý tưởng thứ hai"})
	if err != nil {
		t.Fatal(err)
	}

	// The account already upvoted both ideas; the guest has upvoted the first.
	for _, id := range []uuid.UUID{first.ID, second.ID} {
		if _, _, err := svc.Vote(accountCtx, id); err != nil {
			t.Fatal(err)
		}
	}

	gCtx, guestID := guestContext(t, guests)
	if _, _, err := svc.Vote(gCtx, first.ID); err != nil {
		t.Fatal(err)
	}

	// Hold the guest's first vote row so DropCollidingGuestVotes pauses after
	// taking its statement snapshot, letting a concurrent guest upvote on the
	// second idea arrive before MoveGuestVotes runs.
	blocker, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = blocker.Rollback(t.Context()) }()

	var locked uuid.UUID
	if err := blocker.QueryRow(t.Context(),
		`SELECT id FROM idea_votes WHERE idea_id = $1 AND guest_id = $2 FOR UPDATE`,
		first.ID, guestID,
	).Scan(&locked); err != nil {
		t.Fatal(err)
	}

	mergeDone := make(chan struct{})
	voteDone := make(chan struct{})

	var (
		wg       sync.WaitGroup
		mergeErr error
		voteErr  error
	)

	wg.Go(func() {
		defer close(mergeDone)

		mergeErr = pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			return svc.MergeGuestVotes(gCtx, tx, accountID)
		})
	})

	// Wait until MergeGuestVotes is paused on the row lock inside DropCollidingGuestVotes.
	waitForBlockedLock(t, pool,
		`SELECT count(*) FROM pg_locks WHERE locktype = 'transactionid' AND NOT granted`,
		mergeDone,
	)

	wg.Go(func() {
		defer close(voteDone)

		_, _, voteErr = svc.Vote(gCtx, second.ID)
	})

	// Wait until the concurrent guest vote either completes (without a guest
	// lock) or blocks on the guest's advisory lock.
	waitForBlockedLock(t, pool,
		`SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND NOT granted`,
		voteDone,
	)

	if err := blocker.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}

	wg.Wait()

	if voteErr != nil {
		t.Fatalf("concurrent guest vote failed: %v", voteErr)
	}

	if mergeErr != nil {
		t.Fatalf("MergeGuestVotes failed during concurrent guest vote: %v", mergeErr)
	}

	assertVoteCountsMatch(t, pool)
}
