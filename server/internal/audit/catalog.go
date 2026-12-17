package audit

// The catalog of what admins do. Each type is one action; its fields are the
// event's details. A name, once recorded, never changes meaning.

// The resource types of the catalog. A setting kept in one row has the
// identifier SingletonID.
const (
	ResourceEmailSettings = "email_settings"
	ResourceSignInCode    = "sign_in_code"
	ResourceChallenge     = "challenge"
	ResourceIdea          = "idea"
	ResourceComment       = "comment"
	ResourceSiteSettings  = "site_settings"
	ResourcePerk          = "perk"
	ResourcePerkRequest   = "perk_request"
	// ResourcePerkSubmission is a perk a member submitted.
	ResourcePerkSubmission = "perk_submission"
	SingletonID            = "current"
	// AllID is the identifier of every resource of a type at once, as a
	// download of them all.
	AllID = "all"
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

// ChallengeCreated is a challenge added.
type ChallengeCreated struct {
	Slug string `json:"slug"`
}

func (ChallengeCreated) action() string { return "challenge.create" }

// ChallengeChanged is a challenge changed, with its slug and status after.
type ChallengeChanged struct {
	Slug   string `json:"slug"`
	Status string `json:"status"`
}

func (ChallengeChanged) action() string { return "challenge.change" }

// ChallengeDeleted is a challenge no idea answered, deleted.
type ChallengeDeleted struct {
	Slug string `json:"slug"`
}

func (ChallengeDeleted) action() string { return "challenge.delete" }

// ChallengeCoverChanged is a challenge's cover image replaced.
type ChallengeCoverChanged struct {
	ContentType string `json:"contentType"`
	Bytes       int    `json:"bytes"`
}

func (ChallengeCoverChanged) action() string { return "challenge.change_cover" }

// IdeaStatusChanged is an idea moved from one status to another.
type IdeaStatusChanged struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (IdeaStatusChanged) action() string { return "idea.change_status" }

// ContentHidden is an idea or a comment hidden from everyone but admins.
type ContentHidden struct{}

func (ContentHidden) action() string { return "content.hide" }

// ContentShown is a hidden idea or comment shown again.
type ContentShown struct{}

func (ContentShown) action() string { return "content.show" }

// AuthorRevealed is an admin looking at the account behind an anonymous idea
// or comment, with the reason they gave. The account is not written here:
// the resource names the post, and the post names its author.
type AuthorRevealed struct {
	Reason string `json:"reason"`
}

func (AuthorRevealed) action() string { return "author.reveal" }

// ReportsDismissed is the open reports of an idea or a comment dismissed: it
// breaks no rule and stays as it is.
type ReportsDismissed struct {
	Reports int64 `json:"reports"`
}

func (ReportsDismissed) action() string { return "report.dismiss" }

// SiteSettingsChanged is a change of the site's own words.
type SiteSettingsChanged struct {
	Changes []Change `json:"changes"`
}

func (SiteSettingsChanged) action() string { return "site_settings.change" }

// PerkCreated is a perk added.
type PerkCreated struct {
	Featured bool `json:"featured"`
}

func (PerkCreated) action() string { return "perk.create" }

// PerkChanged is a perk changed, with its status and whether it is featured
// after.
type PerkChanged struct {
	Status   string `json:"status"`
	Featured bool   `json:"featured"`
}

func (PerkChanged) action() string { return "perk.change" }

// PerkDeleted is a perk no one requested, deleted.
type PerkDeleted struct{}

func (PerkDeleted) action() string { return "perk.delete" }

// PerkLogoChanged is a perk's logo replaced.
type PerkLogoChanged struct {
	ContentType string `json:"contentType"`
	Bytes       int    `json:"bytes"`
}

func (PerkLogoChanged) action() string { return "perk.change_logo" }

// PerkRequestDecided is a perk request approved or declined, with the note
// the admin wrote to the requester.
type PerkRequestDecided struct {
	Status string `json:"status"`
	Note   string `json:"note,omitempty"`
}

func (PerkRequestDecided) action() string { return "perk_request.decide" }

// PerkRequestsExported is a perk's requests downloaded, as they hold the
// requesters' emails and answers.
type PerkRequestsExported struct {
	Format string `json:"format"`
	Count  int    `json:"count"`
}

func (PerkRequestsExported) action() string { return "perk.export_requests" }

// IdeasExported is every visible idea downloaded, as the download holds the
// names of the members who posted them.
type IdeasExported struct {
	Format string `json:"format"`
	Count  int    `json:"count"`
}

func (IdeasExported) action() string { return "idea.export_ideas" }

// PerkSubmissionApproved is a member's submission approved into the
// coming_soon perk it names.
type PerkSubmissionApproved struct {
	PerkID string `json:"perkId"`
	Note   string `json:"note,omitempty"`
}

func (PerkSubmissionApproved) action() string { return "perk.submission_approved" }

// PerkSubmissionDeclined is a member's submission declined, with the reason
// the submitter is told.
type PerkSubmissionDeclined struct {
	Note string `json:"note"`
}

func (PerkSubmissionDeclined) action() string { return "perk.submission_declined" }

// catalog is every action above; a type added there is added here, which
// TestCatalog checks for shape and uniqueness.
var catalog = []Action{
	EmailSettingsChanged{},
	AdminGranted{},
	AdminRevoked{},
	SignInCodeIssued{},
	ChallengeCreated{},
	ChallengeChanged{},
	ChallengeDeleted{},
	ChallengeCoverChanged{},
	IdeaStatusChanged{},
	ContentHidden{},
	ContentShown{},
	AuthorRevealed{},
	ReportsDismissed{},
	SiteSettingsChanged{},
	PerkCreated{},
	PerkChanged{},
	PerkDeleted{},
	PerkLogoChanged{},
	PerkRequestDecided{},
	PerkRequestsExported{},
	IdeasExported{},
	PerkSubmissionApproved{},
	PerkSubmissionDeclined{},
}

// ActionNames are the names of the catalog, as events record them.
func ActionNames() []string {
	names := make([]string, 0, len(catalog))
	for _, a := range catalog {
		names = append(names, a.action())
	}

	return names
}
