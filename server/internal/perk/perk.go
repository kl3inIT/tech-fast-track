// Package perk keeps the perks admins offer to try an idea (credits, tools,
// sample data, advice hours) and the requests signed-in people make for them.
// An admin approves or declines each request once, with an optional note, and
// the requester is emailed the decision, as second-bite tells a seller's
// owner (server/internal/seller/admin.go:226-249, status_email.go:30-100).
package perk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/idea"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity"
	"github.com/kl3inIT/tech-fast-track/server/internal/notification"
	"github.com/kl3inIT/tech-fast-track/server/internal/perk/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// httpsURL is a terms address, https as the source keeps every address.
var httpsURL = regexp.MustCompile(`^https://\S+$`)

// MaxLogoBytes bounds a logo image.
const MaxLogoBytes = 1 << 20

// The statuses of a perk.
const (
	StatusActive     = "active"
	StatusComingSoon = "coming_soon"
	StatusArchived   = "archived"
)

// The statuses of a request.
const (
	RequestPending  = "pending"
	RequestApproved = "approved"
	RequestDeclined = "declined"
)

// The kinds of a request.
const (
	RequestKindRequest     = "request"
	RequestKindPreregister = "preregister"
)

const (
	maxNameRunes     = 120
	maxDescRunes     = 500
	maxOfferRunes    = 120
	maxCategoryRunes = 60
	maxSteps         = 10
	maxStepRunes     = 300
	maxPurposeRunes  = 1000
	maxNoteRunes     = 500
	maxAboutRunes    = 4000
	maxTermsRunes    = 4000
	maxURLRunes      = 2048
	limitWindow      = time.Hour
	// requestsPerAccount bounds one account's requests in limitWindow.
	requestsPerAccount = 10
)

// Perk is one perk as people read it.
type Perk struct {
	ID          uuid.UUID
	Name        string
	Description string
	Offer       string
	Category    string
	Steps       []string
	Featured    bool
	Status      string
	Preregister bool
	SortOrder   int
	About       string
	Terms       string
	TermsURL    string
	// Questions are what a request answers, loaded by the owner; none asks
	// only the idea and the purpose.
	Questions []Question
	CreatedAt time.Time
	// LogoUpdatedAt versions the logo's URL; nil without a logo.
	LogoUpdatedAt *time.Time
	// PendingRequests counts the requests waiting for an admin.
	PendingRequests int
	// SubmittedBy is the member whose submission became the perk; nil for one
	// an admin added. SubmittedByName is their display name, empty without one.
	SubmittedBy     *uuid.UUID
	SubmittedByName string
}

// Input is what an admin writes of a perk.
type Input struct {
	Name        string
	Description string
	Offer       string
	Category    string
	Steps       []string
	Featured    bool
	Status      string
	Preregister bool
	SortOrder   int
	// About, Terms and TermsURL left nil keep their values on a change.
	About    *string
	Terms    *string
	TermsURL *string
}

// Summary is what a request shows of its perk.
type Summary struct {
	ID            uuid.UUID
	Name          string
	Offer         string
	Category      string
	LogoUpdatedAt *time.Time
	Questions     []Question
}

// IdeaSummary is what a request shows of the idea it is for.
type IdeaSummary struct {
	ID    uuid.UUID
	Title string
}

// Requester is who made a request, as admins read it.
type Requester struct {
	AccountID uuid.UUID
	Email     string
	Name      string
	Team      string
}

// Request is one request for a perk.
type Request struct {
	ID        uuid.UUID
	Perk      Summary
	Requester Requester
	Idea      *IdeaSummary
	Purpose   string
	Kind      string
	Status    string
	AdminNote string
	CreatedAt time.Time
	DecidedAt *time.Time
	// Answers are kept by question id; nil for a perk without questions.
	Answers map[string]string
}

// Answer is one answer of a request, under its question.
type Answer struct {
	QuestionID string
	Label      string
	Type       string
	Answer     string
}

// AnswersByQuestion are r's answers in its perk's questions' order, the
// questions answered only.
func (r Request) AnswersByQuestion() []Answer {
	out := []Answer{}

	for _, q := range r.Perk.Questions {
		if a, ok := r.Answers[q.ID]; ok {
			out = append(out, Answer{QuestionID: q.ID, Label: q.Label, Type: q.Type, Answer: a})
		}
	}

	return out
}

