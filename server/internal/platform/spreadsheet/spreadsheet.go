// Learned from the owner's earlier perk module, shared/Spreadsheet.java:46-60, :256-283 (CSV with a byte order
// mark, formula-safe cells, a bold header that stays in view with a filter, times in Vietnam), first ported in
// server/internal/perk/export.go; changed: shared by the perk and idea downloads, with optional title lines,
// column widths, numbers, zebra lines and a landscape print one page wide for the idea download (issue #69).

// Package spreadsheet writes a table as an XLSX workbook or a CSV file for an
// admin's download.
package spreadsheet

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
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

// Zone is where every time in a download is read.
var Zone = func() *time.Location {
	z, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.FixedZone("ICT", 7*60*60)
	}

	return z
}()

// figure is a phone number or a figure: a leading sign with nothing a
// spreadsheet could call.
var figure = regexp.MustCompile(`^[+-]?[0-9 ().-]*$`)

// SafeCell writes a cell a spreadsheet would run as a formula as text; a
// phone number keeps its leading plus.
func SafeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) && !figure.MatchString(s) {
		return "'" + s
	}

	return s
}

// CSV writes table, its header first, with every cell after the header safe.
func CSV(table [][]string) ([]byte, error) {
	var b bytes.Buffer

	// The byte order mark tells Excel the file is UTF-8, so names keep their
	// accents.
	b.WriteString("\ufeff")

	w := csv.NewWriter(&b)

	for i, line := range table {
		if i > 0 {
			safe := make([]string, len(line))
			for j, c := range line {
				safe[j] = SafeCell(c)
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

// Sheet is a table as one sheet of a workbook. Only Name and Table are
// required.
type Sheet struct {
	Name string
	// Title and Subtitle, when set, are lines above the header.
	Title    string
	Subtitle string
	// Table is the header, then a line for each row.
	Table [][]string
	// Widths are the columns' widths in characters, from the first.
	Widths []float64
	// Numbers are the columns, from 0, whose cells are written as numbers.
	Numbers []int
	// Zebra shades every other line.
	Zebra bool
	// Landscape prints the sheet landscape, one page wide.
	Landscape bool
}

// headerRow is the row of the header, under the title lines.
func (s Sheet) headerRow() int {
	row := 1

	for _, line := range []string{s.Title, s.Subtitle} {
		if line != "" {
			row++
		}
	}

	return row
}

// styles are the sheet's cell styles.
type styles struct {
	title, subtitle, head, wrap, zebra int
}

// sheetStyles are a bold header on a grey band, cells that wrap, and the
// title lines and zebra lines a sheet may ask for.
func sheetStyles(f *excelize.File) (styles, error) {
	var (
		s   styles
		err error
	)

	for _, n := range []struct {
		id    *int
		style *excelize.Style
	}{
		{&s.head, &excelize.Style{
			Font: &excelize.Font{Bold: true},
			Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"E7E6E6"}},
		}},
		{&s.wrap, &excelize.Style{Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}}},
		{&s.zebra, &excelize.Style{
			Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F7F7F7"}},
			Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"},
		}},
		{&s.title, &excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}}},
		{&s.subtitle, &excelize.Style{Font: &excelize.Font{Italic: true, Color: "595959"}}},
	} {
		if *n.id, err = f.NewStyle(n.style); err != nil {
			return styles{}, fmt.Errorf("styling the sheet: %w", err)
		}
	}

	return s, nil
}

// XLSX writes s as a workbook of one sheet: its header stays in view and
// filters the lines under it.
func XLSX(s Sheet) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := f.SetSheetName("Sheet1", s.Name); err != nil {
		return nil, fmt.Errorf("naming the sheet: %w", err)
	}

	header := s.headerRow()

	// The stream writer writes what the sheet holds besides its rows from
	// the sheet as it is when the writer starts and when it flushes, and
	// drops what is set after.
	if err := prepare(f, s, header); err != nil {
		return nil, err
	}

	sw, err := f.NewStreamWriter(s.Name)
	if err != nil {
		return nil, fmt.Errorf("writing the sheet: %w", err)
	}

	st, err := sheetStyles(f)
	if err != nil {
		return nil, err
	}

	for i, w := range s.Widths {
		if err := sw.SetColWidth(i+1, i+1, w); err != nil {
			return nil, fmt.Errorf("sizing a column: %w", err)
		}
	}

	top, err := excelize.CoordinatesToCellName(1, header+1)
	if err != nil {
		return nil, fmt.Errorf("naming a cell: %w", err)
	}

	// The stream writer takes the panes before any row.
	if err := sw.SetPanes(&excelize.Panes{Freeze: true, YSplit: header, TopLeftCell: top, ActivePane: "bottomLeft"}); err != nil {
		return nil, fmt.Errorf("freezing the header: %w", err)
	}

	if err := writeTitles(sw, s, st); err != nil {
		return nil, err
	}

	if err := writeRows(sw, s, header, st); err != nil {
		return nil, err
	}

	if err := sw.Flush(); err != nil {
		return nil, fmt.Errorf("writing the sheet: %w", err)
	}

	b, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("writing the workbook: %w", err)
	}

	return b.Bytes(), nil
}

