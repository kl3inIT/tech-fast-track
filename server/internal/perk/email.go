package perk

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/notification"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// RequestDecidedEvent tells that an admin approved or declined a request.
// It carries the identifier only.
type RequestDecidedEvent struct {
	RequestID uuid.UUID `json:"requestId"`
}

// EventKey names the event where it is stored, delivered and logged.
func (RequestDecidedEvent) EventKey() string { return "perk.request_decided" }

// RegisterListeners makes the module follow its own events.
func RegisterListeners(events *platform.Events, s *Service) {
	platform.Listen(events, "perk.tell_requester", s.tellRequester)
	platform.Listen(events, "perk.tell_submitter", s.tellSubmitter)
}

// SubmissionDecidedEvent tells that an admin approved or declined a member's
// submission. It carries the identifier only.
type SubmissionDecidedEvent struct {
	SubmissionID uuid.UUID `json:"submissionId"`
}

// EventKey names the event where it is stored, delivered and logged.
func (SubmissionDecidedEvent) EventKey() string { return "perk.submission_decided" }

// tellSubmitter emails the submitter the decision and the admin's note, as
// ever-works emails the decision and its review notes
// (app/api/admin/items/[id]/review/route.ts:229-252), through the outbox as
// tellRequester does.
func (s *Service) tellSubmitter(ctx context.Context, e SubmissionDecidedEvent) error {
	r, err := s.queries.GetSubmission(ctx, e.SubmissionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("reading the submission: %w", err)
	}

	if r.Status == RequestPending {
		return nil
	}

	accounts, err := s.accounts.Accounts(ctx, []uuid.UUID{r.AccountID})
	if err != nil {
		return err
	}

	account, ok := accounts[r.AccountID]
	if !ok || account.Email == "" {
		return nil
	}

	err = s.mail.SendEmail(ctx, submissionEmail(account.Email, r.Name, r.Status, r.AdminNote))
	if errors.Is(err, notification.ErrEmailNotConfigured) {
		s.logger.WarnContext(ctx, "submitter not told: email not configured",
			slog.String("event", "perk.submitter.not_told"),
			slog.String("submission_id", e.SubmissionID.String()),
			slog.String("error_code", notification.ErrEmailNotConfigured.Code),
		)

		return nil
	}

	return err
}

// submissionEmail is written in Vietnamese, the product's only language.
func submissionEmail(to, name, status, note string) notification.Email {
	name = oneLine(name)

	subject := "Đề xuất perk " + name + " đã được duyệt"
	body := "Đề xuất perk " + name + " của bạn đã được duyệt. Perk sẽ hiện ở trang Perk, mục Sắp có, " +
		"và ghi tên bạn là người đề xuất."

	if status == RequestDeclined {
		subject = "Đề xuất perk " + name + " chưa được duyệt"
		body = "Đề xuất perk " + name + " của bạn chưa được duyệt lần này."
	}

	const more = "Bạn xem lại ở trang Perk, mục Đề xuất của tôi."

	text := body + "\n"
	htmlBody := "<p>" + html.EscapeString(body) + "</p>"

	if note != "" {
		label := "Ghi chú của quản trị viên:"
		if status == RequestDeclined {
			label = "Lý do:"
		}

		text += "\n" + label + "\n" + note + "\n"
		htmlBody += "<p>" + html.EscapeString(label) + "</p>" +
			`<blockquote style="white-space:pre-line">` + html.EscapeString(note) + "</blockquote>"
	}

	text += "\n" + more + "\n"
	htmlBody += "<p>" + html.EscapeString(more) + "</p>"

	return notification.Email{Kind: "perk-submission-" + status, To: to, Subject: subject, Text: text, HTML: htmlBody}
}

// tellRequester emails the requester the decision, with the admin's note, as
// second-bite's tellOwner does (server/internal/seller/status_email.go:30-100).
// When no email provider is chosen, it gives up rather than retry for hours;
// a provider's failure is logged and retried, never undoing the decision.
func (s *Service) tellRequester(ctx context.Context, e RequestDecidedEvent) error {
	r, err := s.queries.GetRequest(ctx, e.RequestID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("reading the request: %w", err)
	}

	if r.Status == RequestPending {
		return nil
	}

	accounts, err := s.accounts.Accounts(ctx, []uuid.UUID{r.AccountID})
	if err != nil {
		return err
	}

	account, ok := accounts[r.AccountID]
	if !ok || account.Email == "" {
		return nil
	}

	p, err := s.queries.GetPerk(ctx, r.PerkID)
	if err != nil {
		return fmt.Errorf("reading the perk: %w", err)
	}

	err = s.mail.SendEmail(ctx, decisionEmail(account.Email, p.Name, r.Status, r.AdminNote))
	if errors.Is(err, notification.ErrEmailNotConfigured) {
		s.logger.WarnContext(ctx, "requester not told: email not configured",
			slog.String("event", "perk.requester.not_told"),
			slog.String("request_id", e.RequestID.String()),
			slog.String("error_code", notification.ErrEmailNotConfigured.Code),
		)

		return nil
	}

	return err
}

// decisionEmail is written in Vietnamese, the product's only language.
func decisionEmail(to, perkName, status, note string) notification.Email {
	perkName = oneLine(perkName)

	subject := "Yêu cầu perk " + perkName + " đã được duyệt"
	body := "Yêu cầu perk " + perkName + " của bạn đã được duyệt."

	if status == RequestDeclined {
		subject = "Yêu cầu perk " + perkName + " chưa được duyệt"
		body = "Yêu cầu perk " + perkName + " của bạn chưa được duyệt lần này."
	}

	const more = "Bạn xem lại ở trang Perk, mục Yêu cầu của tôi."

	text := body + "\n"
	htmlBody := "<p>" + html.EscapeString(body) + "</p>"

	if note != "" {
		text += "\nGhi chú của quản trị viên:\n" + note + "\n"
		htmlBody += "<p>Ghi chú của quản trị viên:</p>" +
			`<blockquote style="white-space:pre-line">` + html.EscapeString(note) + "</blockquote>"
	}

	text += "\n" + more + "\n"
	htmlBody += "<p>" + html.EscapeString(more) + "</p>"

	return notification.Email{Kind: "perk-request-" + status, To: to, Subject: subject, Text: text, HTML: htmlBody}
}

// oneLine keeps a name to one line of printable text, for a subject.
func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}

		return r
	}, s)), " ")
}
