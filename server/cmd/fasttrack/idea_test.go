package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
)

// The members of the bodies the checks send, and values they compare.
const (
	keyTitle     = "title"
	keyBody      = "body"
	keyReason    = "reason"
	keyStatus    = "status"
	keyAnonymous = "anonymous"
	reasonCheck  = "Kiểm tra"
	codePhone    = "IDEA_CONTENT_PHONE"
	kindNickname = "nickname"
	kindMember   = "member"
)

type ideaResp struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	Anonymous bool   `json:"anonymous"`
	Hidden    bool   `json:"hidden"`
	VoteCount int    `json:"voteCount"`
	Voted     bool   `json:"voted"`
	Author    struct {
		Kind  string `json:"kind"`
		Name  string `json:"name"`
		Team  string `json:"team"`
		Guest bool   `json:"guest"`
	} `json:"author"`
	Challenge *struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
	} `json:"challenge"`
	Needs []struct {
		Kind string `json:"kind"`
		Text string `json:"text"`
	} `json:"needs"`
}

type ideaFacets struct {
	Total    int            `json:"total"`
	Statuses map[string]int `json:"statuses"`
}

type ideaPage struct {
	Items      []ideaResp  `json:"items"`
	NextCursor string      `json:"nextCursor"`
	Facets     *ideaFacets `json:"facets"`
}

type commentResp struct {
	ID       string        `json:"id"`
	ParentID string        `json:"parentId"`
	Body     string        `json:"body"`
	Hidden   bool          `json:"hidden"`
	Replies  []commentResp `json:"replies"`
	Author   struct {
		Kind  string `json:"kind"`
		Name  string `json:"name"`
		Team  string `json:"team"`
		Guest bool   `json:"guest"`
	} `json:"author"`
}

// tokens makes words no other check writes, so each check finds its own
// ideas in the shared feed.
var tokens atomic.Uint32

func token() string {
	return fmt.Sprintf("mauthu%dx", tokens.Add(1))
}

// guestCookie makes a guest the way the web does and returns the header that
// carries its cookie.
func guestCookie(t *testing.T, svc service) http.Header {
	t.Helper()

	resp := send(t, http.MethodPost, svc.api+"/guest", nil, nil)
	if resp.status != http.StatusOK {
		t.Fatalf("ensure guest: %d %s", resp.status, resp.body)
	}

	return cookieHeader(t, resp)
}

func cookieHeader(t *testing.T, resp response) http.Header {
	t.Helper()

	for _, c := range (&http.Response{Header: resp.header}).Cookies() {
		if c.Name == "fasttrack_guest" {
			if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.MaxAge <= 0 {
				t.Errorf("guest cookie %+v", c)
			}

			return http.Header{"Cookie": {c.Name + "=" + c.Value}}
		}
	}

	t.Fatalf("no guest cookie in %v", resp.header.Values("Set-Cookie"))

	return nil
}

func postIdea(t *testing.T, svc service, header http.Header, body map[string]any) ideaResp {
	t.Helper()

	var i ideaResp

	send(t, http.MethodPost, svc.api+"/ideas", header, body).decode(t, http.StatusCreated, &i)

	return i
}

func listIdeas(t *testing.T, svc service, header http.Header, query string) ideaPage {
	t.Helper()

	var p ideaPage

	send(t, http.MethodGet, svc.api+"/ideas?"+query, header, nil).decode(t, http.StatusOK, &p)

	return p
}

// newAdmin grants email admin with the command line and signs it in.
func newAdmin(t *testing.T, svc service, email string) http.Header {
	t.Helper()

	runCommand(t, svc, commandAdmin, "grant", email)

	return bearer(signIn(t, svc, email).Token)
}

// namedMember signs email in and sets its name and team.
func namedMember(t *testing.T, svc service, email, name, team string) http.Header {
	t.Helper()

	auth := bearer(signIn(t, svc, email).Token)
	send(t, http.MethodPut, svc.api+"/accounts/me", auth, profileBody(name, team)).decode(t, http.StatusOK, &struct{}{})

	return auth
}

// checkGuestVotesOnce: a guest's first write sets its cookie; the same
// browser upvoting twice is one upvote, another browser adds one, and an
// account votes once whatever it sends.
func checkGuestVotesOnce(t *testing.T, svc service) {
	t.Helper()

	first := send(t, http.MethodPost, svc.api+"/ideas", nil, map[string]any{keyTitle: "Ý tưởng để upvote " + token()})
	if first.status != http.StatusCreated {
		t.Fatalf("post as a new guest: %d %s", first.status, first.body)
	}

	jar := cookieHeader(t, first)

	var idea ideaResp

	first.decode(t, http.StatusCreated, &idea)

	if !idea.Anonymous || idea.Author.Kind != kindNickname || idea.Author.Name == "" {
		t.Errorf("a guest's idea: %+v", idea)
	}

	checkVotes(t, svc, idea, jar)
}

// checkContentFilter: ideas and comments with a phone number, an email
// address, an ID number or a blocked word are refused in Vietnamese, and
// nothing is kept.
func checkContentFilter(t *testing.T, svc service) {
	t.Helper()

	tok := token()

	for _, c := range []struct{ text, code, detail string }{
		{"Gọi mình qua 0912 345 678 nhé", codePhone, "Nội dung có số điện thoại. Bạn bỏ số đó đi rồi gửi lại."},
		{"Liên hệ +84 912.345.678", codePhone, ""},
		{"Gửi về lan@example.com", "IDEA_CONTENT_EMAIL", ""},
		{"Số CCCD 012345678901", "IDEA_CONTENT_ID_NUMBER", ""},
		{"Cái này vcl thật", "IDEA_CONTENT_PROFANITY", ""},
		{"This is bullshit", "IDEA_CONTENT_PROFANITY", ""},
	} {
		p := send(t, http.MethodPost, svc.api+"/ideas", nil, map[string]any{keyTitle: "Ý tưởng " + tok, "description": c.text}).
			problem(t, http.StatusBadRequest)
		if p.Code != c.code || (c.detail != "" && p.Detail != c.detail) {
			t.Errorf("%q: %s %q", c.text, p.Code, p.Detail)
		}
	}

	needs := []map[string]string{{"kind": "people", "text": "Gọi 0987654321"}}
	if p := send(t, http.MethodPost, svc.api+"/ideas", nil, map[string]any{keyTitle: "Ý tưởng " + tok, "needs": needs}).
		problem(t, http.StatusBadRequest); p.Code != codePhone {
		t.Errorf("a phone number in a need: %s", p.Code)
	}

	if n := countRows(t, svc, "SELECT count(*) FROM idea_ideas WHERE title = $1", "Ý tưởng "+tok); n != 0 {
		t.Errorf("%d refused ideas kept", n)
	}

	// Money and years are not phone or ID numbers.
	ok := postIdea(t, svc, nil, map[string]any{
		keyTitle: "Ngân sách " + tok, "description": "Khoảng 100.000.000 đồng cho năm 2026-2027",
	})

	if p := send(t, http.MethodPost, svc.api+"/ideas/"+ok.ID+"/comments", nil, map[string]any{keyBody: "Số mình 0912345678"}).
		problem(t, http.StatusBadRequest); p.Code != codePhone {
		t.Errorf("a phone number in a comment: %s", p.Code)
	}
}

// checkAnonymousAuthor: a signed-in person's post shows name and team, or the
// nickname when anonymous, to everyone but an admin; revealing the account
// needs a reason and writes it to the audit trail with the admin and the post.
func checkAnonymousAuthor(t *testing.T, svc service) {
	t.Helper()

	member := namedMember(t, svc, "anonymous.author@example.com", "Phạm Minh", "Nhóm Nền tảng")
	tok := token()

	named := postIdea(t, svc, member, map[string]any{keyTitle: "Có tên " + tok})
	if named.Anonymous || named.Author.Kind != "member" || named.Author.Name != "Phạm Minh" || named.Author.Team != "Nhóm Nền tảng" {
		t.Errorf("a named idea: %+v", named.Author)
	}

	hidden := postIdea(t, svc, member, map[string]any{keyTitle: "Ẩn danh " + tok, keyAnonymous: true})
	if !hidden.Anonymous || hidden.Author.Kind != kindNickname {
		t.Errorf("an anonymous idea: %+v", hidden.Author)
	}

	other := bearer(signIn(t, svc, "other.reader@example.com").Token)
	for name, header := range map[string]http.Header{"a guest": nil, "a member": other, "its author": member} {
		resp := send(t, http.MethodGet, svc.api+"/ideas/"+hidden.ID, header, nil)
		if resp.status != http.StatusOK || bytes.Contains(resp.body, []byte("Phạm Minh")) ||
			bytes.Contains(resp.body, []byte("anonymous.author")) {
			t.Errorf("%s reads the anonymous idea: %d %s", name, resp.status, resp.body)
		}

		feed := send(t, http.MethodGet, svc.api+"/ideas?q="+tok, header, nil)
		if strings.Count(string(feed.body), "Phạm Minh") != 1 {
			t.Errorf("%s reads the feed: %s", name, feed.body)
		}
	}

	checkReveal(t, svc, named, hidden, other, tok)
}

