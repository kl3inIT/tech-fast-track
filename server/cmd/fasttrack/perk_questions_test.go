package main

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type perkQuestionResp struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Type         string   `json:"type"`
	Options      []string `json:"options"`
	Required     bool     `json:"required"`
	Fill         *string  `json:"fill"`
	Multiline    bool     `json:"multiline"`
	AccountEmail bool     `json:"accountEmail"`
}

type perkPageResp struct {
	ID        string             `json:"id"`
	About     string             `json:"about"`
	Terms     string             `json:"terms"`
	TermsURL  string             `json:"termsUrl"`
	Steps     []string           `json:"steps"`
	Questions []perkQuestionResp `json:"questions"`
}

const (
	keyDescription   = "description"
	fillEmail        = "email"
	codePerkNotFound = "PERK_NOT_FOUND"
)

type perkAnswerResp struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Answer string `json:"answer"`
}

// The questions are loaded into the database as the owner loads them, in the
// shape the partner platform keeps them; the last one is of the shape kept
// before types, with only multiline and accountEmail.
const perkQuestionsJSON = `[
 {"id":"q-name","label":"Company name","type":"text","help":null,"options":[],"other":false,"required":true,"fill":"company","multiline":false,"accountEmail":false},
 {"id":"q-mail","label":"Work email","type":"email","help":null,"options":[],"other":false,"required":true,"fill":"email","multiline":false,"accountEmail":true},
 {"id":"q-site","label":"Website","type":"url","help":null,"options":[],"other":false,"required":false,"fill":"website","multiline":false,"accountEmail":false},
 {"id":"q-country","label":"Country","type":"country","help":null,"options":[],"other":false,"required":true,"fill":"country","multiline":false,"accountEmail":false},
 {"id":"q-size","label":"Number of employees","type":"number","help":null,"options":[],"other":false,"required":false,"fill":null,"multiline":false,"accountEmail":false},
 {"id":"q-cloud","label":"Which clouds are you on?","type":"choices","help":null,"options":["AWS","Google Cloud","Microsoft Azure"],"other":true,"required":true,"fill":null,"multiline":false,"accountEmail":false},
 {"id":"q-stage","label":"Stage","type":"choice","help":null,"options":["Idea","Live"],"other":false,"required":true,"fill":null,"multiline":false,"accountEmail":false},
 {"id":"q-ok","label":"I agree to share these details","type":"consent","help":"Shared with the partner.","options":[],"other":false,"required":true,"fill":null,"multiline":false,"accountEmail":false},
 {"id":"q-notes","label":"Anything else","help":null,"options":[],"other":false,"required":false,"fill":null,"multiline":true,"accountEmail":false}
]`

func validPerkAnswers() map[string]string {
	return map[string]string{
		"q-name":    "Công ty Mẫu",
		"q-mail":    "  someone@example.com ",
		"q-country": "vn",
		"q-cloud":   "Microsoft Azure\naws\nOn-premise",
		"q-stage":   "Live",
		"q-ok":      "yes",
		"q-notes":   "Dòng một\nDòng hai",
	}
}

// checkPerkQuestions: a perk has a page with its about, steps and terms; a
// request answers the perk's questions, checked against their types; admins
// read the answers by question and download them, one column a question.
func checkPerkQuestions(t *testing.T, svc service) {
	t.Helper()

	admin := newAdmin(t, svc, "perk.questions.admin@example.com")
	member := bearer(signIn(t, svc, "perk.questions.member@example.com").Token)

	p := newPerk(t, svc, admin, map[string]any{
		keyName: "Perk có câu hỏi " + token(), keyDescription: "Tóm tắt ngắn", "steps": []string{"Điền form", "Chờ duyệt"},
		"about": "Giới thiệu dài\nnhiều dòng", "terms": "Điều khoản dùng", "termsUrl": "https://example.com/terms",
	})
	execSQL(t, svc, `UPDATE perk_perks SET questions = $2::jsonb WHERE id = $1`, p.ID, perkQuestionsJSON)

	checkPerkPage(t, svc, p)
	checkPerkPageKept(t, svc, admin, p)
	checkPerkAnswersRefused(t, svc, member, p.ID)

	var req perkRequestResp

	requestPerk(t, svc, member, p.ID, map[string]any{keyPurpose: purposeTry, "answers": validPerkAnswers()}).
		decode(t, http.StatusCreated, &req)

	if n := countRows(t, svc, `SELECT count(*) FROM perk_requests WHERE id = $1 AND answers->>'q-mail' = 'someone@example.com'
		AND answers->>'q-country' = 'VN' AND answers->>'q-cloud' = E'AWS\nMicrosoft Azure\nOn-premise'
		AND NOT answers ? 'q-site'`, req.ID); n != 1 {
		t.Error("the answers were not kept as checked")
	}

	checkPerkAnswersRead(t, svc, admin, p.ID, req.ID)
	checkPerkExport(t, svc, admin, p.ID)
	checkPerkWithoutQuestions(t, svc, admin, member)
}

