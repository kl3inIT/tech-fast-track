package idea

import (
	_ "embed"
	"errors"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

//go:embed blocked_words.txt
var blockedWordsFile string

// blockedWord matches one entry of the list as whole words, each letter
// repeated once or more. An entry whose only non-ASCII letter is đ is matched
// against the folded text too; one with other diacritics only as written,
// since folded it would hit common words (lồn/lớn, buồi/buổi, cặc/các).
type blockedWord struct {
	pattern *regexp.Regexp
	folded  bool
}

var blockedWords = func() []blockedWord {
	var out []blockedWord

	for line := range strings.SplitSeq(blockedWordsFile, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		line = strings.ToLower(norm.NFC.String(line))
		folded := !strings.ContainsFunc(line, func(r rune) bool { return r > unicode.MaxASCII && r != 'đ' })

		var parts []string

		for word := range strings.FieldsSeq(line) {
			if folded {
				word = fold(word)
			}

			var b strings.Builder
			for _, r := range word {
				b.WriteString(regexp.QuoteMeta(string(r)) + "+")
			}

			parts = append(parts, b.String())
		}

		out = append(out, blockedWord{
			pattern: regexp.MustCompile(" " + strings.Join(parts, " ") + " "),
			folded:  folded,
		})
	}

	return out
}()

const octet = `(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)`

var (
	emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}`)
	// Dates and IPv4 addresses are not numbers to join; libphonenumber's
	// matcher drops slash dates and time stamps too.
	notNumberPattern = regexp.MustCompile(`(?P<pre>^|[^\d.])(?:` +
		`\d{1,2}[/.\-]\d{1,2}[/.\-]\d{4}|` +
		octet + `(?:\.` + octet + `){3}` +
		`)(?P<post>\D|$)`)
	// An ISO date, month/year or year range, as libphonenumber's TIME_STAMPS
	// bounds them. Longer alternatives come first so a match ends on a whole
	// group; maskDates keeps one that is part of a longer number.
	datePattern = regexp.MustCompile(`(?:19|20)\d\d[/.\-](?:1[0-2]|0?[1-9])[/.\-](?:3[01]|[12]\d|0?[1-9])|` +
		`(?:19|20)\d\d(?:[ \t]*[/\-–][ \t]*(?:19|20)\d\d)+|` +
		`(?:1[0-2]|0?[1-9])[/.\-](?:19|20)\d\d`)
	// A run of digits with spaces, dots, dashes, brackets, slashes or "+"
	// between them, within one line: libphonenumber's VALID_PUNCTUATION.
	digitRunPattern = regexp.MustCompile(`\d(?:[ \t\x{a0}.\-()/+]*\d)*`)
	// A hyphen or "+" with a space beside it parts two numbers, as in
	// libphonenumber's matcher ("12345 - 332-445-1234").
	rangeBreakPattern = regexp.MustCompile(`[ \t\x{a0}]+[\-+–]|[\-+–][ \t\x{a0}]+`)
	// An amount with dots between thousands, such as 100.000.000, or a group
	// of digits.
	digitGroupPattern = regexp.MustCompile(`[1-9]\d{0,2}(?:\.\d{3})+|\d+`)
	amountPattern     = regexp.MustCompile(`^[1-9]\d{0,2}(\.\d{3})+$`)
	// A Vietnamese number with 0 or 84 before it: a mobile number has nine
	// digits after that, a landline ten starting with 2 (libphonenumber VN).
	phonePattern = regexp.MustCompile(`^(84|0)([35789]\d{8}|2\d{9})$`)
	// An identity card number: 9 digits (CMND) or 12 (CCCD).
	idNumberPattern = regexp.MustCompile(`^(\d{12}|\d{9})$`)
)

// checkContent refuses text with a blocked word, a phone number, an email
// address or an identity card number.
func checkContent(texts ...string) error {
	for _, text := range texts {
		text = norm.NFKC.String(text)

		if emailPattern.MatchString(text) {
			return ErrEmail
		}

		if err := checkNumbers(text); err != nil {
			return err
		}

		joined := " " + strings.Join(words(text), " ") + " "
		folded := fold(joined)

		for _, w := range blockedWords {
			if w.pattern.MatchString(joined) || (w.folded && w.pattern.MatchString(folded)) {
				return ErrProfanity
			}
		}
	}

	return nil
}

// checkNumbers reads each run of digits as groups and tries every span of
// whole groups as a phone or ID number, so a number before one ("1. 0912 345
// 678") does not hide it. An amount alone is not read as a number. A phone
// number wins over the ID number some of its digits make.
func checkNumbers(text string) error {
	id := false

	for {
		masked := notNumberPattern.ReplaceAllString(text, "${pre} , ${post}")
		if masked == text {
			break
		}

		text = masked
	}

	text = maskDates(text)

	for _, loc := range digitRunPattern.FindAllStringIndex(text, -1) {
		// "+84.912.345.678" reads as an amount without its "+".
		plus := loc[0] > 0 && text[loc[0]-1] == '+'

		for _, part := range rangeBreakPattern.Split(text[loc[0]:loc[1]], -1) {
			err := checkGroups(digitGroupPattern.FindAllString(part, -1), plus)
			if errors.Is(err, ErrPhone) {
				return err
			}

			id = id || err != nil
			plus = false
		}
	}

	if id {
		return ErrIDNumber
	}

	return nil
}

// checkGroups tries every span of whole groups as a phone or ID number.
func checkGroups(groups []string, plus bool) error {
	var id error

	for i := range groups {
		var digits strings.Builder

		amounts := true

		for _, g := range groups[i:] {
			digits.WriteString(strings.ReplaceAll(g, ".", ""))
			amounts = amounts && amountPattern.MatchString(g)

			if digits.Len() > 12 {
				break
			}

			switch {
			case amounts && (!plus || i > 0):
			case phonePattern.MatchString(digits.String()):
				return ErrPhone
			case !amounts && idNumberPattern.MatchString(digits.String()):
				id = ErrIDNumber
			}
		}
	}

	return id
}

// maskDates hides the dates in text that stand alone: one joined to a digit
// by a dot, dash, slash or "+" (0912.34.56.78, 09-2020-1234) is a phone or ID
// number. A space or a range dash beside it parts it, as in rangeBreakPattern.
func maskDates(text string) string {
	var b strings.Builder

	last := 0

	for _, loc := range datePattern.FindAllStringIndex(text, -1) {
		before := strings.TrimRight(text[:loc[0]], ".-/+")
		after := strings.TrimLeft(text[loc[1]:], ".-/+")

		if (before != "" && isDigit(before[len(before)-1])) || (after != "" && isDigit(after[0])) {
			continue
		}

		b.WriteString(text[last:loc[0]])
		b.WriteString(" , ")

		last = loc[1]
	}

	b.WriteString(text[last:])

	return b.String()
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// leet reads digits and symbols written for letters, from obscenity's
// resolve-leetspeak dictionary.
var leet = map[rune]rune{
	'4': 'a', '@': 'a', '3': 'e', '6': 'g', '1': 'i', '0': 'o',
	'5': 's', '$': 's', '7': 't', '2': 'z',
}

// words splits text into its words in lower case. A "*" stays in a word, so
// a masked spelling on the list matches; in a word with a letter, leetspeak
// is read as letters; letters written one by one ("v.c.l", "đ m") are joined,
// but not across a slash ("đ/m", "d/m/yyyy").
func words(text string) []string {
	text = strings.ReplaceAll(strings.ToLower(norm.NFC.String(text)), "/", " / ")
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) && r != '*' && r != '@' && r != '$' && r != '/'
	})

	var (
		out    []string
		single bool
	)

	for _, f := range fields {
		if f == "/" {
			single = false
			continue
		}

		f = readLeet(f)

		one := len([]rune(f)) == 1 && strings.ContainsFunc(f, unicode.IsLetter)
		if one && single {
			out[len(out)-1] += f
			continue
		}

		single = one

		out = append(out, f)
	}

	return out
}

func readLeet(word string) string {
	if !strings.ContainsFunc(word, unicode.IsLetter) {
		return word
	}

	return strings.Map(func(r rune) rune {
		if l, ok := leet[r]; ok {
			return l
		}

		return r
	}, word)
}

// fold removes Vietnamese diacritics and writes đ as d.
func fold(text string) string {
	var b strings.Builder

	for _, r := range norm.NFD.String(text) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case r == 'đ':
			b.WriteRune('d')
		default:
			b.WriteRune(r)
		}
	}

	return norm.NFC.String(b.String())
}

// CheckContent refuses text the filter of ideas and comments refuses, for
// the other modules that take people's words.
func CheckContent(texts ...string) error {
	return checkContent(texts...)
}
