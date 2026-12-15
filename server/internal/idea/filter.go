package idea

import (
	_ "embed"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

//go:embed blocked_words.txt
var blockedWordsFile string

// blockedWords holds each blocked word or phrase between spaces, so it
// matches whole words of a text written the same way.
var blockedWords = func() []string {
	var out []string

	for line := range strings.SplitSeq(blockedWordsFile, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		out = append(out, " "+strings.Join(words(line), " ")+" ")
	}

	return out
}()

var (
	emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}`)
	// A Vietnamese phone number: 0 or +84 and nine digits, spaces, dots or
	// hyphens allowed between them, not inside a longer number.
	phonePattern = regexp.MustCompile(`(^|[^\d])(\+?84|0)([ .\-]?\d){9}([^\d]|$)`)
	// An identity card number: 9 digits (CMND) or 12 (CCCD) on their own.
	idNumberPattern = regexp.MustCompile(`(^|[^\d])(\d{12}|\d{9})([^\d]|$)`)
)

// checkContent refuses text with a blocked word, a phone number, an email
// address or an identity card number.
func checkContent(texts ...string) error {
	for _, text := range texts {
		text = norm.NFC.String(text)

		switch {
		case emailPattern.MatchString(text):
			return ErrEmail
		case phonePattern.MatchString(text):
			return ErrPhone
		case idNumberPattern.MatchString(text):
			return ErrIDNumber
		}

		joined := " " + strings.Join(words(text), " ") + " "
		for _, w := range blockedWords {
			if strings.Contains(joined, w) {
				return ErrProfanity
			}
		}
	}

	return nil
}

// words splits text into its words in lower case; a "*" stays in a word, so
// a masked spelling on the list matches.
func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(norm.NFC.String(text)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) && r != '*'
	})
}

// CheckContent refuses text the filter of ideas and comments refuses, for
// the other modules that take people's words.
func CheckContent(texts ...string) error {
	return checkContent(texts...)
}
