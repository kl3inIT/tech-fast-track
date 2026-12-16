package guest

import "github.com/kl3inIT/tech-fast-track/server/internal/platform"

// The module's failures.
var (
	ErrNicknameInvalid = platform.NewFailure("GUEST_NICKNAME_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Nhập tên từ 2 đến 40 ký tự.",
		EN: "Enter a name of 2 to 40 characters.",
	})
	ErrNicknameReserved = platform.NewFailure("GUEST_NICKNAME_RESERVED", platform.CategoryValidation, platform.Words{
		VI: "Tên này dành cho hệ thống. Bạn chọn tên khác nhé.",
		EN: "This name is reserved. Choose another one.",
	})
	ErrNicknameTaken = platform.NewFailure("GUEST_NICKNAME_TAKEN", platform.CategoryConflict, platform.Words{
		VI: "Tên này trùng với thành viên đã đăng nhập. Bạn chọn tên khác nhé.",
		EN: "This name matches a signed-in member. Choose another one.",
	})
)
