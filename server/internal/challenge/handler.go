package challenge

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

// tags groups the module's operations in the contract.
var tags = []string{"Challenges"}

// challengeBody is a challenge as the API answers it.
type challengeBody struct {
	ID          uuid.UUID  `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	SetBy       string     `json:"setBy"              doc:"Who set the challenge, as the admin wrote it"`
	Offered     string     `json:"offered"            doc:"What the challenge offers"`
	Deadline    *time.Time `json:"deadline,omitempty" doc:"Ideas are taken until then; none without a deadline"`
	Status      string     `json:"status"             enum:"open,closed"`
	CoverURL    string     `json:"coverUrl,omitempty" doc:"The cover image, versioned so it is cached for ever; none without a cover"`
	IdeaCount   int        `json:"ideaCount"          doc:"Its visible ideas"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// bodyOf is c as the API answers it.
func bodyOf(c Challenge) challengeBody {
	b := challengeBody{
		ID: c.ID, Slug: c.Slug, Title: c.Title, Description: c.Description, SetBy: c.SetBy, Offered: c.Offered,
		Deadline: c.Deadline, Status: c.Status, IdeaCount: c.IdeaCount, CreatedAt: c.CreatedAt,
	}

	if c.CoverUpdatedAt != nil {
		b.CoverURL = "/api/challenges/" + c.ID.String() + "/cover?v=" + strconv.FormatInt(c.CoverUpdatedAt.UnixMilli(), 36)
	}

	return b
}

type challengeOutput struct {
	Body challengeBody
}

type challengeInputBody struct {
	Slug        string     `json:"slug,omitempty"        maxLength:"80"   doc:"Written from the title when empty"`
	Title       string     `json:"title"                 maxLength:"200"  minLength:"1"`
	Description string     `json:"description,omitempty" maxLength:"5000"`
	SetBy       string     `json:"setBy,omitempty"       maxLength:"200"`
	Offered     string     `json:"offered,omitempty"     maxLength:"2000"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	Status      string     `json:"status,omitempty"      enum:"open,closed" default:"open"`
}

func (b challengeInputBody) input() Input {
	return Input(b)
}

// RegisterOperations adds the module's public operations to api.
func RegisterOperations(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{
		OperationID: "listChallenges", Method: http.MethodGet, Path: "/challenges",
		Summary: "Every challenge, the open ones first", Tags: tags,
	}, func(ctx context.Context, _ *struct{}) (*struct {
		Body struct {
			Items []challengeBody `json:"items"`
		}
	}, error,
	) {
		list, err := s.List(ctx)
		if err != nil {
			return nil, err
		}

		out := &struct {
			Body struct {
				Items []challengeBody `json:"items"`
			}
		}{}
		out.Body.Items = make([]challengeBody, 0, len(list))

		for _, c := range list {
			out.Body.Items = append(out.Body.Items, bodyOf(c))
		}

		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "getChallenge", Method: http.MethodGet, Path: "/challenges/{slug}",
		Summary: "One challenge", Description: "Its ideas are listed by listIdeas with challengeId.", Tags: tags,
	}, func(ctx context.Context, in *struct {
		Slug string `path:"slug" maxLength:"80"`
	},
	) (*challengeOutput, error) {
		c, err := s.BySlug(ctx, in.Slug)
		if err != nil {
			return nil, err
		}

		return &challengeOutput{Body: bodyOf(c)}, nil
	})

	type coverOutput struct {
		ContentType           string `header:"Content-Type"`
		CacheControl          string `header:"Cache-Control"`
		XContentTypeOptions   string `header:"X-Content-Type-Options"`
		ContentSecurityPolicy string `header:"Content-Security-Policy"`
		Body                  []byte
	}

	huma.Register(api, huma.Operation{
		OperationID: "getChallengeCover", Method: http.MethodGet, Path: "/challenges/{challengeId}/cover",
		Summary: "A challenge's cover image", Tags: tags,
		Responses: map[string]*huma.Response{
			"200": {Description: "The image", Content: map[string]*huma.MediaType{
				"image/jpeg": {}, "image/png": {}, "image/webp": {},
			}},
		},
	}, func(ctx context.Context, in *struct {
		ChallengeID uuid.UUID `path:"challengeId"`
		Version     string    `query:"v" doc:"The version in coverUrl"`
	},
	) (*coverOutput, error) {
		contentType, data, err := s.Cover(ctx, in.ChallengeID)
		if err != nil {
			return nil, err
		}

		// The URL names the version, so what it answers never changes;
		// without one, the cover is cached briefly.
		cache := "public, max-age=31536000, immutable"
		if in.Version == "" {
			cache = "public, max-age=300"
		}

		return &coverOutput{
			ContentType: contentType, CacheControl: cache,
			XContentTypeOptions: "nosniff", ContentSecurityPolicy: "default-src 'none'", Body: data,
		}, nil
	})
}

// RegisterAdminOperations adds the module's admin operations to admin.
func RegisterAdminOperations(admin huma.API, s *Service) {
	huma.Register(admin, huma.Operation{
		OperationID: "createChallenge", Method: http.MethodPost, Path: "/challenges",
		Summary: "Add a challenge", DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *struct{ Body challengeInputBody }) (*challengeOutput, error) {
		c, err := s.Create(ctx, in.Body.input())
		if err != nil {
			return nil, err
		}

		return &challengeOutput{Body: bodyOf(c)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "updateChallenge", Method: http.MethodPut, Path: "/challenges/{challengeId}",
		Summary: "Change a challenge",
	}, func(ctx context.Context, in *struct {
		ChallengeID uuid.UUID `path:"challengeId"`
		Body        challengeInputBody
	},
	) (*challengeOutput, error) {
		c, err := s.Update(ctx, in.ChallengeID, in.Body.input())
		if err != nil {
			return nil, err
		}

		return &challengeOutput{Body: bodyOf(c)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "deleteChallenge", Method: http.MethodDelete, Path: "/challenges/{challengeId}",
		Summary: "Delete a challenge no idea answers", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *struct {
		ChallengeID uuid.UUID `path:"challengeId"`
	},
	) (*struct{}, error) {
		return nil, s.Delete(ctx, in.ChallengeID)
	})

	huma.Register(admin, huma.Operation{
		OperationID: "setChallengeCover", Method: http.MethodPut, Path: "/challenges/{challengeId}/cover",
		Summary:      "Replace a challenge's cover image",
		Description:  "The body is the image itself: JPEG, PNG or WebP, at most 5 MB.",
		MaxBodyBytes: MaxCoverBytes, BodyReadTimeout: time.Minute,
	}, func(ctx context.Context, in *struct {
		ChallengeID uuid.UUID `path:"challengeId"`
		RawBody     []byte    `contentType:"image/*"`
	},
	) (*challengeOutput, error) {
		c, err := s.SetCover(ctx, in.ChallengeID, in.RawBody)
		if err != nil {
			return nil, err
		}

		return &challengeOutput{Body: bodyOf(c)}, nil
	})
}