// checkHiddenContent: a hidden idea or comment disappears for guests and
// members, and stays for admins, marked hidden, until it is shown again.
func checkHiddenContent(t *testing.T, svc service) {
	t.Helper()

	admin := newAdmin(t, svc, "hiding.admin@example.com")
	tok := token()
	idea := postIdea(t, svc, nil, map[string]any{keyTitle: "Sẽ bị ẩn " + tok})

	var c commentResp

	send(t, http.MethodPost, svc.api+"/ideas/"+idea.ID+"/comments", nil, map[string]any{keyBody: "Bình luận sẽ bị ẩn"}).
		decode(t, http.StatusCreated, &c)

	hide := func(path string, hidden bool) {
		t.Helper()

		if r := send(t, http.MethodPut, svc.api+path, admin, map[string]bool{"hidden": hidden}); r.status != http.StatusNoContent {
			t.Fatalf("PUT %s: %d %s", path, r.status, r.body)
		}
	}

	hide("/admin/comments/"+c.ID+"/hidden", true)

	comments := func(header http.Header) []commentResp {
		t.Helper()

		var out struct {
			Items []commentResp `json:"items"`
		}

		send(t, http.MethodGet, svc.api+"/ideas/"+idea.ID+"/comments", header, nil).decode(t, http.StatusOK, &out)

		return out.Items
	}

	if got := comments(nil); len(got) != 0 {
		t.Errorf("a guest reads hidden comments: %+v", got)
	}

	if got := comments(admin); len(got) != 1 || !got[0].Hidden {
		t.Errorf("an admin reads %+v", got)
	}

	checkHiddenIdea(t, svc, admin, idea, tok, hide, comments, c)
}

// checkFeed: search, the three sorts, filters by status and cursor pages.
func checkFeed(t *testing.T, svc service) {
	t.Helper()

	tok := token()
	admin := newAdmin(t, svc, "feed.admin@example.com")

	var ids []string

	for i, votes := range []int{0, 3, 1} {
		idea := postIdea(t, svc, nil, map[string]any{
			keyTitle: fmt.Sprintf("Ý tưởng %s số %d", tok, i), "description": "Làm báo cáo tự động",
			"needs": []map[string]string{{"kind": "data", "text": "Dữ liệu bán hàng"}, {"kind": "budget", "text": "Một ít"}},
		})
		ids = append(ids, idea.ID)

		for range votes {
			send(t, http.MethodPut, svc.api+"/ideas/"+idea.ID+"/vote", guestCookie(t, svc), nil).decode(t, http.StatusOK, &struct{}{})
		}
	}

	order := func(p ideaPage) []string {
		var out []string
		for _, i := range p.Items {
			out = append(out, i.ID)
		}

		return out
	}

	if got, want := order(listIdeas(t, svc, nil, "sort=new&q="+tok)), []string{ids[2], ids[1], ids[0]}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("new: %v, want %v", got, want)
	}

	if got, want := order(listIdeas(t, svc, nil, "sort=top&q="+tok)), []string{ids[1], ids[2], ids[0]}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("top: %v, want %v", got, want)
	}

	if got := order(listIdeas(t, svc, nil, "q="+tok)); len(got) != 3 || got[0] != ids[1] {
		t.Errorf("trending: %v", got)
	}

	checkFeedPages(t, svc, admin, ids, tok, order)
}

// checkSimilarIdeas: a draft title of five characters or more finds ideas
// with a close title; a shorter one finds none.
func checkSimilarIdeas(t *testing.T, svc service) {
	t.Helper()

	tok := token()
	idea := postIdea(t, svc, nil, map[string]any{keyTitle: "Chatbot " + tok + " tra cứu quy trình nội bộ"})

	var out struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/ideas/similar?title=Chatbot+"+tok+"+tra+cứu", nil, nil).decode(t, http.StatusOK, &out)

	found := false
	for _, i := range out.Items {
		found = found || i.ID == idea.ID
	}

	if !found {
		t.Errorf("similar ideas: %+v", out.Items)
	}

	send(t, http.MethodGet, svc.api+"/ideas/similar?title=Chat", nil, nil).decode(t, http.StatusOK, &out)

	if len(out.Items) != 0 {
		t.Errorf("a four-character draft found %+v", out.Items)
	}
}

// checkComments: comments with replies one level deep, a reply to a reply
// answering its top-level comment, with the same author rules as ideas.
func checkComments(t *testing.T, svc service) {
	t.Helper()

	member := namedMember(t, svc, "commenter@example.com", "Lê Hà", "Nhóm Sản phẩm")
	idea := postIdea(t, svc, nil, map[string]any{keyTitle: "Có bình luận " + token()})
	url := svc.api + "/ideas/" + idea.ID + "/comments"

	var root, reply, nested commentResp

	send(t, http.MethodPost, url, member, map[string]any{keyBody: "Mình giúp được phần dữ liệu"}).decode(t, http.StatusCreated, &root)
	send(t, http.MethodPost, url, nil, map[string]any{keyBody: "Cần bao lâu?", "parentId": root.ID}).decode(t, http.StatusCreated, &reply)
	send(t, http.MethodPost, url, member, map[string]any{keyBody: "Hai tuần", "parentId": reply.ID, keyAnonymous: true}).
		decode(t, http.StatusCreated, &nested)

	if root.Author.Name != "Lê Hà" || reply.Author.Kind != kindNickname || nested.ParentID != root.ID || nested.Author.Kind != kindNickname {
		t.Errorf("comments: %+v %+v %+v", root, reply, nested)
	}

	var out struct {
		Items []commentResp `json:"items"`
	}

	send(t, http.MethodGet, url, nil, nil).decode(t, http.StatusOK, &out)

	if len(out.Items) != 1 || len(out.Items[0].Replies) != 2 || out.Items[0].Replies[1].Body != "Hai tuần" {
		t.Errorf("the thread: %+v", out.Items)
	}

	if p := send(t, http.MethodPost, url, nil, map[string]any{keyBody: "x", "parentId": uuid.NewString()}).
		problem(t, http.StatusNotFound); p.Code != "IDEA_COMMENT_NOT_FOUND" {
		t.Errorf("a reply to nothing: %s", p.Code)
	}
}

// checkJoin: only a signed-in person joins; joining twice is one join; who
// joined is listed on the idea by name and team.
func checkJoin(t *testing.T, svc service) {
	t.Helper()

	idea := postIdea(t, svc, nil, map[string]any{keyTitle: "Cần người cùng làm " + token()})
	url := svc.api + "/ideas/" + idea.ID + "/join"

	if p := send(t, http.MethodPut, url, guestCookie(t, svc), nil).problem(t, http.StatusUnauthorized); p.Code != codeAuthenticationRequired {
		t.Errorf("a guest joining: %s", p.Code)
	}

	member := namedMember(t, svc, "joiner@example.com", "Đỗ An", "Nhóm Phân tích")

	var members struct {
		Joined  bool `json:"joined"`
		Members []struct {
			Name string `json:"name"`
			Team string `json:"team"`
		} `json:"members"`
	}

	for range 2 {
		send(t, http.MethodPut, url, member, nil).decode(t, http.StatusOK, &members)
	}

	if !members.Joined || len(members.Members) != 1 || members.Members[0].Name != "Đỗ An" || members.Members[0].Team != "Nhóm Phân tích" {
		t.Errorf("joined: %+v", members)
	}

	send(t, http.MethodGet, svc.api+"/ideas/"+idea.ID, nil, nil).decode(t, http.StatusOK, &members)

	if members.Joined || len(members.Members) != 1 {
		t.Errorf("a guest reads the idea's members: %+v", members)
	}

	send(t, http.MethodDelete, url, member, nil).decode(t, http.StatusOK, &members)

	if members.Joined || len(members.Members) != 0 {
		t.Errorf("after leaving: %+v", members)
	}
}

// pngImage is the smallest PNG: one transparent pixel.
var pngImage = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

type challengeResp struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Status    string `json:"status"`
	CoverURL  string `json:"coverUrl"`
	IdeaCount int    `json:"ideaCount"`
}

func uploadCover(t *testing.T, svc service, admin http.Header, id string, data []byte, contentType string) response {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, svc.api+"/admin/challenges/"+id+"/cover", bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	maps.Copy(req.Header, admin)

	req.Header.Set("Content-Type", contentType)

	return do(t, req)
}

func do(t *testing.T, req *http.Request) response {
	t.Helper()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = resp.Body.Close() }()

	var body bytes.Buffer
	if _, err := body.ReadFrom(resp.Body); err != nil {
		t.Fatal(err)
	}

	return response{status: resp.StatusCode, header: resp.Header, body: body.Bytes()}
}

