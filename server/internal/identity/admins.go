package identity

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// GrantAdminAsSystem makes the account of email an admin with no admin behind
// it, creating the account when the address has never signed in; its owner
// signs in with a code like anyone. Only the command line calls it. Granting
// an admin again changes and records nothing.
func (s *Service) GrantAdminAsSystem(ctx context.Context, email string) (Account, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return Account{}, err
	}

	var (
		a       Account
		granted bool
	)

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)

		if err := q.LockEmail(ctx, email); err != nil {
			return fmt.Errorf("locking the address: %w", err)
		}

		row, err := q.FindAccountByEmail(ctx, email)
		if err == nil && platform.Role(row.Role) == platform.RoleAdmin {
			a = accountOf(db.GetAccountRow(row))

			return nil
		}

		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("finding the account: %w", err)
		}

		made, err := q.GrantRole(ctx, db.GrantRoleParams{Email: email, Role: string(platform.RoleAdmin)})
		if err != nil {
			return fmt.Errorf("granting the role: %w", err)
		}

		a, granted = accountOf(db.GetAccountRow(made)), true

		return s.trail.Record(ctx, tx, accountResource(a), audit.AdminGranted{Source: audit.SourceCommandLine})
	})
	if err != nil {
		return Account{}, err
	}

	if granted {
		s.logger.InfoContext(ctx, "admin granted",
			slog.String("event", "identity.admin.granted"),
			slog.String("account_id", a.ID.String()),
			slog.String("source", audit.SourceCommandLine),
		)
	}

	return a, nil
}

// RevokeAdminAsSystem makes the admin of email a member again with no admin
// behind it; only the command line calls it. The last admin stays
// (ErrLastAdmin). The account's sessions stay: its role is read on every
// request, so its next request is a member's. Revoking a member changes and
// records nothing.
func (s *Service) RevokeAdminAsSystem(ctx context.Context, email string) (Account, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return Account{}, err
	}

	var (
		a       Account
		revoked bool
	)

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)

		if err := q.LockAdmins(ctx); err != nil {
			return fmt.Errorf("locking the admins: %w", err)
		}

		row, err := q.FindAccountByEmail(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAccountNotFound
		}

		if err != nil {
			return fmt.Errorf("finding the account: %w", err)
		}

		a = accountOf(db.GetAccountRow(row))
		if a.Role != platform.RoleAdmin {
			return nil
		}

		admins, err := q.CountAdmins(ctx)
		if err != nil {
			return fmt.Errorf("counting the admins: %w", err)
		}

		if admins <= 1 {
			return ErrLastAdmin
		}

		changed, err := q.SetRole(ctx, db.SetRoleParams{ID: a.ID, Role: string(platform.RoleMember)})
		if err != nil {
			return fmt.Errorf("revoking the role: %w", err)
		}

		a, revoked = accountOf(db.GetAccountRow(changed)), true

		return s.trail.Record(ctx, tx, accountResource(a), audit.AdminRevoked{Source: audit.SourceCommandLine})
	})
	if err != nil {
		return Account{}, err
	}

	if revoked {
		s.logger.InfoContext(ctx, "admin revoked",
			slog.String("event", "identity.admin.revoked"),
			slog.String("account_id", a.ID.String()),
			slog.String("source", audit.SourceCommandLine),
		)
	}

	return a, nil
}

// accountResource is the account as the audit trail names it.
func accountResource(a Account) audit.Resource {
	return audit.Resource{Type: audit.ResourceAccount, ID: a.ID.String(), Label: a.Email}
}
