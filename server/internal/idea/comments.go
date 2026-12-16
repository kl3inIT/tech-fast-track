package idea

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/idea/internal/db"
)

// Comment is a top-level comment with its replies, or a reply.
type Comment struct {
	ID        uuid.UUID
	ParentID  *uuid.UUID
	Body      string
	Author    Author
	Anonymous bool
	Hidden    bool
	CreatedAt time.Time
	Replies   []Comment
}

// Comments returns the comments of a visible idea, the oldest first, each
// top-level comment with its replies. Hidden comments, and the replies of a
// hidden comment, are read by admins only.
func (s *Service) Comments(ctx context.Context, ideaID uuid.UUID) ([]Comment, error) {
	if _, err := s.Get(ctx, ideaID); err != nil {
		return nil, err
	}

	v, err := s.viewerOf(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.ListComments(ctx, ideaID)
	if err != nil {
		return nil, fmt.Errorf("listing the comments: %w", err)
	}

	accountIDs := []uuid.UUID{}

	for _, r := range rows {
		if r.AuthorAccountID.Valid && !r.Anonymous {
			accountIDs = append(accountIDs, r.AuthorAccountID.UUID)
		}
	}

	accounts, err := s.accounts.Accounts(ctx, accountIDs)
	if err != nil {
		return nil, err
	}

	roots := []Comment{}
	index := map[uuid.UUID]int{}

	for _, r := range rows {
		if r.HiddenAt != nil && !v.admin {
			continue
		}

		c := Comment{
			ID: r.ID, Body: r.Body, Author: authorOf(r.AuthorAccountID, r.Anonymous, r.AuthorNickname, accounts),
			Anonymous: r.Anonymous, Hidden: r.HiddenAt != nil, CreatedAt: r.CreatedAt,
		}

		if !r.ParentID.Valid {
			c.Replies = []Comment{}
			index[r.ID] = len(roots)
			roots = append(roots, c)

			continue
		}

		// A reply of a comment left out is left out with it.
		if i, ok := index[r.ParentID.UUID]; ok {
			c.ParentID = &r.ParentID.UUID
			roots[i].Replies = append(roots[i].Replies, c)
		}
	}

	return roots, nil
}

// CommentDraft is what a person writes of a comment.
type CommentDraft struct {
	Body string
	// ParentID answers a comment; a reply to a reply answers its top-level
	// comment, so threads stay one level deep.
	ParentID  *uuid.UUID
	Anonymous bool
}

// Comment adds a comment to a visible idea.
func (s *Service) Comment(ctx context.Context, ideaID uuid.UUID, d CommentDraft) (Comment, []http.Cookie, error) {
	d.Body = strings.TrimSpace(d.Body)
	if d.Body == "" || utf8.RuneCountInString(d.Body) > maxCommentRunes {
		return Comment{}, nil, ErrCommentInvalid
	}

	if err := checkContent(d.Body); err != nil {
		return Comment{}, nil, err
	}

	if _, err := s.Get(ctx, ideaID); err != nil {
		return Comment{}, nil, err
	}

	parent, err := s.parentOf(ctx, ideaID, d.ParentID)
	if err != nil {
		return Comment{}, nil, err
	}

	if err := s.commentsByNetwork.TakeFor(ctx); err != nil {
		return Comment{}, nil, err
	}

	w, err := s.writerOf(ctx, d.Anonymous)
	if err != nil {
		return Comment{}, nil, err
	}

	anonymous := d.Anonymous || w.account == nil

	row, err := s.queries.InsertComment(ctx, db.InsertCommentParams{
		IdeaID: ideaID, ParentID: nullable(parent), Body: d.Body, AuthorAccountID: nullable(w.account),
		AuthorGuestID: w.guest.ID, Anonymous: anonymous, AuthorNickname: w.nickname,
	})
	if err != nil {
		return Comment{}, nil, fmt.Errorf("adding the comment: %w", err)
	}

	s.logger.InfoContext(ctx, "comment added",
		slog.String("event", "idea.comment.added"),
		slog.String("idea_id", ideaID.String()),
		slog.String("comment_id", row.ID.String()),
	)

	var accountIDs []uuid.UUID
	if w.account != nil && !anonymous {
		accountIDs = []uuid.UUID{*w.account}
	}

	accounts, err := s.accounts.Accounts(ctx, accountIDs)
	if err != nil {
		return Comment{}, nil, err
	}

	return Comment{
		ID: row.ID, ParentID: parent, Body: d.Body, Anonymous: anonymous, CreatedAt: row.CreatedAt,
		Author:  authorOf(nullable(w.account), anonymous, w.nickname, accounts),
		Replies: []Comment{},
	}, w.cookies, nil
}

// parentOf is the top-level comment a reply answers: the comment named, or
// its own parent; a hidden one cannot be answered.
func (s *Service) parentOf(ctx context.Context, ideaID uuid.UUID, id *uuid.UUID) (*uuid.UUID, error) {
	if id == nil {
		return nil, nil
	}

	c, err := s.queries.GetComment(ctx, *id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (c.IdeaID != ideaID || c.HiddenAt != nil)) {
		return nil, ErrCommentNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("reading the comment: %w", err)
	}

	if c.ParentID.Valid {
		return s.parentOf(ctx, ideaID, &c.ParentID.UUID)
	}

	return &c.ID, nil
}
