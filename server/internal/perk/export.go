// Learned from the owner's earlier perk module, backend/.../perk/PerkRequests.java:206-236
// (export) and shared/Spreadsheet.java:46-60, :256-283 (CSV with a byte order mark, formula-safe cells, a bold header
// that stays in view with a filter, times in Vietnam); changed: ported to Go with excelize, the columns are this app's
// request fields, no about sheet; the writing is shared in internal/platform/spreadsheet.

package perk

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/perk/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform/spreadsheet"
)

// The formats a download is written in, and their media types.
const (
	FormatXLSX = spreadsheet.FormatXLSX
	FormatCSV  = spreadsheet.FormatCSV
	XLSXType   = spreadsheet.XLSXType
	CSVType    = spreadsheet.CSVType
)

// mostExportRows bounds a download, so writing one keeps to bounded memory.
const mostExportRows = 10_000

// Export is a perk's requests as a file, the latest first, with a column for
// each question by its label; the download is audited.
type Export struct {
	Name        string
	ContentType string
	Data        []byte
}

var requestKinds = map[string]string{RequestKindRequest: "Xin perk", RequestKindPreregister: "Đăng ký trước"}

var requestStatuses = map[string]string{
	RequestPending: "Đang chờ", RequestApproved: "Đã duyệt", RequestDeclined: "Chưa được duyệt",
}

// ExportRequests writes a perk's requests in format, for an admin.
func (s *Service) ExportRequests(ctx context.Context, perkID uuid.UUID, format string) (Export, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Export{}, err
	}

	p, err := s.byID(ctx, perkID)
	if err != nil {
		return Export{}, err
	}

	rows, err := s.queries.ListRequestsOfPerk(ctx, perkID)
	if err != nil {
		return Export{}, fmt.Errorf("listing the requests: %w", err)
	}

	if len(rows) > mostExportRows {
		return Export{}, ErrExportTooLarge
	}

	requests, err := s.assemble(ctx, rows, true)
	if err != nil {
		return Export{}, err
	}

	table := exportTable(p.Questions, requests)

	out := Export{Name: "perk-requests." + format}

	switch format {
	case FormatCSV:
		out.ContentType = CSVType
		out.Data, err = spreadsheet.CSV(table)
	default:
		format = FormatXLSX
		out.Name = "perk-requests.xlsx"
		out.ContentType = XLSXType
		out.Data, err = writeXLSX(p.Name, table)
	}

	if err != nil {
		return Export{}, err
	}

	err = s.inTx(ctx, func(_ *db.Queries, tx pgx.Tx) error {
		return s.trail.Record(ctx, tx, resource(perkID, p.Name), audit.PerkRequestsExported{Format: format, Count: len(requests)})
	})
	if err != nil {
		return Export{}, err
	}

	s.logger.InfoContext(ctx, "perk requests exported",
		slog.String("event", "perk.requests_exported"),
		slog.String("format", format),
		slog.Int("count", len(requests)),
	)

	return out, nil
}

// exportTable is the header and a line for each request.
func exportTable(questions []Question, requests []Request) [][]string {
	head := []string{"Người xin", "Email", "Nhóm", "Loại", "Trạng thái", "Ý tưởng", "Bạn sẽ dùng để làm gì"}
	for _, q := range questions {
		head = append(head, q.Label)
	}

	head = append(head, "Gửi lúc", "Xử lý lúc", "Ghi chú")
	table := [][]string{head}

	for _, r := range requests {
		idea := ""
		if r.Idea != nil {
			idea = r.Idea.Title
		}

		line := []string{
			r.Requester.Name, r.Requester.Email, r.Requester.Team, requestKinds[r.Kind], requestStatuses[r.Status],
			idea, r.Purpose,
		}
		for _, q := range questions {
			line = append(line, shownAnswer(q, r.Answers[q.ID]))
		}

		decided := ""
		if r.DecidedAt != nil {
			decided = r.DecidedAt.In(spreadsheet.Zone).Format("2006-01-02 15:04")
		}

		line = append(line, r.CreatedAt.In(spreadsheet.Zone).Format("2006-01-02 15:04"), decided, r.AdminNote)
		table = append(table, line)
	}

	return table
}

// sheetName is a sheet's name: Excel takes 31 characters at most, none of
// \ / ? * [ ] :, and no single quote first or last.
func sheetName(title string) string {
	name := strings.TrimSpace(strings.NewReplacer(`\`, " ", "/", " ", "?", " ", "*", " ", "[", " ", "]", " ", ":", " ").Replace(title))
	if r := []rune(name); len(r) > 31 {
		name = string(r[:31])
	}

	name = strings.Trim(name, "' ")

	if name == "" {
		return "Requests"
	}

	return name
}

func writeXLSX(title string, table [][]string) ([]byte, error) {
	return spreadsheet.XLSX(spreadsheet.Sheet{Name: sheetName(title), Table: table})
}
