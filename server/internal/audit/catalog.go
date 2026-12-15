package audit

// The catalog of what admins do. Each type is one action; its fields are the
// event's details. A name, once recorded, never changes meaning.

// The resource types of the catalog. A setting kept in one row has the
// identifier SingletonID.
const (
	ResourceEmailSettings = "email_settings"
	ResourceSignInCode    = "sign_in_code"
	SingletonID           = "current"
)

// Change is one setting changed, named as the API names it, with its value
// before and after. A secret, or a value that may name a person, has neither:
// only that it changed is kept.
type Change struct {
	Field string  `json:"field"`
	From  *string `json:"from,omitempty"`
	To    *string `json:"to,omitempty"`
}

// ChangedFromTo is a change whose values may be kept.
func ChangedFromTo(field, from, to string) Change {
	return Change{Field: field, From: &from, To: &to}
}

// Changed is a change kept without its values.
func Changed(field string) Change {
	return Change{Field: field}
}

// EmailSettingsChanged is a change of who delivers email. A password, a key
// and the SMTP user are kept without their values.
type EmailSettingsChanged struct {
	Provider string   `json:"provider"`
	Changes  []Change `json:"changes"`
}

func (EmailSettingsChanged) action() string { return "email_settings.change" }

// Where a change of who is an admin came from.
const (
	SourceAdmin       = "admin"
	SourceCommandLine = "command_line"
	// SourceAdminEmails is FASTTRACK_ADMIN_EMAILS, applied when such an
	// address signs in.
	SourceAdminEmails = "admin_emails"
)

// AdminGranted is an account made an admin.
type AdminGranted struct {
	Source string `json:"source"`
}

func (AdminGranted) action() string { return "admin.grant" }

// AdminRevoked is an admin made a member again.
type AdminRevoked struct {
	Source string `json:"source"`
}

func (AdminRevoked) action() string { return "admin.revoke" }

// SignInCodeIssued is a sign-in code printed by the command line for an
// address, so an operator can let someone in while no email is configured.
type SignInCodeIssued struct{}

func (SignInCodeIssued) action() string { return "sign_in_code.issue" }

// catalog is every action above; a type added there is added here, which
// TestCatalog checks for shape and uniqueness.
var catalog = []Action{
	EmailSettingsChanged{},
	AdminGranted{},
	AdminRevoked{},
	SignInCodeIssued{},
}

// ActionNames are the names of the catalog, as events record them.
func ActionNames() []string {
	names := make([]string, 0, len(catalog))
	for _, a := range catalog {
		names = append(names, a.action())
	}

	return names
}
