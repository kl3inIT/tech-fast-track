package identity

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/notification"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// Challenge is a code waiting to be typed. Its identifier goes back with the
// code, so an emailed code works only for the client that asked for it.
type Challenge struct {
	ID        uuid.UUID
	ExpiresAt time.Time
}

// IssuedCode is a sign-in code the command line printed for an address.
type IssuedCode struct {
	Challenge
	Code string
}

// Session is a signed-in client. Token is shown once, when it is created; only
// its hash is stored.
type Session struct {
	Token     string
	ExpiresAt time.Time
	Account   Account
}

// purposeSignIn is the one purpose of a code; the column keeps second-bite's
// shape so another purpose can be added.
const purposeSignIn = "sign_in"

// RequestCode emails a six-digit code to address. Whether the address has an
// account or not, the answer is the same, so it does not tell who has one.
// The email is sent before the request is answered and the code never
// reaches a queue. While no email provider is configured it answers
// ErrEmailNotConfigured and leaves the address's live code, such as one the
// command line issued, as it was.
func (s *Service) RequestCode(ctx context.Context, address string) (Challenge, error) {
	email, err := normalizeEmail(address)
	if err != nil {
		return Challenge{}, err
	}

	if err := s.codesByAddress.TakeFor(ctx); err != nil {
		return Challenge{}, err
	}

	configured, err := s.email.EmailConfigured(ctx)
	if err != nil {
		return Challenge{}, err
	}

	if !configured {
		return Challenge{}, notification.ErrEmailNotConfigured
	}

	code, c, err := s.storeCode(ctx, email)
	if err != nil {
		return Challenge{}, err
	}

	if err := s.email.SendEmail(ctx, signInCodeEmail(email, code)); err != nil {
		// A code that never left neither works nor counts toward the limits.
		if _, delErr := s.queries.DeleteChallenge(context.WithoutCancel(ctx), c.ID); delErr != nil {
			return Challenge{}, errors.Join(err, fmt.Errorf("deleting the unsent challenge: %w", delErr))
		}

		return Challenge{}, err
	}

	s.logger.InfoContext(ctx, "sign-in code sent",
		slog.String("event", "identity.sign_in_code.sent"),
		slog.String("challenge_id", c.ID.String()),
	)

	return c, nil
}

// IssueCodeAsSystem stores a sign-in code for address and returns it instead
// of emailing it, for an operator who lets someone in before email is
// configured (`fasttrack auth issue-code`). It replaces the address's live
// code like an emailed one, keeps the same limits, and is recorded in the
// audit trail without an actor.
func (s *Service) IssueCodeAsSystem(ctx context.Context, address string) (IssuedCode, error) {
	email, err := normalizeEmail(address)
	if err != nil {
		return IssuedCode{}, err
	}

	code, c, err := s.storeCode(ctx, email)
	if err != nil {
		return IssuedCode{}, err
	}

	if err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return s.trail.Record(ctx, tx, audit.Resource{Type: audit.ResourceSignInCode, ID: c.ID.String(), Label: email},
			audit.SignInCodeIssued{})
	}); err != nil {
		return IssuedCode{}, err
	}

	s.logger.InfoContext(ctx, "sign-in code issued",
		slog.String("event", "identity.sign_in_code.issued"),
		slog.String("challenge_id", c.ID.String()),
	)

	return IssuedCode{Challenge: c, Code: code}, nil
}