// Service is the module's published API.
type Service struct {
	pool      *pgxpool.Pool
	queries   *db.Queries
	ideas     *idea.Service
	accounts  *identity.Service
	mail      *notification.Service
	events    *platform.Events
	trail     *audit.Service
	logger    *slog.Logger
	byNetwork *platform.Limiter
	byAccount *platform.Limiter

	submissionsByNetwork *platform.Limiter
	submissionsByAccount *platform.Limiter
}

// NewService assembles the module.
func NewService(
	pool *pgxpool.Pool, ideas *idea.Service, accounts *identity.Service, mail *notification.Service,
	events *platform.Events, trail *audit.Service, limits platform.Limits, logger *slog.Logger,
) *Service {
	return &Service{
		pool: pool, queries: db.New(pool), ideas: ideas, accounts: accounts, mail: mail, events: events,
		trail: trail, logger: logger,
		byNetwork: platform.NewLimiter(limits.PerkRequestsPerHour, limitWindow),
		byAccount: platform.NewLimiter(requestsPerAccount, limitWindow),

		submissionsByNetwork: platform.NewLimiter(limits.PerkSubmissionsPerHour, limitWindow),
		submissionsByAccount: platform.NewLimiter(submissionsPerAccount, limitWindow),
	}
}

// List returns the active and coming-soon perks, the featured one first and
// active ones before coming-soon ones.
func (s *Service) List(ctx context.Context) ([]Perk, error) {
	return s.list(ctx, true)
}

// ListAll returns every perk, archived ones included, for an admin.
func (s *Service) ListAll(ctx context.Context) ([]Perk, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return nil, err
	}

	return s.list(ctx, false)
}

func (s *Service) list(ctx context.Context, publicOnly bool) ([]Perk, error) {
	rows, err := s.queries.ListPerks(ctx, publicOnly)
	if err != nil {
		return nil, fmt.Errorf("listing the perks: %w", err)
	}

	out := make([]Perk, 0, len(rows))
	for _, r := range rows {
		p, err := perkOf(db.GetPerkRow(r))
		if err != nil {
			return nil, err
		}

		out = append(out, p)
	}

	if err := s.nameSubmitters(ctx, out); err != nil {
		return nil, err
	}

	return out, nil
}

// nameSubmitters credits each submitted perk to its submitter's display name,
// never their email, as a published post names its author (Quackback
// apps/web/src/components/shared/compact-post-card.tsx:87-91 @ab5db47).
func (s *Service) nameSubmitters(ctx context.Context, perks []Perk) error {
	ids := []uuid.UUID{}

	for _, p := range perks {
		if p.SubmittedBy != nil {
			ids = append(ids, *p.SubmittedBy)
		}
	}

	if len(ids) == 0 {
		return nil
	}

	accounts, err := s.accounts.Accounts(ctx, ids)
	if err != nil {
		return err
	}

	for i, p := range perks {
		if p.SubmittedBy != nil {
			perks[i].SubmittedByName = accounts[*p.SubmittedBy].DisplayName
		}
	}

	return nil
}

func nullable(id uuid.NullUUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}

	return &id.UUID
}

// Categories are the categories of perks, in the order they first appear.
func Categories(perks []Perk) []string {
	out := []string{}

	for _, p := range perks {
		if p.Category != "" && !slices.Contains(out, p.Category) {
			out = append(out, p.Category)
		}
	}

	return out
}

func perkOf(r db.GetPerkRow) (Perk, error) {
	questions, err := questionsOf(r.Questions)
	if err != nil {
		return Perk{}, err
	}

	return Perk{
		ID: r.ID, Name: r.Name, Description: r.Description, Offer: r.Offer, Category: r.Category, Steps: r.Steps,
		Featured: r.Featured, Status: r.Status, Preregister: r.Preregister, SortOrder: int(r.SortOrder),
		About: r.About, Terms: r.Terms, TermsURL: r.TermsUrl, Questions: questions,
		CreatedAt: r.CreatedAt, LogoUpdatedAt: r.LogoUpdatedAt, PendingRequests: int(r.PendingRequests),
		SubmittedBy: nullable(r.SubmittedBy),
	}, nil
}