// checkChallenges: an admin sets a challenge with a cover, served with cache
// headers; ideas answer it until it closes; one with ideas is not deleted.
func checkChallenges(t *testing.T, svc service) {
	t.Helper()

	admin := newAdmin(t, svc, "challenge.admin@example.com")
	tok := token()

	var c challengeResp

	send(t, http.MethodPost, svc.api+"/admin/challenges", admin, map[string]any{
		keyTitle: "Đề bài " + tok + " Dữ liệu mở", "setBy": "Nhóm Vận hành", "offered": "Dữ liệu thử",
		"deadline": "2099-01-01T00:00:00Z",
	}).decode(t, http.StatusCreated, &c)

	if c.Slug != "de-bai-"+tok+"-du-lieu-mo" || c.Status != "open" || c.CoverURL != "" {
		t.Errorf("created %+v", c)
	}

	if p := uploadCover(t, svc, admin, c.ID, []byte("not an image at all"), "image/png").problem(t, http.StatusBadRequest); p.Code != "CHALLENGE_COVER_INVALID" {
		t.Errorf("a cover that is not an image: %s", p.Code)
	}

	uploadCover(t, svc, admin, c.ID, pngImage, "image/png").decode(t, http.StatusOK, &c)

	if !strings.HasPrefix(c.CoverURL, "/api/challenges/"+c.ID+"/cover?v=") {
		t.Fatalf("cover URL %q", c.CoverURL)
	}

	cover := send(t, http.MethodGet, svc.base+c.CoverURL, nil, nil)
	if cover.status != http.StatusOK || cover.header.Get("Content-Type") != "image/png" ||
		cover.header.Get("Cache-Control") != "public, max-age=31536000, immutable" ||
		cover.header.Get("X-Content-Type-Options") != "nosniff" || !bytes.Equal(cover.body, pngImage) {
		t.Errorf("cover: %d %v", cover.status, cover.header)
	}

	checkChallengeIdeas(t, svc, admin, c, tok)
}

// checkReports: anyone reports an idea or a comment with a reason, once per
// browser; admins list the reports with what they report.
func checkReports(t *testing.T, svc service) {
	t.Helper()

	tok := token()
	idea := postIdea(t, svc, nil, map[string]any{keyTitle: "Bị báo cáo " + tok})

	var c commentResp

	send(t, http.MethodPost, svc.api+"/ideas/"+idea.ID+"/comments", nil, map[string]any{keyBody: "Bình luận bị báo cáo " + tok}).
		decode(t, http.StatusCreated, &c)

	jar := guestCookie(t, svc)
	for range 2 {
		if r := send(t, http.MethodPost, svc.api+"/ideas/"+idea.ID+"/reports", jar, map[string]string{keyReason: "spam"}); r.status != http.StatusNoContent {
			t.Fatalf("report: %d %s", r.status, r.body)
		}
	}

	if r := send(t, http.MethodPost, svc.api+"/comments/"+c.ID+"/reports", nil,
		map[string]string{keyReason: "personal_info", "note": "Có tên người thật"}); r.status != http.StatusNoContent {
		t.Fatalf("report a comment: %d %s", r.status, r.body)
	}

	if p := send(t, http.MethodPost, svc.api+"/ideas/"+idea.ID+"/reports", nil, map[string]string{keyReason: "boring"}).
		problem(t, http.StatusBadRequest); p.Code == "" {
		t.Error("an unknown reason was not refused")
	}

	if n := countRows(t, svc, "SELECT count(*) FROM moderation_reports WHERE target_id = $1", idea.ID); n != 1 {
		t.Errorf("%d reports of the idea from one browser, want 1", n)
	}

	checkReportsListed(t, svc, idea, c)
}

// checkGuestReroll: a reroll makes the guest when it has none, then changes
// the nickname; an earlier post keeps the one it was written under.
func checkGuestReroll(t *testing.T, svc service) {
	t.Helper()

	var g struct {
		Exists   bool   `json:"exists"`
		Nickname string `json:"nickname"`
	}

	send(t, http.MethodGet, svc.api+"/guest", nil, nil).decode(t, http.StatusOK, &g)

	if g.Exists || g.Nickname != "" {
		t.Errorf("a new browser: %+v", g)
	}

	first := send(t, http.MethodPost, svc.api+"/guest/reroll", nil, nil)
	jar := cookieHeader(t, first)
	first.decode(t, http.StatusOK, &g)

	before := g.Nickname
	if !g.Exists || !strings.Contains(before, " ") {
		t.Errorf("the first nickname: %+v", g)
	}

	idea := postIdea(t, svc, jar, map[string]any{keyTitle: "Trước khi đổi tên " + token()})
	if idea.Author.Name != before {
		t.Errorf("posted as %q, want %q", idea.Author.Name, before)
	}

	send(t, http.MethodPost, svc.api+"/guest/reroll", jar, nil).decode(t, http.StatusOK, &g)

	if g.Nickname == before {
		t.Error("the reroll kept the nickname")
	}

	var read ideaResp

	send(t, http.MethodGet, svc.api+"/ideas/"+idea.ID, jar, nil).decode(t, http.StatusOK, &read)

	if read.Author.Name != before {
		t.Errorf("the earlier post now shows %q", read.Author.Name)
	}

	// A forged cookie is not a guest.
	forged := http.Header{"Cookie": {"fasttrack_guest=" + uuid.NewString() + ".c2lnbmF0dXJl"}}
	send(t, http.MethodGet, svc.api+"/guest", forged, nil).decode(t, http.StatusOK, &g)

	if g.Exists {
		t.Error("a forged cookie was taken for a guest")
	}

	crossSite := jar.Clone()
	crossSite.Set("Sec-Fetch-Site", "cross-site")

	if p := send(t, http.MethodPost, svc.api+"/ideas", crossSite, map[string]any{keyTitle: "Từ trang khác"}).
		problem(t, http.StatusForbidden); p.Code != "PLATFORM_CROSS_ORIGIN_REFUSED" {
		t.Errorf("a cross-site post with the guest cookie: %s", p.Code)
	}
}

// checkGuestSetNickname: a guest sets their own display name, earlier posts
// keep their earlier name, new posts use the chosen name and stay a guest to
// admins; filtered, reserved, taken (case/accent/space-insensitive) and
// out-of-range names are refused.
func checkGuestSetNickname(t *testing.T, svc service) {
	t.Helper()

	var g struct {
		Exists   bool   `json:"exists"`
		Nickname string `json:"nickname"`
	}

	first := send(t, http.MethodPost, svc.api+"/guest", nil, nil)
	jar := cookieHeader(t, first)
	jar.Set(forwardedFor, "203.0.113.71")
	first.decode(t, http.StatusOK, &g)

	animalName := g.Nickname
	earlier := postIdea(t, svc, jar, map[string]any{keyTitle: "Trước khi tự đặt tên " + token()})

	// Valid name is trimmed, saved and shown on a new post; earlier post keeps the animal name.
	send(t, http.MethodPut, svc.api+"/guest/nickname", jar, nicknameBody("  Minh Anh  ")).
		decode(t, http.StatusOK, &g)

	if !g.Exists || g.Nickname != "Minh Anh" {
		t.Fatalf("set nickname: %+v, want Minh Anh", g)
	}

	after := postIdea(t, svc, jar, map[string]any{keyTitle: "Sau khi tự đặt tên " + token()})
	if after.Author.Kind != kindNickname || after.Author.Name != "Minh Anh" || !after.Author.Guest {
		t.Errorf("new post author = %+v, want guest nickname Minh Anh", after.Author)
	}

	// A signed-in member posting without a display name or anonymously is not marked as a guest.
	namelessAuth := bearer(signIn(t, svc, "nameless.member."+token()+"@example.com").Token)
	namelessAuth.Set(forwardedFor, "203.0.113.72")

	namelessPost := postIdea(t, svc, namelessAuth, map[string]any{keyTitle: "Thành viên chưa đặt tên " + token()})
	if namelessPost.Author.Guest {
		t.Errorf("signed-in member without display name marked as guest: %+v", namelessPost.Author)
	}

	anonPost := postIdea(t, svc, namelessAuth, map[string]any{keyTitle: "Thành viên ẩn danh " + token(), keyAnonymous: true})
	if anonPost.Author.Guest {
		t.Errorf("signed-in anonymous post marked as guest: %+v", anonPost.Author)
	}

	var readEarlier ideaResp

	send(t, http.MethodGet, svc.api+"/ideas/"+earlier.ID, jar, nil).decode(t, http.StatusOK, &readEarlier)

	if readEarlier.Author.Name != animalName {
		t.Errorf("earlier post now shows %q, want %q", readEarlier.Author.Name, animalName)
	}

	// Admin still sees the post as a guest with no account to reveal.
	adminAuth := newAdmin(t, svc, "guest.nickname.admin@example.com")
	p := send(t, http.MethodPost, svc.api+"/admin/ideas/"+after.ID+"/author-reveals", adminAuth, map[string]any{
		keyReason: reasonCheck,
	}).problem(t, http.StatusConflict)

	if p.Code != "IDEA_AUTHOR_IS_GUEST" {
		t.Errorf("reveal guest post: %q, want IDEA_AUTHOR_IS_GUEST", p.Code)
	}

	checkGuestNicknameRefusals(t, svc, jar)

	for _, okName := range []string{"An", strings.Repeat("a", 40)} {
		send(t, http.MethodPut, svc.api+"/guest/nickname", jar, nicknameBody(okName)).
			decode(t, http.StatusOK, &g)

		if g.Nickname != okName {
			t.Errorf("valid boundary name %q: got %q", okName, g.Nickname)
		}
	}
}

