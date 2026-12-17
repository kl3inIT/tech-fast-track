package idea

import "github.com/kl3inIT/tech-fast-track/server/internal/platform"

// The failures of the module.
var (
	ErrIdeaNotFound = platform.NewFailure("IDEA_NOT_FOUND", platform.CategoryNotFound, platform.Words{
		VI: "Không tìm thấy ý tưởng này.",
		EN: "The idea does not exist.",
	})
	ErrCommentNotFound = platform.NewFailure("IDEA_COMMENT_NOT_FOUND", platform.CategoryNotFound, platform.Words{
		VI: "Không tìm thấy bình luận này.",
		EN: "The comment does not exist.",
	})
	ErrInvalid = platform.NewFailure("IDEA_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Ý tưởng cần có tên. Mỗi thứ cần để làm phải ghi rõ, tối đa 10 thứ.",
		EN: "An idea needs a title, and each need its words; at most 10 needs.",
	})
	ErrCommentInvalid = platform.NewFailure("IDEA_COMMENT_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Bình luận không được để trống.",
		EN: "A comment cannot be empty.",
	})
	ErrExportTooLarge = platform.NewFailure("IDEA_EXPORT_TOO_LARGE", platform.CategoryValidation, platform.Words{
		VI: "Có quá 10.000 ý tưởng, không tải xuống một lần được.",
		EN: "There are more than 10,000 ideas, too many for one download.",
	})
	ErrCursorInvalid = platform.NewFailure("IDEA_CURSOR_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Trang tiếp theo không hợp lệ. Bạn tải lại danh sách.",
		EN: "The cursor is not valid; load the list again.",
	})
	ErrNotAnonymous = platform.NewFailure("IDEA_NOT_ANONYMOUS", platform.CategoryConflict, platform.Words{
		VI: "Bài này không đăng ẩn danh nên không cần xem người đăng.",
		EN: "The post is not anonymous.",
	})
	ErrNoAccount = platform.NewFailure("IDEA_AUTHOR_IS_GUEST", platform.CategoryConflict, platform.Words{
		VI: "Bài này do khách chưa đăng nhập viết nên không có tài khoản để xem.",
		EN: "A guest who never signed in wrote the post; there is no account to show.",
	})
	ErrProfanity = platform.NewFailure("IDEA_CONTENT_PROFANITY", platform.CategoryValidation, platform.Words{
		VI: "Nội dung có từ ngữ không phù hợp. Bạn sửa lại rồi gửi nhé.",
		EN: "The text has words that are not allowed here.",
	})
	ErrPhone = platform.NewFailure("IDEA_CONTENT_PHONE", platform.CategoryValidation, platform.Words{
		VI: "Nội dung có số điện thoại. Bạn bỏ số đó đi rồi gửi lại.",
		EN: "The text has a phone number; remove it and send again.",
	})
	ErrEmail = platform.NewFailure("IDEA_CONTENT_EMAIL", platform.CategoryValidation, platform.Words{
		VI: "Nội dung có địa chỉ email. Bạn bỏ địa chỉ đó đi rồi gửi lại.",
		EN: "The text has an email address; remove it and send again.",
	})
	ErrIDNumber = platform.NewFailure("IDEA_CONTENT_ID_NUMBER", platform.CategoryValidation, platform.Words{
		VI: "Nội dung có số giống số CMND hoặc CCCD. Bạn bỏ số đó đi rồi gửi lại.",
		EN: "The text has what looks like an ID card number; remove it and send again.",
	})
)
