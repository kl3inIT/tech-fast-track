package idea

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type hiddenInput struct {
	Hidden bool `json:"hidden" doc:"true hides it from everyone but admins; false shows it again"`
}

type revealInput struct {
	Reason string `json:"reason" maxLength:"500" minLength:"1" doc:"Why the admin looks (\"Lý do xem?\"); kept in the audit trail"`
}

type revealedBody struct {
	AccountID   uuid.UUID `json:"accountId"`
	Email       string    `json:"email"`
	DisplayName string    `json:"displayName"`
	Team        string    `json:"team"`
	RevealedAt  time.Time `json:"revealedAt"`
}

// RegisterAdminOperations adds the module's admin operations to admin.
func RegisterAdminOperations(admin huma.API, s *Service) {
	huma.Register(admin, huma.Operation{
		OperationID: "listAdminIdeas", Method: http.MethodGet, Path: "/ideas",
		Summary: "One page of every idea, hidden ones included",
	}, func(ctx context.Context, in *struct {
		listInput

		HiddenOnly bool `query:"hidden" doc:"Only the hidden ideas"`
	},
	) (*struct{ Body pageBody }, error) {
		f := in.filter()
		f.HiddenOnly = in.HiddenOnly

		p, err := s.List(ctx, f)
		if err != nil {
			return nil, err
		}

		return &struct{ Body pageBody }{Body: pageOf(p)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "setIdeaStatus", Method: http.MethodPut, Path: "/ideas/{ideaId}/status",
		Summary: "Move an idea to another status",
	}, func(ctx context.Context, in *struct {
		IdeaID uuid.UUID `path:"ideaId"`
		Body   struct {
			Status string `json:"status" enum:"new,under_review,planned,in_progress,done"`
		}
	},
	) (*struct{ Body IdeaBody }, error) {
		i, err := s.SetStatus(ctx, in.IdeaID, in.Body.Status)
		if err != nil {
			return nil, err
		}

		return &struct{ Body IdeaBody }{Body: bodyOfIdea(i)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "setIdeaHidden", Method: http.MethodPut, Path: "/ideas/{ideaId}/hidden",
		Summary: "Hide an idea from everyone but admins, or show it again", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *struct {
		IdeaID uuid.UUID `path:"ideaId"`
		Body   hiddenInput
	},
	) (*struct{}, error) {
		return nil, s.SetIdeaHidden(ctx, in.IdeaID, in.Body.Hidden)
	})

	huma.Register(admin, huma.Operation{
		OperationID: "setCommentHidden", Method: http.MethodPut, Path: "/comments/{commentId}/hidden",
		Summary: "Hide a comment from everyone but admins, or show it again", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *struct {
		CommentID uuid.UUID `path:"commentId"`
		Body      hiddenInput
	},
	) (*struct{}, error) {
		return nil, s.SetCommentHidden(ctx, in.CommentID, in.Body.Hidden)
	})

	for _, r := range []struct{ id, path, kind, summary string }{
		{"revealIdeaAuthor", "/ideas/{postId}/author-reveals", TargetIdea, "Show the account behind an anonymous idea (\"Xem người đăng\")"},
		{"revealCommentAuthor", "/comments/{postId}/author-reveals", TargetComment, "Show the account behind an anonymous comment"},
	} {
		huma.Register(admin, huma.Operation{
			OperationID: r.id, Method: http.MethodPost, Path: r.path, Summary: r.summary,
			Description: "Each look is written to the audit trail with the admin, the time, the post and the reason.",
		}, func(ctx context.Context, in *struct {
			PostID uuid.UUID `path:"postId"`
			Body   revealInput
		},
		) (*struct{ Body revealedBody }, error) {
			a, err := s.RevealAuthor(ctx, r.kind, in.PostID, in.Body.Reason)
			if err != nil {
				return nil, err
			}

			return &struct{ Body revealedBody }{Body: revealedBody{
				AccountID: a.ID, Email: a.Email, DisplayName: a.DisplayName, Team: a.Team, RevealedAt: time.Now(),
			}}, nil
		})
	}
}