// Get returns an active or coming-soon perk, as its page shows it.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Perk, error) {
	p, err := s.byID(ctx, id)
	if err != nil {
		return Perk{}, err
	}

	if p.Status != StatusActive && p.Status != StatusComingSoon {
		return Perk{}, ErrPerkNotFound
	}

	return p, nil
}

func (s *Service) byID(ctx context.Context, id uuid.UUID) (Perk, error) {
	row, err := s.queries.GetPerk(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Perk{}, ErrPerkNotFound
	}

	if err != nil {
		return Perk{}, fmt.Errorf("reading the perk: %w", err)
	}

	p, err := perkOf(row)
	if err != nil {
		return Perk{}, err
	}

	one := []Perk{p}
	if err := s.nameSubmitters(ctx, one); err != nil {
		return Perk{}, err
	}

	return one[0], nil
}

// Logo returns a perk's logo and its type.
func (s *Service) Logo(ctx context.Context, id uuid.UUID) (string, []byte, error) {
	row, err := s.queries.GetLogo(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, ErrPerkNotFound
	}

	if err != nil {
		return "", nil, fmt.Errorf("reading the logo: %w", err)
	}

	return row.ContentType, row.Data, nil
}

// Create adds a perk, for an admin. A featured perk takes the place of the
// one featured before.
func (s *Service) Create(ctx context.Context, in Input) (Perk, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Perk{}, err
	}

	p, err := in.normalize()
	if err != nil {
		return Perk{}, err
	}

	var id uuid.UUID

	err = s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		if p.Featured {
			if err := unfeatureOthers(ctx, q, uuid.Nil); err != nil {
				return err
			}
		}

		id, err = q.InsertPerk(ctx, p)
		if err != nil {
			return fmt.Errorf("adding the perk: %w", err)
		}

		return s.trail.Record(ctx, tx, resource(id, p.Name), audit.PerkCreated{Featured: p.Featured})
	})
	if err != nil {
		return Perk{}, err
	}

	return s.byID(ctx, id)
}

// Update changes a perk, for an admin; any non-active status unfeatures it.
func (s *Service) Update(ctx context.Context, id uuid.UUID, in Input) (Perk, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Perk{}, err
	}

	p, err := in.normalize()
	if err != nil {
		return Perk{}, err
	}

	err = s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		if p.Featured {
			if err := unfeatureOthers(ctx, q, id); err != nil {
				return err
			}
		}

		n, err := q.UpdatePerk(ctx, db.UpdatePerkParams{
			ID: id, Name: p.Name, Description: p.Description, Offer: p.Offer, Category: p.Category, Steps: p.Steps,
			Featured: p.Featured, Status: p.Status, Preregister: p.Preregister, SortOrder: p.SortOrder,
			About: given(in.About, p.About), Terms: given(in.Terms, p.Terms), TermsUrl: given(in.TermsURL, p.TermsUrl),
		})
		if err != nil {
			return fmt.Errorf("changing the perk: %w", err)
		}

		if n == 0 {
			return ErrPerkNotFound
		}

		return s.trail.Record(ctx, tx, resource(id, p.Name), audit.PerkChanged{Status: p.Status, Featured: p.Featured})
	})
	if err != nil {
		return Perk{}, err
	}

	return s.byID(ctx, id)
}

// Delete removes a perk no one has requested, for an admin; one with
// requests is archived instead.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return err
	}

	return s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		name, err := q.LockPerkForDelete(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPerkNotFound
		}

		if err != nil {
			return fmt.Errorf("reading the perk: %w", err)
		}

		n, err := q.DeletePerk(ctx, id)
		if err != nil {
			return fmt.Errorf("deleting the perk: %w", err)
		}

		if n == 0 {
			return ErrHasRequests
		}

		return s.trail.Record(ctx, tx, resource(id, name), audit.PerkDeleted{})
	})
}

