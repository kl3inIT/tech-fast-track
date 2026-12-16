package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type perkSubmissionResp struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Status        string  `json:"status"`
	AdminNote     string  `json:"adminNote"`
	SubmitterNote string  `json:"submitterNote"`
	PerkID        *string `json:"perkId"`
	Submitter     *struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	} `json:"submitter"`
}

type perkSubmissionsResp struct {
	Items []perkSubmissionResp `json:"items"`
}

const (
	keyOffer    = "offer"
	keyTermsURL = "termsUrl"
	keyNote     = "note"
	codeDecided = "PERK_SUBMISSION_DECIDED"
	stPending   = "pending"
	stDeclined  = "declined"
)

func submitPerk(t *testing.T, svc service, member http.Header, body map[string]any) response {
	t.Helper()

	return send(t, http.MethodPost, svc.api+"/perks/submissions", member, body)
}

func submission(name, link string) map[string]any {
	return map[string]any{keyName: name, keyOffer: "Miễn phí 3 tháng", keyTermsURL: link}
}

func decideSubmission(t *testing.T, svc service, admin http.Header, id, status, note string) response {
	t.Helper()

	return send(t, http.MethodPut, svc.api+"/admin/perk-submissions/"+id+"/decision", admin,
		map[string]string{keyStatus: status, keyNote: note})
}

// checkPerkSubmissions: signed-in members submit perks through the filter, a
// link once; admins approve one into a coming_soon perk crediting its
// submitter, or decline it with a reason, once, audited; the submitter is
// emailed and reads the outcome under "Đề xuất của tôi".
func checkPerkSubmissions(t *testing.T, svc service) {
	t.Helper()

	const memberEmail = "perk.submitter@example.com"

	admin := newAdmin(t, svc, "perk.submissions.admin@example.com")
	auth := signIn(t, svc, memberEmail)
	member := bearer(auth.Token)
	tok := token()

	send(t, http.MethodPut, svc.api+"/accounts/me", member, profileBody("Ngô Minh Châu", "")).decode(t, http.StatusOK, &struct{}{})

	link := "https://example.com/uu-dai/" + tok
	body := submission("Dịch vụ thử "+tok, link)
	body["description"] = "Lưu trữ đám mây cho nhóm nhỏ"
	body["submitterNote"] = "Mình thấy ở trang của hãng"

	if p := submitPerk(t, svc, nil, body).problem(t, http.StatusUnauthorized); p.Code != codeAuthenticationRequired {
		t.Errorf("a guest's submission: %s", p.Code)
	}

	if p := submitPerk(t, svc, member, submission("Gọi 0912 345 678 "+tok, link)).problem(t, http.StatusBadRequest); p.Code != "IDEA_CONTENT_PHONE" {
		t.Errorf("a phone number in the name: %s", p.Code)
	}

	checkInvalidSubmissions(t, svc, member, tok, link)

	var sent perkSubmissionResp

	submitPerk(t, svc, member, body).decode(t, http.StatusCreated, &sent)

	if sent.Status != stPending || sent.Submitter != nil || sent.PerkID != nil {
		t.Errorf("submitted %+v", sent)
	}

	// The same page, written another way, is already waiting.
	again := submission("Lần hai "+tok, "https://WWW.example.com/uu-dai/"+tok+"/?utm_source=x#top")
	if p := submitPerk(t, svc, member, again).problem(t, http.StatusConflict); p.Code != "PERK_SUBMISSION_DUPLICATE" {
		t.Errorf("a waiting link again: %s", p.Code)
	}

	var declined perkSubmissionResp

	submitPerk(t, svc, member, submission("Bị từ chối "+tok, link+"/khac")).decode(t, http.StatusCreated, &declined)

	checkSubmissionQueue(t, svc, admin, member, sent, memberEmail)

	approved := checkApproveSubmission(t, svc, admin, sent, memberEmail)

	if p := submitPerk(t, svc, member, submission("Đã có "+tok, link)).problem(t, http.StatusConflict); p.Code != "PERK_SUBMISSION_DUPLICATE" {
		t.Errorf("the link of a coming_soon perk: %s", p.Code)
	}

	checkDeclineSubmission(t, svc, admin, declined, memberEmail)

	checkMySubmissions(t, svc, member, declined.ID, approved)

	checkSubmissionLimits(t, svc, tok)
}

