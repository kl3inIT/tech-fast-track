package perk

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// tags groups the module's operations in the contract.
var tags = []string{"Perks"}

// perkBody is a perk as the public API answers it.
type perkBody struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Offer       string     `json:"offer"           doc:"The offer in a few words, such as \"Miễn phí 3 tháng\""`
	Category    string     `json:"category"        doc:"Free text; the web picks an icon by it"`
	Steps       []string   `json:"steps"           doc:"How to claim it, in order"`
	Featured    bool       `json:"featured"`
	Status      string     `json:"status"          enum:"active,coming_soon,archived"`
	Preregister bool       `json:"preregister"`
	SortOrder   int        `json:"sortOrder"`
	About       string     `json:"about"           doc:"The perk's page: what it is, in full"`
	Terms       string     `json:"terms"`
	TermsURL    string     `json:"termsUrl"        doc:"An https address of the full terms; empty for none"`
	Questions   []Question `json:"questions"      doc:"What a request answers, in order; empty asks only the idea and the purpose"`
	LogoURL     string     `json:"logoUrl,omitempty" doc:"The logo, versioned so it is cached for ever; none without a logo"`
	// SubmittedByName credits the member who submitted the perk.
	SubmittedByName string    `json:"submittedByName,omitempty" doc:"The display name of the member who submitted the perk; none when an admin added it or the member has no display name"`
	CreatedAt       time.Time `json:"createdAt"`
}

