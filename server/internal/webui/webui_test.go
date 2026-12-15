package webui_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/kl3inIT/tech-fast-track/server/internal/webui"
)

func TestHandler(t *testing.T) {
	t.Parallel()

	files := fstest.MapFS{
		"index.html":      {Data: []byte("<!doctype html><div id=root></div>")},
		"assets/app-1.js": {Data: []byte("console.log(1)")},
		"favicon.svg":     {Data: []byte("<svg/>")},
		".vite/manifest":  {Data: []byte("{}")},
	}
	h := webui.Handler(files)

	for _, c := range []struct {
		method, path string
		status       int
		body, cache  string
	}{
		{http.MethodGet, "/", 200, "<!doctype html><div id=root></div>", "no-cache"},
		{http.MethodGet, "/ideas/123", 200, "<!doctype html><div id=root></div>", "no-cache"},
		{http.MethodGet, "/admin", 200, "<!doctype html><div id=root></div>", "no-cache"},
		{http.MethodGet, "/assets/app-1.js", 200, "console.log(1)", "public, max-age=31536000, immutable"},
		{http.MethodGet, "/assets/gone.js", 404, "", ""},
		{http.MethodGet, "/robots.txt", 404, "", ""},
		{http.MethodGet, "/.vite/manifest", 404, "", ""},
		{http.MethodPost, "/ideas", 405, "", ""},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), c.method, c.path, nil))

		if rec.Code != c.status {
			t.Errorf("%s %s: %d, want %d", c.method, c.path, rec.Code, c.status)

			continue
		}

		if c.body != "" && rec.Body.String() != c.body {
			t.Errorf("%s %s: body %q", c.method, c.path, rec.Body.String())
		}

		if got := rec.Header().Get("Cache-Control"); c.cache != "" && got != c.cache {
			t.Errorf("%s %s: Cache-Control %q, want %q", c.method, c.path, got, c.cache)
		}
	}
}

func TestHandlerWithoutBuild(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	webui.Handler(fstest.MapFS{}).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("a page without the build: %d, want 503", rec.Code)
	}
}

func TestIsAPIPath(t *testing.T) {
	t.Parallel()

	for p, want := range map[string]bool{
		"/api": true, "/api/auth/sessions": true, "//api/x": true, "/x/../api/me": true,
		"/healthz": true, "/readyz": true, "/apis": false, "/": false, "/ideas/1": false,
	} {
		if got := webui.IsAPIPath(p); got != want {
			t.Errorf("IsAPIPath(%q) = %v, want %v", p, got, want)
		}
	}
}
