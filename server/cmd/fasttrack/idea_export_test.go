package main

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

const (
	// publicURLInTests is the public site the service is configured with.
	publicURLInTests = "https://ideas.example.com"
	labelNew         = "Mới"
	labelAnonymous   = "Ẩn danh"
)

var (
	exportColumns = []string{
		"STT", "Tiêu đề", "Mô tả", "Cần gì để làm", "Người đăng", "Upvote", "Bình luận", "Muốn tham gia",
		"Trạng thái", "Ngày đăng", "Link",
	}
	exportName = regexp.MustCompile(`filename="y-tuong-\d{8}-\d{4}\.(xlsx|csv)"`)
	exportDate = regexp.MustCompile(`^\d{2}/\d{2}/\d{4} \d{2}:\d{2}$`)
)

// exportedIdeas are a check's own ideas, in the order export sorts them.
type exportedIdeas struct {
	tok                   string
	voted, named, formula string
}

type exportNeed struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// checkIdeaExport: an admin downloads every visible idea as XLSX and CSV,
// the most upvoted first, then the oldest; an anonymous author is "Ẩn danh";
// a title a spreadsheet would run stays text; each download is audited.
func checkIdeaExport(t *testing.T, svc service) {
	t.Helper()

	admin := newAdmin(t, svc, "export.admin@example.com")
	want := postExportedIdeas(t, svc, admin)
	url := svc.api + "/admin/ideas/export"

	if r := send(t, http.MethodGet, url, nil, nil); r.status != http.StatusUnauthorized {
		t.Errorf("a guest's export: %d", r.status)
	}

	if r := send(t, http.MethodGet, url, bearer(signIn(t, svc, "export.member@example.com").Token), nil); r.status != http.StatusForbidden {
		t.Errorf("a member's export: %d", r.status)
	}

	c := send(t, http.MethodGet, url+"?format=csv", admin, nil)
	checkExportCSV(t, c, want)

	x := send(t, http.MethodGet, url+"?format=xlsx", admin, nil)
	if x.status != http.StatusOK ||
		x.header.Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" ||
		!exportName.MatchString(x.header.Get("Content-Disposition")) {
		t.Fatalf("xlsx export: %d %v", x.status, x.header)
	}

	checkExportWorkbook(t, x.body, want)

	for _, r := range []response{c, x} {
		if n := countRows(t, svc, `SELECT count(*) FROM audit_events WHERE action = 'idea.export_ideas' AND request_id = $1`,
			r.header.Get("X-Request-Id")); n != 1 {
			t.Errorf("%d audit events for an export, want 1", n)
		}
	}
}

// postExportedIdeas posts a named idea with needs, a guest's idea titled as a
// formula, an anonymous idea upvoted twice and a hidden idea.
func postExportedIdeas(t *testing.T, svc service, admin http.Header) exportedIdeas {
	t.Helper()

	member := namedMember(t, svc, "export.author@example.com", "Đặng Thu", "Nhóm Dữ liệu")
	tok := token()

	named := postIdea(t, svc, member, map[string]any{
		keyTitle: "Xuất có tên " + tok, keyDescription: "Mô tả đầy đủ",
		"needs": []exportNeed{{"data", "Bảng đơn hàng"}, {"api", "API thanh toán"}},
	})
	formula := postIdea(t, svc, nil, map[string]any{keyTitle: "=1+1 " + tok})
	voted := postIdea(t, svc, member, map[string]any{keyTitle: "Xuất ẩn danh " + tok, keyAnonymous: true})
	hidden := postIdea(t, svc, nil, map[string]any{keyTitle: "Xuất đang ẩn " + tok})

	for range 2 {
		send(t, http.MethodPut, svc.api+"/ideas/"+voted.ID+"/vote", guestCookie(t, svc), nil).decode(t, http.StatusOK, &struct{}{})
	}

	if r := send(t, http.MethodPut, svc.api+"/admin/ideas/"+hidden.ID+"/hidden", admin, map[string]bool{keyHidden: true}); r.status != http.StatusNoContent {
		t.Fatalf("hiding: %d %s", r.status, r.body)
	}

	return exportedIdeas{tok: tok, voted: voted.ID, named: named.ID, formula: formula.ID}
}