// LockFeatured takes the featured lock for tx, held until it ends.
func LockFeatured(ctx context.Context, tx pgx.Tx) error {
	if err := db.New(tx).LockFeatured(ctx); err != nil {
		return fmt.Errorf("locking the featured perk: %w", err)
	}

	return nil
}

// UnfeatureOthers takes the featured lock for tx and unfeatures every perk but
// id (uuid.Nil unfeatures all).
func UnfeatureOthers(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	return unfeatureOthers(ctx, db.New(tx), id)
}

// unfeatureOthers unfeatures every perk but id, one featuring at a time.
func unfeatureOthers(ctx context.Context, q *db.Queries, id uuid.UUID) error {
	if err := q.LockFeatured(ctx); err != nil {
		return fmt.Errorf("locking the featured perk: %w", err)
	}

	if err := q.UnfeatureOthers(ctx, id); err != nil {
		return fmt.Errorf("unfeaturing: %w", err)
	}

	return nil
}

// SetLogo replaces a perk's logo, for an admin: a JPEG, PNG or WebP image of
// at most MaxLogoBytes. SVG is refused, as it can carry script.
func (s *Service) SetLogo(ctx context.Context, id uuid.UUID, data []byte) (Perk, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Perk{}, err
	}

	if len(data) == 0 || len(data) > MaxLogoBytes {
		return Perk{}, ErrLogoInvalid
	}

	// The type is sniffed from the bytes, never taken from the request.
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return Perk{}, ErrLogoInvalid
	}

	err := s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		n, err := q.UpsertLogo(ctx, db.UpsertLogoParams{PerkID: id, ContentType: contentType, Data: data})
		if err != nil {
			return fmt.Errorf("keeping the logo: %w", err)
		}

		if n == 0 {
			return ErrPerkNotFound
		}

		return s.trail.Record(ctx, tx, resource(id, ""), audit.PerkLogoChanged{ContentType: contentType, Bytes: len(data)})
	})
	if err != nil {
		return Perk{}, err
	}

	return s.byID(ctx, id)
}

// Draft is what a signed-in person writes to request a perk.
type Draft struct {
	// IdeaID is the visible idea the perk is for, any idea; nil for none.
	IdeaID  *uuid.UUID
	Purpose string
	// Answers are the answers to the perk's questions, by question id.
	Answers map[string]string
}

// RequestPerk asks for an active perk for the signed-in caller. An account
// has one pending request per perk at most; once one is approved the perk is
// granted and is not requested again, while a declined one may be.
func (s *Service) RequestPerk(ctx context.Context, perkID uuid.UUID, d Draft) (Request, error) {
	caller, err := platform.RequireCaller(ctx)
	if err != nil {
		return Request{}, err
	}

	d.Purpose = strings.TrimSpace(d.Purpose)
	if err := s.checkDraft(ctx, d); err != nil {
		return Request{}, err
	}

	var ideaID uuid.NullUUID
	if d.IdeaID != nil {
		ideaID = uuid.NullUUID{UUID: *d.IdeaID, Valid: true}
	}

	var id uuid.UUID

	err = s.inTx(ctx, func(q *db.Queries, _ pgx.Tx) error {
		id, err = s.keepRequest(ctx, q, perkID, caller.AccountID, ideaID, d)

		return err
	})
	if err != nil {
		return Request{}, err
	}

	s.logger.InfoContext(ctx, "perk requested",
		slog.String("event", "perk.request.created"),
		slog.String("perk_id", perkID.String()),
		slog.String("request_id", id.String()),
	)

	row, err := s.queries.GetRequest(ctx, id)
	if err != nil {
		return Request{}, fmt.Errorf("reading the request: %w", err)
	}

	out, err := s.assemble(ctx, []db.PerkRequest{row}, false)
	if err != nil {
		return Request{}, err
	}

	return out[0], nil
}

