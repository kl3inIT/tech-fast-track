package perk

import (
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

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
	ErrAnswersInvalid = platform.NewFailure("PERK_ANSWERS_NOT_VALID", platform.CategoryValidation, platform.Words{
		VI: "Bạn trả lời đủ các câu bắt buộc, mỗi câu đúng dạng và độ dài.",
		EN: "Answer every required question, each within its length.",
	})
	ErrAboutInvalid = platform.NewFailure("PERK_PAGE_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Giới thiệu và điều khoản tối đa 4000 ký tự. Link điều khoản phải bắt đầu bằng https://.",
		EN: "About and terms hold at most 4000 characters; the terms address is https.",
	})
	ErrExportTooLarge = platform.NewFailure("PERK_EXPORT_TOO_LARGE", platform.CategoryValidation, platform.Words{
		VI: "Perk này có quá 10.000 yêu cầu, không tải xuống một lần được.",
		EN: "The perk has more than 10,000 requests, too many for one download.",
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
	ErrSubmissionInvalid = platform.NewFailure("PERK_SUBMISSION_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Bạn ghi tên, ưu đãi và liên kết ưu đãi bắt đầu bằng https://, mỗi mục trong độ dài cho phép.",
		EN: "A submission needs a name, an offer and an https link, each within its length.",
	})
	ErrSubmissionDuplicate = platform.NewFailure("PERK_SUBMISSION_DUPLICATE", platform.CategoryConflict, platform.Words{
		VI: "Ưu đãi có liên kết này đã có trên trang hoặc đang chờ duyệt.",
		EN: "A perk with this link is already listed or waiting for review.",
	})
	ErrSubmissionNotFound = platform.NewFailure("PERK_SUBMISSION_NOT_FOUND", platform.CategoryNotFound, platform.Words{
		VI: "Không tìm thấy đề xuất này.",
		EN: "The submission does not exist.",
	})
	ErrSubmissionDecided = platform.NewFailure("PERK_SUBMISSION_DECIDED", platform.CategoryConflict, platform.Words{
		VI: "Đề xuất này đã được xử lý rồi.",
		EN: "The submission was decided already.",
	})
	ErrDeclineReason = platform.NewFailure("PERK_DECLINE_REASON_REQUIRED", platform.CategoryValidation, platform.Words{
		VI: "Bạn ghi lý do từ chối, ít nhất 10 ký tự.",
		EN: "A decline needs a reason of at least 10 characters.",
	})
	ErrDecisionInvalid = platform.NewFailure("PERK_DECISION_INVALID", platform.CategoryValidation, platform.Words{
		VI: "Bạn chọn duyệt hoặc từ chối. Ghi chú tối đa 500 ký tự.",
		EN: "Approve or decline; a note holds at most 500 characters.",
	})
)

// answersInvalid is ErrAnswersInvalid naming the question it is about.
func answersInvalid(label string, missing bool) error {
	f := *ErrAnswersInvalid
	if missing {
		f.Words = platform.Words{
			VI: "Bạn chưa trả lời câu bắt buộc “" + label + "”.",
			EN: "Answer the required question \"" + label + "\".",
		}
	} else {
		f.Words = platform.Words{
			VI: "Câu trả lời cho câu “" + label + "” chưa đúng dạng hoặc quá dài.",
			EN: "The answer to \"" + label + "\" is not of its kind or is too long.",
		}
	}

	return &f
}
