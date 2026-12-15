// Package moderation takes the reports people make of ideas and comments
// ("Báo cáo") and lists them to admins, who hide what breaks the rules
// through the idea module. A report keeps its reason as a code the web
// translates, as second-bite keeps an order's problem
// (server/migrations/0036_order_create_problems.sql).
package moderation

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/guest"
	"github.com/kl3inIT/tech-fast-track/server/internal/idea"
	"github.com/kl3inIT/tech-fast-track/server/internal/moderation/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

const (
	maxNoteRunes    = 500
	defaultPageSize = 50
	maxPageSize     = 100
)

// ErrReportInvalid refuses a report out of bounds.
var ErrReportInvalid = platform.NewFailure("MODERATION_REPORT_INVALID", platform.CategoryValidation, platform.Words{
	VI: "Bạn chọn lý do báo cáo. Ghi chú tối đa 500 ký tự.",
	EN: "Choose a reason; a note holds at most 500 characters.",
})

// ErrCursorInvalid refuses a cursor this module did not write.
var ErrCursorInvalid = platform.NewFailure("MODERATION_CURSOR_INVALID", platform.CategoryValidation, platform.Words{
	VI: "Trang tiếp theo không hợp lệ. Bạn tải lại danh sách.",
	EN: "The cursor is not valid; load the list again.",
})

// Service is the module's published API.
type Service struct {
	queries   *db.Queries
	guests    *guest.Service
	ideas     *idea.Service
	logger    *slog.Logger
	byNetwork *platform.Limiter
}

// NewService assembles the module.
func NewService(pool *pgxpool.Pool, guests *guest.Service, ideas *idea.Service, limits platform.Limits, logger *slog.Logger) *Service {
	return &Service{
		queries: db.New(pool), guests: guests, ideas: ideas, logger: logger,
		byNetwork: platform.NewLimiter(limits.ReportsPerHour, time.Hour),
	}
}

// Report records why someone reports a visible idea or comment; a second
// report of the same one from the same browser changes nothing.
func (s *Service) Report(ctx context.Context, kind string, id uuid.UUID, reason, note string) ([]http.Cookie, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > maxNoteRunes {
		return nil, ErrReportInvalid
	}

	if err := s.ideas.CheckVisible(ctx, kind, id); err != nil {
		return nil, err
	}

	if err := s.byNetwork.TakeFor(ctx); err != nil {
		return nil, err
	}

	g, cookies, err := s.guests.Ensure(ctx)
	if err != nil {
		return nil, err
	}

	p := db.InsertReportParams{TargetType: kind, TargetID: id, Reason: reason, Note: note, ReporterGuestID: g.ID}
	if c, ok := platform.CallerFrom(ctx); ok {
		p.ReporterAccountID = uuid.NullUUID{UUID: c.AccountID, Valid: true}
	}

	if err := s.queries.InsertReport(ctx, p); err != nil {
		return nil, fmt.Errorf("recording the report: %w", err)
	}

	s.logger.InfoContext(ctx, "content reported",
		slog.String("event", "moderation.report.recorded"),
		slog.String("target_type", kind),
		slog.String("target_id", id.String()),
		slog.String("reason", reason),
	)

	return cookies, nil
}

// Report is one report as admins read it, with what it reports.
type Report struct {
	ID         uuid.UUID
	TargetType string
	TargetID   uuid.UUID
	// IdeaID is the reported idea, or the idea of the reported comment.
	IdeaID     uuid.UUID
	TargetText string
	// TargetHidden tells whether the target is hidden already, or gone.
	TargetHidden  bool
	TargetGone    bool
	TargetReports int
	Reason        string
	Note          string
	// SignedIn tells whether the reporter was signed in.
	SignedIn  bool
	CreatedAt time.Time
}

// Page is one page of reports; NextCursor is empty on the last one.
type Page struct {
	Items      []Report
	NextCursor string
}

// List answers one page of reports, the latest first, to an admin.
func (s *Service) List(ctx context.Context, targetType, cursor string, limit int) (Page, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Page{}, err
	}

	offset, err := decodeCursor(cursor)
	if err != nil {
		return Page{}, err
	}

	if limit <= 0 || limit > maxPageSize {
		limit = defaultPageSize
	}

	rows, err := s.queries.ListReports(ctx, db.ListReportsParams{
		TargetType: pgtype.Text{String: targetType, Valid: targetType != ""},
		SkipRows:   int32(offset), PageSize: int32(limit + 1), //nolint:gosec // both are bounded above
	})
	if err != nil {
		return Page{}, fmt.Errorf("listing the reports: %w", err)
	}

	var page Page

	if len(rows) > limit {
		rows = rows[:limit]
		page.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset + limit)))
	}

	var ideaIDs, commentIDs []uuid.UUID

	for _, r := range rows {
		if r.TargetType == idea.TargetIdea {
			ideaIDs = append(ideaIDs, r.TargetID)
		} else {
			commentIDs = append(commentIDs, r.TargetID)
		}
	}

	targets, err := s.ideas.Targets(ctx, ideaIDs, commentIDs)
	if err != nil {
		return Page{}, err
	}

	page.Items = make([]Report, 0, len(rows))

	for _, r := range rows {
		t, ok := targets[r.TargetID]
		page.Items = append(page.Items, Report{
			ID: r.ID, TargetType: r.TargetType, TargetID: r.TargetID, IdeaID: t.IdeaID, TargetText: t.Text,
			TargetHidden: t.Hidden, TargetGone: !ok, TargetReports: int(r.TargetReports), Reason: r.Reason, Note: r.Note,
			SignedIn: r.ReporterAccountID.Valid, CreatedAt: r.CreatedAt,
		})
	}

	return page, nil
}

func decodeCursor(cursor string) (int, error) {
	if cursor == "" {
		return 0, nil
	}

	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, ErrCursorInvalid
	}

	n, err := strconv.Atoi(string(raw))
	if err != nil || n < 0 || n > 100_000 {
		return 0, ErrCursorInvalid
	}

	return n, nil
}