func checkGuestNicknameRefusals(t *testing.T, svc service, jar http.Header) {
	t.Helper()

	// Filtered names are refused by the same content filter as posts.
	for _, tc := range []struct {
		name, code string
	}{
		{"0912345678", codePhone},
		{"guest@example.com", "IDEA_CONTENT_EMAIL"},
		{"001092001234", "IDEA_CONTENT_ID_NUMBER"},
		{"dm", "IDEA_CONTENT_PROFANITY"},
	} {
		p := send(t, http.MethodPut, svc.api+"/guest/nickname", jar, nicknameBody(tc.name)).
			problem(t, http.StatusBadRequest)
		if p.Code != tc.code {
			t.Errorf("filtered name %q: got %q (%q), want %q", tc.name, p.Code, p.Detail, tc.code)
		}
	}

	// Reserved names are refused regardless of case, accents, repeated spaces or zero-width chars.
	for _, reserved := range []string{
		"Admin", "Ad\u200bmin", "ADMINISTRATOR", "Quản trị", "quan   tri", "QUẢN TRỊ VIÊN",
		"Ban   quản  trị", "mod", "Moderator", "Hệ thống", "system",
		"Support", "ho   tro", "Fast  Track",
	} {
		p := send(t, http.MethodPut, svc.api+"/guest/nickname", jar, nicknameBody(reserved)).
			problem(t, http.StatusBadRequest)
		if p.Code != "GUEST_NICKNAME_RESERVED" {
			t.Errorf("reserved name %q: got %q (%q), want GUEST_NICKNAME_RESERVED", reserved, p.Code, p.Detail)
		}
	}

	// A name matching a signed-in account's display_name (different case, accents, spaces) is refused.
	memberAuth := bearer(signIn(t, svc, "real.member."+token()+"@example.com").Token)
	send(t, http.MethodPut, svc.api+"/accounts/me", memberAuth, profileBody("Nguyễn Đức Anh", "")).
		decode(t, http.StatusOK, &struct{}{})

	p := send(t, http.MethodPut, svc.api+"/guest/nickname", jar, nicknameBody("  nguyen   duc  anh  ")).
		problem(t, http.StatusConflict)
	if p.Code != "GUEST_NICKNAME_TAKEN" {
		t.Errorf("taken name: got %q (%q), want GUEST_NICKNAME_TAKEN", p.Code, p.Detail)
	}

	// 1 character and 41 characters are refused.
	for _, bad := range []string{"", " ", "A", strings.Repeat("a", 41)} {
		p := send(t, http.MethodPut, svc.api+"/guest/nickname", jar, nicknameBody(bad)).
			problem(t, http.StatusBadRequest)
		if p.Code != "GUEST_NICKNAME_INVALID" {
			t.Errorf("length-invalid name %q: got %q (%q), want GUEST_NICKNAME_INVALID", bad, p.Code, p.Detail)
		}
	}
}

func nicknameBody(name string) map[string]any {
	return map[string]any{kindNickname: name}
}

// checkMemberAnonymousNickname: a signed-in member's anonymous name is kept per
// account across browsers, never takes a browser's guest cookie name, applies
// the same validation rules as a guest, preserves earlier posts' names, carries
// no guest flag, and remains revealable by admins.
func checkMemberAnonymousNickname(t *testing.T, svc service) {
	t.Helper()

	type guestResp struct {
		Exists   bool   `json:"exists"`
		Nickname string `json:"nickname"`
	}

	const guestBrowserName = "Khách Trình Duyệt"

	// Browser 1 first writes as a guest with a custom guest name.
	first := send(t, http.MethodPost, svc.api+"/guest", nil, nil)
	guestJar := cookieHeader(t, first)
	guestJar.Set(forwardedFor, "203.0.113.81")

	var g guestResp

	send(t, http.MethodPut, svc.api+"/guest/nickname", guestJar, nicknameBody(guestBrowserName)).
		decode(t, http.StatusOK, &g)

	// Sign in as a member on browser 1 (carrying the guest cookie) and browser 2 (no guest cookie).
	email := "anon.member." + token() + "@example.com"
	memberTok := signIn(t, svc, email).Token
	browser1 := bearer(memberTok)
	browser1.Set("Cookie", guestJar.Get("Cookie"))
	browser1.Set(forwardedFor, "203.0.113.82")

	browser2 := bearer(memberTok)
	browser2.Set(forwardedFor, "203.0.113.83")

	send(t, http.MethodPut, svc.api+"/accounts/me", browser1, profileBody("Lê Minh Quân", "Nhóm Sản phẩm")).
		decode(t, http.StatusOK, &struct{}{})

	// Before setting or posting anonymously, GET /guest for the member must not return the browser's guest name.
	send(t, http.MethodGet, svc.api+"/guest", browser1, nil).decode(t, http.StatusOK, &g)

	if g.Exists || g.Nickname != "" {
		t.Errorf("new member GET /guest with guest cookie: %+v, want empty", g)
	}

	// Posting anonymously on browser 1 assigns a per-account animal nickname, never the browser's guest name.
	earlier := postIdea(t, svc, browser1, map[string]any{keyTitle: "Ẩn danh lần đầu " + token(), keyAnonymous: true})
	if earlier.Author.Kind != kindNickname || earlier.Author.Guest || earlier.Author.Name == guestBrowserName {
		t.Errorf("member anonymous post author = %+v, want non-guest nickname != %q", earlier.Author, guestBrowserName)
	}

	firstName := earlier.Author.Name

	// A second browser of the same account sees the same anonymous nickname and can reroll it.
	send(t, http.MethodGet, svc.api+"/guest", browser2, nil).decode(t, http.StatusOK, &g)

	if !g.Exists || g.Nickname != firstName {
		t.Errorf("second browser GET /guest: %+v, want %q", g, firstName)
	}

	send(t, http.MethodPost, svc.api+"/guest/reroll", browser2, nil).decode(t, http.StatusOK, &g)

	if !g.Exists || g.Nickname == firstName {
		t.Errorf("member reroll: %+v, want different from %q", g, firstName)
	}

	rerolled := g.Nickname

	send(t, http.MethodGet, svc.api+"/guest", browser1, nil).decode(t, http.StatusOK, &g)

	if g.Nickname != rerolled {
		t.Errorf("browser 1 after browser 2 reroll: %q, want %q", g.Nickname, rerolled)
	}

	checkMemberCustomAnonymousPost(t, svc, email, browser1, browser2, guestJar, guestBrowserName, earlier.ID, firstName)
}

func checkMemberCustomAnonymousPost(
	t *testing.T, svc service, email string, browser1, browser2, guestJar http.Header,
	guestBrowserName, earlierID, firstName string,
) {
	t.Helper()

	const customName = "Bút Danh Ẩn"

	var g struct {
		Exists   bool   `json:"exists"`
		Nickname string `json:"nickname"`
	}

	// Setting a custom anonymous name trims, saves per account, and is used on new anonymous posts and comments.
	send(t, http.MethodPut, svc.api+"/guest/nickname", browser1, nicknameBody("  "+customName+"  ")).
		decode(t, http.StatusOK, &g)

	if !g.Exists || g.Nickname != customName {
		t.Fatalf("member set nickname: %+v, want %s", g, customName)
	}

	send(t, http.MethodGet, svc.api+"/guest", browser2, nil).decode(t, http.StatusOK, &g)

	if g.Nickname != customName {
		t.Errorf("browser 2 after custom name: %q, want %s", g.Nickname, customName)
	}

	after := postIdea(t, svc, browser2, map[string]any{keyTitle: "Ẩn danh tên tự đặt " + token(), keyAnonymous: true})
	if after.Author.Kind != kindNickname || after.Author.Name != customName || after.Author.Guest {
		t.Errorf("member custom anonymous post author = %+v, want non-guest %s", after.Author, customName)
	}

	var anonComment commentResp

	send(t, http.MethodPost, svc.api+"/ideas/"+after.ID+"/comments", browser2, map[string]any{
		keyBody: "Bình luận ẩn danh", keyAnonymous: true,
	}).decode(t, http.StatusCreated, &anonComment)

	if anonComment.Author.Kind != kindNickname || anonComment.Author.Name != customName || anonComment.Author.Guest {
		t.Errorf("member anonymous comment author = %+v, want non-guest %s", anonComment.Author, customName)
	}

	// Earlier post keeps the name it was written under.
	var readEarlier ideaResp

	send(t, http.MethodGet, svc.api+"/ideas/"+earlierID, browser2, nil).decode(t, http.StatusOK, &readEarlier)

	if readEarlier.Author.Name != firstName {
		t.Errorf("earlier post now shows %q, want %q", readEarlier.Author.Name, firstName)
	}

	checkMemberAnonymousRevealAndRefusals(t, svc, email, after.ID, browser1, guestJar, guestBrowserName)
}

