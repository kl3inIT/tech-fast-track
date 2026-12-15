package identity

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform/platformtest"
)

// newTestService assembles the module on pool without email: codes are
// issued as the command line issues them.
func newTestService(t *testing.T, pool *pgxpool.Pool, adminEmails ...string) *Service {
	t.Helper()

	s, err := NewService(pool, nil, audit.NewService(pool, platformtest.Logger()),
		Config{CodeKey: make([]byte, 32), AdminEmails: adminEmails}, platformtest.Logger())
	if err != nil {
		t.Fatal(err)
	}

	return s
}

// signedIn signs email in with an issued code.
func signedIn(t *testing.T, s *Service, email string) Session {
	t.Helper()

	c, err := s.IssueCodeAsSystem(t.Context(), email)
	if err != nil {
		t.Fatal(err)
	}

	session, err := s.SignInByAddress(t.Context(), email, c.Code)
	if err != nil {
		t.Fatal(err)
	}

	return session
}

func callerCtx(ctx context.Context, s Session) context.Context {
	return platform.WithCaller(ctx, platform.Caller{AccountID: s.Account.ID, Role: s.Account.Role, Label: s.Account.Email})
}

// TestAdmins checks granting and revoking admins from the command line on a
// database of its own, since who is the last admin is a fact of the whole
// database.
func TestAdmins(t *testing.T) {
	t.Parallel()

	pool := platformtest.StartPostgres(t)
	s := newTestService(t, pool)

	first, err := s.GrantAdminAsSystem(t.Context(), "First.Admin@Example.com")
	if err != nil || first.Role != platform.RoleAdmin || first.Email != "first.admin@example.com" {
		t.Fatalf("the first admin: %+v, %v", first, err)
	}

	if _, err := s.RevokeAdminAsSystem(t.Context(), first.Email); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("revoking the last admin: %v, want ErrLastAdmin", err)
	}

	if _, err := s.GrantAdminAsSystem(t.Context(), first.Email); err != nil {
		t.Fatal(err)
	}

	checkAdminEvents(t, pool, first.ID, "admin.grant", 1)

	second, err := s.GrantAdminAsSystem(t.Context(), "second.admin@example.com")
	if err != nil {
		t.Fatal(err)
	}

	member := signedIn(t, s, "member@example.com")
	if a, err := s.RevokeAdminAsSystem(t.Context(), member.Account.Email); err != nil || a.Role != platform.RoleMember {
		t.Errorf("revoking a member: %+v, %v", a, err)
	}

	checkAdminEvents(t, pool, member.Account.ID, "admin.revoke", 0)

	if _, err := s.RevokeAdminAsSystem(t.Context(), "nobody@example.com"); !errors.Is(err, ErrAccountNotFound) {
		t.Errorf("revoking an unknown address: %v", err)
	}

	checkConcurrentRevokes(t, s, first, second)
}

// checkConcurrentRevokes revokes the two admins at once: one revoke passes,
// the other finds the last admin.
func checkConcurrentRevokes(t *testing.T, s *Service, a, b Account) {
	t.Helper()

	var wg sync.WaitGroup

	errs := make([]error, 2)

	for i, who := range []Account{a, b} {
		wg.Go(func() {
			_, errs[i] = s.RevokeAdminAsSystem(t.Context(), who.Email)
		})
	}

	wg.Wait()

	passed, last := 0, 0

	for _, err := range errs {
		switch {
		case err == nil:
			passed++
		case errors.Is(err, ErrLastAdmin):
			last++
		default:
			t.Errorf("revoking at once: %v", err)
		}
	}

	if passed != 1 || last != 1 {
		t.Errorf("revoking at once: %d passed and %d found the last admin, want 1 and 1", passed, last)
	}
}

// TestAdminEmails: an address of AdminEmails is made an admin at its first
// sign-in, once; another address stays a member; a malformed entry stops the
// service.
func TestAdminEmails(t *testing.T) {
	t.Parallel()

	pool := platformtest.StartPostgres(t)
	s := newTestService(t, pool, " Lead@Example.com ")

	lead := signedIn(t, s, "lead@example.com")
	if lead.Account.Role != platform.RoleAdmin {
		t.Fatalf("lead signed in as %q", lead.Account.Role)
	}

	if _, err := pool.Exec(t.Context(),
		`UPDATE identity_sign_in_challenges SET created_at = created_at - interval '2 minutes'`); err != nil {
		t.Fatal(err)
	}

	if again := signedIn(t, s, "LEAD@example.com"); again.Account.Role != platform.RoleAdmin {
		t.Errorf("lead's second sign-in: %q", again.Account.Role)
	}

	checkAdminEvents(t, pool, lead.Account.ID, "admin.grant", 1)

	if other := signedIn(t, s, "other@example.com"); other.Account.Role != platform.RoleMember {
		t.Errorf("another address signed in as %q", other.Account.Role)
	}

	if _, err := NewService(pool, nil, nil, Config{CodeKey: make([]byte, 32), AdminEmails: []string{"not an address"}},
		platformtest.Logger()); err == nil {
		t.Error("a malformed admin address was accepted")
	}
}

