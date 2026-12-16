package idea

import (
	_ "embed"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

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
		folded := !strings.ContainsRune(line, '*') && !strings.ContainsFunc(line, func(r rune) bool { return r > unicode.MaxASCII && r != 'đ' })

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

const (
	octet   = `(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)`
	dmyDate = `(?:3[01]|[12]\d|0?[1-9])[/.\-](?:1[0-2]|0?[1-9])[/.\-](?:19|20)\d\d`
)

var (
	emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}`)
	// IPv4 addresses are not numbers to join.
	ipv4Pattern = regexp.MustCompile(`(?P<pre>^|[^\d.])` + octet + `(?:\.` + octet + `){3}(?P<post>[^\d.]|$)`)
	// Dates (dd/mm/yyyy, ISO, year ranges, month/year), as libphonenumber's
	// SLASH_SEPARATED_DATES and TIME_STAMPS bound them. Longer alternatives come
	// first so a match ends on a whole group; maskDates keeps one that is joined
	// to more digits.
	datePattern = regexp.MustCompile(
		dmyDate + `(?:[ \t]*[\-–][ \t]*` + dmyDate + `)?|` +
			`(?:19|20)\d\d[/.\-](?:1[0-2]|0?[1-9])[/.\-](?:3[01]|[12]\d|0?[1-9])|` +
			`(?:19|20)\d\d(?:[ \t]*[/\-–][ \t]*(?:19|20)\d\d)+|` +
			`(?:1[0-2]|0?[1-9])[/.\-](?:19|20)\d\d`)
	// Percentages (libphonenumber PhoneNumberMatcher.isInvalidPunctuationSymbol)
	// and decimal or thousand-grouped atoms that never join neighboring numbers.
	percentPattern = regexp.MustCompile(`\d+(?:[.,]\d+)*%`)
	// A dot- or comma-decimal or thousand-grouped amount, matched as a whole
	// dot/comma-joined atom.
	atomPattern = regexp.MustCompile(`\d+(?:\.\d+)+|\d+,\d+`)
	// A thousand-grouped amount such as 500.000 or 50.000.000.
	amountPattern = regexp.MustCompile(`^[1-9]\d{0,2}(\.\d{3})+$`)
	// A run of digits with spaces, dots, dashes, brackets, slashes or "+"
	// between them, within one line: libphonenumber's VALID_PUNCTUATION.
	digitRunPattern = regexp.MustCompile(`(?:\(\+?|\+)?\d(?:[ \t\x{a0}.\-()/+]*\d)*\)?`)
	// Breaks between separate numbers, from libphonenumber's INNER_MATCHES:
	// hyphens, slashes or "+" with space beside them, or wide hyphens.
	partBreakPattern = regexp.MustCompile(`[ \t\x{a0}]+[\-–/]|[\-+–/][ \t\x{a0}]+|[\x{2012}-\x{2015}\x{ff0d}]`)
	// A full stop followed by space ("1. 0912 345 678"), split only after
	// checking whether the segment itself is a dot-space phone ("0912. 345. 678").
	dotSpacePattern = regexp.MustCompile(`\.[ \t\x{a0}]+`)
	// Vietnamese mobile (9 digits after 0/84) and fixed-line (10 digits after
	// 0/84) prefixes, from libphonenumber resources/PhoneNumberMetadata.xml.
	phonePattern = regexp.MustCompile(`^(?:84|0)(?:` +
		`(?:3\d\d|5(?:[1689]\d|2[238]|59)|7[06-9]\d|8(?:[1-8]\d|9[6-9])|9(?:[0-8]\d|9[013-9]))\d{6}|` +
		`2(?:0[3-9]|1[0-689]|2[0-25-9]|[38][2-9]|4[2-8]|5[124-9]|6[0-39]|7[0-7]|9[0-4679])\d{7}` +
		`)$`)
	// An identity card number: 9 digits (CMND) or 12 (CCCD).
	idNumberPattern = regexp.MustCompile(`^(\d{12}|\d{9})$`)
	// Folded lower-case contact or ID words whose digits may be stuck directly
	// to the word (e.g. "sđt0912345678", "CCCD001092001234"). Any other letter
	// prefix keeps the code reading per PhoneNumberMatcher.java:402-419.
	contactPrefixes = map[string]struct{}{
		"sdt":      {},
		"dt":       {},
		"goi":      {},
		"call":     {},
		"tel":      {},
		"phone":    {},
		"mobile":   {},
		"hotline":  {},
		"zalo":     {},
		"viber":    {},
		"whatsapp": {},
		"cccd":     {},
		"cmnd":     {},
		"cmt":      {},
		"cancuoc":  {},
	}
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

		for _, oneAsL := range []bool{false, true} {
			joined := " " + strings.Join(words(text, oneAsL), " ") + " "
			folded := fold(joined)

			for _, w := range blockedWords {
				if w.pattern.MatchString(joined) || (w.folded && w.pattern.MatchString(folded)) {
					return ErrProfanity
				}
			}
		}
	}

	return nil
}

// checkNumbers masks non-number atoms (IPs, dates, percentages, decimals and
// thousand-grouped amounts), splits each remaining digit run on libphonenumber
// INNER_MATCHES boundaries, and checks whitespace-separated tokens for phone
// numbers and whole parts for ID numbers. A phone number wins over an ID.
func checkNumbers(text string) error {
	id := false

	for {
		masked := ipv4Pattern.ReplaceAllString(text, "${pre} , ${post}")
		if masked == text {
			break
		}

		text = masked
	}

	text = maskDates(text)
	text = percentPattern.ReplaceAllString(text, " , ")
	text = maskAtoms(text)

	for _, loc := range digitRunPattern.FindAllStringIndex(text, -1) {
		run := text[loc[0]:loc[1]]
		// Skip the code token immediately preceded by a letter (version strings
		// like "v1.12.345678", order/invoice codes like "INV0912345678"), per
		// PhoneNumberMatcher.java:402-419, unless the preceding word is a
		// contact or ID word (e.g. "sđt0912345678", "CCCD0010.92.00.1234").
		// Anything after the first break in the run is checked as usual.
		idPrefixed := hasIDPrefix(text[:loc[0]])
		codeGoesOn := false

		if isLetterCodePrefix(text[:loc[0]], run) {
			run, codeGoesOn = trimLetterCode(run)
			if run == "" {
				continue
			}

			idPrefixed = false
		}

		for i, part := range splitParts(run) {
			err := checkSegment(part, idPrefixed)
			if errors.Is(err, ErrPhone) {
				return err
			}

			// Digits right after "HD001-" are the rest of the code; only a
			// phone there is refused ("SP01-0912345678").
			id = id || (err != nil && (!codeGoesOn || i != 0))
		}
	}

	if id {
		return ErrIDNumber
	}

	return nil
}

// maskAtoms replaces decimals and thousand-grouped amounts with a separator so
// they never join neighboring numbers. A "+84.xxx.xxx.xxx" that matches a
// Vietnamese phone prefix and does not end in ".000.000" is kept as a phone.
func maskAtoms(text string) string {
	var b strings.Builder

	last := 0

	for _, loc := range atomPattern.FindAllStringIndex(text, -1) {
		atom := text[loc[0]:loc[1]]
		if !isNonNumberAtom(atom, text[:loc[0]]) {
			continue
		}

		b.WriteString(text[last:loc[0]])
		b.WriteString(" , ")

		last = loc[1]
	}

	b.WriteString(text[last:])

	return b.String()
}

func isNonNumberAtom(atom, before string) bool {
	if i := strings.IndexByte(atom, ','); i >= 0 {
		// Comma decimal (e.g. 1,5 or 21,028511), not two long numbers joined by a comma.
		return i <= 6 && len(atom)-i-1 <= 8
	}

	if amountPattern.MatchString(atom) {
		return !isDottedVNPhone(atom, before)
	}

	// Standalone single-dot decimal whose fractional part is not 3 digits
	// (e.g. coordinates 21.028511 or 99.95).
	if strings.Count(atom, ".") == 1 {
		i := strings.IndexByte(atom, '.')
		digits := atom[:i] + atom[i+1:]

		if len(atom)-i-1 != 3 && !phonePattern.MatchString(digits) && !hasSpacePhonePrefix(before, digits) {
			return true
		}
	}

	return false
}

func isDottedVNPhone(atom, before string) bool {
	if strings.HasSuffix(atom, ".000.000") {
		return false
	}

	digits := strings.ReplaceAll(atom, ".", "")
	if phonePattern.MatchString(digits) {
		return true
	}

	if phonePattern.MatchString("84"+digits) && hasVNCountryPrefix(before) {
		return true
	}

	return hasSpacePhonePrefix(before, digits)
}

func hasVNCountryPrefix(before string) bool {
	trimmed := strings.TrimRight(before, " \t\u00a0")
	if len(trimmed) == len(before) {
		switch {
		case strings.HasSuffix(before, "-"):
			trimmed = strings.TrimSuffix(before, "-")
		case strings.HasSuffix(before, ")"):
			trimmed = before
		default:
			return false
		}
	}

	trimmed = strings.TrimSuffix(trimmed, ")")
	if strings.HasSuffix(trimmed, "+84") {
		return true
	}

	if !strings.HasSuffix(trimmed, "84") {
		return false
	}

	prefix := trimmed[:len(trimmed)-2]

	return prefix == "" || !isDigit(prefix[len(prefix)-1])
}

func hasSpacePhonePrefix(before, digits string) bool {
	trimmed := strings.TrimRight(before, " \t\u00a0")
	if len(trimmed) == len(before) || trimmed == "" {
		return false
	}

	trimmed = strings.TrimSuffix(trimmed, ")")

	end := len(trimmed)
	start := end

	for start > 0 && isDigit(trimmed[start-1]) {
		start--
	}

	prefix := trimmed[start:end]
	if len(prefix) < 2 || len(prefix) > 4 || prefix[0] != '0' {
		return false
	}

	return phonePattern.MatchString(prefix + digits)
}

func trailingWord(s string) (string, string) {
	i := len(s)
	for i > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:i])
		if !unicode.IsLetter(r) {
			break
		}

		i -= size
	}

	return s[i:], s[:i]
}

func hasContactPrefix(before string) bool {
	word, rest := trailingWord(before)
	if word == "" {
		return false
	}

	folded := fold(strings.ToLower(word))
	if _, ok := contactPrefixes[folded]; ok {
		return true
	}

	if folded == "cuoc" {
		prev, _ := trailingWord(strings.TrimRight(rest, " \t\u00a0"))

		return fold(strings.ToLower(prev)) == "can"
	}

	return false
}

func hasIDPrefix(before string) bool {
	trimmed := strings.TrimRight(before, " \t\u00a0:")

	word, rest := trailingWord(trimmed)
	if word == "" {
		return false
	}

	switch fold(strings.ToLower(word)) {
	case "cccd", "cmnd", "cmt", "cancuoc":
		return true
	case "cuoc":
		prev, _ := trailingWord(strings.TrimRight(rest, " \t\u00a0"))

		return fold(strings.ToLower(prev)) == "can"
	default:
		return false
	}
}

func isLetterCodePrefix(before, run string) bool {
	if before == "" || !isDigit(run[0]) {
		return false
	}

	r, _ := utf8.DecodeLastRuneInString(before)

	return unicode.IsLetter(r) && !hasContactPrefix(before)
}

// trimLetterCode drops the leading code token stuck to a letter prefix
// (digits with optional internal dots) and returns the remainder from the
// first space, hyphen, slash, bracket or "+" break, and whether a bare hyphen
// joins the remainder to the code.
func trimLetterCode(run string) (string, bool) {
	for i, r := range run {
		if (r >= '0' && r <= '9') || r == '.' {
			continue
		}

		if r == '/' || r == '-' {
			rest := run[i+1:]

			return rest, r == '-' && rest != "" && isDigit(rest[0])
		}

		return run[i:], false
	}

	return "", false
}

// splitParts splits a digit run on operator/range breaks and parenthesis
// boundaries (PhoneNumberMatcher.java INNER_MATCHES and MATCHING_BRACKETS).
func splitParts(run string) []string {
	var parts []string

	for _, seg := range partBreakPattern.Split(run, -1) {
		var (
			cur   strings.Builder
			depth int
		)

		for i := range len(seg) {
			c := seg[i]
			switch c {
			case '(':
				if depth == 0 {
					prefix := digitsOnly(cur.String())
					if prefix != "" && prefix != "84" {
						parts = append(parts, cur.String())
						cur.Reset()
					}
				}

				depth++

				cur.WriteByte(c)
			case ')':
				if depth == 0 {
					if cur.Len() > 0 {
						parts = append(parts, cur.String())
						cur.Reset()
					}

					continue
				}

				depth--

				cur.WriteByte(c)
			default:
				cur.WriteByte(c)
			}
		}

		if cur.Len() > 0 {
			parts = append(parts, cur.String())
		}
	}

	return parts
}

// checkSegment checks a bracket/operator-delimited segment. If it contains a
// full stop followed by space, it first tests whether the whole segment is a
// dot-space phone ("0912. 345. 678") before splitting on ". " as INNER_MATCHES
// does for list markers ("1. 0912 345 678").
func checkSegment(seg string, hasIDPrefix bool) error {
	if dotSpacePattern.MatchString(seg) {
		if isDotSpacePhone(seg) {
			return ErrPhone
		}

		id := false

		for i, sub := range dotSpacePattern.Split(seg, -1) {
			err := checkPart(sub, hasIDPrefix && i == 0)
			if errors.Is(err, ErrPhone) {
				return err
			}

			id = id || err != nil
		}

		if id {
			return ErrIDNumber
		}

		return nil
	}

	return checkPart(seg, hasIDPrefix)
}

func isDotSpacePhone(seg string) bool {
	groups := digitGroups(seg)
	if len(groups) < 2 || groups[0] < 2 {
		return false
	}

	digits := digitsOnly(seg)

	return phonePattern.MatchString(digits) && isPhoneGrouping(digits, groups)
}

// checkPart checks spans of whitespace-separated tokens for a Vietnamese phone
// number (with phone-shaped grouping), splits compact "/" or "-" joined pairs
// of phones, and checks the whole part (or a standalone pure-digit token) for
// an ID number in an ID-like grouping.
func checkPart(part string, hasIDPrefix bool) error {
	rawTokens := strings.Fields(part)
	if len(rawTokens) == 0 {
		return nil
	}

	tokens := make([]string, 0, len(rawTokens))
	pureDigits := make([]bool, 0, len(rawTokens))
	tokenGroups := make([][]int, 0, len(rawTokens))

	var (
		all       strings.Builder
		allGroups []int
	)

	for _, raw := range rawTokens {
		d := digitsOnly(raw)
		if d == "" {
			continue
		}

		g := digitGroups(raw)

		tokens = append(tokens, d)
		pureDigits = append(pureDigits, len(d) == len(raw))
		tokenGroups = append(tokenGroups, g)

		all.WriteString(d)

		allGroups = append(allGroups, g...)
	}

	if hasPhoneSpan(tokens, tokenGroups) || hasJoinedPhoneToken(rawTokens) {
		return ErrPhone
	}

	if idNumberPattern.MatchString(all.String()) && isIDGrouping(allGroups, len(tokens) > 1, hasIDPrefix) {
		return ErrIDNumber
	}

	for i, tok := range tokens {
		if pureDigits[i] && idNumberPattern.MatchString(tok) {
			return ErrIDNumber
		}
	}

	return nil
}

func hasPhoneSpan(tokens []string, tokenGroups [][]int) bool {
	for i := range tokens {
		var (
			digits strings.Builder
			groups []int
		)

		for j := i; j < len(tokens); j++ {
			digits.WriteString(tokens[j])
			groups = append(groups, tokenGroups[j]...)

			if digits.Len() > 12 {
				break
			}

			s := digits.String()
			if phonePattern.MatchString(s) && isPhoneGrouping(s, groups) {
				return true
			}
		}
	}

	return false
}

// hasJoinedPhoneToken catches two phones joined by "/" or "-" without spaces
// (e.g. "0912345678/0987654321", "0912.345.678/0987.654.321",
// "0912345678-0987654321"), as libphonenumber's INNER_MATCHES breaks on "/".
func hasJoinedPhoneToken(rawTokens []string) bool {
	for _, raw := range rawTokens {
		for _, sep := range []string{"/", "-"} {
			if !strings.Contains(raw, sep) {
				continue
			}

			for piece := range strings.SplitSeq(raw, sep) {
				d := digitsOnly(piece)
				if phonePattern.MatchString(d) && isPhoneGrouping(d, digitGroups(piece)) {
					return true
				}
			}
		}
	}

	return false
}

func digitGroups(s string) []int {
	var (
		groups []int
		cur    int
	)

	for i := range len(s) {
		if isDigit(s[i]) {
			cur++

			continue
		}

		if cur > 0 {
			groups = append(groups, cur)
			cur = 0
		}
	}

	if cur > 0 {
		groups = append(groups, cur)
	}

	return groups
}

// isPhoneGrouping checks whether digit group lengths match a Vietnamese phone
// formatting shape (libphonenumber PhoneNumberMetadata.xml VN formats plus
// common spaced/dotted/single-digit variants).
func isPhoneGrouping(digits string, groups []int) bool {
	if len(groups) == 1 || len(groups) == len(digits) {
		return true
	}

	if strings.HasPrefix(digits, "84") && groups[0] == 2 {
		return matchGroupShape(groups[1:], vnIntlPhoneShapes)
	}

	if strings.HasPrefix(digits, "0") {
		return matchGroupShape(groups, vnNationalPhoneShapes)
	}

	return false
}

// isIDGrouping checks whether digit group lengths match a 9- or 12-digit ID
// shape rather than space-grouped thousands ("100 000 000", "120 150 180") or
// dotted version strings ("1.12.345678", "10.0.19045.3803").
func isIDGrouping(groups []int, spaceSeparated, hasIDPrefix bool) bool {
	if len(groups) == 1 {
		return true
	}

	if spaceSeparated && !hasIDPrefix {
		return matchGroupShape(groups, [][]int{{4, 4, 4}})
	}

	if hasIDPrefix && matchGroupShape(groups, [][]int{{4, 4, 1}}) {
		return true
	}

	return matchGroupShape(groups, vnIDShapes)
}

func matchGroupShape(groups []int, shapes [][]int) bool {
	for _, shape := range shapes {
		if slices.Equal(groups, shape) {
			return true
		}
	}

	return false
}

var (
	vnNationalPhoneShapes = [][]int{
		// 10-digit mobile (0xxx xxx xxx, 0xx xxx xxxx, 0x xxxx xxxx, etc.).
		{4, 6},
		{3, 7},
		{2, 8},
		{5, 5},
		{6, 4},
		{4, 3, 3},
		{3, 3, 4},
		{3, 4, 3},
		{2, 4, 4},
		{4, 2, 4},
		{4, 4, 2},
		{4, 2, 2, 2},
		{2, 2, 3, 3},
		{2, 3, 3, 2},
		{1, 3, 3, 3},
		{3, 2, 2, 3},
		{3, 3, 2, 2},
		{2, 2, 2, 2, 2},
		// 11-digit fixed-line (024 3826 1234, 0210 382 1234, etc.).
		{3, 8},
		{4, 7},
		{3, 4, 4},
		{4, 3, 4},
		{4, 4, 3},
		{3, 3, 5},
		{3, 4, 2, 2},
		{4, 2, 2, 3},
		{4, 3, 2, 2},
		{3, 2, 3, 3},
		{3, 2, 2, 4},
	}
	vnIntlPhoneShapes = [][]int{
		// 9-digit mobile after country code 84.
		{9},
		{3, 3, 3},
		{2, 3, 4},
		{3, 4, 2},
		{3, 2, 2, 2},
		{4, 5},
		{2, 4, 3},
		{4, 2, 3},
		{3, 6},
		{1, 1, 1, 1, 1, 1, 1, 1, 1},
		// 10-digit fixed-line after country code 84.
		{10},
		{2, 4, 4},
		{3, 4, 3},
		{3, 3, 4},
		{2, 8},
		{3, 7},
		{2, 4, 2, 2},
		{3, 2, 2, 3},
		{3, 3, 2, 2},
	}
	vnIDShapes = [][]int{
		// 9-digit CMND.
		{3, 3, 3},
		{3, 6},
		{4, 5},
		{3, 2, 4},
		{4, 2, 3},
		// 12-digit CCCD.
		{4, 4, 4},
		{3, 3, 3, 3},
		{4, 2, 2, 4},
		{6, 6},
		{3, 3, 6},
		{4, 8},
		{3, 9},
	}
)

func digitsOnly(s string) string {
	var b strings.Builder

	for i := range len(s) {
		if isDigit(s[i]) {
			b.WriteByte(s[i])
		}
	}

	return b.String()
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
// resolve-leetspeak dictionary. '1' maps to 'i'; as better_profanity's
// CHARS_MAPPING also reads it as 'l', it does so only inside a word, before a
// letter ("s1ut"), so product codes like "VC1" and spaced tokens like "c 1 m"
// and "s 1 u t" stay allowed.
var leet = map[rune]rune{
	'4': 'a', '@': 'a', '3': 'e', '6': 'g', '1': 'i', '0': 'o',
	'5': 's', '$': 's', '7': 't', '2': 'z',
}

type singleTok struct {
	ch     string
	digit  bool
	letter bool
}

// words splits text into its words in lower case. A "*" stays in a word, so
// a masked spelling on the list matches; in a word with a letter, leetspeak
// is read as letters; letters written one by one ("v.c.l", "đ m", "v c 1")
// are joined, but not across a slash ("đ/m", "d/m/yyyy").
func words(text string, oneAsL bool) []string {
	text = strings.ReplaceAll(strings.ToLower(norm.NFC.String(text)), "/", " / ")
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) && r != '*' && r != '@' && r != '$' && r != '/'
	})

	var (
		out []string
		run []singleTok
	)

	flush := func() {
		if len(run) == 0 {
			return
		}

		out = appendRun(out, run)
		run = run[:0]
	}

	for _, f := range fields {
		if f == "/" {
			flush()

			continue
		}

		if tok, ok := singleToken(f, len(run) > 0); ok {
			run = append(run, tok)

			continue
		}

		flush()

		out = append(out, readLeet(f, oneAsL))
	}

	flush()

	return out
}

func singleToken(f string, inRun bool) (singleTok, bool) {
	runes := []rune(f)
	if len(runes) != 1 {
		return singleTok{}, false
	}

	r := runes[0]
	if unicode.IsLetter(r) {
		return singleTok{ch: f, letter: true}, true
	}

	if inRun && r == '*' {
		return singleTok{ch: "*"}, true
	}

	if l, ok := leet[r]; ok {
		return singleTok{ch: string(l), digit: unicode.IsDigit(r)}, true
	}

	return singleTok{}, false
}

func appendRun(out []string, run []singleTok) []string {
	hasLetter := false

	for _, tok := range run {
		if tok.letter {
			hasLetter = true

			break
		}
	}

	if !hasLetter {
		return out
	}

	var joined strings.Builder
	for _, tok := range run {
		joined.WriteString(tok.ch)
	}

	out = append(out, joined.String())

	// If the run began with a list number ("1. d m"), also emit the suffix
	// after leading digits so the number cannot hide a spelled-out word.
	firstNonDigit := 0
	for firstNonDigit < len(run) && run[firstNonDigit].digit {
		firstNonDigit++
	}

	if firstNonDigit > 0 && firstNonDigit < len(run) {
		var tail strings.Builder
		for _, tok := range run[firstNonDigit:] {
			tail.WriteString(tok.ch)
		}

		out = append(out, tail.String())
	}

	return out
}

func readLeet(word string, oneAsL bool) string {
	if !strings.ContainsFunc(word, unicode.IsLetter) {
		return word
	}

	runes := []rune(word)
	for i, r := range runes {
		if r == '1' && oneAsL && beforeLetter(runes[i+1:]) {
			runes[i] = 'l'
		} else if l, ok := leet[r]; ok {
			runes[i] = l
		}
	}

	return string(runes)
}

// beforeLetter reports whether the next rune that is not a '1' is a letter.
func beforeLetter(rest []rune) bool {
	for _, r := range rest {
		if r != '1' {
			return unicode.IsLetter(r)
		}
	}

	return false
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
