// Package identity knows who is signed in: accounts, the codes emailed to
// sign in, and sessions. It puts the caller of each request in the request's
// context for every other module (platform.CallerFrom).
package identity

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/notification"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// Limits of sign-in, taken from second-bite's identity module, which took
// them from Ory Kratos's defaults (five guesses per code).
const (
	codeLifetime       = 15 * time.Minute
	codeAttempts       = 5
	codeCooldown       = time.Minute
	codesPerHour       = 10
	wrongGuessesInHour = 15
	wrongGuessesInDay  = 30
	sessionLifetime    = 30 * 24 * time.Hour
	sessionTouchEvery  = time.Hour
	maxEmailLength     = 254
)

// Config is what the module needs from the environment.
type Config struct {
	// CodeKey keys the HMAC that stores sign-in codes: 32 bytes. Without it a
	// copy of the database would let six digits be tried offline.
	CodeKey []byte
	// AdminEmails are made admins when they sign in (FASTTRACK_ADMIN_EMAILS),
	// so the first admin exists without the command line.
	AdminEmails []string
}

// Account is a person who has signed in at least once.
type Account struct {
	ID    uuid.UUID
	Email string
	Role  platform.Role
	// DisplayName and Team are empty until the person sets them.
	DisplayName string
	Team        string
}

// Service is the module's published API.
type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	email   *notification.Service
	trail   *audit.Service
	codeKey []byte
	// adminEmails are normalized addresses made admins at sign-in.
	adminEmails map[string]bool
	logger      *slog.Logger
	// crossOrigin refuses changes signed in by the cookie from other origins.
	crossOrigin *http.CrossOriginProtection
	// codesByAddress bounds the codes one network address asks for, whatever
	// the email addresses, so a script cannot spend the provider's quota.
	codesByAddress *platform.Limiter
}

// codesPerAddress codes may be asked for from one network address in
// limitWindow: enough for an office behind one address, too few for a script.
const (
	codesPerAddress = 30
	limitWindow     = 10 * time.Minute
)

// NewService assembles the module.
func NewService(
	pool *pgxpool.Pool, email *notification.Service, trail *audit.Service, cfg Config, logger *slog.Logger,
) (*Service, error) {
	if len(cfg.CodeKey) != 32 {
		return nil, errors.New("the sign-in code key must be 32 bytes")
	}

	admins := make(map[string]bool, len(cfg.AdminEmails))

	for _, raw := range cfg.AdminEmails {
		email, err := normalizeEmail(raw)
		if err != nil {
			return nil, fmt.Errorf("FASTTRACK_ADMIN_EMAILS holds %q, which is not one email address", raw)
		}

		admins[email] = true
	}

	return &Service{
		pool: pool, queries: db.New(pool), email: email, trail: trail, codeKey: cfg.CodeKey,
		adminEmails:    admins,
		logger:         logger,
		crossOrigin:    http.NewCrossOriginProtection(),
		codesByAddress: platform.NewLimiter(codesPerAddress, limitWindow),
	}, nil
}

// Account returns the account id.
func (s *Service) Account(ctx context.Context, id uuid.UUID) (Account, error) {
	row, err := s.queries.GetAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}

	if err != nil {
		return Account{}, fmt.Errorf("reading the account: %w", err)
	}

	return accountOf(row), nil
}

// Accounts returns the accounts of ids that exist, keyed by id.
func (s *Service) Accounts(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Account, error) {
	rows, err := s.queries.GetAccounts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reading the accounts: %w", err)
	}

	accounts := make(map[uuid.UUID]Account, len(rows))
	for _, r := range rows {
		accounts[r.ID] = accountOf(db.GetAccountRow(r))
	}

	return accounts, nil
}

func accountOf(r db.GetAccountRow) Account {
	return Account{ID: r.ID, Email: r.Email, Role: platform.Role(r.Role), DisplayName: r.DisplayName, Team: r.Team}
}

// normalizeEmail accepts one plain address and returns it in lower case, the
// form every table keys on.
func normalizeEmail(raw string) (string, error) {
	email := strings.TrimSpace(raw)
	if len(email) > maxEmailLength {
		return "", ErrEmailInvalid
	}

	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email || a.Name != "" {
		return "", ErrEmailInvalid
	}

	return strings.ToLower(email), nil
}