// checkPerkWithoutQuestions: a perk with no questions asks only the idea and
// the purpose; an archived perk has no page.
func checkPerkWithoutQuestions(t *testing.T, svc service, admin, member http.Header) {
	t.Helper()

	var req perkRequestResp

	plain := newPerk(t, svc, admin, map[string]any{keyName: "Perk không câu hỏi " + token()})

	requestPerk(t, svc, member, plain.ID, map[string]any{keyPurpose: purposeTry}).decode(t, http.StatusCreated, &req)

	if p := requestPerk(t, svc, member, plain.ID, map[string]any{keyPurpose: purposeTry}); p.status != http.StatusConflict {
		t.Errorf("a second request: %d", p.status)
	}

	if n := countRows(t, svc, `SELECT count(*) FROM perk_requests WHERE id = $1 AND answers IS NULL`, req.ID); n != 1 {
		t.Error("a request for a perk without questions keeps answers")
	}

	var archived perkResp

	send(t, http.MethodPut, svc.api+"/admin/perks/"+plain.ID, admin, map[string]any{keyName: plain.Name, keyStatus: statusArchived}).
		decode(t, http.StatusOK, &archived)

	if pr := send(t, http.MethodGet, svc.api+"/perks/"+plain.ID, nil, nil).problem(t, http.StatusNotFound); pr.Code != codePerkNotFound {
		t.Errorf("an archived perk's page: %s", pr.Code)
	}
}

// checkPerkPage: the page reads the perk's about, steps, terms and questions,
// the questions kept before types read with a type; a change that leaves the
// page out keeps it.
func checkPerkPage(t *testing.T, svc service, p perkResp) {
	t.Helper()

	var page perkPageResp

	send(t, http.MethodGet, svc.api+"/perks/"+p.ID, nil, nil).decode(t, http.StatusOK, &page)

	if page.About != "Giới thiệu dài\nnhiều dòng" || page.Terms != "Điều khoản dùng" ||
		page.TermsURL != "https://example.com/terms" || len(page.Steps) != 2 || len(page.Questions) != 9 {
		t.Fatalf("perk page %+v", page)
	}

	if notes := page.Questions[8]; notes.Type != "paragraph" || !notes.Multiline {
		t.Errorf("a question kept before types reads as %+v, want paragraph", notes)
	}

	if mail := page.Questions[1]; !mail.AccountEmail || mail.Fill == nil || *mail.Fill != fillEmail {
		t.Errorf("the work email question %+v", mail)
	}
}

// checkPerkPageKept: a change that leaves the page out keeps it, as an older
// form sends it.
func checkPerkPageKept(t *testing.T, svc service, admin http.Header, p perkResp) {
	t.Helper()

	var page perkPageResp

	send(t, http.MethodPut, svc.api+"/admin/perks/"+p.ID, admin, map[string]any{keyName: p.Name, "offer": "Mới"}).
		decode(t, http.StatusOK, &perkResp{})
	send(t, http.MethodGet, svc.api+"/perks/"+p.ID, nil, nil).decode(t, http.StatusOK, &page)

	if page.About == "" || page.TermsURL == "" || len(page.Questions) != 9 {
		t.Errorf("a change without the page cleared it: %+v", page)
	}
}

func checkPerkAnswersRefused(t *testing.T, svc service, header http.Header, perkID string) {
	t.Helper()

	refused := map[string]func(map[string]string){
		"no answers":                 func(a map[string]string) { clear(a) },
		"a required answer missing":  func(a map[string]string) { delete(a, "q-name") },
		"a required answer blank":    func(a map[string]string) { a["q-stage"] = "  " },
		"an email that is not one":   func(a map[string]string) { a["q-mail"] = "not-an-email" },
		"an address that is not one": func(a map[string]string) { a["q-site"] = "example.com" },
		"a number that is not one":   func(a map[string]string) { a["q-size"] = "12a" },
		"a country that is not one":  func(a map[string]string) { a["q-country"] = "XX" },
		"a choice not offered":       func(a map[string]string) { a["q-stage"] = "Scaling" },
		"two typed choices":          func(a map[string]string) { a["q-cloud"] = "AWS\nOne\nTwo" },
		"a consent not given":        func(a map[string]string) { a["q-ok"] = "no" },
		"an answer to no question":   func(a map[string]string) { a["q-other"] = "x" },
		"a line longer than 200":     func(a map[string]string) { a["q-name"] = strings.Repeat("a", 201) },
		"a paragraph longer than 2000": func(a map[string]string) {
			a["q-notes"] = strings.Repeat("a", 2001)
		},
	}

	for name, change := range refused {
		answers := validPerkAnswers()
		change(answers)

		pr := requestPerk(t, svc, header, perkID, map[string]any{keyPurpose: purposeTry, "answers": answers}).
			problem(t, http.StatusBadRequest)
		if pr.Code != "PERK_ANSWERS_NOT_VALID" || !strings.Contains(pr.Detail, "câu") {
			t.Errorf("%s: %s %q", name, pr.Code, pr.Detail)
		}
	}

	pr := requestPerk(t, svc, header, perkID, map[string]any{keyPurpose: purposeTry, "answers": map[string]string{"q-mail": "a@example.com"}}).
		problem(t, http.StatusBadRequest)
	if !strings.Contains(pr.Detail, "Company name") {
		t.Errorf("a required answer missing names its question: %q", pr.Detail)
	}
}

