package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// envAdminEmail is an address of FASTTRACK_ADMIN_EMAILS in the service's
// environment.
const envAdminEmail = "Env.Admin@example.com"

var issuedCode = regexp.MustCompile(`^\d{6}\n$`)

// checkIssuedCode: `fasttrack auth issue-code` prints only a code, which signs
// its address in on the web's form without a challenge, once; the issue is
// audited without an actor.
func checkIssuedCode(t *testing.T, svc service) {
	t.Helper()

	const email = "issued.code@example.com"

	out := runCommand(t, svc, "auth", "issue-code", "-email", strings.ToUpper(email))
	if !issuedCode.MatchString(out) {
		t.Fatalf("issue-code printed %q, want six digits and a newline", out)
	}

	code := strings.TrimSpace(out)
	body := map[string]string{"email": email, "code": code, "session": "cookie"}

	resp := send(t, http.MethodPost, svc.api+"/auth/sessions", nil, body)

	var s session
	resp.decode(t, http.StatusCreated, &s)

	if s.Account.Email != email || s.Account.Role != roleMember {
		t.Errorf("signed in as %+v", s.Account)
	}

	if sessionCookieOf(t, resp).Value == "" {
		t.Error("no session cookie")
	}

	if p := send(t, http.MethodPost, svc.api+"/auth/sessions", nil, body).problem(t, http.StatusGone); p.Code != "IDENTITY_CHALLENGE_GONE" {
		t.Errorf("the code again: %q", p.Code)
	}

	events := countRows(t, svc, `SELECT count(*) FROM audit_events
		WHERE action = 'sign_in_code.issue' AND resource_label = $1 AND actor_id IS NULL`, email)
	if events != 1 {
		t.Errorf("%d issues of %s recorded, want 1", events, email)
	}

	if err := run(t.Context(), []string{"auth", "issue-code"}, svc.getenv, strings.NewReader(""), &strings.Builder{}, &strings.Builder{}); err == nil {
		t.Error("issue-code without -email succeeded")
	}
}

// checkAdminEmails: an address of FASTTRACK_ADMIN_EMAILS, however its case
// is typed, signs in as an admin and the grant is audited once; another
// address does not.
func checkAdminEmails(t *testing.T, svc service) {
	t.Helper()

	lower := strings.ToLower(envAdminEmail)

	first := signIn(t, svc, envAdminEmail)
	if first.Account.Role != roleAdmin {
		t.Fatalf("%s signed in as %q", envAdminEmail, first.Account.Role)
	}

	send(t, http.MethodGet, svc.api+"/admin/email-settings", bearer(first.Token), nil).decode(t, http.StatusOK, &struct{}{})

	// Move the first code back past the minute between codes.
	execSQL(t, svc, "UPDATE identity_sign_in_challenges SET created_at = created_at - interval '2 minutes' WHERE email = $1", lower)

	if again := signIn(t, svc, lower); again.Account.Role != roleAdmin {
		t.Errorf("the second sign-in: %q", again.Account.Role)
	}

	events := countRows(t, svc, `SELECT count(*) FROM audit_events
		WHERE action = 'admin.grant' AND resource_label = $1 AND details->>'source' = 'admin_emails'`, lower)
	if events != 1 {
		t.Errorf("%d grants recorded, want 1", events)
	}

	if other := signIn(t, svc, "not.env.admin@example.com"); other.Account.Role != roleMember {
		t.Errorf("another address signed in as %q", other.Account.Role)
	}
}

// checkWebApp: a page path is answered by the web app (the build or, in a
// binary built without it, the page that says so), never by the API, and an
// unknown API path is the API's problem.
func checkWebApp(t *testing.T, svc service) {
	t.Helper()

	for _, path := range []string{"/", "/ideas/123", "/admin", "/sign-in"} {
		resp := send(t, http.MethodGet, svc.base+path, nil, nil)
		if !strings.HasPrefix(resp.header.Get("Content-Type"), "text/html") {
			t.Errorf("%s: Content-Type %q, status %d", path, resp.header.Get("Content-Type"), resp.status)
		}
	}

	if p := send(t, http.MethodGet, svc.api+"/ideas", nil, nil).problem(t, http.StatusNotFound); p.Code != "PLATFORM_ROUTE_NOT_FOUND" {
		t.Errorf("an unknown API path: %q", p.Code)
	}
}
