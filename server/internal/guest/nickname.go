package guest

import (
	"math/rand/v2"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	minNicknameRunes = 2
	maxNicknameRunes = 40
)

// reservedNames are folded names that a guest cannot adopt.
var reservedNames = map[string]struct{}{
	"admin":         {},
	"administrator": {},
	"quan tri":      {},
	"quan tri vien": {},
	"ban quan tri":  {},
	"mod":           {},
	"moderator":     {},
	"he thong":      {},
	"system":        {},
	"support":       {},
	"ho tro":        {},
	"fast track":    {},
}

// stripFormat removes Unicode format characters (category Cf, such as
// zero-width spaces) so they cannot bypass reserved or member name checks.
func stripFormat(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}

		return r
	}, text)
}

// foldName normalizes a display name for case-, accent- and space-insensitive
// matching: format characters dropped, NFKC/NFD with combining marks dropped,
// đ written as d, lowercased, and repeated whitespace collapsed.
func foldName(text string) string {
	var b strings.Builder

	for _, r := range norm.NFD.String(strings.ToLower(norm.NFKC.String(text))) {
		switch {
		case unicode.Is(unicode.Mn, r), unicode.Is(unicode.Cf, r):
		case r == 'đ':
			b.WriteRune('d')
		default:
			b.WriteRune(r)
		}
	}

	return strings.Join(strings.Fields(norm.NFC.String(b.String())), " ")
}

// A nickname is an animal and a colour, as Quackback names its anonymous
// users "Adjective Animal" (apps/web/src/lib/shared/anonymous-names.ts), in
// Vietnamese order and with the animal's emoji: "🦊 Cáo Xám".
var animals = []struct{ emoji, name string }{
	{"🦊", "Cáo"},
	{"🐻", "Gấu"},
	{"🐼", "Gấu Trúc"},
	{"🐯", "Hổ"},
	{"🦁", "Sư Tử"},
	{"🐰", "Thỏ"},
	{"🐱", "Mèo"},
	{"🐘", "Voi"},
	{"🦒", "Hươu"},
	{"🦓", "Ngựa Vằn"},
	{"🐧", "Cánh Cụt"},
	{"🦉", "Cú"},
	{"🦅", "Đại Bàng"},
	{"🐬", "Cá Heo"},
	{"🐳", "Cá Voi"},
	{"🐢", "Rùa"},
	{"🦔", "Nhím"},
	{"🐿️", "Sóc"},
	{"🦌", "Nai"},
	{"🐨", "Koala"},
	{"🦦", "Rái Cá"},
	{"🐝", "Ong"},
	{"🦋", "Bướm"},
	{"🐙", "Bạch Tuộc"},
	{"🦀", "Cua"},
	{"🐸", "Ếch"},
	{"🦜", "Vẹt"},
	{"🐒", "Khỉ"},
	{"🐃", "Trâu"},
	{"🐎", "Ngựa"},
	{"🦭", "Hải Cẩu"},
	{"🐋", "Cá Kình"},
}

var colours = []string{
	"Xám", "Đỏ", "Xanh", "Vàng", "Tím", "Hồng", "Cam", "Trắng",
	"Đen", "Nâu", "Bạc", "Ngọc", "Lục", "Lam", "Chàm", "Kem",
}

// newNickname picks a nickname at random, other than avoid.
func newNickname(avoid string) string {
	for {
		a := animals[rand.IntN(len(animals))] //nolint:gosec // a nickname is not a secret
		c := colours[rand.IntN(len(colours))] //nolint:gosec // a nickname is not a secret

		if n := a.emoji + " " + a.name + " " + c; n != avoid {
			return n
		}
	}
}