// checkPerkAnswersRead: admins read a request's answers by question, in the
// questions' order; the requester does not read them back on the list.
func checkPerkAnswersRead(t *testing.T, svc service, admin http.Header, perkID, requestID string) {
	t.Helper()

	var listed struct {
		Items []struct {
			ID      string           `json:"id"`
			Answers []perkAnswerResp `json:"answers"`
		} `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/admin/perk-requests?perkId="+perkID, admin, nil).decode(t, http.StatusOK, &listed)

	if len(listed.Items) != 1 || listed.Items[0].ID != requestID {
		t.Fatalf("requests of the perk %+v", listed.Items)
	}

	labels := []string{}
	for _, a := range listed.Items[0].Answers {
		labels = append(labels, a.Label)
	}

	want := []string{
		"Company name", "Work email", "Country", "Which clouds are you on?", "Stage", "I agree to share these details", "Anything else",
	}
	if !slices.Equal(labels, want) {
		t.Errorf("answers by question %v, want %v", labels, want)
	}

	if a := listed.Items[0].Answers[2]; a.ID != "q-country" || a.Answer != "VN" {
		t.Errorf("country answer %+v", a)
	}
}

// checkPerkExport: the requests of a perk download as CSV and XLSX, with a
// column for each question by its label and a country by its English name.
func checkPerkExport(t *testing.T, svc service, admin http.Header, perkID string) {
	t.Helper()

	url := svc.api + "/admin/perks/" + perkID + "/requests/export"

	if r := send(t, http.MethodGet, url+"?format=csv", nil, nil); r.status != http.StatusUnauthorized {
		t.Errorf("a guest's export: %d", r.status)
	}

	checkPerkCSV(t, send(t, http.MethodGet, url+"?format=csv", admin, nil))

	x := send(t, http.MethodGet, url+"?format=xlsx", admin, nil)
	if x.status != http.StatusOK ||
		x.header.Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("xlsx export: %d %v", x.status, x.header)
	}

	if text := xlsxText(t, x.body); !strings.Contains(text, "Which clouds are you on?") || !strings.Contains(text, "someone@example.com") {
		t.Errorf("the workbook lacks the questions or answers: %.400s", text)
	}

	if n := countRows(t, svc, `SELECT count(*) FROM audit_events WHERE action = 'perk.export_requests' AND resource_id = $1`, perkID); n != 2 {
		t.Errorf("%d audit events for the exports, want 2", n)
	}
}

// checkPerkCSV: the CSV has a column for each question by its label, a
// country by its English name.
func checkPerkCSV(t *testing.T, r response) {
	t.Helper()

	if r.status != http.StatusOK || !strings.HasPrefix(r.header.Get("Content-Type"), "text/csv") ||
		!strings.Contains(r.header.Get("Content-Disposition"), ".csv") {
		t.Fatalf("csv export: %d %v %s", r.status, r.header, r.body)
	}

	rows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(r.body, []byte("\ufeff")))).ReadAll()
	if err != nil || len(rows) != 2 {
		t.Fatalf("csv rows %v: %v", rows, err)
	}

	head, row := rows[0], rows[1]
	for _, label := range []string{"Company name", "Work email", "Website", "Country", "Which clouds are you on?", "Anything else"} {
		if !slices.Contains(head, label) {
			t.Errorf("csv header %v has no %q", head, label)
		}
	}

	cell := func(label string) string {
		if i := slices.Index(head, label); i >= 0 {
			return row[i]
		}

		return ""
	}

	if cell("Work email") != "someone@example.com" || cell("Country") != "Vietnam" ||
		cell("Which clouds are you on?") != "AWS\nMicrosoft Azure\nOn-premise" {
		t.Errorf("csv row %v", row)
	}
}

// xlsxText is every XML part of a workbook, joined, for a check to search.
func xlsxText(t *testing.T, data []byte) string {
	t.Helper()

	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}

	var b strings.Builder

	for _, f := range z.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}

		if _, err := io.CopyN(&b, rc, 1<<20); err != nil && !errors.Is(err, io.EOF) {
			t.Fatal(err)
		}

		_ = rc.Close()
	}

	return b.String()
}
