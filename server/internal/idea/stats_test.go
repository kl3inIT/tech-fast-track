package idea_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform/platformtest"
)

// TestStatsCountsPeopleWhoPostedAnIdea pins the hero's third number: the people
// who posted at least one visible idea, guests included, each person once.
func TestStatsCountsPeopleWhoPostedAnIdea(t *testing.T) {
	t.Parallel()

	pool := platformtest.StartPostgres(t)
	svc, _ := newVoteTestServices(t, pool)

	guestA, guestB := uuid.New(), uuid.New()
	browserX, browserY1, browserY2 := uuid.New(), uuid.New(), uuid.New()
	accountX, accountY, joiner := uuid.New(), uuid.New(), uuid.New()

	type post struct {
		account *uuid.UUID
		guest   uuid.UUID
		hidden  bool
	}

	posts := []post{
		{guest: guestA},                       // a guest posts twice
		{guest: guestA},                       //
		{account: &accountX, guest: browserX}, // an account posts twice
		{account: &accountX, guest: browserX}, //
		{guest: browserY1},                    // a guest posts, then signs in as Y
		{account: &accountY, guest: browserY1},
		{account: &accountY, guest: browserY2}, // and posts again from a second browser
		{guest: guestB, hidden: true},          // a hidden idea's author is not counted
	}

	var firstIdea uuid.UUID

	for i, p := range posts {
		var id uuid.UUID
		if err := pool.QueryRow(t.Context(), `
			INSERT INTO idea_ideas (title, author_account_id, author_guest_id, anonymous, author_nickname, hidden_at)
			VALUES ('Ý tưởng', $1, $2, $3, 'Khách', CASE WHEN $4::boolean THEN now() END)
			RETURNING id`, p.account, p.guest, p.account == nil, p.hidden).Scan(&id); err != nil {
			t.Fatal(err)
		}

		if i == 0 {
			firstIdea = id
		}
	}

	// Wanting to join an idea is not taking part in the count.
	if _, err := pool.Exec(t.Context(), `INSERT INTO idea_joins (idea_id, account_id) VALUES ($1, $2)`, firstIdea, joiner); err != nil {
		t.Fatal(err)
	}

	st, err := svc.Stats(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if st.Participants != 3 {
		t.Errorf("participants = %d, want 3 (guest A, account X, account Y)", st.Participants)
	}

	if st.Ideas != 7 {
		t.Errorf("ideas = %d, want 7", st.Ideas)
	}
}