func checkMemberAnonymousRevealAndRefusals(
	t *testing.T, svc service, email, ideaID string, browser1, guestJar http.Header, guestBrowserName string,
) {
	t.Helper()

	var g struct {
		Exists   bool   `json:"exists"`
		Nickname string `json:"nickname"`
	}

	// Admin still reveals the real account behind the anonymous post.
	var revealed struct {
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
	}

	adminAuth := newAdmin(t, svc, "member.anon.admin@example.com")
	send(t, http.MethodPost, svc.api+"/admin/ideas/"+ideaID+"/author-reveals", adminAuth, map[string]any{
		keyReason: reasonCheck,
	}).decode(t, http.StatusOK, &revealed)

	if revealed.Email != email || revealed.DisplayName != "Lê Minh Quân" {
		t.Errorf("revealed author = %+v, want %s / Lê Minh Quân", revealed, email)
	}

	// Browser 1's guest cookie still has its own guest nickname when signed out.
	send(t, http.MethodGet, svc.api+"/guest", guestJar, nil).decode(t, http.StatusOK, &g)

	if g.Nickname != guestBrowserName {
		t.Errorf("browser guest cookie after member changes: %q, want %s", g.Nickname, guestBrowserName)
	}

	// Same validation rules apply: filtered, reserved, taken (including own display_name), 1- and 41-char refused.
	checkGuestNicknameRefusals(t, svc, browser1)

	if p := send(t, http.MethodPut, svc.api+"/guest/nickname", browser1, nicknameBody("  le   minh  quan  ")).
		problem(t, http.StatusConflict); p.Code != "GUEST_NICKNAME_TAKEN" {
		t.Errorf("own display name as anonymous nickname: got %q, want GUEST_NICKNAME_TAKEN", p.Code)
	}
}

// checkMemberAnonymousNicknameLazy: voting, posting named ideas and posting
// named comments create no guest_account_nicknames row; an anonymous idea or
// anonymous comment creates one.
func checkMemberAnonymousNicknameLazy(t *testing.T, svc service) {
	t.Helper()

	seedAuth := http.Header{forwardedFor: {"203.0.113.84"}}
	target := postIdea(t, svc, seedAuth, map[string]any{keyTitle: "Ý tưởng để bình chọn " + token()})

	s := signIn(t, svc, "lazy.member."+token()+"@example.com")
	auth := bearer(s.Token)
	auth.Set(forwardedFor, "203.0.113.85")

	send(t, http.MethodPut, svc.api+"/accounts/me", auth, profileBody("Phạm Gia Huy", "Nhóm Sản phẩm")).
		decode(t, http.StatusOK, &struct{}{})

	// Voting, unvoting, a named idea and a named comment must not create an account nickname row.
	send(t, http.MethodPut, svc.api+"/ideas/"+target.ID+"/vote", auth, nil).decode(t, http.StatusOK, &struct{}{})
	send(t, http.MethodDelete, svc.api+"/ideas/"+target.ID+"/vote", auth, nil).decode(t, http.StatusOK, &struct{}{})
	assertAccountNicknameRows(t, svc, s.Account.ID, 0, "after vote/unvote")

	named := postIdea(t, svc, auth, map[string]any{keyTitle: "Ý tưởng hiện tên " + token()})
	if named.Author.Kind != "member" || named.Author.Name != "Phạm Gia Huy" {
		t.Errorf("named idea author = %+v, want member Phạm Gia Huy", named.Author)
	}

	var namedComment commentResp

	send(t, http.MethodPost, svc.api+"/ideas/"+target.ID+"/comments", auth, map[string]any{
		keyBody: "Bình luận hiện tên",
	}).decode(t, http.StatusCreated, &namedComment)

	if namedComment.Author.Kind != "member" || namedComment.Author.Name != "Phạm Gia Huy" {
		t.Errorf("named comment author = %+v, want member Phạm Gia Huy", namedComment.Author)
	}

	assertAccountNicknameRows(t, svc, s.Account.ID, 0, "after named idea and comment")
	assertGuestNickname(t, svc, auth, false, "")

	// An anonymous idea creates the account's nickname row.
	anonIdea := postIdea(t, svc, auth, map[string]any{keyTitle: "Ý tưởng ẩn danh " + token(), keyAnonymous: true})
	if anonIdea.Author.Kind != kindNickname || anonIdea.Author.Name == "" || anonIdea.Author.Guest {
		t.Errorf("anonymous idea author = %+v, want non-guest nickname", anonIdea.Author)
	}

	assertAccountNicknameRows(t, svc, s.Account.ID, 1, "after anonymous idea")
	assertGuestNickname(t, svc, auth, true, anonIdea.Author.Name)

	// A second member whose first anonymous write is a comment also gets one row lazily.
	s2 := signIn(t, svc, "lazy.commenter."+token()+"@example.com")
	auth2 := bearer(s2.Token)
	auth2.Set(forwardedFor, "203.0.113.86")

	var anonComment commentResp

	send(t, http.MethodPost, svc.api+"/ideas/"+target.ID+"/comments", auth2, map[string]any{
		keyBody: "Bình luận ẩn danh đầu tiên", keyAnonymous: true,
	}).decode(t, http.StatusCreated, &anonComment)

	if anonComment.Author.Kind != kindNickname || anonComment.Author.Name == "" || anonComment.Author.Guest {
		t.Errorf("anonymous comment author = %+v, want non-guest nickname", anonComment.Author)
	}

	assertAccountNicknameRows(t, svc, s2.Account.ID, 1, "after anonymous comment")
}

// checkMemberEmptyDisplayNameFallback: a member with an empty display name who
// posts or comments by name shows the email local part as a non-guest member
// and never leaks "@" in any public response; anonymous posts and members with
// a display name are unchanged.
func checkMemberEmptyDisplayNameFallback(t *testing.T, svc service) {
	t.Helper()

	tok := token()
	local := "lan.nguyen." + tok
	email := local + "@mail.example.com"
	auth := bearer(signIn(t, svc, email).Token)
	auth.Set(forwardedFor, "203.0.113.87")

	title := "Ý tưởng thành viên chưa đặt tên " + tok
	createResp := send(t, http.MethodPost, svc.api+"/ideas", auth, map[string]any{keyTitle: title})
	assertNoAt(t, "create named idea", createResp)

	var created ideaResp
	createResp.decode(t, http.StatusCreated, &created)
	assertMemberAuthor(t, "create named idea", created.Author.Kind, created.Author.Name, created.Author.Team, created.Author.Guest, local, "")

	getResp := send(t, http.MethodGet, svc.api+"/ideas/"+created.ID, nil, nil)
	assertNoAt(t, "get named idea", getResp)

	var fetched ideaResp
	getResp.decode(t, http.StatusOK, &fetched)
	assertMemberAuthor(t, "get named idea", fetched.Author.Kind, fetched.Author.Name, fetched.Author.Team, fetched.Author.Guest, local, "")

	listResp := send(t, http.MethodGet, svc.api+"/ideas?q="+tok, nil, nil)
	assertNoAt(t, "list named ideas", listResp)

	var page ideaPage
	listResp.decode(t, http.StatusOK, &page)

	if len(page.Items) != 1 {
		t.Fatalf("list named ideas: got %d items, want 1", len(page.Items))
	}

	assertMemberAuthor(t, "list named idea", page.Items[0].Author.Kind, page.Items[0].Author.Name, page.Items[0].Author.Team, page.Items[0].Author.Guest, local, "")

	commentRespRaw := send(t, http.MethodPost, svc.api+"/ideas/"+created.ID+"/comments", auth, map[string]any{
		keyBody: "Bình luận thành viên chưa đặt tên " + tok,
	})
	assertNoAt(t, "create named comment", commentRespRaw)

	var createdComment commentResp
	commentRespRaw.decode(t, http.StatusCreated, &createdComment)
	assertMemberAuthor(t, "create named comment", createdComment.Author.Kind, createdComment.Author.Name, createdComment.Author.Team, createdComment.Author.Guest, local, "")

	commentsRespRaw := send(t, http.MethodGet, svc.api+"/ideas/"+created.ID+"/comments", nil, nil)
	assertNoAt(t, "list named comments", commentsRespRaw)

	var comments struct {
		Items []commentResp `json:"items"`
	}
	commentsRespRaw.decode(t, http.StatusOK, &comments)

	if len(comments.Items) != 1 {
		t.Fatalf("list named comments: got %d items, want 1", len(comments.Items))
	}

	assertMemberAuthor(t, "list named comment", comments.Items[0].Author.Kind, comments.Items[0].Author.Name, comments.Items[0].Author.Team, comments.Items[0].Author.Guest, local, "")

	joinResp := send(t, http.MethodPut, svc.api+"/ideas/"+created.ID+"/join", auth, nil)
	assertNoAt(t, "join idea", joinResp)

	var joined struct {
		Members []struct {
			Name string `json:"name"`
		} `json:"members"`
	}
	joinResp.decode(t, http.StatusOK, &joined)

	if len(joined.Members) != 1 || joined.Members[0].Name != local {
		t.Errorf("joiners of a nameless member = %+v, want one named %q", joined.Members, local)
	}

	checkMemberEmptyDisplayNameVariants(t, svc, auth, created.ID, local, tok)
}

