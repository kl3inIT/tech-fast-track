// Learned from the owner's earlier perk module, backend/.../perk/PerkRequests.java:206-236
// (export) and shared/Spreadsheet.java:46-60, :256-283 (CSV with a byte order mark, formula-safe cells, a bold header
// that stays in view with a filter, times in Vietnam); changed: ported to Go with excelize, the columns are this app's
// request fields, no about sheet.

package perk

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/perk/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// The formats a download is written in.
const (
	FormatXLSX = "xlsx"
	FormatCSV  = "csv"
)

// The media types of the formats.
const (
	XLSXType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	CSVType  = "text/csv; charset=utf-8"
)

// mostExportRows bounds a download, so writing one keeps to bounded memory.
const mostExportRows = 10_000

// exportZone is where every time in a download is read.
var exportZone = func() *time.Location {
	z, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.FixedZone("ICT", 7*60*60)
	}

	return z
}()

// figure is a phone number or a figure: a leading sign with nothing a
// spreadsheet could call.
var figure = regexp.MustCompile(`^[+-]?[0-9 ().-]*$`)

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
		out.Data, err = writeCSV(table)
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
			decided = r.DecidedAt.In(exportZone).Format("2006-01-02 15:04")
		}

		line = append(line, r.CreatedAt.In(exportZone).Format("2006-01-02 15:04"), decided, r.AdminNote)
		table = append(table, line)
	}

	return table
}

// safeCell writes a cell a spreadsheet would run as a formula as text; a
// phone number keeps its leading plus.
func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) && !figure.MatchString(s) {
		return "'" + s
	}

	return s
}

func writeCSV(table [][]string) ([]byte, error) {
	var b bytes.Buffer

	// The byte order mark tells Excel the file is UTF-8, so names keep their
	// accents.
	b.WriteString("\ufeff")

	w := csv.NewWriter(&b)

	for i, line := range table {
		if i > 0 {
			safe := make([]string, len(line))
			for j, c := range line {
				safe[j] = safeCell(c)
			}

			line = safe
		}

		if err := w.Write(line); err != nil {
			return nil, fmt.Errorf("writing the csv: %w", err)
		}
	}

	w.Flush()

	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("writing the csv: %w", err)
	}

	return b.Bytes(), nil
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

// sheetStyles are a bold header on a grey band, and cells that wrap.
func sheetStyles(f *excelize.File) (int, int, error) {
	head, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"E7E6E6"}},
	})
	if err != nil {
		return 0, 0, fmt.Errorf("styling the header: %w", err)
	}

	wrap, err := f.NewStyle(&excelize.Style{Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}})
	if err != nil {
		return 0, 0, fmt.Errorf("styling the cells: %w", err)
	}

	return head, wrap, nil
}

func writeXLSX(title string, table [][]string) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := sheetName(title)
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return nil, fmt.Errorf("naming the sheet: %w", err)
	}

	sw, err := f.NewStreamWriter(sheet)
	if err != nil {
		return nil, fmt.Errorf("writing the sheet: %w", err)
	}

	head, wrap, err := sheetStyles(f)
	if err != nil {
		return nil, err
	}

	if err := sw.SetPanes(&excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return nil, fmt.Errorf("freezing the header: %w", err)
	}

	if err := writeRows(sw, table, head, wrap); err != nil {
		return nil, err
	}

	if err := sw.Flush(); err != nil {
		return nil, fmt.Errorf("writing the sheet: %w", err)
	}

	last, err := excelize.CoordinatesToCellName(len(table[0]), len(table))
	if err != nil {
		return nil, fmt.Errorf("naming a cell: %w", err)
	}

	if err := f.AutoFilter(sheet, "A1:"+last, nil); err != nil {
		return nil, fmt.Errorf("filtering the header: %w", err)
	}

	b, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("writing the workbook: %w", err)
	}

	return b.Bytes(), nil
}

// writeRows writes the header in head's style and the lines in wrap's.
func writeRows(sw *excelize.StreamWriter, table [][]string, head, wrap int) error {
	for i, line := range table {
		cells := make([]any, len(line))

		for j, c := range line {
			style := wrap
			if i == 0 {
				style = head
			}

			cells[j] = excelize.Cell{Value: c, StyleID: style}
		}

		cell, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			return fmt.Errorf("naming a cell: %w", err)
		}

		if err := sw.SetRow(cell, cells); err != nil {
			return fmt.Errorf("writing a row: %w", err)
		}
	}

	return nil
}
