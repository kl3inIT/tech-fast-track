// Package guest gives every browser that writes an identity of its own: a row
// named by a signed, httpOnly cookie, and the animal nickname it writes under
// when it is not signed in, or chose to post anonymously. Quackback lets
// people vote without signing up the same way, with an anonymous user behind a
// cookie (apps/web/src/lib/server/auth/index.ts, the anonymous plugin).
package guest

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/guest/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// CookieName is the cookie that names the browser's guest.
const CookieName = "fasttrack_guest"

// cookieLifetime is the most browsers keep a cookie (RFC 6265bis), as the
// session cookie's.
const cookieLifetime = 400 * 24 * time.Hour

// Guest is the identity of one browser.
type Guest struct {
	ID       uuid.UUID
	Nickname string
}

// Service is the module's published API.
type Service struct {
	queries *db.Queries
	key     []byte
	logger  *slog.Logger
	// crossOrigin refuses changes made with the cookie from other origins,
	// as identity does for the session cookie.
	crossOrigin  *http.CrossOriginProtection
	checkContent func(texts ...string) error
	displayNames func(ctx context.Context) ([]string, error)
	takeLimit    func(ctx context.Context) error
}

// NewService assembles the module; key signs the cookie and is 32 bytes.
func NewService(pool *pgxpool.Pool, key []byte, logger *slog.Logger) (*Service, error) {
	if len(key) != 32 {
		return nil, errors.New("the guest key must be 32 bytes")
	}

	return &Service{
		queries:      db.New(pool),
		key:          key,
		logger:       logger,
		crossOrigin:  http.NewCrossOriginProtection(),
		checkContent: func(...string) error { return nil },
		displayNames: func(context.Context) ([]string, error) { return nil, nil },
		takeLimit:    func(context.Context) error { return nil },
	}, nil
}

// CheckContentWith sets the content filter applied to chosen guest names.
func (s *Service) CheckContentWith(fn func(texts ...string) error) { s.checkContent = fn }

// DisplayNamesWith sets how signed-in account names are read to prevent
// impersonation.
func (s *Service) DisplayNamesWith(fn func(ctx context.Context) ([]string, error)) {
	s.displayNames = fn
}

// LimitWith sets the per-network write limiter counted on custom name saves.
func (s *Service) LimitWith(fn func(ctx context.Context) error) { s.takeLimit = fn }

type guestKey struct{}

// Identify puts the guest a request's cookie names in its context, when the
// cookie's signature holds; a request without one goes on without a guest.
func (s *Service) Identify(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(CookieName); err == nil {
			if err := s.crossOrigin.Check(r); err != nil {
				platform.WriteFailure(w, r, platform.ErrCrossOriginRefused)

				return
			}

			if id, ok := s.verify(c.Value); ok {
				r = r.WithContext(context.WithValue(r.Context(), guestKey{}, id))
			}
		}

		next.ServeHTTP(w, r)
	})
}

// Current returns the guest of ctx's cookie, if the browser has one.
func (s *Service) Current(ctx context.Context) (Guest, bool, error) {
	id, ok := ctx.Value(guestKey{}).(uuid.UUID)
	if !ok {
		return Guest{}, false, nil
	}

	row, err := s.queries.GetGuest(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Guest{}, false, nil
	}

	if err != nil {
		return Guest{}, false, fmt.Errorf("reading the guest: %w", err)
	}

	return Guest(row), true, nil
}

// Ensure returns the guest of ctx's cookie, or makes one with a new nickname;
// a new guest comes with the cookie the response sets.
func (s *Service) Ensure(ctx context.Context) (Guest, []http.Cookie, error) {
	g, ok, err := s.Current(ctx)
	if err != nil || ok {
		return g, nil, err
	}

	row, err := s.queries.InsertGuest(ctx, newNickname(""))
	if err != nil {
		return Guest{}, nil, fmt.Errorf("making a guest: %w", err)
	}

	s.logger.InfoContext(ctx, "guest created",
		slog.String("event", "guest.guest.created"),
		slog.String("guest_id", row.ID.String()),
	)

	return Guest(row), []http.Cookie{s.cookie(row.ID)}, nil
}

// CurrentNickname returns the anonymous nickname of the signed-in account, or
// the browser's guest when not signed in.
func (s *Service) CurrentNickname(ctx context.Context) (string, bool, error) {
	if c, ok := platform.CallerFrom(ctx); ok {
		name, err := s.queries.GetAccountNickname(ctx, c.AccountID)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}

		if err != nil {
			return "", false, fmt.Errorf("reading the account nickname: %w", err)
		}

		return name, true, nil
	}

	g, ok, err := s.Current(ctx)

	return g.Nickname, ok, err
}