// storeCode stores a new code for email within the address's limits and
// returns it with its challenge.
func (s *Service) storeCode(ctx context.Context, email string) (string, Challenge, error) {
	code, err := newCode()
	if err != nil {
		return "", Challenge{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return "", Challenge{}, fmt.Errorf("creating the challenge id: %w", err)
	}

	var expiresAt time.Time

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)

		// One request per address at a time, so requests arriving together
		// cannot all pass the limits.
		if err := q.LockEmail(ctx, email); err != nil {
			return fmt.Errorf("locking the address: %w", err)
		}

		usage, err := q.ChallengeUsage(ctx, db.ChallengeUsageParams{Email: email, Purpose: purposeSignIn})
		if err != nil {
			return fmt.Errorf("reading the address's limits: %w", err)
		}

		if wait := limitWait(usage, codesPerHour); wait > 0 {
			return ErrCodeLimitExceeded.WithRetryAfter(wait)
		}

		if err := q.DeleteOldChallenges(ctx); err != nil {
			return fmt.Errorf("deleting old challenges: %w", err)
		}

		// One live code per address: otherwise codes asked for within the
		// limits could each take five guesses, past the limits on wrong ones.
		if err := q.EndLiveChallenges(ctx, db.EndLiveChallengesParams{Email: email, Purpose: purposeSignIn}); err != nil {
			return fmt.Errorf("ending earlier codes: %w", err)
		}

		expiresAt, err = q.InsertChallenge(ctx, db.InsertChallengeParams{
			ID:              id,
			Email:           email,
			CodeHash:        s.codeHash(id, code),
			Purpose:         purposeSignIn,
			LifetimeSeconds: int32(codeLifetime / time.Second),
		})
		if err != nil {
			return fmt.Errorf("storing the challenge: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", Challenge{}, err
	}

	return code, Challenge{ID: id, ExpiresAt: expiresAt}, nil
}

// limitWait returns how long the address must wait before another code, when
// perHour codes are allowed an hour, or 0.
func limitWait(u db.ChallengeUsageRow, perHour int32) time.Duration {
	now := u.CheckedAt

	var wait time.Duration

	until := func(t time.Time) {
		if d := t.Sub(now); d > wait {
			wait = d
		}
	}

	until(u.NewestSentAt.Add(codeCooldown))

	if u.SentLastHour >= perHour {
		until(u.OldestSentLastHour.Add(time.Hour))
	}

	if u.WrongLastHour >= wrongGuessesInHour {
		until(u.OldestWrongLastHour.Add(time.Hour))
	}

	if u.WrongLastDay >= wrongGuessesInDay {
		until(u.OldestWrongLastDay.Add(24 * time.Hour))
	}

	return wait
}

// SignIn checks the code typed for the challenge and, when it is right, opens
// a session, creating the account on its first sign-in. Each guess is paid
// before it is compared; a right code works once.
func (s *Service) SignIn(ctx context.Context, challengeID uuid.UUID, code string) (Session, error) {
	email, err := s.checkCode(ctx, challengeID, code)
	if err != nil {
		return Session{}, err
	}

	var (
		session Session
		granted bool
	)

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)

		deleted, err := q.DeleteChallenge(ctx, challengeID)
		if err != nil {
			return fmt.Errorf("using the challenge: %w", err)
		}

		if deleted == 0 {
			return ErrChallengeGone // another request used the code first
		}

		row, err := q.UpsertAccount(ctx, email)
		if err != nil {
			return fmt.Errorf("finding the account: %w", err)
		}

		account := accountOf(db.GetAccountRow(row))

		if s.adminEmails[email] && account.Role != platform.RoleAdmin {
			changed, err := q.SetRole(ctx, db.SetRoleParams{ID: account.ID, Role: string(platform.RoleAdmin)})
			if err != nil {
				return fmt.Errorf("granting the role: %w", err)
			}

			account, granted = accountOf(db.GetAccountRow(changed)), true

			if err := s.trail.Record(ctx, tx, accountResource(account), audit.AdminGranted{Source: audit.SourceAdminEmails}); err != nil {
				return err
			}
		}

		session, err = s.openSession(ctx, q, account)

		return err
	})
	if err != nil {
		return Session{}, err
	}

	if granted {
		s.logger.InfoContext(ctx, "admin granted",
			slog.String("event", "identity.admin.granted"),
			slog.String("account_id", session.Account.ID.String()),
			slog.String("source", audit.SourceAdminEmails),
		)
	}

	s.logger.InfoContext(ctx, "signed in",
		slog.String("event", "identity.sign_in.succeeded"),
		slog.String("account_id", session.Account.ID.String()),
	)

	return session, nil
}