// keepRequest inserts the request in q's transaction while the perk accepts
// requests (active, or coming_soon with preregister); an account with the perk
// approved is refused.
func (s *Service) keepRequest(
	ctx context.Context, q *db.Queries, perkID, account uuid.UUID, ideaID uuid.NullUUID, d Draft,
) (uuid.UUID, error) {
	p, err := q.LockPerk(ctx, perkID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrPerkNotFound
	}

	if err != nil {
		return uuid.Nil, fmt.Errorf("reading the perk: %w", err)
	}

	kind, err := kindFor(p.Status, p.Preregister)
	if err != nil {
		return uuid.Nil, err
	}

	answers, err := answersOf(p.Questions, d.Answers)
	if err != nil {
		return uuid.Nil, err
	}

	if err := s.byNetwork.TakeFor(ctx); err != nil {
		return uuid.Nil, err
	}

	if err := s.byAccount.Take(account.String()); err != nil {
		return uuid.Nil, err
	}

	id, err := q.InsertRequest(ctx, db.InsertRequestParams{
		PerkID: perkID, AccountID: account, IdeaID: ideaID, Purpose: d.Purpose, Kind: kind, Answers: answers,
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return uuid.Nil, ErrAlreadyPending
	}

	if err != nil {
		return uuid.Nil, fmt.Errorf("keeping the request: %w", err)
	}

	// Read after the insert, which waits for a decision being kept on the
	// pending request, so an approval committed meanwhile is seen here.
	approved, err := q.HasApprovedRequest(ctx, db.HasApprovedRequestParams{PerkID: perkID, AccountID: account})
	if err != nil {
		return uuid.Nil, fmt.Errorf("reading the requests: %w", err)
	}

	if approved {
		return uuid.Nil, ErrAlreadyApproved
	}

	return id, nil
}

// kindFor is the kind of a request a perk takes: a request while active, a
// pre-registration while coming soon with preregister, none otherwise.
func kindFor(status string, preregister bool) (string, error) {
	switch {
	case status == StatusActive:
		return RequestKindRequest, nil
	case status == StatusComingSoon && preregister:
		return RequestKindPreregister, nil
	default:
		return "", ErrPerkNotFound
	}
}

// answersOf checks the answers against the perk's questions and encodes them
// as perk_requests.answers keeps them; nil for a perk without questions.
func answersOf(rawQuestions []byte, given map[string]string) ([]byte, error) {
	questions, err := questionsOf(rawQuestions)
	if err != nil {
		return nil, err
	}

	if len(questions) == 0 {
		if len(given) > 0 {
			return nil, ErrAnswersInvalid
		}

		return nil, nil
	}

	kept, err := checkAnswers(questions, given)
	if err != nil {
		return nil, err
	}

	out, err := json.Marshal(kept)
	if err != nil {
		return nil, fmt.Errorf("encoding the answers: %w", err)
	}

	return out, nil
}

// checkDraft tells whether d may be sent: its purpose passes the filter and
// the idea, when named, is visible.
func (s *Service) checkDraft(ctx context.Context, d Draft) error {
	if d.Purpose == "" || utf8.RuneCountInString(d.Purpose) > maxPurposeRunes {
		return ErrRequestInvalid
	}

	if err := idea.CheckContent(d.Purpose); err != nil {
		return err
	}

	if d.IdeaID == nil {
		return nil
	}

	i, err := s.ideas.Get(ctx, *d.IdeaID)
	if err != nil {
		return err
	}

	// An admin reads hidden ideas too; a request names a visible one.
	if i.Hidden {
		return idea.ErrIdeaNotFound
	}

	return nil
}

// Mine returns the signed-in caller's requests, the latest first.
func (s *Service) Mine(ctx context.Context) ([]Request, error) {
	caller, err := platform.RequireCaller(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.ListRequestsOfAccount(ctx, caller.AccountID)
	if err != nil {
		return nil, fmt.Errorf("listing the requests: %w", err)
	}

	return s.assemble(ctx, rows, false)
}

// RequestFilter is what admins list requests by.
type RequestFilter struct {
	Status string
	Kind   string
	PerkID *uuid.UUID
}

// Requests lists requests for an admin, the pending first, then the latest.
func (s *Service) Requests(ctx context.Context, f RequestFilter) ([]Request, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return nil, err
	}

	p := db.ListRequestsParams{}
	if f.Status != "" {
		p.Status = pgtype.Text{String: f.Status, Valid: true}
	}

	if f.Kind != "" {
		p.Kind = pgtype.Text{String: f.Kind, Valid: true}
	}

	if f.PerkID != nil {
		p.PerkID = uuid.NullUUID{UUID: *f.PerkID, Valid: true}
	}

	rows, err := s.queries.ListRequests(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("listing the requests: %w", err)
	}

	return s.assemble(ctx, rows, true)
}

// Decide approves or declines a pending request, for an admin, with a note
// for the requester, who is emailed after the commit.
func (s *Service) Decide(ctx context.Context, id uuid.UUID, status, note string) (Request, error) {
	caller, err := platform.RequireAdmin(ctx)
	if err != nil {
		return Request{}, err
	}

	note = strings.TrimSpace(note)
	if (status != RequestApproved && status != RequestDeclined) || utf8.RuneCountInString(note) > maxNoteRunes {
		return Request{}, ErrDecisionInvalid
	}

	err = s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		return s.decide(ctx, q, tx, caller.AccountID, id, status, note)
	})
	if err != nil {
		return Request{}, err
	}

	row, err := s.queries.GetRequest(ctx, id)
	if err != nil {
		return Request{}, fmt.Errorf("reading the request: %w", err)
	}

	out, err := s.assemble(ctx, []db.PerkRequest{row}, true)
	if err != nil {
		return Request{}, err
	}

	return out[0], nil
}