// writeTitles writes the title lines above the header.
func writeTitles(sw *excelize.StreamWriter, s Sheet, st styles) error {
	row := 0

	for _, line := range []struct {
		text  string
		style int
	}{{s.Title, st.title}, {s.Subtitle, st.subtitle}} {
		if line.text == "" {
			continue
		}

		row++

		cell, err := excelize.CoordinatesToCellName(1, row)
		if err != nil {
			return fmt.Errorf("naming a cell: %w", err)
		}

		if err := sw.SetRow(cell, []any{excelize.Cell{Value: line.text, StyleID: line.style}}); err != nil {
			return fmt.Errorf("writing a title: %w", err)
		}
	}

	return nil
}

// writeRows writes the header at row header and the lines under it.
func writeRows(sw *excelize.StreamWriter, s Sheet, header int, st styles) error {
	for i, line := range s.Table {
		cells := make([]any, len(line))

		for j, c := range line {
			style := st.wrap

			switch {
			case i == 0:
				style = st.head
			case s.Zebra && i%2 == 0:
				style = st.zebra
			}

			var value any = c
			if n, err := strconv.Atoi(c); i > 0 && err == nil && slices.Contains(s.Numbers, j) {
				value = n
			}

			cells[j] = excelize.Cell{Value: value, StyleID: style}
		}

		cell, err := excelize.CoordinatesToCellName(1, header+i)
		if err != nil {
			return fmt.Errorf("naming a cell: %w", err)
		}

		var opts []excelize.RowOpts
		if h := s.rowHeight(line); h > 0 {
			opts = append(opts, excelize.RowOpts{Height: h})
		}

		if err := sw.SetRow(cell, cells, opts...); err != nil {
			return fmt.Errorf("writing a row: %w", err)
		}
	}

	return nil
}

// The height of a line of text at the default font, and the most a row may
// be, in points.
const (
	lineHeight    = 15
	mostRowHeight = 409
)

// rowHeight is how tall line's wrapped cells need its row: a cell holds about
// as many characters on a line as its column's width. A sheet without widths
// leaves its rows to the spreadsheet (0); the stream writer writes rows
// without a height, which LibreOffice then shows one line tall.
func (s Sheet) rowHeight(line []string) float64 {
	if len(s.Widths) == 0 {
		return 0
	}

	lines := 1

	for j, c := range line {
		if j >= len(s.Widths) {
			break
		}

		perLine := max(1, int(s.Widths[j]))
		n := 0

		for part := range strings.SplitSeq(c, "\n") {
			n += max(1, (utf8.RuneCountInString(part)+perLine-1)/perLine)
		}

		lines = max(lines, n)
	}

	return min(float64(lines*lineHeight), mostRowHeight)
}

// prepare filters the header and sets how the sheet prints.
func prepare(f *excelize.File, s Sheet, header int) error {
	first, err := excelize.CoordinatesToCellName(1, header)
	if err != nil {
		return fmt.Errorf("naming a cell: %w", err)
	}

	last, err := excelize.CoordinatesToCellName(len(s.Table[0]), header+len(s.Table)-1)
	if err != nil {
		return fmt.Errorf("naming a cell: %w", err)
	}

	if err := f.AutoFilter(s.Name, first+":"+last, nil); err != nil {
		return fmt.Errorf("filtering the header: %w", err)
	}

	if !s.Landscape {
		return nil
	}

	fit, wide, tall, landscape := true, 1, 0, "landscape"

	if err := f.SetSheetProps(s.Name, &excelize.SheetPropsOptions{FitToPage: &fit}); err != nil {
		return fmt.Errorf("fitting the sheet to the page: %w", err)
	}

	if err := f.SetPageLayout(s.Name, &excelize.PageLayoutOptions{
		Orientation: &landscape, FitToWidth: &wide, FitToHeight: &tall,
	}); err != nil {
		return fmt.Errorf("laying the page out: %w", err)
	}

	return nil
}