// SignInByAddress is SignIn for the address's live code, for a person whose
// code the command line issued and who therefore holds no challenge.
func (s *Service) SignInByAddress(ctx context.Context, address, code string) (Session, error) {
	email, err := normalizeEmail(address)
	if err != nil {
		return Session{}, err
	}

	id, err := s.queries.LiveChallenge(ctx, db.LiveChallengeParams{Email: email, Purpose: purposeSignIn})
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrChallengeGone
	}

	if err != nil {
		return Session{}, fmt.Errorf("finding the code: %w", err)
	}

	return s.SignIn(ctx, id, code)
}

// checkCode spends a guess on the challenge and returns its address when code
// is right.
func (s *Service) checkCode(ctx context.Context, challengeID uuid.UUID, code string) (string, error) {
	spent, err := s.queries.SpendAttempt(ctx, db.SpendAttemptParams{
		ID: challengeID, Purpose: purposeSignIn, MaxAttempts: codeAttempts,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		exhausted, err := s.queries.ChallengeExhausted(ctx, db.ChallengeExhaustedParams{
			ID: challengeID, Purpose: purposeSignIn, MaxAttempts: codeAttempts,
		})
		if err != nil {
			return "", fmt.Errorf("reading the challenge: %w", err)
		}

		if exhausted {
			return "", ErrCodeAttemptsExhausted
		}

		return "", ErrChallengeGone
	}

	if err != nil {
		return "", fmt.Errorf("spending a guess: %w", err)
	}

	if !hmac.Equal(spent.CodeHash, s.codeHash(challengeID, code)) {
		s.logger.InfoContext(ctx, "sign-in code wrong",
			slog.String("event", "identity.sign_in.failed"),
			slog.String("challenge_id", challengeID.String()),
			slog.String("error_code", ErrCodeIncorrect.Code),
		)

		return "", ErrCodeIncorrect
	}

	return spent.Email, nil
}

// openSession opens a session for a and records the sign-in on the account.
func (s *Service) openSession(ctx context.Context, q *db.Queries, a Account) (Session, error) {
	token := rand.Text()

	row, err := q.InsertSession(ctx, db.InsertSessionParams{
		AccountID:       a.ID,
		TokenHash:       tokenHash(token),
		LifetimeSeconds: int32(sessionLifetime / time.Second),
	})
	if err != nil {
		return Session{}, fmt.Errorf("opening the session: %w", err)
	}

	if err := q.DeleteExpiredSessions(ctx, a.ID); err != nil {
		return Session{}, fmt.Errorf("deleting expired sessions: %w", err)
	}

	if err := q.RecordSignIn(ctx, a.ID); err != nil {
		return Session{}, fmt.Errorf("recording the sign-in: %w", err)
	}

	return Session{Token: token, ExpiresAt: row.ExpiresAt, Account: a}, nil
}

// codeHash is HMAC-SHA-256 of the challenge and the code under the code key,
// as Ory Kratos stores its codes.
func (s *Service) codeHash(challengeID uuid.UUID, code string) []byte {
	mac := hmac.New(sha256.New, s.codeKey)
	mac.Write(challengeID[:])
	mac.Write([]byte(code))

	return mac.Sum(nil)
}

func tokenHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))

	return sum[:]
}

func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("drawing a code: %w", err)
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

// signInCodeEmail is written in Vietnamese, the product's only language.
func signInCodeEmail(to, code string) notification.Email {
	minutes := int(codeLifetime / time.Minute)

	return notification.Email{
		Kind:    "sign-in-code",
		To:      to,
		Subject: "Mã đăng nhập Technology Fast Track",
		Text: fmt.Sprintf("Mã đăng nhập của bạn: %[1]s\n"+
			"Mã dùng được trong %[2]d phút. Nếu bạn không yêu cầu mã này, hãy bỏ qua email.\n", code, minutes),
		HTML: fmt.Sprintf(`<p>Mã đăng nhập của bạn:</p><p style="font-size:28px;font-weight:bold;letter-spacing:4px">%[1]s</p>`+
			`<p>Mã dùng được trong %[2]d phút. Nếu bạn không yêu cầu mã này, hãy bỏ qua email.</p>`, html.EscapeString(code), minutes),
	}
}