func checkMemberEmptyDisplayNameVariants(t *testing.T, svc service, auth http.Header, ideaID, local, tok string) {
	t.Helper()

	// Anonymous writes by the same nameless member still show a non-guest nickname and never "@".
	anonIdeaResp := send(t, http.MethodPost, svc.api+"/ideas", auth, map[string]any{
		keyTitle:     "Ý tưởng ẩn danh thành viên chưa đặt tên " + tok,
		keyAnonymous: true,
	})
	assertNoAt(t, "create anonymous idea", anonIdeaResp)

	var anonIdea ideaResp
	anonIdeaResp.decode(t, http.StatusCreated, &anonIdea)

	if anonIdea.Author.Kind != kindNickname || anonIdea.Author.Name == "" || anonIdea.Author.Name == local || anonIdea.Author.Guest {
		t.Errorf("anonymous idea author = %+v, want non-guest nickname != %q", anonIdea.Author, local)
	}

	anonCommentResp := send(t, http.MethodPost, svc.api+"/ideas/"+ideaID+"/comments", auth, map[string]any{
		keyBody:      "Bình luận ẩn danh " + tok,
		keyAnonymous: true,
	})
	assertNoAt(t, "create anonymous comment", anonCommentResp)

	var anonComment commentResp
	anonCommentResp.decode(t, http.StatusCreated, &anonComment)

	if anonComment.Author.Kind != kindNickname || anonComment.Author.Name == "" || anonComment.Author.Name == local || anonComment.Author.Guest {
		t.Errorf("anonymous comment author = %+v, want non-guest nickname != %q", anonComment.Author, local)
	}

	// Once a display name is set, named reads and writes show it unchanged.
	send(t, http.MethodPut, svc.api+"/accounts/me", auth, profileBody("Trần Lan", "Nhóm Sản phẩm")).
		decode(t, http.StatusOK, &struct{}{})

	afterIdeaResp := send(t, http.MethodGet, svc.api+"/ideas/"+ideaID, nil, nil)
	assertNoAt(t, "get idea after setting display name", afterIdeaResp)

	var afterIdea ideaResp
	afterIdeaResp.decode(t, http.StatusOK, &afterIdea)
	assertMemberAuthor(t, "get idea after display name", afterIdea.Author.Kind, afterIdea.Author.Name, afterIdea.Author.Team, afterIdea.Author.Guest, "Trần Lan", "Nhóm Sản phẩm")

	afterCommentResp := send(t, http.MethodPost, svc.api+"/ideas/"+ideaID+"/comments", auth, map[string]any{
		keyBody: "Bình luận sau khi đặt tên " + tok,
	})
	assertNoAt(t, "create comment after display name", afterCommentResp)

	var afterComment commentResp
	afterCommentResp.decode(t, http.StatusCreated, &afterComment)
	assertMemberAuthor(t, "create comment after display name", afterComment.Author.Kind, afterComment.Author.Name, afterComment.Author.Team, afterComment.Author.Guest, "Trần Lan", "Nhóm Sản phẩm")
}

func assertNoAt(t *testing.T, label string, resp response) {
	t.Helper()

	if bytes.Contains(resp.body, []byte("@")) {
		t.Errorf("%s: response leaked '@': %s", label, resp.body)
	}
}

func assertMemberAuthor(t *testing.T, label, kind, name, team string, guest bool, wantName, wantTeam string) {
	t.Helper()

	if kind != kindMember || name != wantName || team != wantTeam || guest {
		t.Errorf("%s: author = {Kind:%q Name:%q Team:%q Guest:%v}, want {Kind:%q Name:%q Team:%q Guest:false}",
			label, kind, name, team, guest, kindMember, wantName, wantTeam)
	}
}

func assertAccountNicknameRows(t *testing.T, svc service, accountID string, want int, phase string) {
	t.Helper()

	const q = "SELECT count(*) FROM guest_account_nicknames WHERE account_id = $1"
	if n := countRows(t, svc, q, accountID); n != want {
		t.Errorf("%s: %d guest_account_nicknames rows, want %d", phase, n, want)
	}
}

func assertGuestNickname(t *testing.T, svc service, auth http.Header, wantExists bool, wantName string) {
	t.Helper()

	var g struct {
		Exists   bool   `json:"exists"`
		Nickname string `json:"nickname"`
	}

	send(t, http.MethodGet, svc.api+"/guest", auth, nil).decode(t, http.StatusOK, &g)

	if g.Exists != wantExists || g.Nickname != wantName {
		t.Errorf("GET /guest = %+v, want exists=%v nickname=%q", g, wantExists, wantName)
	}
}

// checkIdeaLimitPerNetwork: one network posting more ideas than its limit
// in an hour is refused with a wait; another network is not.
func checkIdeaLimitPerNetwork(t *testing.T, svc service) {
	t.Helper()

	from := func(address string) http.Header { return http.Header{forwardedFor: {address}} }

	for range ideasPerHourInTests {
		postIdea(t, svc, from("203.0.113.40"), map[string]any{keyTitle: "Giới hạn " + token()})
	}

	checkTooMany(t, "one idea too many", send(t, http.MethodPost, svc.api+"/ideas", from("203.0.113.40"), map[string]any{keyTitle: "Thêm một"}))

	postIdea(t, svc, from("203.0.113.41"), map[string]any{keyTitle: "Mạng khác " + token()})
}

// checkSiteSettings: anyone reads the site's words, shipped with the
// neutral defaults.
func checkSiteSettings(t *testing.T, svc service) {
	t.Helper()

	var s struct {
		ProductName string `json:"productName"`
		HeroTitle   string `json:"heroTitle"`
	}

	send(t, http.MethodGet, svc.api+"/site-settings", nil, nil).decode(t, http.StatusOK, &s)

	if s.ProductName != "Technology Fast Track" || s.HeroTitle != "Có ý tưởng công nghệ? Đưa nó đi nhanh hơn." {
		t.Errorf("site settings %+v", s)
	}
}

// checkSeed: the sample command adds neutral challenges and ideas once.
func checkSeed(t *testing.T, svc service) {
	t.Helper()

	if out := runCommand(t, svc, "seed", "-sample"); !strings.HasPrefix(out, "added 3 challenges, 6 ideas and ") {
		t.Errorf("seed: %q", out)
	}

	if out := runCommand(t, svc, "seed", "-sample"); !strings.Contains(out, "there already") {
		t.Errorf("seed again: %q", out)
	}

	if n := countRows(t, svc, `SELECT count(*) FROM idea_ideas i
		WHERE vote_count <> (SELECT count(*) FROM idea_votes v WHERE v.idea_id = i.id)`); n != 0 {
		t.Errorf("%d ideas whose count is not their votes", n)
	}
}

// checkVotes votes on idea as its guest, another guest and an account.
func checkVotes(t *testing.T, svc service, idea ideaResp, jar http.Header) {
	t.Helper()

	voteURL := svc.api + "/ideas/" + idea.ID + "/vote"

	var vote struct {
		VoteCount int  `json:"voteCount"`
		Voted     bool `json:"voted"`
	}

	for range 2 {
		send(t, http.MethodPut, voteURL, jar, nil).decode(t, http.StatusOK, &vote)
	}

	if vote.VoteCount != 1 || !vote.Voted {
		t.Errorf("the same guest voting twice: %+v", vote)
	}

	if n := countRows(t, svc, "SELECT count(*) FROM idea_votes WHERE idea_id = $1", idea.ID); n != 1 {
		t.Errorf("%d votes kept, want 1", n)
	}

	got := send(t, http.MethodGet, svc.api+"/ideas/"+idea.ID, jar, nil)

	var read ideaResp

	got.decode(t, http.StatusOK, &read)

	if !read.Voted || read.VoteCount != 1 {
		t.Errorf("the voter reads %+v", read)
	}

	send(t, http.MethodPut, voteURL, guestCookie(t, svc), nil).decode(t, http.StatusOK, &vote)

	if vote.VoteCount != 2 {
		t.Errorf("a second guest: %d upvotes", vote.VoteCount)
	}

	member := bearer(signIn(t, svc, "voter@example.com").Token)
	for range 2 {
		send(t, http.MethodPut, voteURL, member, nil).decode(t, http.StatusOK, &vote)
	}

	if vote.VoteCount != 3 {
		t.Errorf("an account voting twice: %d upvotes, want 3", vote.VoteCount)
	}

	send(t, http.MethodDelete, voteURL, jar, nil).decode(t, http.StatusOK, &vote)

	if vote.VoteCount != 2 || vote.Voted {
		t.Errorf("after taking it back: %+v", vote)
	}
}