// checkExportCSV: the CSV starts with a byte order mark and the header, and
// a title a spreadsheet would run is quoted.
func checkExportCSV(t *testing.T, c response, want exportedIdeas) {
	t.Helper()

	if c.status != http.StatusOK || !strings.HasPrefix(c.header.Get("Content-Type"), "text/csv") ||
		!exportName.MatchString(c.header.Get("Content-Disposition")) || !bytes.HasPrefix(c.body, []byte("\ufeff")) {
		t.Fatalf("csv export: %d %v %.200s", c.status, c.header, c.body)
	}

	rows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(c.body, []byte("\ufeff")))).ReadAll()
	if err != nil || len(rows) < 4 {
		t.Fatalf("csv rows %v: %v", rows, err)
	}

	if !slices.Equal(rows[0], exportColumns) {
		t.Errorf("csv header %q", rows[0])
	}

	checkExportedRows(t, "csv", rows[1:], want, "'=1+1 "+want.tok)
}

// checkExportWorkbook: the sheet "Ý tưởng" has a title, a line with the
// count, the header, the rows, and prints landscape on one page wide.
func checkExportWorkbook(t *testing.T, data []byte, want exportedIdeas) {
	t.Helper()

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = f.Close() }()

	const sheet = "Ý tưởng"

	rows, err := f.GetRows(sheet)
	if err != nil || len(rows) < 6 {
		t.Fatalf("xlsx rows %v: %v", rows, err)
	}

	if !strings.Contains(rows[0][0], "Ý tưởng") || !strings.Contains(rows[1][0], strconv.Itoa(len(rows)-3)+" ý tưởng") {
		t.Errorf("xlsx title rows %q %q", rows[0], rows[1])
	}

	if !slices.Equal(rows[2], exportColumns) {
		t.Errorf("xlsx header %q", rows[2])
	}

	checkExportedRows(t, "xlsx", rows[3:], want, "=1+1 "+want.tok)

	for i := range rows {
		if formula, _ := f.GetCellFormula(sheet, "B"+strconv.Itoa(i+1)); formula != "" {
			t.Errorf("row %d holds a formula %q", i+1, formula)
		}
	}

	checkExportLayout(t, f, sheet)
}

// checkExportLayout: the sheet prints landscape, one page wide.
func checkExportLayout(t *testing.T, f *excelize.File, sheet string) {
	t.Helper()

	layout, err := f.GetPageLayout(sheet)
	if err != nil || layout.Orientation == nil || *layout.Orientation != "landscape" ||
		layout.FitToWidth == nil || *layout.FitToWidth != 1 {
		t.Errorf("page layout %+v: %v", layout, err)
	}
}

// checkExportedRows finds the check's own rows among rows and checks them.
func checkExportedRows(t *testing.T, format string, rows [][]string, want exportedIdeas, formulaTitle string) {
	t.Helper()

	mine := map[string][]string{}
	order := []string{}
	last := 0

	for _, r := range rows {
		if len(r) != len(exportColumns) {
			t.Fatalf("%s row %q has %d cells", format, r, len(r))
		}

		n, err := strconv.Atoi(r[0])
		if err != nil || n != last+1 {
			t.Errorf("%s STT %q after %d", format, r[0], last)
		}

		last = n

		if strings.Contains(r[1], want.tok) {
			id := r[10][strings.LastIndex(r[10], "/")+1:]
			mine[id] = r
			order = append(order, id)
		}
	}

	if !slices.Equal(order, []string{want.voted, want.named, want.formula}) {
		t.Fatalf("%s order %v, want the upvoted, the named, then the formula; hidden left out", format, order)
	}

	checkExportedCells(t, format, mine, want, formulaTitle)
}

// checkExportedCells checks the cells of the check's own rows, by idea; STT
// and the time posted are checked by their shape.
func checkExportedCells(t *testing.T, format string, mine map[string][]string, want exportedIdeas, formulaTitle string) {
	t.Helper()

	link := func(id string) string { return publicURLInTests + "/ideas/" + id }

	for id, cells := range map[string][]string{
		want.voted:   {"Xuất ẩn danh " + want.tok, "", "", labelAnonymous, "2", "0", "0", labelNew, "", link(want.voted)},
		want.named:   {"Xuất có tên " + want.tok, "Mô tả đầy đủ", "Dữ liệu: Bảng đơn hàng\nAPI: API thanh toán", "Đặng Thu (Nhóm Dữ liệu)", "0", "0", "0", labelNew, "", link(want.named)},
		want.formula: {formulaTitle, "", "", labelAnonymous, "0", "0", "0", labelNew, "", link(want.formula)},
	} {
		got := slices.Clone(mine[id][1:])
		if !exportDate.MatchString(got[8]) {
			t.Errorf("%s posted at %q", format, got[8])
		}

		got[8] = ""

		if !slices.Equal(got, cells) {
			t.Errorf("%s row\n got %q\nwant %q", format, got, cells)
		}
	}
}