// adminPerkBody is a perk as admins read it. Its fields are spelled out, as
// huma leaves an unexported embedded struct out of the schema.
type adminPerkBody struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	Offer           string     `json:"offer"`
	Category        string     `json:"category"`
	Steps           []string   `json:"steps"`
	Featured        bool       `json:"featured"`
	Status          string     `json:"status"            enum:"active,coming_soon,archived"`
	Preregister     bool       `json:"preregister"`
	SortOrder       int        `json:"sortOrder"`
	About           string     `json:"about"`
	Terms           string     `json:"terms"`
	TermsURL        string     `json:"termsUrl"`
	Questions       []Question `json:"questions"        doc:"Loaded by the owner; read-only here"`
	LogoURL         string     `json:"logoUrl,omitempty"`
	PendingRequests int        `json:"pendingRequests"   doc:"Requests waiting for an admin"`
	SubmittedByName string     `json:"submittedByName,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
}

func questionsOrEmpty(q []Question) []Question {
	if q == nil {
		return []Question{}
	}

	return q
}

func logoURL(id uuid.UUID, updated *time.Time) string {
	if updated == nil {
		return ""
	}

	return "/api/perks/" + id.String() + "/logo?v=" + strconv.FormatInt(updated.UnixMilli(), 36)
}

func bodyOf(p Perk) perkBody {
	return perkBody{
		ID: p.ID, Name: p.Name, Description: p.Description, Offer: p.Offer, Category: p.Category, Steps: p.Steps,
		Featured: p.Featured, Status: p.Status, Preregister: p.Preregister, SortOrder: p.SortOrder,
		About: p.About, Terms: p.Terms, TermsURL: p.TermsURL, Questions: questionsOrEmpty(p.Questions),
		LogoURL: logoURL(p.ID, p.LogoUpdatedAt), SubmittedByName: p.SubmittedByName, CreatedAt: p.CreatedAt,
	}
}

func adminBodyOf(p Perk) adminPerkBody {
	b := bodyOf(p)

	return adminPerkBody{
		ID: b.ID, Name: b.Name, Description: b.Description, Offer: b.Offer, Category: b.Category, Steps: b.Steps,
		Featured: b.Featured, Status: b.Status, Preregister: b.Preregister, SortOrder: b.SortOrder,
		About: b.About, Terms: b.Terms, TermsURL: b.TermsURL, Questions: b.Questions, LogoURL: b.LogoURL,
		PendingRequests: p.PendingRequests, SubmittedByName: b.SubmittedByName, CreatedAt: b.CreatedAt,
	}
}

type perkOutput struct {
	Body adminPerkBody
}

type perksBody struct {
	Items      []perkBody `json:"items"`
	Categories []string   `json:"categories" doc:"The categories of the perks listed, in their order"`
}

func perksOf(list []Perk) perksBody {
	out := perksBody{Items: make([]perkBody, 0, len(list)), Categories: Categories(list)}
	for _, p := range list {
		out.Items = append(out.Items, bodyOf(p))
	}

	return out
}

type adminPerksBody struct {
	Items      []adminPerkBody `json:"items"`
	Categories []string        `json:"categories" doc:"The categories of the perks listed, in their order"`
}

func adminPerksOf(list []Perk) adminPerksBody {
	out := adminPerksBody{Items: make([]adminPerkBody, 0, len(list)), Categories: Categories(list)}
	for _, p := range list {
		out.Items = append(out.Items, adminBodyOf(p))
	}

	return out
}

type perkInputBody struct {
	Name        string   `json:"name"                  maxLength:"120" minLength:"1"`
	Description string   `json:"description,omitempty" maxLength:"500"`
	Offer       string   `json:"offer,omitempty"       maxLength:"120"`
	Category    string   `json:"category,omitempty"    maxLength:"60"`
	Steps       []string `json:"steps,omitempty"       maxItems:"10"`
	Featured    bool     `json:"featured,omitempty"    doc:"Featuring a perk unfeatures the one featured before"`
	Status      string   `json:"status,omitempty"      enum:"active,coming_soon,archived" default:"active"`
	Preregister bool     `json:"preregister,omitempty" doc:"Allow pre-registration while status is coming_soon"`
	SortOrder   int      `json:"sortOrder,omitempty"   minimum:"-1000" maximum:"1000" doc:"Lower first"`
	About       *string  `json:"about,omitempty"       maxLength:"4000" doc:"Left out, kept as it is"`
	Terms       *string  `json:"terms,omitempty"       maxLength:"4000" doc:"Left out, kept as it is"`
	TermsURL    *string  `json:"termsUrl,omitempty"    maxLength:"2048" doc:"An https address; left out, kept as it is"`
}

func (b perkInputBody) input() Input {
	return Input(b)
}

type perkSummaryBody struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Offer    string    `json:"offer"`
	Category string    `json:"category"`
	LogoURL  string    `json:"logoUrl,omitempty"`
}

type perkIdeaBody struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

type perkAnswerBody struct {
	ID     string `json:"id"     doc:"The question's id"`
	Label  string `json:"label"  doc:"The question as it reads now"`
	Type   string `json:"type"   enum:"text,paragraph,email,url,phone,number,country,choice,choices,consent"`
	Answer string `json:"answer" doc:"As kept: choices one a line, a consent yes, a country its ISO code"`
}

type perkRequesterBody struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Team  string `json:"team"`
}

// perkRequestBody is a request as the API answers it; requester only to admins.
type perkRequestBody struct {
	ID        uuid.UUID          `json:"id"`
	Perk      perkSummaryBody    `json:"perk"`
	Idea      *perkIdeaBody      `json:"idea,omitempty"      doc:"The idea it is for, while visible"`
	Requester *perkRequesterBody `json:"requester,omitempty" doc:"Who asked; for admins only"`
	Answers   []perkAnswerBody   `json:"answers,omitempty"   doc:"The answers by question, in the questions' order; for admins only"`
	Purpose   string             `json:"purpose"`
	Kind      string             `json:"kind"                enum:"request,preregister"`
	Status    string             `json:"status"              enum:"pending,approved,declined"`
	AdminNote string             `json:"adminNote"`
	CreatedAt time.Time          `json:"createdAt"`
	DecidedAt *time.Time         `json:"decidedAt,omitempty"`
}

func perkRequestBodyOf(r Request, withRequester bool) perkRequestBody {
	b := perkRequestBody{
		ID: r.ID,
		Perk: perkSummaryBody{
			ID: r.Perk.ID, Name: r.Perk.Name, Offer: r.Perk.Offer, Category: r.Perk.Category,
			LogoURL: logoURL(r.Perk.ID, r.Perk.LogoUpdatedAt),
		},
		Purpose: r.Purpose, Kind: r.Kind, Status: r.Status, AdminNote: r.AdminNote, CreatedAt: r.CreatedAt, DecidedAt: r.DecidedAt,
	}

	if r.Idea != nil {
		b.Idea = &perkIdeaBody{ID: r.Idea.ID, Title: r.Idea.Title}
	}

	if withRequester {
		b.Requester = &perkRequesterBody{Email: r.Requester.Email, Name: r.Requester.Name, Team: r.Requester.Team}

		b.Answers = []perkAnswerBody{}
		for _, a := range r.AnswersByQuestion() {
			b.Answers = append(b.Answers, perkAnswerBody{ID: a.QuestionID, Label: a.Label, Type: a.Type, Answer: a.Answer})
		}
	}

	return b
}

type perkRequestsBody struct {
	Items []perkRequestBody `json:"items"`
}

func requestsOf(list []Request, withRequester bool) perkRequestsBody {
	out := perkRequestsBody{Items: make([]perkRequestBody, 0, len(list))}
	for _, r := range list {
		out.Items = append(out.Items, perkRequestBodyOf(r, withRequester))
	}

	return out
}

// RegisterOperations adds the module's public operations to api.
func RegisterOperations(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{
		OperationID: "listPerks", Method: http.MethodGet, Path: "/perks",
		Summary: "The active and coming-soon perks, the featured one first, with their categories", Tags: tags,
	}, func(ctx context.Context, _ *struct{}) (*struct{ Body perksBody }, error) {
		list, err := s.List(ctx)
		if err != nil {
			return nil, err
		}

		return &struct{ Body perksBody }{Body: perksOf(list)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "listMyPerkRequests", Method: http.MethodGet, Path: "/perks/requests/mine",
		Summary: "The caller's perk requests, the latest first (\"Yêu cầu của tôi\")", Tags: tags,
		Security: platform.SignedIn(),
	}, func(ctx context.Context, _ *struct{}) (*struct{ Body perkRequestsBody }, error) {
		list, err := s.Mine(ctx)
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkRequestsBody }{Body: requestsOf(list, false)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "requestPerk", Method: http.MethodPost, Path: "/perks/{perkId}/requests",
		Summary: "Request a perk (\"Xin perk\")",
		Description: "One pending request per account and perk. The idea, when named, is any visible idea. The purpose " +
			"may hold no blocked word, phone number, email address or ID number. The answers answer every required " +
			"question of the perk and no other, each as its type holds it (PERK_ANSWERS_NOT_VALID).",
		Tags: tags, Security: platform.SignedIn(), DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *struct {
		PerkID uuid.UUID `path:"perkId"`
		Body   struct {
			IdeaID  *uuid.UUID        `json:"ideaId,omitempty"  doc:"The idea it is for (\"Dùng cho ý tưởng nào\")"`
			Purpose string            `json:"purpose"           maxLength:"1000" minLength:"1" doc:"\"Bạn sẽ dùng để làm gì\""`
			Answers map[string]string `json:"answers,omitempty" doc:"The answers to the perk's questions by question id, each a string"`
		}
	},
	) (*struct{ Body perkRequestBody }, error) {
		r, err := s.RequestPerk(ctx, in.PerkID, Draft{IdeaID: in.Body.IdeaID, Purpose: in.Body.Purpose, Answers: in.Body.Answers})
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkRequestBody }{Body: perkRequestBodyOf(r, false)}, nil
	})

	registerSubmissions(api, s)

	huma.Register(api, huma.Operation{
		OperationID: "getPerk", Method: http.MethodGet, Path: "/perks/{perkId}",
		Summary: "An active or coming-soon perk, as its page shows it", Tags: tags,
	}, func(ctx context.Context, in *struct {
		PerkID uuid.UUID `path:"perkId"`
	},
	) (*struct{ Body perkBody }, error) {
		p, err := s.Get(ctx, in.PerkID)
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkBody }{Body: bodyOf(p)}, nil
	})

	type logoOutput struct {
		ContentType           string `header:"Content-Type"`
		CacheControl          string `header:"Cache-Control"`
		XContentTypeOptions   string `header:"X-Content-Type-Options"`
		ContentSecurityPolicy string `header:"Content-Security-Policy"`
		Body                  []byte
	}

	huma.Register(api, huma.Operation{
		OperationID: "getPerkLogo", Method: http.MethodGet, Path: "/perks/{perkId}/logo",
		Summary: "A perk's logo", Tags: tags,
		Responses: map[string]*huma.Response{
			"200": {Description: "The image", Content: map[string]*huma.MediaType{
				"image/jpeg": {}, "image/png": {}, "image/webp": {},
			}},
		},
	}, func(ctx context.Context, in *struct {
		PerkID  uuid.UUID `path:"perkId"`
		Version string    `query:"v" doc:"The version in logoUrl"`
	},
	) (*logoOutput, error) {
		contentType, data, err := s.Logo(ctx, in.PerkID)
		if err != nil {
			return nil, err
		}

		cache := "public, max-age=31536000, immutable"
		if in.Version == "" {
			cache = "public, max-age=300"
		}

		return &logoOutput{
			ContentType: contentType, CacheControl: cache,
			XContentTypeOptions: "nosniff", ContentSecurityPolicy: "default-src 'none'", Body: data,
		}, nil
	})
}

// RegisterAdminOperations adds the module's admin operations to admin.
func RegisterAdminOperations(admin huma.API, s *Service) {
	huma.Register(admin, huma.Operation{
		OperationID: "listAdminPerks", Method: http.MethodGet, Path: "/perks",
		Summary: "Every perk, archived ones included",
	}, func(ctx context.Context, _ *struct{}) (*struct{ Body adminPerksBody }, error) {
		list, err := s.ListAll(ctx)
		if err != nil {
			return nil, err
		}

		return &struct{ Body adminPerksBody }{Body: adminPerksOf(list)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "createPerk", Method: http.MethodPost, Path: "/perks",
		Summary: "Add a perk", DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *struct{ Body perkInputBody }) (*perkOutput, error) {
		p, err := s.Create(ctx, in.Body.input())
		if err != nil {
			return nil, err
		}

		return &perkOutput{Body: adminBodyOf(p)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "updatePerk", Method: http.MethodPut, Path: "/perks/{perkId}",
		Summary: "Change, feature or archive a perk",
	}, func(ctx context.Context, in *struct {
		PerkID uuid.UUID `path:"perkId"`
		Body   perkInputBody
	},
	) (*perkOutput, error) {
		p, err := s.Update(ctx, in.PerkID, in.Body.input())
		if err != nil {
			return nil, err
		}

		return &perkOutput{Body: adminBodyOf(p)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "deletePerk", Method: http.MethodDelete, Path: "/perks/{perkId}",
		Summary: "Delete a perk no one requested", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *struct {
		PerkID uuid.UUID `path:"perkId"`
	},
	) (*struct{}, error) {
		return nil, s.Delete(ctx, in.PerkID)
	})

	huma.Register(admin, huma.Operation{
		OperationID: "setPerkLogo", Method: http.MethodPut, Path: "/perks/{perkId}/logo",
		Summary:      "Replace a perk's logo",
		Description:  "The body is the image itself: JPEG, PNG or WebP, at most 1 MB. SVG is refused.",
		MaxBodyBytes: MaxLogoBytes, BodyReadTimeout: time.Minute,
	}, func(ctx context.Context, in *struct {
		PerkID  uuid.UUID `path:"perkId"`
		RawBody []byte    `contentType:"image/*"`
	},
	) (*perkOutput, error) {
		p, err := s.SetLogo(ctx, in.PerkID, in.RawBody)
		if err != nil {
			return nil, err
		}

		return &perkOutput{Body: adminBodyOf(p)}, nil
	})

	huma.Register(admin, huma.Operation{
		OperationID: "listPerkRequests", Method: http.MethodGet, Path: "/perk-requests",
		Summary: "Perk requests, the pending first, then the latest; at most 500",
	}, func(ctx context.Context, in *struct {
		Status string    `query:"status" enum:"pending,approved,declined"`
		Kind   string    `query:"kind"   enum:"request,preregister"`
		PerkID uuid.UUID `query:"perkId"`
	},
	) (*struct{ Body perkRequestsBody }, error) {
		f := RequestFilter{Status: in.Status, Kind: in.Kind}
		if in.PerkID != uuid.Nil {
			f.PerkID = &in.PerkID
		}

		list, err := s.Requests(ctx, f)
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkRequestsBody }{Body: requestsOf(list, true)}, nil
	})

	registerExport(admin, s)
	registerAdminSubmissions(admin, s)

	huma.Register(admin, huma.Operation{
		OperationID: "decidePerkRequest", Method: http.MethodPut, Path: "/perk-requests/{requestId}/decision",
		Summary:     "Approve or decline a pending perk request",
		Description: "The requester is emailed the decision and the note after it is kept.",
	}, func(ctx context.Context, in *struct {
		RequestID uuid.UUID `path:"requestId"`
		Body      struct {
			Status string `json:"status"         enum:"approved,declined"`
			Note   string `json:"note,omitempty" maxLength:"500" doc:"For the requester"`
		}
	},
	) (*struct{ Body perkRequestBody }, error) {
		r, err := s.Decide(ctx, in.RequestID, in.Body.Status, in.Body.Note)
		if err != nil {
			return nil, err
		}

		return &struct{ Body perkRequestBody }{Body: perkRequestBodyOf(r, true)}, nil
	})
}

// registerExport adds the download of a perk's requests to admin.
func registerExport(admin huma.API, s *Service) {
	type exportOutput struct {
		ContentType        string `header:"Content-Type"`
		ContentDisposition string `header:"Content-Disposition"`
		CacheControl       string `header:"Cache-Control"`
		Body               []byte
	}

	huma.Register(admin, huma.Operation{
		OperationID: "exportPerkRequests", Method: http.MethodGet, Path: "/perks/{perkId}/requests/export",
		Summary:     "Download a perk's requests as a spreadsheet",
		Description: "The requests, the latest first, with a column for each question by its label. The download is audited.",
		Responses: map[string]*huma.Response{
			"200": {Description: "The file", Content: map[string]*huma.MediaType{
				XLSXType: {Schema: &huma.Schema{Type: "string", Format: "binary"}},
				CSVType:  {Schema: &huma.Schema{Type: "string", Format: "binary"}},
			}},
		},
	}, func(ctx context.Context, in *struct {
		PerkID uuid.UUID `path:"perkId"`
		Format string    `query:"format" enum:"xlsx,csv" default:"xlsx"`
	},
	) (*exportOutput, error) {
		e, err := s.ExportRequests(ctx, in.PerkID, in.Format)
		if err != nil {
			return nil, err
		}

		return &exportOutput{
			ContentType: e.ContentType, ContentDisposition: `attachment; filename="` + e.Name + `"`,
			CacheControl: "no-store", Body: e.Data,
		}, nil
	})
}