// checkInvalidSubmissions: a submission without an offer, an https link with
// a host or a name is refused.
func checkInvalidSubmissions(t *testing.T, svc service, member http.Header, tok, link string) {
	t.Helper()

	for what, b := range map[string]map[string]any{
		"no offer":      {keyName: "Không có ưu đãi " + tok, keyOffer: " ", keyTermsURL: link},
		"an http link":  submission("Link http "+tok, "http://example.com/"+tok),
		"no host":       submission("Link lạ "+tok, "https:///"+tok),
		"an empty name": submission("  ", link),
	} {
		if p := submitPerk(t, svc, member, b).problem(t, http.StatusBadRequest); p.Code != "PERK_SUBMISSION_INVALID" {
			t.Errorf("%s: %s", what, p.Code)
		}
	}
}

// checkSubmissionQueue: members read no queue; admins read the pending with
// who submitted them, and only those when they filter so.
func checkSubmissionQueue(t *testing.T, svc service, admin, member http.Header, sent perkSubmissionResp, email string) {
	t.Helper()

	if p := send(t, http.MethodGet, svc.api+"/admin/perk-submissions", member, nil).problem(t, http.StatusForbidden); p.Code != codeAdminRequired {
		t.Errorf("a member reading the queue: %s", p.Code)
	}

	if p := decideSubmission(t, svc, member, sent.ID, statusApproved, "").problem(t, http.StatusForbidden); p.Code != codeAdminRequired {
		t.Errorf("a member approving: %s", p.Code)
	}

	var queue perkSubmissionsResp

	send(t, http.MethodGet, svc.api+"/admin/perk-submissions?status=pending", admin, nil).decode(t, http.StatusOK, &queue)

	found := false

	for _, s := range queue.Items {
		if s.Status != stPending {
			t.Errorf("a %s submission in the pending queue", s.Status)
		}

		if s.ID == sent.ID {
			found = true

			if s.Submitter == nil || s.Submitter.Email != email || s.SubmitterNote != "Mình thấy ở trang của hãng" {
				t.Errorf("queued %+v", s)
			}
		}
	}

	if !found {
		t.Error("the submission is not in the pending queue")
	}
}

// checkApproveSubmission: an approval makes a coming_soon perk with the
// submitted words, credited to the submitter's display name, in one audited
// decision; deciding again is refused. It returns the perk's id.
func checkApproveSubmission(t *testing.T, svc service, admin http.Header, sent perkSubmissionResp, email string) string {
	t.Helper()

	var approved perkSubmissionResp

	resp := decideSubmission(t, svc, admin, sent.ID, statusApproved, "")
	resp.decode(t, http.StatusOK, &approved)

	if approved.Status != statusApproved || approved.PerkID == nil {
		t.Fatalf("approved %+v", approved)
	}

	var perk struct {
		perkResp

		Offer           string `json:"offer"`
		Description     string `json:"description"`
		TermsURL        string `json:"termsUrl"`
		SubmittedByName string `json:"submittedByName"`
	}

	send(t, http.MethodGet, svc.api+"/perks/"+*approved.PerkID, nil, nil).decode(t, http.StatusOK, &perk)

	if perk.Status != statusSoon || perk.Name != sent.Name || perk.Offer != "Miễn phí 3 tháng" || perk.Featured ||
		perk.Description != "Lưu trữ đám mây cho nhóm nhỏ" || !strings.HasPrefix(perk.TermsURL, "https://example.com/") ||
		perk.SubmittedByName != "Ngô Minh Châu" {
		t.Errorf("the approved perk %+v", perk)
	}

	if n := countRows(t, svc, `SELECT count(*) FROM audit_events WHERE action = 'perk.submission_approved'
		AND resource_id = $1 AND request_id = $2`, sent.ID, resp.header.Get("X-Request-Id")); n != 1 {
		t.Errorf("%d audit events for the approval, want 1", n)
	}

	waitEmail(t, svc, email, "đã được duyệt")

	if p := decideSubmission(t, svc, admin, sent.ID, stDeclined, "Đã xử lý ở chỗ khác").problem(t, http.StatusConflict); p.Code != codeDecided {
		t.Errorf("deciding twice: %s", p.Code)
	}

	if n := countRows(t, svc, "SELECT count(*) FROM perk_perks WHERE submitted_by IS NOT NULL AND name = $1", sent.Name); n != 1 {
		t.Errorf("%d perks made of the submission, want 1", n)
	}

	return *approved.PerkID
}

