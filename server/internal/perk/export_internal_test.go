package perk

import "testing"

// Excel refuses a sheet name that starts or ends with a single quote, so a perk
// named so, or cut to 31 characters just after one, still downloads.
func TestWriteXLSXQuotedTitle(t *testing.T) {
	t.Parallel()

	table := [][]string{{"Email"}, {"an@example.com"}}

	for _, title := range []string{
		"'Leading and trailing quote'",
		"Gói ưu đãi máy chủ cho nhóm ab' và nhiều hơn",
		"''",
	} {
		if _, err := writeXLSX(title, table); err != nil {
			t.Errorf("writeXLSX(%q): %v", title, err)
		}
	}
}
