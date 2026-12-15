package main

import (
	"maps"
	"net/http"
	"testing"
)

// The happy paths of the admin changes of ideas, challenges, moderation and
// the site, each on fixtures of its own; adminChanges names them.

func newChallenge(t *testing.T, svc service, admin http.Header) challengeResp {
	t.Helper()

	var c challengeResp

	send(t, http.MethodPost, svc.api+"/admin/challenges", admin, map[string]any{keyTitle: "Đề kiểm tra " + token()}).
		decode(t, http.StatusCreated, &c)

	return c
}

func callCreateChallenge(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	return send(t, http.MethodPost, svc.api+"/admin/challenges", admin, map[string]any{keyTitle: "Đề mới " + token()}), func() {}
}

func callUpdateChallenge(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	c := newChallenge(t, svc, admin)

	return send(t, http.MethodPut, svc.api+"/admin/challenges/"+c.ID, admin, map[string]any{
		keyTitle: "Đề đã sửa " + token(), keyStatus: "closed",
	}), func() {}
}

func callDeleteChallenge(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	c := newChallenge(t, svc, admin)

	return send(t, http.MethodDelete, svc.api+"/admin/challenges/"+c.ID, admin, nil), func() {}
}

func callSetChallengeCover(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	c := newChallenge(t, svc, admin)

	return uploadCover(t, svc, admin, c.ID, pngImage, "image/png"), func() {}
}

func callSetIdeaStatus(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	i := postIdea(t, svc, nil, map[string]any{keyTitle: "Đổi trạng thái " + token()})

	return send(t, http.MethodPut, svc.api+"/admin/ideas/"+i.ID+"/status", admin, map[string]string{keyStatus: "in_progress"}), func() {}
}

func callSetIdeaHidden(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	i := postIdea(t, svc, nil, map[string]any{keyTitle: "Ẩn đi " + token()})

	return send(t, http.MethodPut, svc.api+"/admin/ideas/"+i.ID+"/hidden", admin, map[string]bool{"hidden": true}), func() {}
}

func newComment(t *testing.T, svc service, header http.Header, anonymous bool) commentResp {
	t.Helper()

	i := postIdea(t, svc, nil, map[string]any{keyTitle: "Có bình luận " + token()})

	var c commentResp

	send(t, http.MethodPost, svc.api+"/ideas/"+i.ID+"/comments", header, map[string]any{keyBody: "Một bình luận", keyAnonymous: anonymous}).
		decode(t, http.StatusCreated, &c)

	return c
}

func callSetCommentHidden(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	c := newComment(t, svc, nil, false)

	return send(t, http.MethodPut, svc.api+"/admin/comments/"+c.ID+"/hidden", admin, map[string]bool{"hidden": true}), func() {}
}

func callRevealIdeaAuthor(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	member := bearer(signIn(t, svc, "revealed.idea.author@example.com").Token)
	i := postIdea(t, svc, member, map[string]any{keyTitle: "Ẩn danh " + token(), keyAnonymous: true})

	return send(t, http.MethodPost, svc.api+"/admin/ideas/"+i.ID+"/author-reveals", admin, map[string]string{keyReason: reasonCheck}), func() {}
}

func callRevealCommentAuthor(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	member := bearer(signIn(t, svc, "revealed.comment.author@example.com").Token)
	c := newComment(t, svc, member, true)

	return send(t, http.MethodPost, svc.api+"/admin/comments/"+c.ID+"/author-reveals", admin, map[string]string{keyReason: reasonCheck}), func() {}
}

func callDismissReports(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	i := postIdea(t, svc, nil, map[string]any{keyTitle: "Bị báo cáo " + token()})
	if r := send(t, http.MethodPost, svc.api+"/ideas/"+i.ID+"/reports", nil, map[string]string{keyReason: "spam"}); r.status != http.StatusNoContent {
		t.Fatalf("reporting: %d %s", r.status, r.body)
	}

	return send(t, http.MethodPost, svc.api+"/admin/reports/dismissals", admin, map[string]string{"targetType": "idea", "targetId": i.ID}), func() {}
}

func callSaveSiteSettings(t *testing.T, svc service, admin http.Header) (response, func()) {
	t.Helper()

	var before map[string]any

	send(t, http.MethodGet, svc.api+"/site-settings", nil, nil).decode(t, http.StatusOK, &before)
	delete(before, "updatedAt")

	changed := maps.Clone(before)

	changed["heroTitle"] = "Tiêu đề thử"

	resp := send(t, http.MethodPut, svc.api+"/admin/site-settings", admin, changed)

	return resp, func() {
		if back := send(t, http.MethodPut, svc.api+"/admin/site-settings", admin, before); back.status != http.StatusOK {
			t.Errorf("restoring the site settings: %d %s", back.status, back.body)
		}
	}
}
