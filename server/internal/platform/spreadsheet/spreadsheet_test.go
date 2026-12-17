package spreadsheet_test

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform/spreadsheet"
)

func TestSafeCell(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"=1+1":          "'=1+1",
		"@SUM(A1)":      "'@SUM(A1)",
		"-2+3 rồi":      "'-2+3 rồi",
		"+84 912 345 6": "+84 912 345 6",
		"-12.5":         "-12.5",
		"Bình thường":   "Bình thường",
		"":              "",
	} {
		if got := spreadsheet.SafeCell(in); got != want {
			t.Errorf("SafeCell(%q) = %q, want %q", in, got, want)
		}
	}
}

// A sheet with title lines keeps its header under them, frozen and filtered,
// and its numbers as numbers.
func TestXLSXWithTitles(t *testing.T) {
	t.Parallel()

	data, err := spreadsheet.XLSX(spreadsheet.Sheet{
		Name: "Ý tưởng", Title: "Tiêu đề", Subtitle: "2 dòng",
		Table:  [][]string{{"STT", "Tên"}, {"1", "=1+1"}, {"2", "Hai\nba"}},
		Widths: []float64{6, 30}, Numbers: []int{0}, Zebra: true, Landscape: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = f.Close() }()

	if v, _ := f.GetCellValue("Ý tưởng", "A3"); v != "STT" {
		t.Errorf("header at A3 is %q", v)
	}

	if typ, _ := f.GetCellType("Ý tưởng", "A4"); typ != excelize.CellTypeNumber && typ != excelize.CellTypeUnset {
		t.Errorf("STT cell type %v", typ)
	}

	if formula, _ := f.GetCellFormula("Ý tưởng", "B4"); formula != "" {
		t.Errorf("a formula %q", formula)
	}

	if h, _ := f.GetRowHeight("Ý tưởng", 5); h != 30 {
		t.Errorf("a row of two lines is %v points tall, want 30", h)
	}

	panes, err := f.GetPanes("Ý tưởng")
	if err != nil || !panes.Freeze || panes.YSplit != 3 {
		t.Errorf("panes %+v: %v", panes, err)
	}
}

// The header filters its column, and a landscape sheet prints one page wide.
func TestXLSXFilterAndPrint(t *testing.T) {
	t.Parallel()

	for _, landscape := range []bool{false, true} {
		data, err := spreadsheet.XLSX(spreadsheet.Sheet{
			Name: "S", Title: "T", Table: [][]string{{"a", "b"}, {"1", "2"}}, Landscape: landscape,
		})
		if err != nil {
			t.Fatal(err)
		}

		xml := sheetXML(t, data)
		if !strings.Contains(xml, `<autoFilter ref="$A$2:$B$3"`) {
			t.Errorf("landscape %v: no filter on the header in %s", landscape, xml)
		}

		if got := strings.Contains(xml, `orientation="landscape"`) && strings.Contains(xml, `fitToPage="true"`) &&
			strings.Contains(xml, `fitToHeight="0"`); got != landscape {
			t.Errorf("landscape %v: page setup in %s", landscape, xml)
		}
	}
}

func sheetXML(t *testing.T, data []byte) string {
	t.Helper()

	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}

	r, err := z.Open("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = r.Close() }()

	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}
