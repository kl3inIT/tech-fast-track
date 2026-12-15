package perk

import "github.com/kl3inIT/tech-fast-track/server/internal/platform"

// The failures of the module.
var (
	ErrPerkNotFound = platform.NewFailure("PERK_NOT_FOUND", platform.CategoryNotFound, platform.Words{
		VI: "Không tìm thấy perk này.",
		EN: "The perk does not exist.",
	})
	ErrInvalid = platform.NewFailure("PERK_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Perk cần có tên. Mỗi bước nhận ghi rõ, tối đa 10 bước.",
		EN: "A perk needs a name, and each step its words; at most 10 steps.",
	})
	ErrHasRequests = platform.NewFailure("PERK_HAS_REQUESTS", platform.CategoryConflict, platform.Words{
		VI: "Perk đã có người xin nên không xoá được. Bạn lưu trữ perk thay vì xoá.",
		EN: "The perk has requests; archive it instead of deleting it.",
	})
	ErrLogoInvalid = platform.NewFailure("PERK_LOGO_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Logo phải là ảnh JPEG, PNG hoặc WebP, tối đa 1 MB.",
		EN: "A logo is a JPEG, PNG or WebP image of at most 1 MB.",
	})
	ErrRequestInvalid = platform.NewFailure("PERK_REQUEST_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Bạn ghi ngắn bạn sẽ dùng perk để làm gì, tối đa 1000 ký tự.",
		EN: "Say what the perk is for, in at most 1000 characters.",
	})
	ErrAlreadyPending = platform.NewFailure("PERK_REQUEST_PENDING", platform.CategoryConflict, platform.Words{
		VI: "Bạn đã xin perk này rồi. Yêu cầu đang được xử lý.",
		EN: "You already have a pending request for this perk.",
	})
	ErrAlreadyApproved = platform.NewFailure("PERK_REQUEST_APPROVED", platform.CategoryConflict, platform.Words{
		VI: "Perk này đã được duyệt cho bạn rồi.",
		EN: "The perk was approved for you already.",
	})
	ErrRequestNotFound = platform.NewFailure("PERK_REQUEST_NOT_FOUND", platform.CategoryNotFound, platform.Words{
		VI: "Không tìm thấy yêu cầu này.",
		EN: "The request does not exist.",
	})
	ErrAlreadyDecided = platform.NewFailure("PERK_REQUEST_DECIDED", platform.CategoryConflict, platform.Words{
		VI: "Yêu cầu này đã được xử lý rồi.",
		EN: "The request was decided already.",
	})
	ErrDecisionInvalid = platform.NewFailure("PERK_DECISION_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Bạn chọn duyệt hoặc từ chối. Ghi chú tối đa 500 ký tự.",
		EN: "Approve or decline; a note holds at most 500 characters.",
	})
)
