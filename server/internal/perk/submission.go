package perk

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/idea"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity"
	"github.com/kl3inIT/tech-fast-track/server/internal/perk/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// A submission is decided once: approved into a coming_soon perk crediting
// its submitter, or declined with a reason, as ever-works reviews a client's
// item (apps/web/lib/types/item.ts:33-38, lib/utils/review-notes.ts:17-43).
const (
	minReasonRunes = 10
	// submissionsPerAccount bounds one account's submissions in limitWindow.
	submissionsPerAccount = 5
)

// Submission is a perk a signed-in member submitted.
type Submission struct {
	ID            uuid.UUID
	Name          string
	Offer         string
	Description   string
	Category      string
	TermsURL      string
	SubmitterNote string
	Status        string
	AdminNote     string
	// PerkID is the perk an approval made; nil before, or once it is deleted.
	PerkID    *uuid.UUID
	Submitter Requester
	CreatedAt time.Time
	DecidedAt *time.Time
}

// SubmissionDraft is what a member writes to submit a perk.
type SubmissionDraft struct {
	Name          string
	Offer         string
	Description   string
	Category      string
	TermsURL      string
	SubmitterNote string
}

func (d SubmissionDraft) normalize() (SubmissionDraft, error) {
	d = SubmissionDraft{
		Name: strings.TrimSpace(d.Name), Offer: strings.TrimSpace(d.Offer), Description: strings.TrimSpace(d.Description),
		Category: strings.TrimSpace(d.Category), TermsURL: strings.TrimSpace(d.TermsURL),
		SubmitterNote: strings.TrimSpace(d.SubmitterNote),
	}

	if d.Name == "" || !within(d.Name, maxNameRunes) || d.Offer == "" || !within(d.Offer, maxOfferRunes) ||
		!within(d.Description, maxDescRunes) || !within(d.Category, maxCategoryRunes) ||
		!within(d.SubmitterNote, maxNoteRunes) || !within(d.TermsURL, maxURLRunes) || !httpsURL.MatchString(d.TermsURL) ||
		linkKey(d.TermsURL) == "" {
		return SubmissionDraft{}, ErrSubmissionInvalid
	}

	for _, text := range []string{d.Name, d.Offer, d.Description, d.Category, d.SubmitterNote} {
		if err := idea.CheckContent(text); err != nil {
			return SubmissionDraft{}, err
		}
	}

	return d, nil
}

// SubmitPerk keeps a perk the signed-in caller submits, for an admin to
// decide. A link already offered, or waiting in another submission, is
// refused as ever-works refuses one (lib/repositories/client-item.repository.ts:95-99).
func (s *Service) SubmitPerk(ctx context.Context, d SubmissionDraft) (Submission, error) {
	caller, err := platform.RequireCaller(ctx)
	if err != nil {
		return Submission{}, err
	}

	d, err = d.normalize()
	if err != nil {
		return Submission{}, err
	}

	urls, err := s.queries.ListLiveURLs(ctx)
	if err != nil {
		return Submission{}, fmt.Errorf("reading the links: %w", err)
	}

	key := linkKey(d.TermsURL)

	if slices.ContainsFunc(urls, func(u string) bool { return linkKey(u) == key }) {
		return Submission{}, ErrSubmissionDuplicate
	}

	if err := s.submissionsByNetwork.TakeFor(ctx); err != nil {
		return Submission{}, err
	}

	if err := s.submissionsByAccount.Take(caller.AccountID.String()); err != nil {
		return Submission{}, err
	}

	id, err := s.queries.InsertSubmission(ctx, db.InsertSubmissionParams{
		AccountID: caller.AccountID, Name: d.Name, Offer: d.Offer, Description: d.Description, Category: d.Category,
		TermsUrl: d.TermsURL, SubmitterNote: d.SubmitterNote,
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return Submission{}, ErrSubmissionDuplicate
	}

	if err != nil {
		return Submission{}, fmt.Errorf("keeping the submission: %w", err)
	}

	s.logger.InfoContext(ctx, "perk submitted",
		slog.String("event", "perk.submission.created"),
		slog.String("submission_id", id.String()),
	)

	return s.submission(ctx, id, false)
}

// MySubmissions returns the signed-in caller's submissions, the latest first.
func (s *Service) MySubmissions(ctx context.Context) ([]Submission, error) {
	caller, err := platform.RequireCaller(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.ListSubmissionsOfAccount(ctx, caller.AccountID)
	if err != nil {
		return nil, fmt.Errorf("listing the submissions: %w", err)
	}

	return s.assembleSubmissions(ctx, rows, false)
}

// Submissions lists submissions for an admin, the pending first, then the
// latest; status "" lists every one.
func (s *Service) Submissions(ctx context.Context, status string) ([]Submission, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return nil, err
	}

	rows, err := s.queries.ListSubmissions(ctx, pgtype.Text{String: status, Valid: status != ""})
	if err != nil {
		return nil, fmt.Errorf("listing the submissions: %w", err)
	}

	return s.assembleSubmissions(ctx, rows, true)
}

// DecideSubmission approves or declines a pending submission, for an admin.
// An approval adds a coming_soon perk crediting the submitter in the same
// transaction, for the admin to finish and open; a decline needs a reason of
// minReasonRunes at least. The submitter is emailed after the commit.
func (s *Service) DecideSubmission(ctx context.Context, id uuid.UUID, status, note string) (Submission, error) {
	caller, err := platform.RequireAdmin(ctx)
	if err != nil {
		return Submission{}, err
	}

	note = strings.TrimSpace(note)
	if (status != RequestApproved && status != RequestDeclined) || !within(note, maxNoteRunes) {
		return Submission{}, ErrDecisionInvalid
	}

	if status == RequestDeclined && utf8.RuneCountInString(note) < minReasonRunes {
		return Submission{}, ErrDeclineReason
	}

	err = s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		return s.decideSubmission(ctx, q, tx, caller.AccountID, id, status, note)
	})
	if err != nil {
		return Submission{}, err
	}

	return s.submission(ctx, id, true)
}