// EnsureNickname returns the anonymous nickname of the signed-in account
// (creating one if it has none, without touching the browser's guest cookie),
// or ensures the browser's guest when not signed in.
func (s *Service) EnsureNickname(ctx context.Context) (string, []http.Cookie, error) {
	if c, ok := platform.CallerFrom(ctx); ok {
		name, err := s.queries.GetAccountNickname(ctx, c.AccountID)
		if err == nil {
			return name, nil, nil
		}

		if !errors.Is(err, pgx.ErrNoRows) {
			return "", nil, fmt.Errorf("reading the account nickname: %w", err)
		}

		name, err = s.queries.EnsureAccountNickname(ctx, db.EnsureAccountNicknameParams{
			AccountID: c.AccountID, Nickname: newNickname(""),
		})
		if err != nil {
			return "", nil, fmt.Errorf("making an account nickname: %w", err)
		}

		return name, nil, nil
	}

	g, cookies, err := s.Ensure(ctx)

	return g.Nickname, cookies, err
}

// Reroll gives the signed-in account (or the browser's guest when not signed
// in) another animal nickname, making it first when it has none. Posts written
// before keep the nickname they were written under.
func (s *Service) Reroll(ctx context.Context) (Guest, []http.Cookie, error) {
	if c, ok := platform.CallerFrom(ctx); ok {
		current, err := s.queries.GetAccountNickname(ctx, c.AccountID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Guest{}, nil, fmt.Errorf("reading the account nickname: %w", err)
		}

		name, err := s.queries.SetAccountNickname(ctx, db.SetAccountNicknameParams{
			AccountID: c.AccountID, Nickname: newNickname(current),
		})
		if err != nil {
			return Guest{}, nil, fmt.Errorf("rerolling the account nickname: %w", err)
		}

		return Guest{Nickname: name}, nil, nil
	}

	g, cookies, err := s.Ensure(ctx)
	if err != nil {
		return Guest{}, nil, err
	}

	row, err := s.queries.SetNickname(ctx, db.SetNicknameParams{ID: g.ID, Nickname: newNickname(g.Nickname)})
	if err != nil {
		return Guest{}, nil, fmt.Errorf("rerolling the nickname: %w", err)
	}

	return Guest(row), cookies, nil
}

// SetNickname gives the signed-in account (or the browser's guest when not
// signed in) a name it chose (2 to 40 characters after trimming, passing the
// content filter, not reserved and not matching any signed-in member's display
// name). Earlier posts keep the name they were written under.
func (s *Service) SetNickname(ctx context.Context, raw string) (Guest, []http.Cookie, error) {
	name, err := s.validateNickname(ctx, raw)
	if err != nil {
		return Guest{}, nil, err
	}

	if c, ok := platform.CallerFrom(ctx); ok {
		saved, err := s.queries.SetAccountNickname(ctx, db.SetAccountNicknameParams{
			AccountID: c.AccountID, Nickname: name,
		})
		if err != nil {
			return Guest{}, nil, fmt.Errorf("saving the account nickname: %w", err)
		}

		return Guest{Nickname: saved}, nil, nil
	}

	g, cookies, err := s.Ensure(ctx)
	if err != nil {
		return Guest{}, nil, err
	}

	row, err := s.queries.SetNickname(ctx, db.SetNicknameParams{ID: g.ID, Nickname: name})
	if err != nil {
		return Guest{}, nil, fmt.Errorf("saving the nickname: %w", err)
	}

	return Guest(row), cookies, nil
}

func (s *Service) validateNickname(ctx context.Context, raw string) (string, error) {
	name := strings.TrimSpace(stripFormat(raw))
	n := utf8.RuneCountInString(name)

	if !utf8.ValidString(name) || n < minNicknameRunes || n > maxNicknameRunes || strings.ContainsFunc(name, unicode.IsControl) {
		return "", ErrNicknameInvalid
	}

	if err := s.checkContent(name); err != nil {
		return "", err
	}

	folded := foldName(name)
	if _, reserved := reservedNames[folded]; reserved {
		return "", ErrNicknameReserved
	}

	if err := s.takeLimit(ctx); err != nil {
		return "", err
	}

	existing, err := s.displayNames(ctx)
	if err != nil {
		return "", fmt.Errorf("checking member names: %w", err)
	}

	for _, memberName := range existing {
		if foldName(memberName) == folded {
			return "", ErrNicknameTaken
		}
	}

	return name, nil
}

// cookie carries the guest's id and its HMAC: the page's script cannot read
// it, and it travels only over HTTPS, as the session cookie.
func (s *Service) cookie(id uuid.UUID) http.Cookie {
	return http.Cookie{
		Name: CookieName, Value: id.String() + "." + s.sign(id), Path: "/", MaxAge: int(cookieLifetime / time.Second),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	}
}

func (s *Service) sign(id uuid.UUID) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write(id[:])

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Service) verify(value string) (uuid.UUID, bool) {
	raw, sig, found := strings.Cut(value, ".")
	if !found {
		return uuid.UUID{}, false
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, false
	}

	return id, hmac.Equal([]byte(sig), []byte(s.sign(id)))
}
