package audit

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

const (
	defaultPageSize = 50
	maxPageSize     = 100
)

// ErrCursorInvalid refuses a cursor this module did not write.
var ErrCursorInvalid = platform.NewFailure("AUDIT_CURSOR_INVALID", platform.CategoryValidation, platform.Words{
	VI: "Trang tiếp theo không hợp lệ. Bạn tải lại danh sách.",
	EN: "The cursor is not valid; load the list again.",
})

// Event is one recorded action as admins read it.
type Event struct {
	ID         uuid.UUID
	OccurredAt time.Time
	Action     string
	// ActorLabel names the admin; empty for the command line.
	ActorLabel    string
	ResourceType  string
	ResourceID    string
	ResourceLabel string
	Details       map[string]any
}

// Page is one page of events; NextCursor is empty on the last one.
type Page struct {
	Items      []Event
	NextCursor string
}

// List answers one page of the trail, the latest first, to an admin, as
// Quackback's audit log page reads its feed
// (apps/web/src/components/admin/settings/security/audit-log-page.tsx).
func (s *Service) List(ctx context.Context, cursor string, limit int) (Page, error) {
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

	rows, err := s.queries.ListEvents(ctx, db.ListEventsParams{
		SkipRows: int32(offset), PageSize: int32(limit + 1), //nolint:gosec // both are bounded above
	})
	if err != nil {
		return Page{}, fmt.Errorf("listing the audit trail: %w", err)
	}

	var page Page

	if len(rows) > limit {
		rows = rows[:limit]
		page.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset + limit)))
	}

	page.Items = make([]Event, 0, len(rows))

	for _, r := range rows {
		details := map[string]any{}
		if err := json.Unmarshal(r.Details, &details); err != nil {
			return Page{}, fmt.Errorf("reading the details of %s: %w", r.ID, err)
		}

		page.Items = append(page.Items, Event{
			ID: r.ID, OccurredAt: r.OccurredAt, Action: r.Action, ActorLabel: r.ActorLabel.String,
			ResourceType: r.ResourceType, ResourceID: r.ResourceID, ResourceLabel: r.ResourceLabel.String, Details: details,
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
