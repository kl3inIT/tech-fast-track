// Learned from Fider @db16d31 (AGPL-3.0) app/handlers/post.go:130-146 and app/cmd/routes.go:200 (ExportPostsToCSV, an
// admin route), app/pkg/csv/csv.go:26-41 (number, title, description, created_at, created_by, votes_count,
// comments_count, status), and Quackback @6ca7a1f (AGPL-3.0) apps/web/src/routes/api/export.ts:28-32, :58-68 (403
// unless allowed; title, content, status, author, vote_count, created_at);
// changed: written through internal/platform/spreadsheet as the perk-request download is, with this app's needs and
// joins, the hand-made file's look and order (issue #69), anonymous authors as "Ẩn danh".

package idea

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/idea/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform/spreadsheet"
)

// mostExportRows bounds a download, so writing one keeps to bounded memory.
const mostExportRows = 10_000

// The words of the web for a need's kind and an idea's status
// (web/src/features/ideas/meta.ts).
var (
	needLabels = map[string]string{
		"data": "Dữ liệu", "api": "API", "people": "Người", "budget": "Ngân sách", "tools": "Công cụ", "other": "Khác",
	}
	statusLabels = map[string]string{
		StatusNew: "Mới", StatusUnderReview: "Đang xem xét", StatusPlanned: "Đã lên kế hoạch",
		StatusInProgress: "Đang làm", StatusDone: "Đã xong",
	}
	exportColumns = []string{
		"STT", "Tiêu đề", "Mô tả", "Cần gì để làm", "Người đăng", "Upvote", "Bình luận", "Muốn tham gia",
		"Trạng thái", "Ngày đăng", "Link",
	}
	exportWidths = []float64{6, 32, 50, 34, 22, 9, 11, 16, 16, 17, 48}
	// exportNumbers are the columns written as numbers: STT and the counts.
	exportNumbers = []int{0, 5, 6, 7}
)

// Export is the ideas as a file.
type Export struct {
	Name        string
	ContentType string
	Data        []byte
}

// ExportIdeas writes every visible idea in format, for an admin: the most
// upvoted first, then the oldest. Each links to its page under the configured
// public address, or origin when none is. The download is audited.
func (s *Service) ExportIdeas(ctx context.Context, format, origin string) (Export, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Export{}, err
	}

	v, err := s.viewerOf(ctx)
	if err != nil {
		return Export{}, err
	}

	rows, err := s.queries.ExportIdeas(ctx, mostExportRows+1)
	if err != nil {
		return Export{}, fmt.Errorf("listing the ideas: %w", err)
	}

	if len(rows) > mostExportRows {
		return Export{}, ErrExportTooLarge
	}

	ideaRows := make([]ideaRow, len(rows))
	for i, r := range rows {
		ideaRows[i] = ideaRow(r)
	}

	ideas, err := s.assemble(ctx, v, ideaRows)
	if err != nil {
		return Export{}, err
	}

	base := s.publicURL
	if base == "" {
		base = origin
	}

	now := time.Now().In(spreadsheet.Zone)
	table := ideaTable(ideas, base)

	if format != spreadsheet.FormatCSV {
		format = spreadsheet.FormatXLSX
	}

	out := Export{Name: "y-tuong-" + now.Format("20060102-1504") + "." + format}

	switch format {
	case spreadsheet.FormatCSV:
		out.ContentType = spreadsheet.CSVType
		out.Data, err = spreadsheet.CSV(table)
	default:
		out.ContentType = spreadsheet.XLSXType
		out.Data, err = spreadsheet.XLSX(spreadsheet.Sheet{
			Name: "Ý tưởng", Title: "Ý tưởng đã đăng",
			Subtitle: fmt.Sprintf("%d ý tưởng · xuất lúc %s (giờ Hà Nội)", len(ideas), now.Format("02/01/2006 15:04")),
			Table:    table, Widths: exportWidths, Numbers: exportNumbers, Zebra: true, Landscape: true,
		})
	}

	if err != nil {
		return Export{}, err
	}

	err = s.inTx(ctx, func(_ *db.Queries, tx pgx.Tx) error {
		return s.trail.Record(ctx, tx, audit.Resource{Type: audit.ResourceIdea, ID: audit.AllID, Label: "Mọi ý tưởng"},
			audit.IdeasExported{Format: format, Count: len(ideas)})
	})
	if err != nil {
		return Export{}, err
	}

	s.logger.InfoContext(ctx, "ideas exported",
		slog.String("event", "idea.ideas_exported"),
		slog.String("format", format),
		slog.Int("count", len(ideas)),
	)

	return out, nil
}

// ideaTable is the header and a line for each idea, linked under base.
func ideaTable(ideas []Idea, base string) [][]string {
	table := [][]string{exportColumns}

	for n, i := range ideas {
		needs := make([]string, 0, len(i.Needs))
		for _, need := range i.Needs {
			needs = append(needs, needLabels[need.Kind]+": "+need.Text)
		}

		table = append(table, []string{
			strconv.Itoa(n + 1), i.Title, i.Description, strings.Join(needs, "\n"), exportAuthor(i),
			strconv.Itoa(i.VoteCount), strconv.Itoa(i.CommentCount), strconv.Itoa(i.JoinCount), statusLabels[i.Status],
			i.CreatedAt.In(spreadsheet.Zone).Format("02/01/2006 15:04"), base + "/ideas/" + i.ID.String(),
		})
	}

	return table
}

// exportAuthor is the author as the download names them: an anonymous idea
// is "Ẩn danh", never its nickname or account.
func exportAuthor(i Idea) string {
	if i.Anonymous {
		return "Ẩn danh"
	}

	if i.Author.Team != "" {
		return i.Author.Name + " (" + i.Author.Team + ")"
	}

	return i.Author.Name
}
