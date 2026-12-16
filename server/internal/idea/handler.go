package idea

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// tags groups the module's operations in the contract.
var tags = []string{"Ideas"}

type challengeRef struct {
	ID    uuid.UUID `json:"id"`
	Slug  string    `json:"slug"`
	Title string    `json:"title"`
}

type authorBody struct {
	Kind  string `json:"kind"  enum:"member,nickname" doc:"member: an account by name and team; nickname: an animal or chosen nickname"`
	Name  string `json:"name"`
	Team  string `json:"team"  doc:"A member's team; empty for a nickname"`
	Guest bool   `json:"guest" doc:"True when written without a signed-in account"`
}

type needBody struct {
	Kind string `json:"kind" enum:"data,api,people,budget,tools,other"`
	Text string `json:"text" maxLength:"200" minLength:"1"`
}

// IdeaBody is an idea as the API answers it; ideaDetailBody embeds it, so it
// is exported for the contract to read its fields.
type IdeaBody struct { //nolint:revive // the contract names its schema after the type: IdeaBody

	ID           uuid.UUID     `json:"id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	Challenge    *challengeRef `json:"challenge,omitempty" doc:"None for \"Đề tự do\""`
	Needs        []needBody    `json:"needs"`
	Status       string        `json:"status"              enum:"new,under_review,planned,in_progress,done"`
	Author       authorBody    `json:"author"`
	Anonymous    bool          `json:"anonymous"           doc:"Shown by nickname; only an admin may reveal the account"`
	VoteCount    int           `json:"voteCount"`
	CommentCount int           `json:"commentCount"`
	JoinCount    int           `json:"joinCount"`
	Voted        bool          `json:"voted"               doc:"Whether the viewer upvoted it"`
	Hidden       bool          `json:"hidden"              doc:"Hidden from everyone but admins; only admins read it"`
	CreatedAt    time.Time     `json:"createdAt"`
}

func bodyOfIdea(i Idea) IdeaBody {
	b := IdeaBody{
		ID: i.ID, Title: i.Title, Description: i.Description, Status: i.Status,
		Author:    authorBody{Kind: i.Author.Kind, Name: i.Author.Name, Team: i.Author.Team, Guest: i.Author.Guest},
		Anonymous: i.Anonymous, VoteCount: i.VoteCount, CommentCount: i.CommentCount, JoinCount: i.JoinCount,
		Voted: i.Voted, Hidden: i.Hidden, CreatedAt: i.CreatedAt, Needs: make([]needBody, 0, len(i.Needs)),
	}

	if i.Challenge != nil {
		b.Challenge = &challengeRef{ID: i.Challenge.ID, Slug: i.Challenge.Slug, Title: i.Challenge.Title}
	}

	for _, n := range i.Needs {
		b.Needs = append(b.Needs, needBody(n))
	}

	return b
}

type memberBody struct {
	AccountID uuid.UUID `json:"accountId"`
	Name      string    `json:"name" doc:"The display name, or the email's part before @ until the person sets one"`
	Team      string    `json:"team"`
	JoinedAt  time.Time `json:"joinedAt"`
}

// MembersBody is who wants to join an idea; exported, as IdeaBody, for the
// contract.
type MembersBody struct {
	Members []memberBody `json:"members" doc:"Who wants to join, the first first"`
	Joined  bool         `json:"joined"  doc:"Whether the signed-in viewer is among them"`
}

func membersOf(ctx context.Context, list []Member) MembersBody {
	caller, signedIn := platform.CallerFrom(ctx)
	b := MembersBody{Members: make([]memberBody, 0, len(list))}

	for _, m := range list {
		b.Members = append(b.Members, memberBody(m))
		b.Joined = b.Joined || (signedIn && m.AccountID == caller.AccountID)
	}

	return b
}

type ideaDetailBody struct {
	IdeaBody
	MembersBody
}

// ListQuery is the feed's query. It is exported because huma reads the query
// parameters of an embedded struct only when the field is exported, as the
// admin list embeds it.
type ListQuery struct {
	Sort        string    `query:"sort"        enum:"trending,top,new" default:"trending" doc:"trending: upvotes over age in days; top: most upvotes; new: newest"`
	Query       string    `query:"q"           maxLength:"200" doc:"Full-text and trigram search of titles and descriptions"`
	ChallengeID uuid.UUID `query:"challengeId" doc:"Only the ideas of this challenge"`
	Free        bool      `query:"free"        doc:"Only the ideas of no challenge (\"Đề tự do\")"`
	Status      string    `query:"status"      enum:"new,under_review,planned,in_progress,done"`
	Cursor      string    `query:"cursor"      maxLength:"40" doc:"nextCursor of the page before"`
	Limit       int       `query:"limit"       minimum:"1" maximum:"50" default:"20"`
}

func (in ListQuery) filter() Filter {
	f := Filter{Sort: in.Sort, Query: in.Query, FreeOnly: in.Free, Status: in.Status, Cursor: in.Cursor, Limit: in.Limit}
	if in.ChallengeID != uuid.Nil {
		f.ChallengeID = &in.ChallengeID
	}

	return f
}

type facetsBody struct {
	Total    int            `json:"total"    doc:"Total ideas matching the active filters"`
	Statuses map[string]int `json:"statuses" doc:"Matching ideas per status, ignoring the status filter"`
}

type pageBody struct {
	Items      []IdeaBody  `json:"items"`
	NextCursor string      `json:"nextCursor,omitempty" doc:"Send it as cursor for the next page; none on the last"`
	Facets     *facetsBody `json:"facets,omitempty"     doc:"Filter panel counts and list total; carried on the first page"`
}

func pageOf(p Page) pageBody {
	b := pageBody{Items: make([]IdeaBody, 0, len(p.Items)), NextCursor: p.NextCursor}
	for _, i := range p.Items {
		b.Items = append(b.Items, bodyOfIdea(i))
	}

	if p.Facets != nil {
		b.Facets = &facetsBody{Total: p.Facets.Total, Statuses: p.Facets.Statuses}
	}

	return b
}

type commentBody struct {
	ID        uuid.UUID     `json:"id"`
	ParentID  *uuid.UUID    `json:"parentId,omitempty"`
	Body      string        `json:"body"`
	Author    authorBody    `json:"author"`
	Anonymous bool          `json:"anonymous"`
	Hidden    bool          `json:"hidden"            doc:"Hidden from everyone but admins; only admins read it"`
	CreatedAt time.Time     `json:"createdAt"`
	Replies   []commentBody `json:"replies,omitempty" doc:"The replies of a top-level comment, the oldest first"`
}

func commentBodyOf(c Comment) commentBody {
	b := commentBody{
		ID: c.ID, ParentID: c.ParentID, Body: c.Body, Anonymous: c.Anonymous, Hidden: c.Hidden, CreatedAt: c.CreatedAt,
		Author: authorBody{Kind: c.Author.Kind, Name: c.Author.Name, Team: c.Author.Team, Guest: c.Author.Guest},
	}

	if c.ParentID == nil {
		b.Replies = make([]commentBody, 0, len(c.Replies))
		for _, r := range c.Replies {
			b.Replies = append(b.Replies, commentBodyOf(r))
		}
	}

	return b
}

type ideaPath struct {
	IdeaID uuid.UUID `path:"ideaId"`
}

type voteOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie" doc:"The guest cookie, when this vote made the guest"`
	Body      struct {
		VoteCount int  `json:"voteCount"`
		Voted     bool `json:"voted"`
	}
}

