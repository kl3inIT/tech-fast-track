package idea

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/idea/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// ErrReasonRequired refuses a look at an author without a reason.
var ErrReasonRequired = platform.NewFailure("IDEA_REVEAL_REASON_REQUIRED", platform.CategoryValidation, platform.Words{
	VI: "Bạn ghi lý do xem người đăng.",
	EN: "Give the reason for looking at the author.",
})

// SetStatus moves an idea to status, for an admin.
func (s *Service) SetStatus(ctx context.Context, id uuid.UUID, status string) (Idea, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Idea{}, err
	}

	err := s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		row, err := q.SetIdeaStatus(ctx, db.SetIdeaStatusParams{ID: id, Status: status})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrIdeaNotFound
		}

		if err != nil {
			return fmt.Errorf("changing the status: %w", err)
		}

		if row.Previous == status {
			return nil
		}

		return s.trail.Record(ctx, tx, audit.Resource{Type: audit.ResourceIdea, ID: id.String(), Label: row.Title},
			audit.IdeaStatusChanged{From: row.Previous, To: status})
	})
	if err != nil {
		return Idea{}, err
	}

	return s.Get(ctx, id)
}

// SetIdeaHidden hides an idea from everyone but admins, or shows it again.
func (s *Service) SetIdeaHidden(ctx context.Context, id uuid.UUID, hidden bool) error {
	return s.setHidden(ctx, TargetIdea, id, hidden)
}

// SetCommentHidden hides a comment from everyone but admins, or shows it
// again.
func (s *Service) SetCommentHidden(ctx context.Context, id uuid.UUID, hidden bool) error {
	return s.setHidden(ctx, TargetComment, id, hidden)
}

func (s *Service) setHidden(ctx context.Context, kind string, id uuid.UUID, hidden bool) error {
	caller, err := platform.RequireAdmin(ctx)
	if err != nil {
		return err
	}

	admin := uuid.NullUUID{UUID: caller.AccountID, Valid: true}

	return s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		var (
			label        string
			err          error
			notFound     = ErrIdeaNotFound
			resourceType = audit.ResourceIdea
		)

		if kind == TargetComment {
			notFound, resourceType = ErrCommentNotFound, audit.ResourceComment
			label, err = q.SetCommentHidden(ctx, db.SetCommentHiddenParams{ID: id, Hidden: hidden, AdminID: admin})
		} else {
			label, err = q.SetIdeaHidden(ctx, db.SetIdeaHiddenParams{ID: id, Hidden: hidden, AdminID: admin})
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return notFound
		}

		if err != nil {
			return fmt.Errorf("hiding the %s: %w", kind, err)
		}

		return s.trail.Record(ctx, tx, audit.Resource{Type: resourceType, ID: id.String(), Label: label}, visibility(hidden))
	})
}

func visibility(hidden bool) audit.Action {
	if hidden {
		return audit.ContentHidden{}
	}

	return audit.ContentShown{}
}

// The kinds of post whose author an admin may reveal.
const (
	TargetIdea    = "idea"
	TargetComment = "comment"
)

// RevealAuthor returns the account behind an anonymous idea or comment to an
// admin, and records who looked, when, at which post and why in the audit
// trail, in the same transaction: no look goes unrecorded.
func (s *Service) RevealAuthor(ctx context.Context, kind string, id uuid.UUID, reason string) (identity.Account, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return identity.Account{}, err
	}

	reason = strings.TrimSpace(reason)
	if reason == "" {
		return identity.Account{}, ErrReasonRequired
	}

	var account uuid.UUID

	err := s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		author, anonymous, label, resourceType, err := s.authorOf(ctx, q, kind, id)
		if err != nil {
			return err
		}

		if !anonymous {
			return ErrNotAnonymous
		}

		if !author.Valid {
			return ErrNoAccount
		}

		account = author.UUID

		return s.trail.Record(ctx, tx, audit.Resource{Type: resourceType, ID: id.String(), Label: label},
			audit.AuthorRevealed{Reason: reason})
	})
	if err != nil {
		return identity.Account{}, err
	}

	return s.accounts.Account(ctx, account)
}

func (s *Service) authorOf(
	ctx context.Context, q *db.Queries, kind string, id uuid.UUID,
) (author uuid.NullUUID, anonymous bool, label, resourceType string, err error) {
	if kind == TargetComment {
		r, err := q.CommentAuthor(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.NullUUID{}, false, "", "", ErrCommentNotFound
		}

		return r.AuthorAccountID, r.Anonymous, r.Label, audit.ResourceComment, err
	}

	r, err := q.IdeaAuthor(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.NullUUID{}, false, "", "", ErrIdeaNotFound
	}

	return r.AuthorAccountID, r.Anonymous, r.Label, audit.ResourceIdea, err
}

// Target is an idea or a comment as a report shows it to admins.
type Target struct {
	ID     uuid.UUID
	IdeaID uuid.UUID
	// Text is an idea's title or a comment's words.
	Text   string
	Hidden bool
}

// Targets returns the ideas and comments of ids that exist, keyed by id.
func (s *Service) Targets(ctx context.Context, ideaIDs, commentIDs []uuid.UUID) (map[uuid.UUID]Target, error) {
	out := map[uuid.UUID]Target{}

	if len(ideaIDs) > 0 {
		rows, err := s.queries.IdeaTargets(ctx, ideaIDs)
		if err != nil {
			return nil, fmt.Errorf("reading the reported ideas: %w", err)
		}

		for _, r := range rows {
			out[r.ID] = Target{ID: r.ID, IdeaID: r.ID, Text: r.Title, Hidden: r.HiddenAt != nil}
		}
	}

	if len(commentIDs) > 0 {
		rows, err := s.queries.CommentTargets(ctx, commentIDs)
		if err != nil {
			return nil, fmt.Errorf("reading the reported comments: %w", err)
		}

		for _, r := range rows {
			out[r.ID] = Target{ID: r.ID, IdeaID: r.IdeaID, Text: r.Body, Hidden: r.Hidden}
		}
	}

	return out, nil
}

// CheckVisible tells whether a visible idea or comment of kind exists, which
// is what people may report.
func (s *Service) CheckVisible(ctx context.Context, kind string, id uuid.UUID) error {
	if kind == TargetIdea {
		_, err := s.Get(ctx, id)

		return err
	}

	c, err := s.queries.GetComment(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && c.HiddenAt != nil) {
		return ErrCommentNotFound
	}

	if err != nil {
		return fmt.Errorf("reading the comment: %w", err)
	}

	_, err = s.Get(ctx, c.IdeaID)

	return err
}

func (s *Service) inTx(ctx context.Context, fn func(*db.Queries, pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(s.queries.WithTx(tx), tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing: %w", err)
	}

	return nil
}
