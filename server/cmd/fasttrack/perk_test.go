package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type perkResp struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Featured    bool   `json:"featured"`
	Status      string `json:"status"`
	Preregister bool   `json:"preregister"`
	LogoURL     string `json:"logoUrl"`
}

type perkRequestResp struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
	Perk   struct {
		ID string `json:"id"`
	} `json:"perk"`
	Idea *struct {
		ID string `json:"id"`
	} `json:"idea"`
	Requester *struct {
		Email string `json:"email"`
	} `json:"requester"`
	AdminNote string `json:"adminNote"`
}

const (
	keyPurpose     = "purpose"
	keyName        = "name"
	keyHidden      = "hidden"
	keyFeatured    = "featured"
	keyCategory    = "category"
	catTools       = "Công cụ"
	purposeTry     = "Làm thử"
	statusSoon     = "coming_soon"
	statusArchived = "archived"
	statusApproved = "approved"
)

func newPerk(t *testing.T, svc service, admin http.Header, body map[string]any) perkResp {
	t.Helper()

	var p perkResp

	send(t, http.MethodPost, svc.api+"/admin/perks", admin, body).decode(t, http.StatusCreated, &p)

	return p
}

func uploadLogo(t *testing.T, svc service, admin http.Header, id string, data []byte, contentType string) response {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, svc.api+"/admin/perks/"+id+"/logo", bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	maps.Copy(req.Header, admin)
	req.Header.Set("Content-Type", contentType)

	return do(t, req)
}

func requestPerk(t *testing.T, svc service, member http.Header, perkID string, body map[string]any) response {
	t.Helper()

	return send(t, http.MethodPost, svc.api+"/perks/"+perkID+"/requests", member, body)
}

// checkPerks: admins keep perks, one featured at most, with raster logos;
// signed-in people request them once at a time, through the content filter,
// for a visible idea; admins decide each request once, audited, and the
// requester is emailed.
func checkPerks(t *testing.T, svc service) {
	t.Helper()

	admin := newAdmin(t, svc, "perk.admin@example.com")
	tok := token()

	first := newPerk(t, svc, admin, map[string]any{
		keyName: "Perk một " + tok, "offer": "Miễn phí 3 tháng", keyCategory: "Cloud & AI", keyFeatured: true,
		"steps": []string{"Gửi yêu cầu", "Nhận mã qua email"},
	})
	second := newPerk(t, svc, admin, map[string]any{keyName: "Perk hai " + tok, keyCategory: catTools})

	var changed perkResp

	send(t, http.MethodPut, svc.api+"/admin/perks/"+second.ID, admin, map[string]any{
		keyName: second.Name, keyCategory: catTools, keyFeatured: true,
	}).decode(t, http.StatusOK, &changed)

	if !changed.Featured {
		t.Errorf("featured %+v", changed)
	}

	if n := countRows(t, svc, "SELECT count(*) FROM perk_perks WHERE featured"); n != 1 {
		t.Errorf("%d featured perks, want 1", n)
	}

	if n := countRows(t, svc, "SELECT count(*) FROM perk_perks WHERE id = $1 AND featured", first.ID); n != 0 {
		t.Error("the perk featured before is still featured")
	}

	checkFeaturingRace(t, svc, admin, first, second)
	checkPerkLogo(t, svc, admin, first)
	checkPerkRequests(t, svc, admin, first, second)
}

// checkFeaturingRace: two admins featuring two perks at once both succeed,
// the later one wins, and one perk stays featured.
func checkFeaturingRace(t *testing.T, svc service, admin http.Header, a, b perkResp) {
	t.Helper()

	feature := func(p perkResp) int {
		body, err := json.Marshal(map[string]any{keyName: p.Name, keyFeatured: true})
		if err != nil {
			return 0
		}

		req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, svc.api+"/admin/perks/"+p.ID, bytes.NewReader(body))
		if err != nil {
			return 0
		}

		maps.Copy(req.Header, admin)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(forwardedFor, nextAddress())

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0
		}

		_ = resp.Body.Close()

		return resp.StatusCode
	}

	for range 20 {
		var (
			wg       sync.WaitGroup
			statuses [2]int
		)

		wg.Go(func() { statuses[0] = feature(a) })
		wg.Go(func() { statuses[1] = feature(b) })
		wg.Wait()

		if statuses != [2]int{http.StatusOK, http.StatusOK} {
			t.Fatalf("featuring two perks at once: %v, want both 200", statuses)
		}

		if n := countRows(t, svc, "SELECT count(*) FROM perk_perks WHERE featured AND id IN ($1, $2)", a.ID, b.ID); n != 1 {
			t.Fatalf("%d of the two perks featured, want 1", n)
		}
	}
}