// TestSignInByAddress: an issued code signs its address in once, a wrong one
// spends a guess, and an address without a live code is gone.
func TestSignInByAddress(t *testing.T) {
	t.Parallel()

	pool := platformtest.StartPostgres(t)
	s := newTestService(t, pool)

	c, err := s.IssueCodeAsSystem(t.Context(), "Lan@Example.com")
	if err != nil {
		t.Fatal(err)
	}

	// A second code within a minute of the first is refused, as an emailed one.
	if _, err := s.IssueCodeAsSystem(t.Context(), "lan@example.com"); !errors.Is(err, ErrCodeLimitExceeded) {
		t.Errorf("a second code at once: %v", err)
	}

	wrong := "000000"
	if c.Code == wrong {
		wrong = "111111"
	}

	if _, err := s.SignInByAddress(t.Context(), "lan@example.com", wrong); !errors.Is(err, ErrCodeIncorrect) {
		t.Errorf("a wrong code: %v", err)
	}

	session, err := s.SignInByAddress(t.Context(), "lan@example.com", c.Code)
	if err != nil || session.Account.Email != "lan@example.com" || session.Token == "" {
		t.Fatalf("the issued code: %+v, %v", session, err)
	}

	if _, err := s.SignInByAddress(t.Context(), "lan@example.com", c.Code); !errors.Is(err, ErrChallengeGone) {
		t.Errorf("the code again: %v", err)
	}

	if _, err := s.SignInByAddress(t.Context(), "nobody@example.com", c.Code); !errors.Is(err, ErrChallengeGone) {
		t.Errorf("an address without a code: %v", err)
	}
}

// TestSetProfile checks the rules below the HTTP flow: the name and team are
// kept trimmed, an invalid one changes nothing, and someone signed out is
// refused.
func TestSetProfile(t *testing.T) {
	t.Parallel()

	pool := platformtest.StartPostgres(t)
	s := newTestService(t, pool)
	lan := signedIn(t, s, "lan."+uuid.NewString()[:8]+"@example.com")
	ctx := callerCtx(t.Context(), lan)

	a, err := s.SetProfile(ctx, "  Trần Thị Lan  ", "  Nhóm Dữ liệu ")
	if err != nil || a.DisplayName != "Trần Thị Lan" || a.Team != "Nhóm Dữ liệu" {
		t.Fatalf("SetProfile: %+v, %v", a, err)
	}

	for _, c := range []struct {
		name, team string
		want       error
	}{
		{"", "x", ErrDisplayNameInvalid},
		{"   ", "x", ErrDisplayNameInvalid},
		{string(make([]rune, 51)), "", ErrDisplayNameInvalid},
		{"Lan\nAnh", "", ErrDisplayNameInvalid},
		{"Lan", "Nhóm\x00", ErrTeamInvalid},
	} {
		if _, err := s.SetProfile(ctx, c.name, c.team); !errors.Is(err, c.want) {
			t.Errorf("SetProfile(%q, %q): %v, want %v", c.name, c.team, err, c.want)
		}
	}

	if got, err := s.Account(t.Context(), lan.Account.ID); err != nil || got.DisplayName != "Trần Thị Lan" {
		t.Errorf("an invalid profile changed the account: %+v, %v", got, err)
	}

	if _, err := s.SetProfile(t.Context(), "Lan", ""); !errors.Is(err, platform.ErrAuthenticationRequired) {
		t.Errorf("signed out: %v, want ErrAuthenticationRequired", err)
	}
}

// checkAdminEvents checks that action was recorded want times on account.
func checkAdminEvents(t *testing.T, pool *pgxpool.Pool, account uuid.UUID, action string, want int) {
	t.Helper()

	var got int
	if err := pool.QueryRow(t.Context(),
		`SELECT count(*) FROM audit_events WHERE resource_type = 'account' AND resource_id = $1::text AND action = $2`,
		account, action).Scan(&got); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("%d %s events on %s, want %d", got, action, account, want)
	}
}
