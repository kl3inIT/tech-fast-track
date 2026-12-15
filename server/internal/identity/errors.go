package identity

import (
	"time"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// The module's failures.
var (
	ErrEmailInvalid = platform.NewFailure("IDENTITY_EMAIL_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Nhập một địa chỉ email, ví dụ ten@example.com.",
		EN: "Enter one email address, such as name@example.com.",
	})
	ErrCodeLimitExceeded = platform.NewFailure("IDENTITY_CODE_LIMIT_EXCEEDED", platform.CategoryLimitExceeded, platform.Words{
		VI: "Bạn đã xin quá nhiều mã cho email này. Đợi một lúc rồi thử lại.",
		EN: "Too many codes were asked for this address. Wait before asking again.",
	})
	ErrChallengeGone = platform.NewFailure("IDENTITY_CHALLENGE_GONE", platform.CategoryGone, platform.Words{
		VI: "Mã này đã hết hạn hoặc đã dùng. Bấm Gửi lại mã để nhận mã mới.",
		EN: "This code has expired or was already used. Ask for a new code.",
	})
	ErrCodeAttemptsExhausted = platform.NewFailure("IDENTITY_CODE_ATTEMPTS_EXHAUSTED", platform.CategoryGone, platform.Words{
		VI: "Bạn đã nhập sai quá nhiều lần. Bấm Gửi lại mã để nhận mã mới.",
		EN: "Too many wrong codes. Ask for a new code.",
	})
	ErrCodeIncorrect = platform.NewFailure("IDENTITY_CODE_INCORRECT", platform.CategoryValidation, platform.Words{
		VI: "Mã chưa đúng. Xem lại email mới nhất rồi nhập lại.",
		EN: "The code is not right. Check the latest email and try again.",
	})
	ErrSessionInvalid = platform.NewFailure("IDENTITY_SESSION_INVALID", platform.CategoryUnauthenticated, platform.Words{
		VI: "Phiên đăng nhập đã hết. Đăng nhập lại để tiếp tục.",
		EN: "Your session has ended. Sign in again.",
	})
	ErrSessionUnavailable = platform.NewFailure("IDENTITY_SESSION_UNAVAILABLE", platform.CategoryServiceUnavailable, platform.Words{
		VI: "Chưa kiểm tra được phiên đăng nhập. Thử lại sau giây lát.",
		EN: "Your session could not be checked. Try again shortly.",
	}).WithRetryAfter(5 * time.Second)
	ErrDisplayNameInvalid = platform.NewFailure("IDENTITY_DISPLAY_NAME_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Nhập tên hiển thị từ 1 đến 50 ký tự.",
		EN: "Enter a display name of 1 to 50 characters.",
	})
	ErrAccountNotFound = platform.NewFailure("IDENTITY_ACCOUNT_NOT_FOUND", platform.CategoryNotFound, platform.Words{
		VI: "Không tìm thấy tài khoản này.",
		EN: "The account does not exist.",
	})
	ErrLastAdmin = platform.NewFailure("IDENTITY_LAST_ADMIN", platform.CategoryConflict, platform.Words{
		VI: "Đây là quản trị viên cuối cùng. Cấp quyền cho một người khác trước khi thu hồi.",
		EN: "This is the last admin. Make someone else an admin before revoking.",
	})
	ErrTeamInvalid = platform.NewFailure("IDENTITY_TEAM_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Tên nhóm tối đa 50 ký tự.",
		EN: "A team name has at most 50 characters.",
	})
)
