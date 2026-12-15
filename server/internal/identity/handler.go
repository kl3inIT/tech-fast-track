package identity

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

type requestCodeInput struct {
	Body struct {
		Email string `json:"email" doc:"The address to send the code to" maxLength:"254" minLength:"3"`
	}
}

type requestCodeOutput struct {
	Body struct {
		ChallengeID uuid.UUID `json:"challengeId" doc:"Send it back with the code"`
		ExpiresAt   time.Time `json:"expiresAt"`
	}
}

// sessionAsCookie asks a sign-in for the session in the cookie (the web)
// rather than as a token in the body (scripts).
const sessionAsCookie = "cookie"

// tagAccounts groups the operations on the signed-in account in the contract.
var tagAccounts = []string{"Accounts"}

// tagSignIn groups the sign-in operations in the contract.
var tagSignIn = []string{"Sign-in"}

type signInInput struct {
	Body struct {
		ChallengeID *uuid.UUID `json:"challengeId,omitempty" doc:"The challenge of an emailed code; without it, email names the address whose live code it is"`
		Email       string     `json:"email,omitempty" maxLength:"254" doc:"The address of a code an operator issued, when there is no challengeId"`
		Code        string     `json:"code"              pattern:"^[0-9]{6}$" doc:"The six digits"`
		Session     string     `json:"session,omitempty" enum:"token,cookie" default:"token" doc:"token: the token in the body; cookie: the session cookie instead (the web)"`
	}
}

type setProfileInput struct {
	Body struct {
		DisplayName string `json:"displayName" maxLength:"200" doc:"1 to 50 characters once trimmed"`
		Team        string `json:"team"        maxLength:"200" doc:"At most 50 characters once trimmed; may be empty"`
	}
}

type accountBody struct {
	ID          uuid.UUID     `json:"id"`
	Email       string        `json:"email"`
	Role        platform.Role `json:"role"        enum:"member,admin"`
	DisplayName string        `json:"displayName" doc:"Empty until the person sets it"`
	Team        string        `json:"team"        doc:"Empty until the person sets it"`
}

type sessionOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie" doc:"The session cookie, when it was asked for"`
	Body      struct {
		Token     string      `json:"token,omitempty" doc:"Send it as Authorization: Bearer <token>; it is shown only now, and not when the cookie was asked for"`
		ExpiresAt time.Time   `json:"expiresAt"       doc:"The session ends then unless it is used; each use moves the end 30 days on"`
		Account   accountBody `json:"account"`
	}
}

type signOutOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie" doc:"Clears the session cookie"`
}

// handOver puts session in out: in the cookie when asked, otherwise in the body.
func handOver(out *sessionOutput, session Session, as string) {
	if as == sessionAsCookie {
		out.SetCookie = []http.Cookie{sessionCookie(session.Token)}
	} else {
		out.Body.Token = session.Token
	}

	out.Body.ExpiresAt = session.ExpiresAt
	out.Body.Account = accountBody(session.Account)
}

type accountOutput struct {
	Body accountBody
}

// RegisterOperations adds the module's operations to api.
func RegisterOperations(api huma.API, s *Service) {
	security := platform.SignedIn()

	huma.Register(api, huma.Operation{
		OperationID:   "requestSignInCode",
		Method:        http.MethodPost,
		Path:          "/auth/sign-in-codes",
		Summary:       "Email a six-digit sign-in code",
		Description:   "The answer is the same whether or not the address has an account. 503 NOTIFICATION_EMAIL_NOT_CONFIGURED while no email provider is configured: an operator then issues the code.",
		Tags:          tagSignIn,
		DefaultStatus: http.StatusAccepted,
	}, func(ctx context.Context, in *requestCodeInput) (*requestCodeOutput, error) {
		c, err := s.RequestCode(ctx, in.Body.Email)
		if err != nil {
			return nil, err
		}

		out := &requestCodeOutput{}
		out.Body.ChallengeID = c.ID
		out.Body.ExpiresAt = c.ExpiresAt

		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "signIn",
		Method:        http.MethodPost,
		Path:          "/auth/sessions",
		Summary:       "Sign in with the code",
		Description:   "Creates the account on its first sign-in. The web asks for the session in a cookie.",
		Tags:          tagSignIn,
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *signInInput) (*sessionOutput, error) {
		var (
			session Session
			err     error
		)

		if in.Body.ChallengeID != nil {
			session, err = s.SignIn(ctx, *in.Body.ChallengeID, in.Body.Code)
		} else {
			session, err = s.SignInByAddress(ctx, in.Body.Email, in.Body.Code)
		}

		if err != nil {
			return nil, err
		}

		out := &sessionOutput{}
		handOver(out, session, in.Body.Session)

		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "signOut",
		Method:        http.MethodDelete,
		Path:          "/auth/sessions/current",
		Summary:       "Sign out: end this session and clear its cookie",
		Tags:          tagSignIn,
		Security:      security,
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, _ *struct{}) (*signOutOutput, error) {
		if err := s.SignOut(ctx); err != nil {
			return nil, err
		}

		return &signOutOutput{SetCookie: []http.Cookie{clearedCookie()}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "getMyAccount",
		Method:      http.MethodGet,
		Path:        "/accounts/me",
		Summary:     "The signed-in account",
		Tags:        tagAccounts,
		Security:    security,
	}, func(ctx context.Context, _ *struct{}) (*accountOutput, error) {
		caller, err := platform.RequireCaller(ctx)
		if err != nil {
			return nil, err
		}

		a, err := s.Account(ctx, caller.AccountID)
		if err != nil {
			return nil, err
		}

		return &accountOutput{Body: accountBody(a)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "setMyProfile",
		Method:      http.MethodPut,
		Path:        "/accounts/me",
		Summary:     "Set the signed-in account's display name and team",
		Description: "Both are trimmed; the name holds 1 to 50 characters, the team at most 50, and neither a control character.",
		Tags:        tagAccounts,
		Security:    security,
	}, func(ctx context.Context, in *setProfileInput) (*accountOutput, error) {
		a, err := s.SetProfile(ctx, in.Body.DisplayName, in.Body.Team)
		if err != nil {
			return nil, err
		}

		return &accountOutput{Body: accountBody(a)}, nil
	})
}