func checkPerkLogo(t *testing.T, svc service, admin http.Header, p perkResp) {
	t.Helper()

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if pr := uploadLogo(t, svc, admin, p.ID, svg, "image/svg+xml").problem(t, http.StatusBadRequest); pr.Code != "PERK_LOGO_INVALID" {
		t.Errorf("an SVG logo: %s", pr.Code)
	}

	var withLogo perkResp

	uploadLogo(t, svc, admin, p.ID, pngImage, "image/png").decode(t, http.StatusOK, &withLogo)

	logo := send(t, http.MethodGet, svc.base+withLogo.LogoURL, nil, nil)
	if logo.status != http.StatusOK || logo.header.Get("Content-Type") != "image/png" ||
		logo.header.Get("X-Content-Type-Options") != "nosniff" || !bytes.Equal(logo.body, pngImage) {
		t.Errorf("logo %q: %d %v", withLogo.LogoURL, logo.status, logo.header)
	}
}

func checkPerkRequests(t *testing.T, svc service, admin http.Header, first, second perkResp) {
	t.Helper()

	const memberEmail = "perk.member@example.com"

	member := bearer(signIn(t, svc, memberEmail).Token)
	idea := postIdea(t, svc, nil, map[string]any{keyTitle: "Ý tưởng cần perk " + token()})
	hidden := postIdea(t, svc, nil, map[string]any{keyTitle: "Ý tưởng bị ẩn " + token()})

	if r := send(t, http.MethodPut, svc.api+"/admin/ideas/"+hidden.ID+"/hidden", admin, map[string]bool{keyHidden: true}); r.status != http.StatusNoContent {
		t.Fatalf("hiding: %d %s", r.status, r.body)
	}

	body := map[string]any{"ideaId": idea.ID, keyPurpose: "Chạy thử 2 tuần với 50 người dùng"}

	if p := requestPerk(t, svc, nil, first.ID, body).problem(t, http.StatusUnauthorized); p.Code != codeAuthenticationRequired {
		t.Errorf("a guest's request: %s", p.Code)
	}

	if p := requestPerk(t, svc, member, first.ID, map[string]any{keyPurpose: "Gọi mình số 0912 345 678"}).
		problem(t, http.StatusBadRequest); p.Code != "IDEA_CONTENT_PHONE" {
		t.Errorf("a phone number in the purpose: %s", p.Code)
	}

	if p := requestPerk(t, svc, member, first.ID, map[string]any{"ideaId": hidden.ID, keyPurpose: purposeTry}).
		problem(t, http.StatusNotFound); p.Code != "IDEA_NOT_FOUND" {
		t.Errorf("a hidden idea: %s", p.Code)
	}

	var req perkRequestResp

	requestPerk(t, svc, member, first.ID, body).decode(t, http.StatusCreated, &req)

	if req.Status != "pending" || req.Idea == nil || req.Idea.ID != idea.ID || req.Requester != nil {
		t.Errorf("request %+v", req)
	}

	if p := requestPerk(t, svc, member, first.ID, body).problem(t, http.StatusConflict); p.Code != "PERK_REQUEST_PENDING" {
		t.Errorf("a second pending request: %s", p.Code)
	}

	checkPerkDecisions(t, svc, admin, member, first, second, req, body)
}

