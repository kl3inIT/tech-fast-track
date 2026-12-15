// Package webui serves the web app's production build, embedded in the
// binary: a file of the build as it is, and index.html for any other page path
// so the app's router takes it, as PocketBase's apis.Static does with
// indexFallback. `make web-build` copies web/dist here; without it only
// .gitkeep is embedded, so `go build` needs no Node and pages answer that the
// build is missing.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var embedded embed.FS

const index = "index.html"

// missing is what a page answers in a binary built without the web app.
const missing = "<!doctype html><title>Technology Fast Track</title><p>This server was built without the web app. " +
	"Run <code>make web-build</code> before <code>go build</code>, or use the image.</p>\n"

// Dist is the embedded build: index.html and assets/.
func Dist() fs.FS {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err) // dist is embedded above; fs.Sub fails only on an invalid name.
	}

	return sub
}

// IsAPIPath tells whether p, cleaned, is the API's or a probe's: those never
// fall back to the app.
func IsAPIPath(p string) bool {
	clean := path.Clean("/" + p)

	return clean == "/api" || strings.HasPrefix(clean, "/api/") || clean == "/healthz" || clean == "/readyz"
}

// Handler serves files. A file is served as it is, with a year's cache under
// assets/ (Vite names those by their content); a missing file under assets/,
// a path with an extension or a hidden file is 404; any other path gets
// index.html, never cached, so a new release is seen at once.
func Handler(files fs.FS) http.Handler {
	page, err := fs.ReadFile(files, index)
	built := err == nil
	static := http.FileServerFS(files)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			h.Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

		switch {
		case name == "" || name == index:
			servePage(w, r, page, built)
		case hidden(name):
			http.NotFound(w, r)
		case isFile(files, name):
			if strings.HasPrefix(name, "assets/") {
				h.Set("Cache-Control", "public, max-age=31536000, immutable")
			}

			static.ServeHTTP(w, r)
		case name == "assets" || strings.HasPrefix(name, "assets/") || path.Ext(name) != "":
			http.NotFound(w, r)
		default:
			servePage(w, r, page, built)
		}
	})
}

func servePage(w http.ResponseWriter, r *http.Request, page []byte, built bool) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-cache")

	if !built {
		w.WriteHeader(http.StatusServiceUnavailable)

		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(missing))
		}

		return
	}

	if r.Method == http.MethodHead {
		return
	}

	_, _ = w.Write(page)
}

func isFile(files fs.FS, name string) bool {
	info, err := fs.Stat(files, name)

	return err == nil && !info.IsDir()
}

func hidden(name string) bool {
	for segment := range strings.SplitSeq(name, "/") {
		if strings.HasPrefix(segment, ".") {
			return true
		}
	}

	return false
}
