package moderation

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/idea"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

type reportInput struct {
	Body struct {
		Reason string `json:"reason"         enum:"abuse,personal_info,spam,other" doc:"abuse: \"Công kích, xúc phạm\"; personal_info: \"Lộ thông tin cá nhân\"; spam; other: \"Lý do khác\""`
		Note   string `json:"note,omitempty" maxLength:"500"`
	}
}

type reportOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie" doc:"The guest cookie, when this report made the guest"`
}

type reportBody struct {
	ID            uuid.UUID `json:"id"`
	TargetType    string    `json:"targetType"    enum:"idea,comment"`
	TargetID      uuid.UUID `json:"targetId"`
	IdeaID        uuid.UUID `json:"ideaId"        doc:"The reported idea, or the idea of the reported comment; nil when gone"`
	TargetText    string    `json:"targetText"    doc:"The idea's title or the comment's words"`
	TargetHidden  bool      `json:"targetHidden"`
	TargetGone    bool      `json:"targetGone"`
	TargetReports int       `json:"targetReports" doc:"How many reports the target has in all"`
	Reason        string    `json:"reason"        enum:"abuse,personal_info,spam,other"`
	Note          string    `json:"note"`
	SignedIn      bool      `json:"signedIn"      doc:"Whether the reporter was signed in"`
	CreatedAt     time.Time `json:"createdAt"`
}

// RegisterOperations adds the module's public operations to api.
func RegisterOperations(api huma.API, s *Service) {
	for _, r := range []struct{ id, path, kind, summary string }{
		{"reportIdea", "/ideas/{targetId}/reports", idea.TargetIdea, "Report an idea (\"Báo cáo\")"},
		{"reportComment", "/comments/{targetId}/reports", idea.TargetComment, "Report a comment (\"Báo cáo\")"},
	} {
		huma.Register(api, huma.Operation{
			OperationID: r.id, Method: http.MethodPost, Path: r.path, Summary: r.summary,
			Description: "A second report of the same post from the same browser changes nothing.",
			Tags:        []string{"Moderation"}, Security: platform.MaybeSignedIn(), DefaultStatus: http.StatusNoContent,
		}, func(ctx context.Context, in *struct {
			TargetID uuid.UUID `path:"targetId"`
			reportInput
		},
		) (*reportOutput, error) {
			cookies, err := s.Report(ctx, r.kind, in.TargetID, in.Body.Reason, in.Body.Note)
			if err != nil {
				return nil, err
			}

			return &reportOutput{SetCookie: cookies}, nil
		})
	}
}

// RegisterAdminOperations adds the module's admin operations to admin.
func RegisterAdminOperations(admin huma.API, s *Service) {
	huma.Register(admin, huma.Operation{
		OperationID: "listReports", Method: http.MethodGet, Path: "/reports",
		Summary: "One page of reports, the latest first, with what each reports",
	}, func(ctx context.Context, in *struct {
		TargetType string `query:"targetType" enum:"idea,comment"`
		Cursor     string `query:"cursor"     maxLength:"40"`
		Limit      int    `query:"limit"      minimum:"1" maximum:"100" default:"50"`
	},
	) (*struct {
		Body struct {
			Items      []reportBody `json:"items"`
			NextCursor string       `json:"nextCursor,omitempty"`
		}
	}, error,
	) {
		p, err := s.List(ctx, in.TargetType, in.Cursor, in.Limit)
		if err != nil {
			return nil, err
		}

		out := &struct {
			Body struct {
				Items      []reportBody `json:"items"`
				NextCursor string       `json:"nextCursor,omitempty"`
			}
		}{}
		out.Body.NextCursor = p.NextCursor
		out.Body.Items = make([]reportBody, 0, len(p.Items))

		for _, r := range p.Items {
			out.Body.Items = append(out.Body.Items, reportBody(r))
		}

		return out, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "dismissReports", Method: http.MethodPost, Path: "/reports/dismissals",
		Summary:       "Dismiss the open reports of an idea or a comment that breaks no rule",
		Description:   "They leave the list; the audit trail keeps who dismissed them.",
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *struct {
		Body struct {
			TargetType string    `json:"targetType" enum:"idea,comment"`
			TargetID   uuid.UUID `json:"targetId"`
		}
	},
	) (*struct{}, error) {
		return nil, s.Dismiss(ctx, in.Body.TargetType, in.Body.TargetID)
	})
}
