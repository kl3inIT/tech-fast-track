package idea

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/idea/internal/db"
)

// Vote upvotes a visible idea once per account, or once per browser for a
// guest; a second upvote changes nothing. It answers the idea's upvotes.
func (s *Service) Vote(ctx context.Context, id uuid.UUID) (int, []http.Cookie, error) {
	return s.changeVote(ctx, id, true)
}

// Unvote takes the viewer's upvote back, if there was one.
func (s *Service) Unvote(ctx context.Context, id uuid.UUID) (int, []http.Cookie, error) {
	return s.changeVote(ctx, id, false)
}

func (s *Service) changeVote(ctx context.Context, id uuid.UUID, up bool) (int, []http.Cookie, error) {
	if err := s.votesByNetwork.TakeFor(ctx); err != nil {
		return 0, nil, err
	}

	w, err := s.writerOf(ctx)
	if err != nil {
		return 0, nil, err
	}

	// A signed-in person votes as their account, on every browser.
	voter := db.InsertVoteParams{IdeaID: id, AccountID: nullable(w.account)}
	if w.account == nil {
		voter.GuestID = uuid.NullUUID{UUID: w.guest.ID, Valid: true}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("beginning: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := s.queries.WithTx(tx)

	if _, err := q.LockVisibleIdea(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, ErrIdeaNotFound
	} else if err != nil {
		return 0, nil, fmt.Errorf("reading the idea: %w", err)
	}

	var changed int64

	if up {
		changed, err = q.InsertVote(ctx, voter)
	} else {
		changed, err = q.DeleteVote(ctx, db.DeleteVoteParams(voter))
	}

	if err != nil {
		return 0, nil, fmt.Errorf("changing the upvote: %w", err)
	}

	var delta int32

	switch {
	case changed == 0:
	case up:
		delta = 1
	default:
		delta = -1
	}

	count, err := q.AddVotes(ctx, db.AddVotesParams{ID: id, Delta: delta})
	if err != nil {
		return 0, nil, fmt.Errorf("counting the upvotes: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, nil, fmt.Errorf("committing: %w", err)
	}

	return int(count), w.cookies, nil
}
