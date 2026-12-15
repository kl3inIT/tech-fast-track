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
		{"Gọi (0912) 345 678", ErrPhone},
		{"Gọi 0 9 1 2 3 4 5 6 7 8 nhé", ErrPhone},
		{"Zalo +84 912 345 678", ErrPhone},
		{"Zalo 84-912-345-678", ErrPhone},
		{"Số 0912/345/678", ErrPhone},
		{"Gọi 0912 345 678 2 lần", ErrPhone},
		{"Bàn 024 3826 1234", ErrPhone},
		{"Bàn (+84 24) 3826-1234", ErrPhone},
		{"Ｓố ０９１２３４５６７８", ErrPhone},
		{"Mail an.nguyen@example.com", ErrEmail},
		{"CMND 123456789", ErrIDNumber},
		{"CCCD 001203004005", ErrIDNumber},
		{"CCCD 0010 9200 1234", ErrIDNumber},
		{"CCCD 001-092-001-234", ErrIDNumber},
		{"CCCD 001.092.001.234", ErrIDNumber},
		{"CMND 123 456 789", ErrIDNumber},
		// A number before a phone or ID number, or a line break between two.
		{"1. 0912 345 678", ErrPhone},
		{"1. 0912345678", ErrPhone},
		{"1) 0912 345 678", ErrPhone},
		{"(1) 0912 345 678", ErrPhone},
		{"Liên hệ 24/7 0912 345 678", ErrPhone},
		{"Hỗ trợ 24/7 +84 912 345 678", ErrPhone},
		{"Năm 2026 0912 345 678", ErrPhone},
		{"1. 001203004005", ErrIDNumber},
		{"123456789\n987654321", ErrIDNumber},
		// A CCCD whose province code looks like a phone prefix.
		{"CCCD 079092001234", ErrIDNumber},
		{"CCCD 0790 9200 1234", ErrIDNumber},
		{"CCCD 031092001234", ErrIDNumber},
		{"Đồ đĩ", ErrProfanity},
		{"what the FUCK", ErrProfanity},
		// Decomposed diacritics match the list as composed ones do.
		{"Đồ đi\u0303", ErrProfanity},
		{"đ.m", ErrProfanity},
		{"Đ.M cái ý tưởng này", ErrProfanity},
		{"d m", ErrProfanity},
		{"dm", ErrProfanity},
		{"vcl", ErrProfanity},
		{"Hay v.c.l", ErrProfanity},
		{"V C L luôn", ErrProfanity},
		{"đ m m", ErrProfanity},
		{"dmm", ErrProfanity},
		{"đmmmm", ErrProfanity},
		{"vclllll", ErrProfanity},
		{"đ-c-m", ErrProfanity},
		{"dkm", ErrProfanity},
		{"vkl", ErrProfanity},
		{"đ ị t", ErrProfanity},
		{"l.ồ.n", ErrProfanity},
		{"lồồồn", ErrProfanity},
		{"f u c k", ErrProfanity},
		{"f.u.c.k this", ErrProfanity},
		{"fuuuuck", ErrProfanity},
		{"sh1t", ErrProfanity},
		{"$hit", ErrProfanity},
		{"b1tch", ErrProfanity},
		{"đ*t", ErrProfanity},
		// Abbreviations added to the list.
		{"đcmm", ErrProfanity},
		{"dcmm", ErrProfanity},
		{"clgt", ErrProfanity},
		{"djt", ErrProfanity},
		{"đjt mẹ", ErrProfanity},
		{"cmn", ErrProfanity},

		{"Ngân sách 100.000.000 đồng", nil},
		{"Ngân sách 1.000.000.000 đồng", nil},
		{"Năm 2026-2027, 12 người, 3 tháng", nil},
		{"Năm 2026", nil},
		{"Ngày 16/12/2026 lúc 9 giờ", nil},
		{"Từ 16/12/2026 9 giờ sáng", nil},
		{"Từ 16.12.2026 đến 16.01.2027", nil},
		{"Giá 500.000 đ mỗi tháng", nil},
		{"Vốn 1,5 tỷ", nil},
		{"100 người trong 3 tháng", nil},
		{"Phiên bản v1.2.3", nil},
		{"Máy chủ 203.0.113.40 và 192.168.100.200 chạy chậm.", nil},
		{"Máy chủ 192.168.1.100 123456", nil},
		{"Máy chủ 192.168.1.100:123456", nil},
		{"Máy chủ 192.168.1.100 (2026-12)", nil},
		{"IP 10.0.0.10,10.0.0.100", nil},
		{"Từ 16/12/2026-17/12/2026 9 giờ", nil},
		{"Ngân sách 100.000 - 500.000 đ", nil},
		{"Chi phí 500.000 - 900.000 đ", nil},
		{"Chi phí 200.000 + 300.000 đ", nil},
		{"Kế hoạch 03/2026 - 06/2026", nil},
		{"Kế hoạch 09/2026 - 12/2026", nil},
		{"Kế hoạch 01/2026 - 06/2026", nil},
		{"Lộ trình 2025 - 2026 - 2027", nil},
		{"Lộ trình 2025/2026/2027", nil},
		{"Ngày 2026-12-16 9 giờ", nil},
		{"2025\n2026\n2027", nil},
		{"100\n200\n300", nil},
		{"Giá 500.000 đ/m", nil},
		{"Định dạng d/m/yyyy", nil},
		{"Bản 2.10.15 ra ngày 03/04", nil},
		{"Mã ABC123, OTP 123456, phòng 302", nil},
		{"Mạng 4G, 5G, B2B, Q1/2026, H2O", nil},
		{"Tỷ lệ 12,5% - 30%", nil},
		{"Dự án Dickens và Scunthorpe", nil},
		{"Ý tưởng bình thường về dữ liệu", nil},
		// Words that fold onto a listed syllable.
		{"Đi du lịch, đeo kính, các bạn", nil},
		{"Buổi họp đầu buổi sáng rất lớn", nil},
		{"Cắt giảm, cút đi, con dì, tháng cho", nil},
		{"Đi đâu, đã đến, dễ dàng, đúng", nil},
		{"Cá mập và đậu mầm", nil},
		{"Chiều dài 5 cm, cmt số 3", nil},
		{"We could add a shared dashboard so every team can track cloud costs, then classify the spending and assess it each month.", nil},
	} {
		if err := checkContent(tc.text); !errors.Is(err, tc.want) && (err != nil || tc.want != nil) {
			t.Errorf("checkContent(%q) = %v, want %v", tc.text, err, tc.want)
		}
	}
}
