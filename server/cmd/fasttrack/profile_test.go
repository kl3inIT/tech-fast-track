package main

import (
	"net/http"
	"testing"
)

// checkProfile has a person set their name and team through HTTP: both come
// back trimmed, the account reads them, and a name too long is refused in the
// request's language without changing them.
func checkProfile(t *testing.T, svc service) {
	t.Helper()

	auth := bearer(signIn(t, svc, "named.person@example.com").Token)

	var account struct {
		DisplayName string `json:"displayName"`
		Team        string `json:"team"`
	}

	send(t, http.MethodPut, svc.api+"/accounts/me", auth, profileBody("  Trần Thị Lan  ", " Nhóm Dữ liệu ")).
		decode(t, http.StatusOK, &account)

	if account.DisplayName != "Trần Thị Lan" || account.Team != "Nhóm Dữ liệu" {
		t.Errorf("set profile %+v", account)
	}

	send(t, http.MethodGet, svc.api+"/accounts/me", auth, nil).decode(t, http.StatusOK, &account)

	if account.DisplayName != "Trần Thị Lan" || account.Team != "Nhóm Dữ liệu" {
		t.Errorf("read profile %+v", account)
	}

	tooLong := profileBody("Một cái tên dài hơn năm mươi ký tự thì không được nhận", "")

	p := send(t, http.MethodPut, svc.api+"/accounts/me", auth, tooLong).problem(t, http.StatusBadRequest)
	if p.Code != "IDENTITY_DISPLAY_NAME_INVALID" || p.Detail != "Nhập tên hiển thị từ 1 đến 50 ký tự." {
		t.Errorf("a name too long: %q %q", p.Code, p.Detail)
	}

	inEnglish := auth.Clone()
	inEnglish.Set("Accept-Language", "en")

	if p := send(t, http.MethodPut, svc.api+"/accounts/me", inEnglish, tooLong).problem(t, http.StatusBadRequest); p.Detail != "Enter a display name of 1 to 50 characters." {
		t.Errorf("a name too long in English: %q", p.Detail)
	}

	longTeam := profileBody("Lan", "Một cái tên nhóm dài hơn năm mươi ký tự thì không được nhận")
	if p := send(t, http.MethodPut, svc.api+"/accounts/me", auth, longTeam).problem(t, http.StatusBadRequest); p.Code != "IDENTITY_TEAM_INVALID" {
		t.Errorf("a team too long: %q", p.Code)
	}

	send(t, http.MethodGet, svc.api+"/accounts/me", auth, nil).decode(t, http.StatusOK, &account)

	if account.DisplayName != "Trần Thị Lan" || account.Team != "Nhóm Dữ liệu" {
		t.Errorf("a refused profile changed the account: %+v", account)
	}

	if p := send(t, http.MethodPut, svc.api+"/accounts/me", nil, profileBody("Lan", "")).problem(t, http.StatusUnauthorized); p.Code != codeAuthenticationRequired {
		t.Errorf("signed out: %q", p.Code)
	}
}

func profileBody(displayName, team string) map[string]any {
	return map[string]any{"displayName": displayName, "team": team}
}