// RegisterOperations adds the module's public operations to api.
func RegisterOperations(api huma.API, s *Service) {
	registerReads(api, s)
	registerWrites(api, s)
}

func registerReads(api huma.API, s *Service) {
	maybe := platform.MaybeSignedIn()

	huma.Register(api, huma.Operation{
		OperationID: "listIdeas", Method: http.MethodGet, Path: "/ideas",
		Summary: "One page of the feed", Tags: tags, Security: maybe,
	}, func(ctx context.Context, in *ListQuery) (*struct{ Body pageBody }, error) {
		p, err := s.List(ctx, in.filter())
		if err != nil {
			return nil, err
		}

		return &struct{ Body pageBody }{Body: pageOf(p)}, nil
	})

	registerNumbers(api, s)

	huma.Register(api, huma.Operation{
		OperationID: "getIdea", Method: http.MethodGet, Path: "/ideas/{ideaId}",
		Summary: "One idea with who wants to join it", Tags: tags, Security: maybe,
	}, func(ctx context.Context, in *ideaPath) (*struct{ Body ideaDetailBody }, error) {
		i, err := s.Get(ctx, in.IdeaID)
		if err != nil {
			return nil, err
		}

		members, err := s.members(ctx, in.IdeaID)
		if err != nil {
			return nil, err
		}

		return &struct{ Body ideaDetailBody }{Body: ideaDetailBody{IdeaBody: bodyOfIdea(i), MembersBody: membersOf(ctx, members)}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "listComments", Method: http.MethodGet, Path: "/ideas/{ideaId}/comments",
		Summary: "The comments of an idea, each top-level one with its replies", Tags: tags, Security: maybe,
	}, func(ctx context.Context, in *ideaPath) (*struct {
		Body struct {
			Items []commentBody `json:"items"`
		}
	}, error,
	) {
		list, err := s.Comments(ctx, in.IdeaID)
		if err != nil {
			return nil, err
		}

		out := &struct {
			Body struct {
				Items []commentBody `json:"items"`
			}
		}{}
		out.Body.Items = make([]commentBody, 0, len(list))

		for _, c := range list {
			out.Body.Items = append(out.Body.Items, commentBodyOf(c))
		}

		return out, nil
	})
}

// registerNumbers adds the headline numbers and the similar ideas of a draft.
func registerNumbers(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{
		OperationID: "getIdeaStats", Method: http.MethodGet, Path: "/ideas/stats",
		Summary: "The headline numbers: ideas, upvotes, people who posted one", Tags: tags,
	}, func(ctx context.Context, _ *struct{}) (*struct {
		Body struct {
			Ideas        int `json:"ideas"`
			Upvotes      int `json:"upvotes"`
			Participants int `json:"participants" doc:"People who posted at least one visible idea, guests included"`
		}
	}, error,
	) {
		st, err := s.Stats(ctx)
		if err != nil {
			return nil, err
		}

		out := &struct {
			Body struct {
				Ideas        int `json:"ideas"`
				Upvotes      int `json:"upvotes"`
				Participants int `json:"participants" doc:"People who posted at least one visible idea, guests included"`
			}
		}{}
		out.Body.Ideas, out.Body.Upvotes, out.Body.Participants = st.Ideas, st.Upvotes, st.Participants

		return out, nil
	})

	type similarBody struct {
		ID        uuid.UUID `json:"id"`
		Title     string    `json:"title"`
		Status    string    `json:"status"    enum:"new,under_review,planned,in_progress,done"`
		VoteCount int       `json:"voteCount"`
	}

	huma.Register(api, huma.Operation{
		OperationID: "listSimilarIdeas", Method: http.MethodGet, Path: "/ideas/similar",
		Summary:     "Up to five ideas whose title is close to a draft's",
		Description: "A title shorter than five characters finds none.", Tags: tags,
	}, func(ctx context.Context, in *struct {
		Title string `query:"title" maxLength:"200"`
	},
	) (*struct {
		Body struct {
			Items []similarBody `json:"items"`
		}
	}, error,
	) {
		list, err := s.Similar(ctx, in.Title)
		if err != nil {
			return nil, err
		}

		out := &struct {
			Body struct {
				Items []similarBody `json:"items"`
			}
		}{}
		out.Body.Items = make([]similarBody, 0, len(list))

		for _, i := range list {
			out.Body.Items = append(out.Body.Items, similarBody(i))
		}

		return out, nil
	})
}