// checkReveal reveals the author of hidden as an admin, after a refused
// reveal without a reason and by a member.
func checkReveal(t *testing.T, svc service, named, hidden ideaResp, other http.Header, tok string) {
	t.Helper()

	admin := newAdmin(t, svc, "reveal.admin@example.com")
	revealURL := svc.api + "/admin/ideas/" + hidden.ID + "/author-reveals"

	if p := send(t, http.MethodPost, revealURL, admin, map[string]string{keyReason: ""}).problem(t, http.StatusBadRequest); p.Code == "" {
		t.Error("a reveal without a reason was not refused")
	}

	if n := countRows(t, svc, "SELECT count(*) FROM audit_events WHERE action = 'author.reveal' AND resource_id = $1", hidden.ID); n != 0 {
		t.Errorf("%d reveals recorded before one was made", n)
	}

	if p := send(t, http.MethodPost, revealURL, other, map[string]string{keyReason: "Tò mò"}).problem(t, http.StatusForbidden); p.Code != codeAdminRequired {
		t.Errorf("a member revealing: %s", p.Code)
	}

	var account struct {
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
	}

	resp := send(t, http.MethodPost, revealURL, admin, map[string]string{keyReason: "Bài bị báo cáo lộ thông tin"})
	resp.decode(t, http.StatusOK, &account)

	if account.Email != "anonymous.author@example.com" || account.DisplayName != "Phạm Minh" {
		t.Errorf("revealed %+v", account)
	}

	if n := countRows(t, svc, `SELECT count(*) FROM audit_events
		WHERE action = 'author.reveal' AND resource_type = 'idea' AND resource_id = $1
		AND actor_label = 'reveal.admin@example.com' AND details->>'reason' = 'Bài bị báo cáo lộ thông tin'
		AND request_id = $2`, hidden.ID, resp.header.Get("X-Request-Id")); n != 1 {
		t.Errorf("%d audit rows for the reveal, want 1", n)
	}

	if p := send(t, http.MethodPost, svc.api+"/admin/ideas/"+named.ID+"/author-reveals", admin,
		map[string]string{keyReason: reasonCheck}).problem(t, http.StatusConflict); p.Code != "IDEA_NOT_ANONYMOUS" {
		t.Errorf("revealing a named idea: %s", p.Code)
	}

	byGuest := postIdea(t, svc, nil, map[string]any{keyTitle: "Khách " + tok})
	if p := send(t, http.MethodPost, svc.api+"/admin/ideas/"+byGuest.ID+"/author-reveals", admin,
		map[string]string{keyReason: reasonCheck}).problem(t, http.StatusConflict); p.Code != "IDEA_AUTHOR_IS_GUEST" {
		t.Errorf("revealing a guest's idea: %s", p.Code)
	}
}

// checkHiddenIdea hides idea and shows it again with hide, after its
// comments were checked.
func checkHiddenIdea(t *testing.T, svc service, admin http.Header, idea ideaResp, tok string, hide func(string, bool), comments func(http.Header) []commentResp, c commentResp) {
	t.Helper()

	hide("/admin/ideas/"+idea.ID+"/hidden", true)

	if p := send(t, http.MethodGet, svc.api+"/ideas/"+idea.ID, nil, nil).problem(t, http.StatusNotFound); p.Code != "IDEA_NOT_FOUND" {
		t.Errorf("a guest reads the hidden idea: %s", p.Code)
	}

	if p := listIdeas(t, svc, nil, "q="+tok); len(p.Items) != 0 {
		t.Errorf("the hidden idea is in a guest's feed: %+v", p.Items)
	}

	if p := send(t, http.MethodPut, svc.api+"/ideas/"+idea.ID+"/vote", nil, nil).problem(t, http.StatusNotFound); p.Code != "IDEA_NOT_FOUND" {
		t.Errorf("voting on the hidden idea: %s", p.Code)
	}

	if p := listIdeas(t, svc, admin, "q="+tok); len(p.Items) != 1 || !p.Items[0].Hidden {
		t.Errorf("an admin's feed: %+v", p.Items)
	}

	if p := listIdeas(t, svc, admin, ""); len(p.Items) == 0 {
		t.Error("the admin's feed is empty")
	}

	var adminPage ideaPage

	send(t, http.MethodGet, svc.api+"/admin/ideas?hidden=true&q="+tok, admin, nil).decode(t, http.StatusOK, &adminPage)

	if len(adminPage.Items) != 1 {
		t.Errorf("the admin list of hidden ideas: %+v", adminPage.Items)
	}

	var firstPage ideaPage

	send(t, http.MethodGet, svc.api+"/admin/ideas?limit=1&sort=new", admin, nil).decode(t, http.StatusOK, &firstPage)

	if len(firstPage.Items) != 1 || firstPage.NextCursor == "" {
		t.Errorf("the admin list by one: %d items, cursor %q", len(firstPage.Items), firstPage.NextCursor)
	}

	hide("/admin/ideas/"+idea.ID+"/hidden", false)
	hide("/admin/comments/"+c.ID+"/hidden", false)

	if got := comments(nil); len(got) != 1 || got[0].Hidden {
		t.Errorf("after showing again a guest reads %+v", got)
	}
}

// checkFeedFilters filters the ideas of tok by status and challenge, and
// searches their descriptions.
func checkFeedFilters(t *testing.T, svc service, admin http.Header, ids []string, tok string, order func(ideaPage) []string) {
	t.Helper()

	var moved ideaResp

	send(t, http.MethodPut, svc.api+"/admin/ideas/"+ids[0]+"/status", admin, map[string]string{keyStatus: "planned"}).
		decode(t, http.StatusOK, &moved)

	if moved.Status != "planned" {
		t.Errorf("status %q", moved.Status)
	}

	planned := listIdeas(t, svc, nil, "status=planned&q="+tok)
	if got := order(planned); len(got) != 1 || got[0] != ids[0] {
		t.Errorf("filtered by status: %v", got)
	}

	checkFeedFacets(t, svc, planned, tok)

	if got := listIdeas(t, svc, nil, "free=true&q="+tok); len(got.Items) != 3 || len(got.Items[0].Needs) != 2 {
		t.Errorf("free ideas: %+v", got.Items)
	}

	// Full text finds a word of the description too.
	if got := listIdeas(t, svc, nil, "q="+tok+"+tự+động"); len(got.Items) != 3 {
		t.Errorf("search by description: %d", len(got.Items))
	}

	var stats struct {
		Ideas, Upvotes int
	}

	send(t, http.MethodGet, svc.api+"/ideas/stats", nil, nil).decode(t, http.StatusOK, &stats)

	if stats.Ideas < 3 || stats.Upvotes < 4 {
		t.Errorf("stats %+v", stats)
	}
}

func checkFeedFacets(t *testing.T, svc service, planned ideaPage, tok string) {
	t.Helper()

	if planned.Facets == nil || planned.Facets.Total != 1 || planned.Facets.Statuses["planned"] != 1 || planned.Facets.Statuses["new"] != 2 {
		t.Errorf("planned facets: %+v, want total=1 planned=1 new=2", planned.Facets)
	}

	all := listIdeas(t, svc, nil, "q="+tok)
	if all.Facets == nil || all.Facets.Total != 3 || all.Facets.Statuses["planned"] != 1 || all.Facets.Statuses["new"] != 2 {
		t.Errorf("all facets: %+v, want total=3 planned=1 new=2", all.Facets)
	}
}

// checkChallengeIdeas posts an idea for c, counts it, closes c and finds it
// refusing ideas.
func checkChallengeIdeas(t *testing.T, svc service, admin http.Header, c challengeResp, tok string) {
	t.Helper()

	idea := postIdea(t, svc, nil, map[string]any{keyTitle: "Trả lời đề " + tok, "challengeId": c.ID})
	if idea.Challenge == nil || idea.Challenge.Slug != c.Slug {
		t.Errorf("the idea's challenge: %+v", idea.Challenge)
	}

	send(t, http.MethodGet, svc.api+"/challenges/"+c.Slug, nil, nil).decode(t, http.StatusOK, &c)

	if c.IdeaCount != 1 {
		t.Errorf("idea count %d", c.IdeaCount)
	}

	if got := listIdeas(t, svc, nil, "challengeId="+c.ID); len(got.Items) != 1 || got.Items[0].ID != idea.ID {
		t.Errorf("the challenge's ideas: %+v", got.Items)
	}

	checkChallengeClosing(t, svc, admin, c, tok)
}