func (s *Service) decideSubmission(
	ctx context.Context, q *db.Queries, tx pgx.Tx, admin, id uuid.UUID, status, note string,
) error {
	row, err := q.LockPendingSubmission(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSubmissionNotFound
	}

	if err != nil {
		return fmt.Errorf("reading the submission: %w", err)
	}

	if row.Status != RequestPending {
		return ErrSubmissionDecided
	}

	var perkID uuid.NullUUID

	if status == RequestApproved {
		created, err := q.InsertSubmittedPerk(ctx, db.InsertSubmittedPerkParams{
			Name: row.Name, Description: row.Description, Offer: row.Offer, Category: row.Category,
			TermsUrl: row.TermsUrl, SubmittedBy: uuid.NullUUID{UUID: row.AccountID, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("adding the perk: %w", err)
		}

		perkID = uuid.NullUUID{UUID: created, Valid: true}
	}

	if _, err := q.DecideSubmission(ctx, db.DecideSubmissionParams{
		ID: id, Status: status, AdminNote: note, PerkID: perkID, DecidedBy: uuid.NullUUID{UUID: admin, Valid: true},
	}); err != nil {
		return fmt.Errorf("deciding the submission: %w", err)
	}

	where := audit.Resource{Type: audit.ResourcePerkSubmission, ID: id.String(), Label: row.Name}

	var action audit.Action = audit.PerkSubmissionDeclined{Note: note}
	if perkID.Valid {
		action = audit.PerkSubmissionApproved{PerkID: perkID.UUID.String(), Note: note}
	}

	if err := s.trail.Record(ctx, tx, where, action); err != nil {
		return err
	}

	return platform.Publish(ctx, tx, s.events, SubmissionDecidedEvent{SubmissionID: id})
}

func (s *Service) submission(ctx context.Context, id uuid.UUID, withSubmitter bool) (Submission, error) {
	row, err := s.queries.GetSubmission(ctx, id)
	if err != nil {
		return Submission{}, fmt.Errorf("reading the submission: %w", err)
	}

	out, err := s.assembleSubmissions(ctx, []db.PerkSubmission{row}, withSubmitter)
	if err != nil {
		return Submission{}, err
	}

	return out[0], nil
}

// assembleSubmissions reads, for admins, who made each submission.
func (s *Service) assembleSubmissions(ctx context.Context, rows []db.PerkSubmission, withSubmitter bool) ([]Submission, error) {
	accounts := map[uuid.UUID]identity.Account{}

	if withSubmitter {
		ids := make([]uuid.UUID, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.AccountID)
		}

		var err error
		if accounts, err = s.accounts.Accounts(ctx, ids); err != nil {
			return nil, err
		}
	}

	out := make([]Submission, 0, len(rows))

	for _, r := range rows {
		sub := Submission{
			ID: r.ID, Name: r.Name, Offer: r.Offer, Description: r.Description, Category: r.Category,
			TermsURL: r.TermsUrl, SubmitterNote: r.SubmitterNote, Status: r.Status, AdminNote: r.AdminNote,
			Submitter: Requester{AccountID: r.AccountID}, CreatedAt: r.CreatedAt, DecidedAt: r.DecidedAt,
		}

		if r.PerkID.Valid {
			sub.PerkID = &r.PerkID.UUID
		}

		if a, ok := accounts[r.AccountID]; ok {
			sub.Submitter = Requester{AccountID: a.ID, Email: a.Email, Name: a.DisplayName, Team: a.Team}
		}

		out = append(out, sub)
	}

	return out, nil
}

// trackingParams only tell where a visitor came from, never which page.
var trackingParams = []string{"fbclid", "gclid", "msclkid", "mc_cid", "mc_eid", "igshid"}

// hostKey is the host without case or a leading www., with its port unless
// it is the scheme's default, which new URL() drops.
func hostKey(u *url.URL) string {
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if port := u.Port(); host != "" && port != "" && port != defaultPorts[u.Scheme] {
		host += ":" + port
	}

	return host
}

var defaultPorts = map[string]string{"http": "80", "https": "443"}

// linkKey reduces a link to what tells two links of one page apart, empty for
// no http(s) link: the scheme, the host's case and a leading www., trailing
// slashes, the fragment, tracking parameters and the order of the others do
// not count. From: ever-works apps/web/lib/utils/source-url.ts:25-53.
func linkKey(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}

	host := hostKey(u)
	if host == "" {
		return ""
	}

	type param struct{ k, v string }

	kept := []param{}

	for k, vs := range u.Query() {
		lower := strings.ToLower(k)
		if strings.HasPrefix(lower, "utm_") || slices.Contains(trackingParams, lower) {
			continue
		}

		for _, v := range vs {
			kept = append(kept, param{k, v})
		}
	}

	slices.SortStableFunc(kept, func(a, b param) int { return strings.Compare(a.k, b.k) })

	query := make([]string, 0, len(kept))
	for _, p := range kept {
		query = append(query, url.QueryEscape(p.k)+"="+url.QueryEscape(p.v))
	}

	key := host + strings.TrimRight(u.EscapedPath(), "/")
	if len(query) > 0 {
		key += "?" + strings.Join(query, "&")
	}

	return key
}