// checkDeclineSubmission: a decline needs a reason of 10 characters, which
// the submitter is emailed; it makes no perk.
func checkDeclineSubmission(t *testing.T, svc service, admin http.Header, declined perkSubmissionResp, email string) {
	t.Helper()

	const reason = "Ưu đãi này đã hết hạn từ tháng trước"

	if p := decideSubmission(t, svc, admin, declined.ID, stDeclined, " ngắn ").problem(t, http.StatusBadRequest); p.Code != "PERK_DECLINE_REASON_REQUIRED" {
		t.Errorf("a decline with a short reason: %s", p.Code)
	}

	var out perkSubmissionResp

	decideSubmission(t, svc, admin, declined.ID, stDeclined, reason).decode(t, http.StatusOK, &out)

	if out.Status != stDeclined || out.AdminNote != reason || out.PerkID != nil {
		t.Errorf("declined %+v", out)
	}

	if text := waitEmail(t, svc, email, "chưa được duyệt"); !strings.Contains(text, reason) {
		t.Errorf("the decline email: %q", text)
	}

	if p := decideSubmission(t, svc, admin, declined.ID, statusApproved, "").problem(t, http.StatusConflict); p.Code != codeDecided {
		t.Errorf("approving a declined submission: %s", p.Code)
	}

	if p := decideSubmission(t, svc, admin, "0190a0a0-0000-7000-8000-000000000000", statusApproved, "").
		problem(t, http.StatusNotFound); p.Code != "PERK_SUBMISSION_NOT_FOUND" {
		t.Errorf("an unknown submission: %s", p.Code)
	}
}

// checkMySubmissions: the submitter reads both outcomes, the latest first,
// without who submitted them.
func checkMySubmissions(t *testing.T, svc service, member http.Header, declinedID, perkID string) {
	t.Helper()

	var mine perkSubmissionsResp

	send(t, http.MethodGet, svc.api+"/perks/submissions/mine", member, nil).decode(t, http.StatusOK, &mine)

	if len(mine.Items) != 2 || mine.Items[0].ID != declinedID || mine.Items[0].Status != stDeclined ||
		mine.Items[0].AdminNote == "" || mine.Items[1].PerkID == nil || *mine.Items[1].PerkID != perkID ||
		mine.Items[0].Submitter != nil {
		t.Errorf("mine %+v", mine.Items)
	}
}

// checkSubmissionLimits: an account submits 5 an hour; a network, as many as
// FASTTRACK_LIMIT_PERK_SUBMISSIONS_PER_HOUR (20 by default) whatever the
// accounts.
func checkSubmissionLimits(t *testing.T, svc service, tok string) {
	t.Helper()

	const network = "198.18.0.9"

	from := func(member http.Header) http.Header {
		h := member.Clone()
		h.Set(forwardedFor, network)

		return h
	}

	n := 0
	next := func() map[string]any {
		n++

		return submission(fmt.Sprintf("Giới hạn %s %d", tok, n), fmt.Sprintf("https://example.org/gioi-han/%s/%d", tok, n))
	}

	var members []http.Header

	for i := range 6 {
		members = append(members, bearer(signIn(t, svc, fmt.Sprintf("perk.limit.%d@example.com", i)).Token))
	}

	for range 5 {
		submitPerk(t, svc, members[0], next()).decode(t, http.StatusCreated, &perkSubmissionResp{})
	}

	checkTooMany(t, "an account's 6th submission", submitPerk(t, svc, members[0], next()))

	for _, m := range members[1:5] {
		for range 5 {
			submitPerk(t, svc, from(m), next()).decode(t, http.StatusCreated, &perkSubmissionResp{})
		}
	}

	checkTooMany(t, "a network's 21st submission", submitPerk(t, svc, from(members[5]), next()))
	submitPerk(t, svc, members[5], next()).decode(t, http.StatusCreated, &perkSubmissionResp{})
}

func callDecidePerkSubmission(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	member := bearer(signIn(t, svc, "audited.perk.submitter@example.com").Token)
	tok := token()

	var sent perkSubmissionResp

	submitPerk(t, svc, member, submission("Đề xuất duyệt "+tok, "https://example.net/"+tok)).decode(t, http.StatusCreated, &sent)

	return decideSubmission(t, svc, admin, sent.ID, statusApproved, ""), func() {}
}