// checkReportsListed finds the reports of idea and c in the admin list.
func checkReportsListed(t *testing.T, svc service, idea ideaResp, c commentResp) {
	t.Helper()

	admin := newAdmin(t, svc, "reports.admin@example.com")

	var reports struct {
		Items []struct {
			TargetType string `json:"targetType"`
			TargetID   string `json:"targetId"`
			IdeaID     string `json:"ideaId"`
			TargetText string `json:"targetText"`
			Reason     string `json:"reason"`
			Note       string `json:"note"`
		} `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/admin/reports?limit=100", admin, nil).decode(t, http.StatusOK, &reports)

	seen := map[string]bool{}

	for _, r := range reports.Items {
		switch r.TargetID {
		case idea.ID:
			seen["idea"] = r.TargetText == idea.Title && r.Reason == "spam"
		case c.ID:
			seen["comment"] = r.IdeaID == idea.ID && r.Reason == "personal_info" && r.Note == "Có tên người thật"
		}
	}

	if !seen["idea"] || !seen["comment"] {
		t.Errorf("the reports listed: %+v", reports.Items)
	}

	checkReportsDismissed(t, svc, admin, idea)
}

// checkReportsDismissed dismisses the reports of idea, finds them gone from
// the list and a second dismissal refused.
func checkReportsDismissed(t *testing.T, svc service, admin http.Header, idea ideaResp) {
	t.Helper()

	dismissal := map[string]string{"targetType": "idea", "targetId": idea.ID}
	if r := send(t, http.MethodPost, svc.api+"/admin/reports/dismissals", admin, dismissal); r.status != http.StatusNoContent {
		t.Fatalf("dismissing: %d %s", r.status, r.body)
	}

	var reports struct {
		Items []struct {
			TargetID string `json:"targetId"`
		} `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/admin/reports?limit=100", admin, nil).decode(t, http.StatusOK, &reports)

	for _, r := range reports.Items {
		if r.TargetID == idea.ID {
			t.Errorf("a dismissed report is still listed: %+v", r)
		}
	}

	if p := send(t, http.MethodPost, svc.api+"/admin/reports/dismissals", admin, dismissal).problem(t, http.StatusNotFound); p.Code != "MODERATION_NO_OPEN_REPORTS" {
		t.Errorf("a second dismissal: %s", p.Code)
	}

	checkAuditTrailListed(t, svc, admin, idea)
}

// checkAuditTrailListed finds the dismissal of idea's reports in the audit
// trail admins read, one page at a time.
func checkAuditTrailListed(t *testing.T, svc service, admin http.Header, idea ideaResp) {
	t.Helper()

	var trail struct {
		Items []struct {
			Action        string         `json:"action"`
			ActorLabel    string         `json:"actorLabel"`
			ResourceID    string         `json:"resourceId"`
			ResourceLabel string         `json:"resourceLabel"`
			Details       map[string]any `json:"details"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}

	send(t, http.MethodGet, svc.api+"/admin/audit-events?limit=100", admin, nil).decode(t, http.StatusOK, &trail)

	found := false
	for _, e := range trail.Items {
		found = found || (e.Action == "report.dismiss" && e.ResourceID == idea.ID && e.ResourceLabel == idea.Title &&
			e.ActorLabel == "reports.admin@example.com" && e.Details["reports"] == float64(1))
	}

	if !found {
		t.Errorf("the audit trail lacks the dismissal: %+v", trail.Items)
	}

	var first struct {
		Items      []json.RawMessage `json:"items"`
		NextCursor string            `json:"nextCursor"`
	}

	send(t, http.MethodGet, svc.api+"/admin/audit-events?limit=1", admin, nil).decode(t, http.StatusOK, &first)

	if len(first.Items) != 1 || first.NextCursor == "" {
		t.Errorf("the first page of one: %d items, cursor %q", len(first.Items), first.NextCursor)
	}

	if p := send(t, http.MethodGet, svc.api+"/admin/audit-events?cursor=bad!", admin, nil).problem(t, http.StatusBadRequest); p.Code == "" {
		t.Error("a bad cursor was not refused")
	}
}

// checkChallengeClosing finds c in the list, refuses deleting it with ideas,
// closes it and finds it refusing ideas.
func checkChallengeClosing(t *testing.T, svc service, admin http.Header, c challengeResp, tok string) {
	t.Helper()

	var list struct {
		Items []challengeResp `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/challenges", nil, nil).decode(t, http.StatusOK, &list)

	found := false
	for _, each := range list.Items {
		found = found || (each.ID == c.ID && each.IdeaCount == 1 && each.CoverURL != "")
	}

	if !found {
		t.Errorf("the list lacks the challenge: %+v", list.Items)
	}

	if p := send(t, http.MethodDelete, svc.api+"/admin/challenges/"+c.ID, admin, nil).problem(t, http.StatusConflict); p.Code != "CHALLENGE_HAS_IDEAS" {
		t.Errorf("deleting a challenge with ideas: %s", p.Code)
	}

	send(t, http.MethodPut, svc.api+"/admin/challenges/"+c.ID, admin, map[string]any{
		keyTitle: "Đề bài " + tok + " Dữ liệu mở", "slug": c.Slug, keyStatus: "closed",
	}).decode(t, http.StatusOK, &c)

	if p := send(t, http.MethodPost, svc.api+"/ideas", nil, map[string]any{keyTitle: "Muộn " + tok, "challengeId": c.ID}).
		problem(t, http.StatusConflict); p.Code != "CHALLENGE_CLOSED" {
		t.Errorf("an idea for a closed challenge: %s", p.Code)
	}

	if p := send(t, http.MethodGet, svc.api+"/challenges/khong-co-de-nay", nil, nil).problem(t, http.StatusNotFound); p.Code != "CHALLENGE_NOT_FOUND" {
		t.Errorf("an unknown challenge: %s", p.Code)
	}
}

// checkFeedPages reads the three ideas of tok two at a time.
func checkFeedPages(t *testing.T, svc service, admin http.Header, ids []string, tok string, order func(ideaPage) []string) {
	t.Helper()

	first := listIdeas(t, svc, nil, "sort=new&limit=2&q="+tok)
	if len(first.Items) != 2 || first.NextCursor == "" || first.Facets == nil || first.Facets.Total != 3 {
		t.Fatalf("the first page: %+v", first)
	}

	second := listIdeas(t, svc, nil, "sort=new&limit=2&q="+tok+"&cursor="+first.NextCursor)
	if len(second.Items) != 1 || second.Items[0].ID != ids[0] || second.NextCursor != "" || second.Facets != nil {
		t.Errorf("the second page: %+v", second)
	}

	if p := send(t, http.MethodGet, svc.api+"/ideas?cursor=bad!", nil, nil).problem(t, http.StatusBadRequest); p.Code == "" {
		t.Error("a bad cursor was not refused")
	}

	checkFeedFilters(t, svc, admin, ids, tok, order)
}

// checkVotesMergeOnSignIn: a browser's guest upvotes become the account's
// when it signs in there; an idea both had upvoted keeps one upvote, and a
// second sign-in moves nothing more. Signed in, the browser votes as the
// account only, and every stored count matches the votes kept.
func checkVotesMergeOnSignIn(t *testing.T, svc service) {
	t.Helper()

	author := guestCookie(t, svc)
	guestOnly := postIdea(t, svc, author, map[string]any{keyTitle: "Chỉ khách upvote " + token()})
	both := postIdea(t, svc, author, map[string]any{keyTitle: "Cả hai upvote " + token()})
	accountOnly := postIdea(t, svc, author, map[string]any{keyTitle: "Chỉ tài khoản upvote " + token()})
	later := postIdea(t, svc, author, map[string]any{keyTitle: "Upvote sau khi đăng nhập " + token()})

	email := "merge." + token() + "@example.com"
	elsewhere := bearer(signIn(t, svc, email).Token)
	jar := guestCookie(t, svc)
	guestID, _, _ := strings.Cut(strings.TrimPrefix(jar.Get("Cookie"), "fasttrack_guest="), ".")

	vote := func(header http.Header, i ideaResp) {
		t.Helper()
		send(t, http.MethodPut, svc.api+"/ideas/"+i.ID+"/vote", header, nil).decode(t, http.StatusOK, &struct{}{})
	}

	vote(jar, guestOnly)
	vote(jar, both)
	vote(elsewhere, both)
	vote(elsewhere, accountOnly)

	read := func(header http.Header, i ideaResp) ideaResp {
		t.Helper()

		var got ideaResp

		send(t, http.MethodGet, svc.api+"/ideas/"+i.ID, header, nil).decode(t, http.StatusOK, &got)

		return got
	}

	if got := read(jar, both); got.VoteCount != 2 {
		t.Fatalf("before signing in, %d upvotes on the idea both voted, want 2", got.VoteCount)
	}

	signedIn := func() http.Header {
		t.Helper()

		// Past the minute between two codes to one address.
		execSQL(t, svc, "UPDATE identity_sign_in_challenges SET created_at = created_at - interval '2 minutes' WHERE email = $1", email)

		id, code := requestCode(t, svc, email)

		var s session

		send(t, http.MethodPost, svc.api+"/auth/sessions", jar, codeBody(id, code)).decode(t, http.StatusCreated, &s)

		h := bearer(s.Token)
		h.Set("Cookie", jar.Get("Cookie"))

		return h
	}

	member := signedIn()

	for _, i := range []ideaResp{guestOnly, both, accountOnly} {
		if got := read(member, i); got.VoteCount != 1 || !got.Voted {
			t.Errorf("after signing in, %q: %d upvotes, voted %v; want 1, true", i.Title, got.VoteCount, got.Voted)
		}
	}

	if n := countRows(t, svc, "SELECT count(*) FROM idea_votes WHERE guest_id = $1", guestID); n != 0 {
		t.Errorf("%d guest upvotes left after signing in, want 0", n)
	}

	vote(member, later)

	if n := countRows(t, svc, "SELECT count(*) FROM idea_votes WHERE idea_id = $1 AND guest_id IS NOT NULL", later.ID); n != 0 {
		t.Errorf("signed in, the vote was kept as a guest's")
	}

	signedIn()

	for _, i := range []ideaResp{guestOnly, both, accountOnly, later} {
		if got := read(elsewhere, i); got.VoteCount != 1 || !got.Voted {
			t.Errorf("after a second sign-in, %q: %d upvotes, voted %v; want 1, true", i.Title, got.VoteCount, got.Voted)
		}
	}

	if n := countRows(t, svc, `SELECT count(*) FROM idea_ideas i
		WHERE vote_count <> (SELECT count(*) FROM idea_votes v WHERE v.idea_id = i.id)`); n != 0 {
		t.Errorf("%d ideas whose stored upvotes differ from a recount", n)
	}
}