// checkPerkDecisions: admins list and decide requests once each, audited, and
// the requester is emailed and reads the outcome under "Yêu cầu của tôi".
func checkPerkDecisions(t *testing.T, svc service, admin, member http.Header, first, second perkResp, req perkRequestResp,
	body map[string]any,
) {
	t.Helper()

	const memberEmail = "perk.member@example.com"

	var declined perkRequestResp

	requestPerk(t, svc, member, second.ID, map[string]any{keyPurpose: "Dựng bản mẫu"}).decode(t, http.StatusCreated, &declined)

	var listed struct {
		Items []perkRequestResp `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/admin/perk-requests?status=pending&perkId="+first.ID, admin, nil).decode(t, http.StatusOK, &listed)

	if len(listed.Items) != 1 || listed.Items[0].ID != req.ID || listed.Items[0].Requester == nil ||
		listed.Items[0].Requester.Email != memberEmail {
		t.Errorf("pending requests of the perk: %+v", listed.Items)
	}

	decide := func(id, status, note string) response {
		return send(t, http.MethodPut, svc.api+"/admin/perk-requests/"+id+"/decision", admin,
			map[string]string{keyStatus: status, "note": note})
	}

	var decided perkRequestResp

	resp := decide(req.ID, statusApproved, "Mã sẽ tới trong tuần này")
	resp.decode(t, http.StatusOK, &decided)

	if decided.Status != statusApproved || decided.AdminNote != "Mã sẽ tới trong tuần này" {
		t.Errorf("decided %+v", decided)
	}

	if n := countRows(t, svc, `SELECT count(*) FROM audit_events WHERE action = 'perk_request.decide' AND resource_id = $1
		AND request_id = $2`, req.ID, resp.header.Get("X-Request-Id")); n != 1 {
		t.Errorf("%d audit events for the decision, want 1", n)
	}

	if text := waitEmail(t, svc, memberEmail, "đã được duyệt"); !strings.Contains(text, "Mã sẽ tới trong tuần này") {
		t.Errorf("approval email: %q", text)
	}

	if p := decide(req.ID, "declined", "").problem(t, http.StatusConflict); p.Code != "PERK_REQUEST_DECIDED" {
		t.Errorf("deciding twice: %s", p.Code)
	}

	decide(declined.ID, "declined", "Đợt này hết suất").decode(t, http.StatusOK, &decided)
	waitEmail(t, svc, memberEmail, "chưa được duyệt")

	checkMyPerkRequests(t, svc, member)

	// Approved, the perk is granted and is not requested again; declined, it may be.
	if p := requestPerk(t, svc, member, first.ID, body).problem(t, http.StatusConflict); p.Code != "PERK_REQUEST_APPROVED" {
		t.Errorf("requesting an approved perk again: %s", p.Code)
	}

	requestPerk(t, svc, member, second.ID, map[string]any{keyPurpose: "Dựng bản mẫu, lần hai"}).
		decode(t, http.StatusCreated, &req)

	// One with requests is not deleted.

	if p := send(t, http.MethodDelete, svc.api+"/admin/perks/"+first.ID, admin, nil).problem(t, http.StatusConflict); p.Code != "PERK_HAS_REQUESTS" {
		t.Errorf("deleting a requested perk: %s", p.Code)
	}

	checkArchivedPerk(t, svc, admin, member, second)
	checkComingSoonPerk(t, svc, admin, member)
	checkPreregisterPerk(t, svc, admin, member)
}

// checkMyPerkRequests: the member reads both decisions, the latest first.
func checkMyPerkRequests(t *testing.T, svc service, member http.Header) {
	t.Helper()

	var mine struct {
		Items []perkRequestResp `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/perks/requests/mine", member, nil).decode(t, http.StatusOK, &mine)

	if len(mine.Items) != 2 || mine.Items[0].Status != "declined" || mine.Items[0].AdminNote != "Đợt này hết suất" ||
		mine.Items[1].Status != statusApproved {
		t.Errorf("mine %+v", mine.Items)
	}
}

// checkArchivedPerk: an archived perk leaves the public list and takes no
// request.
func checkArchivedPerk(t *testing.T, svc service, admin, member http.Header, p perkResp) {
	t.Helper()

	var archived perkResp

	send(t, http.MethodPut, svc.api+"/admin/perks/"+p.ID, admin, map[string]any{
		keyName: p.Name, keyStatus: statusArchived, keyFeatured: true,
	}).decode(t, http.StatusOK, &archived)

	if archived.Status != statusArchived || archived.Featured {
		t.Errorf("archived %+v", archived)
	}

	var public struct {
		Items []perkResp `json:"items"`
	}

	listed := send(t, http.MethodGet, svc.api+"/perks", nil, nil)
	listed.decode(t, http.StatusOK, &public)

	if bytes.Contains(listed.body, []byte("pendingRequests")) {
		t.Error("the public list tells how many requests wait")
	}

	if admins := send(t, http.MethodGet, svc.api+"/admin/perks", admin, nil); !bytes.Contains(admins.body, []byte(`"pendingRequests"`)) {
		t.Errorf("the admin list has no pendingRequests: %s", admins.body)
	}

	for _, item := range public.Items {
		if item.ID == p.ID {
			t.Error("an archived perk is listed")
		}
	}

	if pr := requestPerk(t, svc, member, p.ID, map[string]any{keyPurpose: purposeTry}).problem(t, http.StatusNotFound); pr.Code != "PERK_NOT_FOUND" {
		t.Errorf("requesting an archived perk: %s", pr.Code)
	}
}

// checkComingSoonPerk: a coming_soon perk is listed after active ones, cannot
// be featured and takes no request (same error as an archived one).
func checkComingSoonPerk(t *testing.T, svc service, admin, member http.Header) {
	t.Helper()

	coming := newPerk(t, svc, admin, map[string]any{
		keyName: "Perk sắp có " + token(), keyCategory: catTools, keyStatus: statusSoon,
		keyFeatured: true, "sortOrder": -100,
	})
	if coming.Status != statusSoon || coming.Featured {
		t.Errorf("created coming_soon %+v", coming)
	}

	var updated perkResp

	send(t, http.MethodPut, svc.api+"/admin/perks/"+coming.ID, admin, map[string]any{
		keyName: coming.Name, keyCategory: catTools, keyStatus: statusSoon,
		keyFeatured: true, "sortOrder": -100,
	}).decode(t, http.StatusOK, &updated)

	if updated.Status != statusSoon || updated.Featured {
		t.Errorf("updated coming_soon %+v", updated)
	}

	var public struct {
		Items []perkResp `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/perks", nil, nil).decode(t, http.StatusOK, &public)

	foundAt, lastActive := -1, -1

	for i, item := range public.Items {
		if item.Status == "active" {
			lastActive = i
		}

		if item.ID == coming.ID {
			foundAt = i

			if item.Status != statusSoon {
				t.Errorf("listed coming_soon perk status = %q", item.Status)
			}
		}
	}

	if foundAt < 0 {
		t.Fatal("coming_soon perk is not in the public list")
	}

	if lastActive < 0 || foundAt <= lastActive {
		t.Errorf("coming_soon perk at %d should be ordered after last active perk at %d", foundAt, lastActive)
	}

	if pr := requestPerk(t, svc, member, coming.ID, map[string]any{keyPurpose: purposeTry}).problem(t, http.StatusNotFound); pr.Code != "PERK_NOT_FOUND" {
		t.Errorf("requesting a coming_soon perk: %s", pr.Code)
	}
}

// checkPreregisterPerk: a coming_soon perk with preregister accepts a
// pre-registration, refuses a second one, shows its kind and filters in admin,
// and keeps preregister when switched to active without sending email.
func checkPreregisterPerk(t *testing.T, svc service, admin, member http.Header) {
	t.Helper()

	const (
		keyPreregister  = "preregister"
		kindPreregister = "preregister"
	)

	// Archived perks keep preregister as set, yet still refuse requests.
	archived := newPerk(t, svc, admin, map[string]any{
		keyName: "Perk lưu trữ " + token(), keyCategory: catTools, keyStatus: statusArchived,
		keyPreregister: true,
	})
	if !archived.Preregister {
		t.Errorf("archived perk preregister = false, want true")
	}

	if pr := requestPerk(t, svc, member, archived.ID, map[string]any{keyPurpose: purposeTry}).
		problem(t, http.StatusNotFound); pr.Code != "PERK_NOT_FOUND" {
		t.Errorf("requesting an archived perk with preregister: %s", pr.Code)
	}

	coming := newPerk(t, svc, admin, map[string]any{
		keyName: "Perk đăng ký trước " + token(), keyCategory: catTools, keyStatus: statusSoon,
		keyPreregister: true,
	})
	if coming.Status != statusSoon || !coming.Preregister || coming.Featured {
		t.Errorf("created coming_soon preregister %+v", coming)
	}

	checkPublicPreregister(t, svc, coming.ID)

	var req perkRequestResp

	requestPerk(t, svc, member, coming.ID, map[string]any{keyPurpose: "Đăng ký thử ngay khi mở"}).
		decode(t, http.StatusCreated, &req)

	if req.Status != "pending" || req.Kind != kindPreregister {
		t.Errorf("preregister request %+v", req)
	}

	// Once-per-person rule refuses a second pending request.
	if p := requestPerk(t, svc, member, coming.ID, map[string]any{keyPurpose: purposeTry}).
		problem(t, http.StatusConflict); p.Code != "PERK_REQUEST_PENDING" {
		t.Errorf("a second preregister request: %s", p.Code)
	}

	checkPreregisterAdminAndOpen(t, svc, admin, coming, req)
}

func checkPublicPreregister(t *testing.T, svc service, perkID string) {
	t.Helper()

	var public struct {
		Items []perkResp `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/perks", nil, nil).decode(t, http.StatusOK, &public)

	for _, item := range public.Items {
		if item.ID == perkID {
			if !item.Preregister {
				t.Errorf("public coming_soon perk preregister = false, want true")
			}

			return
		}
	}

	t.Fatal("coming_soon preregister perk is not in the public list")
}

func checkPreregisterAdminAndOpen(t *testing.T, svc service, admin http.Header, coming perkResp, req perkRequestResp) {
	t.Helper()

	const (
		kindPreregister = "preregister"
		kindRequest     = "request"
	)

	var listed struct {
		Items []perkRequestResp `json:"items"`
	}

	send(t, http.MethodGet, svc.api+"/admin/perk-requests?kind="+kindPreregister, admin, nil).decode(t, http.StatusOK, &listed)

	if len(listed.Items) != 1 || listed.Items[0].ID != req.ID || listed.Items[0].Kind != kindPreregister {
		t.Errorf("admin preregister list: %+v", listed.Items)
	}

	send(t, http.MethodGet, svc.api+"/admin/perk-requests?kind="+kindRequest, admin, nil).decode(t, http.StatusOK, &listed)

	for _, item := range listed.Items {
		if item.ID == req.ID || item.Kind != kindRequest {
			t.Errorf("admin normal request list included unexpected item: %+v", item)
		}
	}

	// Switching to active keeps preregister as is and leaves the pre-registration pending.
	var opened perkResp

	send(t, http.MethodPut, svc.api+"/admin/perks/"+coming.ID, admin, map[string]any{
		keyName: coming.Name, keyCategory: catTools, keyStatus: "active", "preregister": true,
	}).decode(t, http.StatusOK, &opened)

	if opened.Status != "active" || !opened.Preregister {
		t.Errorf("opened perk %+v", opened)
	}

	var decided perkRequestResp

	send(t, http.MethodPut, svc.api+"/admin/perk-requests/"+req.ID+"/decision", admin,
		map[string]string{keyStatus: statusApproved, "note": "Chào mừng đợt mở"}).decode(t, http.StatusOK, &decided)

	if decided.Status != statusApproved || decided.Kind != kindPreregister {
		t.Errorf("decided preregister %+v", decided)
	}
}

func callCreatePerk(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	return send(t, http.MethodPost, svc.api+"/admin/perks", admin, map[string]any{keyName: "Perk mới " + token()}), func() {}
}

func callUpdatePerk(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	p := newPerk(t, svc, admin, map[string]any{keyName: "Perk sửa " + token()})

	return send(t, http.MethodPut, svc.api+"/admin/perks/"+p.ID, admin, map[string]any{keyName: p.Name, keyStatus: statusArchived}), func() {}
}

func callDeletePerk(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	p := newPerk(t, svc, admin, map[string]any{keyName: "Perk xoá " + token()})

	return send(t, http.MethodDelete, svc.api+"/admin/perks/"+p.ID, admin, nil), func() {}
}

func callSetPerkLogo(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	p := newPerk(t, svc, admin, map[string]any{keyName: "Perk logo " + token()})

	return uploadLogo(t, svc, admin, p.ID, pngImage, "image/png"), func() {}
}

func callDecidePerkRequest(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	p := newPerk(t, svc, admin, map[string]any{keyName: "Perk duyệt " + token()})
	member := bearer(signIn(t, svc, "audited.perk.member@example.com").Token)

	var req perkRequestResp

	requestPerk(t, svc, member, p.ID, map[string]any{keyPurpose: purposeTry}).decode(t, http.StatusCreated, &req)

	return send(t, http.MethodPut, svc.api+"/admin/perk-requests/"+req.ID+"/decision", admin,
		map[string]string{keyStatus: "declined"}), func() {}
}
