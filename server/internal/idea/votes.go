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

	w, err := s.writerOf(ctx, false)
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

	if err := lockForVote(ctx, q, id, voter.GuestID); err != nil {
		return 0, nil, err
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

// lockForVote acquires the guest lock before the idea row lock, matching
// MergeGuestVotes's lock order so a guest vote cannot slip in between
// DropCollidingGuestVotes and MoveGuestVotes or deadlock with a merge.
func lockForVote(ctx context.Context, q *db.Queries, id uuid.UUID, guestID uuid.NullUUID) error {
	if guestID.Valid {
		if err := q.LockGuestVotes(ctx, guestID.UUID); err != nil {
			return fmt.Errorf("locking the guest's upvotes: %w", err)
		}
	}

	if _, err := q.LockVisibleIdea(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return ErrIdeaNotFound
	} else if err != nil {
		return fmt.Errorf("reading the idea: %w", err)
	}

	return nil
}

// MergeGuestVotes makes the upvotes of ctx's guest accountID's, in tx, the
// transaction that signs that browser in: an idea both upvoted keeps one.
// A second sign-in finds no guest upvote left and changes nothing.
func (s *Service) MergeGuestVotes(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) error {
	g, ok, err := s.guests.Current(ctx)
	if err != nil || !ok {
		return err
	}

	q := s.queries.WithTx(tx)
	guestID := uuid.NullUUID{UUID: g.ID, Valid: true}
	account := uuid.NullUUID{UUID: accountID, Valid: true}

	if err := q.LockGuestVotes(ctx, g.ID); err != nil {
		return fmt.Errorf("locking the guest's upvotes: %w", err)
	}

	if err := q.LockGuestVotedIdeas(ctx, guestID); err != nil {
		return fmt.Errorf("locking the guest's upvoted ideas: %w", err)
	}

	if err := q.DropCollidingGuestVotes(ctx, db.DropCollidingGuestVotesParams{GuestID: guestID, AccountID: account}); err != nil {
		return fmt.Errorf("dropping the guest's upvotes the account has: %w", err)
	}

	if err := q.MoveGuestVotes(ctx, db.MoveGuestVotesParams{AccountID: account, GuestID: guestID}); err != nil {
		return fmt.Errorf("moving the guest's upvotes: %w", err)
	}

	return nil
}