// decide keeps the decision in tx with its audit event and the event that
// emails the requester.
func (s *Service) decide(ctx context.Context, q *db.Queries, tx pgx.Tx, admin, id uuid.UUID, status, note string) error {
	row, err := q.GetRequest(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRequestNotFound
	}

	if err != nil {
		return fmt.Errorf("reading the request: %w", err)
	}

	n, err := q.DecideRequest(ctx, db.DecideRequestParams{
		ID: id, Status: status, AdminNote: note, DecidedBy: uuid.NullUUID{UUID: admin, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("deciding the request: %w", err)
	}

	if n == 0 {
		return ErrAlreadyDecided
	}

	p, err := q.GetPerk(ctx, row.PerkID)
	if err != nil {
		return fmt.Errorf("reading the perk: %w", err)
	}

	if err := s.trail.Record(ctx, tx,
		audit.Resource{Type: audit.ResourcePerkRequest, ID: id.String(), Label: p.Name},
		audit.PerkRequestDecided{Status: status, Note: note}); err != nil {
		return err
	}

	return platform.Publish(ctx, tx, s.events, RequestDecidedEvent{RequestID: id})
}

// assemble reads what requests show beside their own columns: their perks,
// their ideas while visible and, for admins, who made them.
func (s *Service) assemble(ctx context.Context, rows []db.PerkRequest, withRequester bool) ([]Request, error) {
	perkIDs := make([]uuid.UUID, 0, len(rows))
	ideaIDs := []uuid.UUID{}
	accountIDs := []uuid.UUID{}

	for _, r := range rows {
		perkIDs = append(perkIDs, r.PerkID)

		if r.IdeaID.Valid {
			ideaIDs = append(ideaIDs, r.IdeaID.UUID)
		}

		accountIDs = append(accountIDs, r.AccountID)
	}

	byID, err := s.summaries(ctx, perkIDs)
	if err != nil {
		return nil, err
	}

	ideas, err := s.ideas.Targets(ctx, ideaIDs, nil)
	if err != nil {
		return nil, err
	}

	accounts := map[uuid.UUID]identity.Account{}
	if withRequester {
		if accounts, err = s.accounts.Accounts(ctx, accountIDs); err != nil {
			return nil, err
		}
	}

	out := make([]Request, 0, len(rows))

	for _, r := range rows {
		req := Request{
			ID: r.ID, Perk: byID[r.PerkID], Requester: Requester{AccountID: r.AccountID}, Purpose: r.Purpose,
			Kind: r.Kind, Status: r.Status, AdminNote: r.AdminNote, CreatedAt: r.CreatedAt, DecidedAt: r.DecidedAt,
		}

		if req.Answers, err = answersRead(r.Answers); err != nil {
			return nil, err
		}

		if i, ok := ideas[r.IdeaID.UUID]; ok && r.IdeaID.Valid && !i.Hidden {
			req.Idea = &IdeaSummary{ID: i.ID, Title: i.Text}
		}

		if a, ok := accounts[r.AccountID]; ok {
			req.Requester = Requester{AccountID: a.ID, Email: a.Email, Name: a.DisplayName, Team: a.Team}
		}

		out = append(out, req)
	}

	return out, nil
}

// answersRead reads perk_requests.answers; nil stays nil.
func answersRead(raw []byte) (map[string]string, error) {
	if raw == nil {
		return nil, nil
	}

	var out map[string]string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("reading the answers: %w", err)
	}

	return out, nil
}

// summaries are the perks of ids as their requests show them.
func (s *Service) summaries(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Summary, error) {
	perks, err := s.queries.GetPerksByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reading the perks: %w", err)
	}

	byID := make(map[uuid.UUID]Summary, len(perks))

	for _, p := range perks {
		questions, err := questionsOf(p.Questions)
		if err != nil {
			return nil, err
		}

		byID[p.ID] = Summary{
			ID: p.ID, Name: p.Name, Offer: p.Offer, Category: p.Category, LogoUpdatedAt: p.LogoUpdatedAt,
			Questions: questions,
		}
	}

	return byID, nil
}

