package idea

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/idea/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// Member is a signed-in person who wants to join an idea.
type Member struct {
	AccountID uuid.UUID
	Name      string
	Team      string
	JoinedAt  time.Time
}

// Join says the signed-in caller wants to join a visible idea; joining twice
// changes nothing.
func (s *Service) Join(ctx context.Context, ideaID uuid.UUID) ([]Member, error) {
	return s.changeJoin(ctx, ideaID, true)
}

// Leave takes the caller's join back.
func (s *Service) Leave(ctx context.Context, ideaID uuid.UUID) ([]Member, error) {
	return s.changeJoin(ctx, ideaID, false)
}

func (s *Service) changeJoin(ctx context.Context, ideaID uuid.UUID, join bool) ([]Member, error) {
	caller, err := platform.RequireCaller(ctx)
	if err != nil {
		return nil, err
	}

	if _, err := s.Get(ctx, ideaID); err != nil {
		return nil, err
	}

	p := db.InsertJoinParams{IdeaID: ideaID, AccountID: caller.AccountID}
	if join {
		err = s.queries.InsertJoin(ctx, p)
	} else {
		err = s.queries.DeleteJoin(ctx, db.DeleteJoinParams(p))
	}

	if err != nil {
		return nil, fmt.Errorf("changing the join: %w", err)
	}

	return s.members(ctx, ideaID)
}

// Members returns who wants to join a visible idea, the first first.
func (s *Service) Members(ctx context.Context, ideaID uuid.UUID) ([]Member, error) {
	if _, err := s.Get(ctx, ideaID); err != nil {
		return nil, err
	}

	return s.members(ctx, ideaID)
}

func (s *Service) members(ctx context.Context, ideaID uuid.UUID) ([]Member, error) {
	rows, err := s.queries.ListJoins(ctx, ideaID)
	if err != nil {
		return nil, fmt.Errorf("listing who joined: %w", err)
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.AccountID)
	}

	accounts, err := s.accounts.Accounts(ctx, ids)
	if err != nil {
		return nil, err
	}

	out := make([]Member, 0, len(rows))
	for _, r := range rows {
		a := accounts[r.AccountID]
		out = append(out, Member{AccountID: r.AccountID, Name: memberName(a), Team: a.Team, JoinedAt: r.CreatedAt})
	}

	return out, nil
}
