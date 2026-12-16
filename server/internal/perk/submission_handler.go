package perk

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// perkSubmissionBody is a submission as the API answers it; submitter only to
// admins.
type perkSubmissionBody struct {
	ID            uuid.UUID          `json:"id"`
	Name          string             `json:"name"`
	Offer         string             `json:"offer"`
	Description   string             `json:"description"`
	Category      string             `json:"category"`
	TermsURL      string             `json:"termsUrl"`
	SubmitterNote string             `json:"submitterNote"       doc:"For admins; the submitter reads their own"`
	Status        string             `json:"status"              enum:"pending,approved,declined"`
	AdminNote     string             `json:"adminNote"           doc:"The reason of a decline, or a note with an approval"`
	PerkID        *uuid.UUID         `json:"perkId,omitempty"    doc:"The coming_soon perk the approval made, while it exists"`
	Submitter     *perkRequesterBody `json:"submitter,omitempty" doc:"Who submitted it; for admins only"`
	CreatedAt     time.Time          `json:"createdAt"`
	DecidedAt     *time.Time         `json:"decidedAt,omitempty"`
}

func submissionBodyOf(s Submission, withSubmitter bool) perkSubmissionBody {
	b := perkSubmissionBody{
		ID: s.ID, Name: s.Name, Offer: s.Offer, Description: s.Description, Category: s.Category, TermsURL: s.TermsURL,
		SubmitterNote: s.SubmitterNote, Status: s.Status, AdminNote: s.AdminNote, PerkID: s.PerkID,
		CreatedAt: s.CreatedAt, DecidedAt: s.DecidedAt,
	}

	if withSubmitter {
		b.Submitter = &perkRequesterBody{Email: s.Submitter.Email, Name: s.Submitter.Name, Team: s.Submitter.Team}
	}

	return b
}

type perkSubmissionsBody struct {
	Items []perkSubmissionBody `json:"items"`
}

func submissionsOf(list []Submission, withSubmitter bool) perkSubmissionsBody {
	out := perkSubmissionsBody{Items: make([]perkSubmissionBody, 0, len(list))}
	for _, s := range list {
		out.Items = append(out.Items, submissionBodyOf(s, withSubmitter))
	}

	return out
}

// registerSubmissions adds what members do with the perks they submit.
func registerSubmissions(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{
		OperationID: "submitPerk", Method: http.MethodPost, Path: "/perks/submissions",
		Summary: "Submit a perk for admins to review (\"Đề xuất perk\")",
		Description: "The link may not be one a listed perk or a waiting submission already has " +
			"(PERK_SUBMISSION_DUPLICATE). The words may hold no blocked word, phone number, email address or ID number. " +
			"An account submits at most 5 an hour, a network FASTTRACK_LIMIT_PERK_SUBMISSIONS_PER_HOUR.",
		Tags: tags, Security: platform.SignedIn(), DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *struct {
		Body struct {
			Name          string `json:"name"                    maxLength:"120" minLength:"1" doc:"\"Tên nhà cung cấp / perk\""`
			Offer         string `json:"offer"                   maxLength:"120" minLength:"1" doc:"\"Ưu đãi\", such as \"Miễn phí 3 tháng\""`
			TermsURL      string `json:"termsUrl"                maxLength:"2048" minLength:"1" doc:"\"Liên kết ưu đãi\", an https address"`
			Description   string `json:"description,omitempty"   maxLength:"500" doc:"\"Mô tả ngắn\""`
			Category      string `json:"category,omitempty"      maxLength:"60" doc:"\"Nhóm\""`
			SubmitterNote string `json:"submitterNote,omitempty" maxLength:"500" doc:"\"Ghi chú cho quản trị viên\", read by admins only"`
		}
	},
	) (*struct{ Body perkSubmissionBody }, error) {
		b := in.Body

		sub, err := s.SubmitPerk(ctx, SubmissionDraft{
			Name: b.Name, Offer: b.Offer, Description: b.Description, Category: b.Category, TermsURL: b.TermsURL,
			SubmitterNote: b.SubmitterNote,
		})
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkSubmissionBody }{Body: submissionBodyOf(sub, false)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "listMyPerkSubmissions", Method: http.MethodGet, Path: "/perks/submissions/mine",
		Summary: "The caller's perk submissions, the latest first (\"Đề xuất của tôi\")", Tags: tags,
		Security: platform.SignedIn(),
	}, func(ctx context.Context, _ *struct{}) (*struct{ Body perkSubmissionsBody }, error) {
		list, err := s.MySubmissions(ctx)
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkSubmissionsBody }{Body: submissionsOf(list, false)}, nil
	})
}

// registerAdminSubmissions adds the review of members' submissions to admin.
func registerAdminSubmissions(admin huma.API, s *Service) {
	huma.Register(admin, huma.Operation{
		OperationID: "listPerkSubmissions", Method: http.MethodGet, Path: "/perk-submissions",
		Summary: "Members' perk submissions, the pending first, then the latest; at most 500",
	}, func(ctx context.Context, in *struct {
		Status string `query:"status" enum:"pending,approved,declined"`
	},
	) (*struct{ Body perkSubmissionsBody }, error) {
		list, err := s.Submissions(ctx, in.Status)
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkSubmissionsBody }{Body: submissionsOf(list, true)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "decidePerkSubmission", Method: http.MethodPut, Path: "/perk-submissions/{submissionId}/decision",
		Summary: "Approve a pending submission into a coming_soon perk, or decline it with a reason",
		Description: "An approval adds a coming_soon perk crediting the submitter, named in perkId, for an admin to " +
			"finish and open. A decline needs a reason of at least 10 characters (PERK_DECLINE_REASON_REQUIRED). " +
			"The submitter is emailed the decision and the note after it is kept.",
	}, func(ctx context.Context, in *struct {
		SubmissionID uuid.UUID `path:"submissionId"`
		Body         struct {
			Status string `json:"status"         enum:"approved,declined"`
			Note   string `json:"note,omitempty" maxLength:"500" doc:"For the submitter; required to decline"`
		}
	},
	) (*struct{ Body perkSubmissionBody }, error) {
		sub, err := s.DecideSubmission(ctx, in.SubmissionID, in.Body.Status, in.Body.Note)
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkSubmissionBody }{Body: submissionBodyOf(sub, true)}, nil
	})
}