func (s *Service) inTx(ctx context.Context, fn func(*db.Queries, pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(s.queries.WithTx(tx), tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing: %w", err)
	}

	return nil
}

func resource(id uuid.UUID, name string) audit.Resource {
	return audit.Resource{Type: audit.ResourcePerk, ID: id.String(), Label: name}
}

func (in Input) normalize() (db.InsertPerkParams, error) {
	p := db.InsertPerkParams{
		Name: strings.TrimSpace(in.Name), Description: strings.TrimSpace(in.Description),
		Offer: strings.TrimSpace(in.Offer), Category: strings.TrimSpace(in.Category),
		Featured: in.Featured, Status: in.Status, Preregister: in.Preregister,
		SortOrder: int32(in.SortOrder), //nolint:gosec // bounded by the API
		About:     trimmed(in.About), Terms: trimmed(in.Terms), TermsUrl: trimmed(in.TermsURL),
	}

	if p.Status == "" {
		p.Status = StatusActive
	}

	if p.Status != StatusActive {
		p.Featured = false
	}

	steps, err := normalizeSteps(in.Steps)
	if err != nil {
		return db.InsertPerkParams{}, err
	}

	p.Steps = steps

	if p.Name == "" || !within(p.Name, maxNameRunes) || !within(p.Description, maxDescRunes) ||
		!within(p.Offer, maxOfferRunes) || !within(p.Category, maxCategoryRunes) ||
		(p.Status != StatusActive && p.Status != StatusComingSoon && p.Status != StatusArchived) {
		return db.InsertPerkParams{}, ErrInvalid
	}

	if !pageValid(p) {
		return db.InsertPerkParams{}, ErrAboutInvalid
	}

	return p, nil
}

func trimmed(s *string) string {
	if s == nil {
		return ""
	}

	return strings.TrimSpace(*s)
}

// given is the normalized value when the caller sent one, none otherwise.
func given(sent *string, normalized string) pgtype.Text {
	return pgtype.Text{String: normalized, Valid: sent != nil}
}

// pageValid tells whether the perk's page fits: about and terms within their
// lengths, the terms address https.
func pageValid(p db.InsertPerkParams) bool {
	return within(p.About, maxAboutRunes) && within(p.Terms, maxTermsRunes) && within(p.TermsUrl, maxURLRunes) &&
		(p.TermsUrl == "" || httpsURL.MatchString(p.TermsUrl))
}

// normalizeSteps trims the steps and drops the empty ones.
func normalizeSteps(in []string) ([]string, error) {
	out := []string{}

	for _, step := range in {
		if step = strings.TrimSpace(step); step != "" {
			if !within(step, maxStepRunes) {
				return nil, ErrInvalid
			}

			out = append(out, step)
		}
	}

	if len(out) > maxSteps {
		return nil, ErrInvalid
	}

	return out, nil
}

func within(s string, runes int) bool {
	return utf8.RuneCountInString(s) <= runes
}
