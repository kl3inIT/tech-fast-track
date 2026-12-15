package challenge

import "github.com/kl3inIT/tech-fast-track/server/internal/platform"

// The failures of the module.
var (
	ErrChallengeNotFound = platform.NewFailure("CHALLENGE_NOT_FOUND", platform.CategoryNotFound, platform.Words{
		VI: "Không tìm thấy đề bài này.",
		EN: "The challenge does not exist.",
	})
	ErrChallengeClosed = platform.NewFailure("CHALLENGE_CLOSED", platform.CategoryConflict, platform.Words{
		VI: "Đề bài này đã đóng nhận ý tưởng. Bạn đăng theo đề tự do nhé.",
		EN: "The challenge no longer takes ideas.",
	})
	ErrSlugTaken = platform.NewFailure("CHALLENGE_SLUG_TAKEN", platform.CategoryConflict, platform.Words{
		VI: "Đường dẫn này đã có đề bài khác dùng. Bạn chọn đường dẫn khác.",
		EN: "Another challenge has this slug.",
	})
	ErrHasIdeas = platform.NewFailure("CHALLENGE_HAS_IDEAS", platform.CategoryConflict, platform.Words{
		VI: "Đề bài đã có ý tưởng nên không xoá được. Bạn đóng đề thay vì xoá.",
		EN: "The challenge has ideas; close it instead of deleting it.",
	})
	ErrInvalid = platform.NewFailure("CHALLENGE_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Đề bài cần có tên, và đường dẫn chỉ gồm chữ thường không dấu, số và dấu gạch ngang.",
		EN: "A challenge needs a title, and its slug only lower-case letters, digits and hyphens.",
	})
	ErrCoverInvalid = platform.NewFailure("CHALLENGE_COVER_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Ảnh bìa phải là JPEG, PNG hoặc WebP, tối đa 5 MB.",
		EN: "A cover is a JPEG, PNG or WebP image of at most 5 MB.",
	})
)