func registerWrites(api huma.API, s *Service) {
	maybe := platform.MaybeSignedIn()

	huma.Register(api, huma.Operation{
		OperationID: "createIdea", Method: http.MethodPost, Path: "/ideas",
		Summary: "Post an idea",
		Description: "Signed in, it is shown by the account's name and team unless anonymous; as a guest, by the " +
			"browser's nickname. The text may hold no blocked word, phone number, email address or ID number.",
		Tags: tags, Security: maybe, DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *struct {
		Body struct {
			Title       string     `json:"title"                 maxLength:"200" minLength:"1"`
			Description string     `json:"description,omitempty" maxLength:"5000"`
			ChallengeID *uuid.UUID `json:"challengeId,omitempty" doc:"None for \"Đề tự do\""`
			Needs       []needBody `json:"needs,omitempty"       maxItems:"10"`
			Anonymous   bool       `json:"anonymous,omitempty"   doc:"Show the nickname instead of the account's name"`
		}
	},
	) (*struct {
		SetCookie []http.Cookie `header:"Set-Cookie" doc:"The guest cookie, when this post made the guest"`
		Body      IdeaBody
	}, error,
	) {
		needs := make([]Need, 0, len(in.Body.Needs))
		for _, n := range in.Body.Needs {
			needs = append(needs, Need(n))
		}

		i, cookies, err := s.Create(ctx, Draft{
			Title: in.Body.Title, Description: in.Body.Description, ChallengeID: in.Body.ChallengeID,
			Needs: needs, Anonymous: in.Body.Anonymous,
		})
		if err != nil {
			return nil, err
		}

		return &struct {
			SetCookie []http.Cookie `header:"Set-Cookie" doc:"The guest cookie, when this post made the guest"`
			Body      IdeaBody
		}{SetCookie: cookies, Body: bodyOfIdea(i)}, nil
	})

	for _, v := range []struct {
		id, method, summary string
		change              func(context.Context, uuid.UUID) (int, []http.Cookie, error)
		voted               bool
	}{
		{"voteIdea", http.MethodPut, "Upvote an idea, once per account or browser", s.Vote, true},
		{"unvoteIdea", http.MethodDelete, "Take an upvote back", s.Unvote, false},
	} {
		huma.Register(api, huma.Operation{
			OperationID: v.id, Method: v.method, Path: "/ideas/{ideaId}/vote", Summary: v.summary, Tags: tags, Security: maybe,
		}, func(ctx context.Context, in *ideaPath) (*voteOutput, error) {
			count, cookies, err := v.change(ctx, in.IdeaID)
			if err != nil {
				return nil, err
			}

			out := &voteOutput{SetCookie: cookies}
			out.Body.VoteCount, out.Body.Voted = count, v.voted

			return out, nil
		})
	}

	huma.Register(api, huma.Operation{
		OperationID: "createComment", Method: http.MethodPost, Path: "/ideas/{ideaId}/comments",
		Summary:     "Comment on an idea, or reply to a comment",
		Description: "A reply to a reply answers its top-level comment: threads are one level deep. The same author rules and filter as an idea.",
		Tags:        tags, Security: maybe, DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *struct {
		IdeaID uuid.UUID `path:"ideaId"`
		Body   struct {
			Body      string     `json:"body"                maxLength:"2000" minLength:"1"`
			ParentID  *uuid.UUID `json:"parentId,omitempty"  doc:"The comment it answers"`
			Anonymous bool       `json:"anonymous,omitempty"`
		}
	},
	) (*struct {
		SetCookie []http.Cookie `header:"Set-Cookie" doc:"The guest cookie, when this comment made the guest"`
		Body      commentBody
	}, error,
	) {
		c, cookies, err := s.Comment(ctx, in.IdeaID, CommentDraft{Body: in.Body.Body, ParentID: in.Body.ParentID, Anonymous: in.Body.Anonymous})
		if err != nil {
			return nil, err
		}

		return &struct {
			SetCookie []http.Cookie `header:"Set-Cookie" doc:"The guest cookie, when this comment made the guest"`
			Body      commentBody
		}{SetCookie: cookies, Body: commentBodyOf(c)}, nil
	})

	for _, j := range []struct {
		id, method, summary string
		change              func(context.Context, uuid.UUID) ([]Member, error)
	}{
		{"joinIdea", http.MethodPut, "Say the signed-in person wants to join an idea (\"Tôi muốn tham gia\")", s.Join},
		{"leaveIdea", http.MethodDelete, "Take back wanting to join an idea", s.Leave},
	} {
		huma.Register(api, huma.Operation{
			OperationID: j.id, Method: j.method, Path: "/ideas/{ideaId}/join", Summary: j.summary, Tags: tags,
			Security: platform.SignedIn(),
		}, func(ctx context.Context, in *ideaPath) (*struct{ Body MembersBody }, error) {
			list, err := j.change(ctx, in.IdeaID)
			if err != nil {
				return nil, err
			}

			return &struct{ Body MembersBody }{Body: membersOf(ctx, list)}, nil
		})
	}
}
