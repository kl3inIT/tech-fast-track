package guest

import (
	"math/rand/v2"
)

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
