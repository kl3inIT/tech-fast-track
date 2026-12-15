package idea

import (
	"errors"
	"testing"
)

func TestCheckContent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		text string
		want error
	}{
		{"Gọi 0912 345 678", ErrPhone},
		{"Số 0912.345.678 nhé", ErrPhone},
		{"+84912345678", ErrPhone},
		{"Mail an.nguyen@example.com", ErrEmail},
		{"CMND 123456789", ErrIDNumber},
		{"CCCD 001203004005", ErrIDNumber},
		{"Đồ đĩ", ErrProfanity},
		{"what the FUCK", ErrProfanity},
		// Decomposed diacritics match the list as composed ones do.
		{"Đồ đi\u0303", ErrProfanity},
		{"Ngân sách 100.000.000 đồng", nil},
		{"Năm 2026-2027, 12 người, 3 tháng", nil},
		{"Dự án Dickens và Scunthorpe", nil},
		{"Ý tưởng bình thường về dữ liệu", nil},
	} {
		if err := checkContent(tc.text); !errors.Is(err, tc.want) && (err != nil || tc.want != nil) {
			t.Errorf("checkContent(%q) = %v, want %v", tc.text, err, tc.want)
		}
	}
}
