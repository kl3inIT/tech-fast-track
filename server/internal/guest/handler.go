package guest

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

type guestBody struct {
	Exists   bool   `json:"exists"   doc:"Whether this browser has written yet; false until its first write"`
	Nickname string `json:"nickname" doc:"The animal nickname it writes under, such as \"🦊 Cáo Xám\"; empty until it exists"`
}

type guestOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie" doc:"The guest cookie, when this call made the guest"`
	Body      guestBody
}

type setNicknameInput struct {
	Body struct {
		Nickname string `json:"nickname" maxLength:"200" doc:"2 to 40 characters once trimmed"`
	}
}

// RegisterOperations adds the module's operations to api.
func RegisterOperations(api huma.API, s *Service) {
	tags := []string{"Guests"}
	maybe := platform.MaybeSignedIn()

	huma.Register(api, huma.Operation{
		OperationID: "getGuest", Method: http.MethodGet, Path: "/guest",
		Summary: "This browser's guest nickname, or the signed-in account's anonymous nickname, if set",
		Tags:    tags, Security: maybe,
	}, func(ctx context.Context, _ *struct{}) (*guestOutput, error) {
		nickname, ok, err := s.CurrentNickname(ctx)
		if err != nil {
			return nil, err
		}

		return &guestOutput{Body: guestBody{Exists: ok, Nickname: nickname}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "ensureGuest", Method: http.MethodPost, Path: "/guest",
		Summary:     "Give this browser or signed-in account an anonymous nickname, or return the one it has",
		Description: "Sets the signed, httpOnly guest cookie on the first call when not signed in; signed-in accounts keep their anonymous nickname per account.",
		Tags:        tags, Security: maybe,
	}, func(ctx context.Context, _ *struct{}) (*guestOutput, error) {
		nickname, cookies, err := s.EnsureNickname(ctx)
		if err != nil {
			return nil, err
		}

		return &guestOutput{SetCookie: cookies, Body: guestBody{Exists: true, Nickname: nickname}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "rerollGuest", Method: http.MethodPost, Path: "/guest/reroll",
		Summary:     "Give this browser or signed-in account another anonymous nickname",
		Description: "Posts written before keep the nickname they were written under.",
		Tags:        tags, Security: maybe,
	}, func(ctx context.Context, _ *struct{}) (*guestOutput, error) {
		g, cookies, err := s.Reroll(ctx)
		if err != nil {
			return nil, err
		}

		return &guestOutput{SetCookie: cookies, Body: guestBody{Exists: true, Nickname: g.Nickname}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "setGuestNickname", Method: http.MethodPut, Path: "/guest/nickname",
		Summary:     "Set this browser's guest or signed-in account's anonymous display name",
		Description: "2 to 40 characters once trimmed, filtered like posts, and refusing reserved or member names. Earlier posts keep their name.",
		Tags:        tags, Security: maybe,
	}, func(ctx context.Context, in *setNicknameInput) (*guestOutput, error) {
		g, cookies, err := s.SetNickname(ctx, in.Body.Nickname)
		if err != nil {
			return nil, err
		}

		return &guestOutput{SetCookie: cookies, Body: guestBody{Exists: true, Nickname: g.Nickname}}, nil
	})
}
