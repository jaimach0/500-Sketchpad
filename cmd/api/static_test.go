package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeFixture(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func frontendMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/assets/", serveSPAAssets)
	mux.HandleFunc("/static/", serveStatic)
	mux.HandleFunc("/", serveSPA)
	return mux
}

func checkFrontend(t *testing.T, h http.Handler, path string, status int, body, cache string) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	if w.Code != status || w.Body.String() != body || w.Header().Get("Cache-Control") != cache {
		t.Errorf("GET %s: got (%d, %q, cache %q), want (%d, %q, cache %q)",
			path, w.Code, w.Body.String(), w.Header().Get("Cache-Control"), status, body, cache)
	}
}

const notFoundBody = "404 page not found\n"

func TestFrontendRouting(t *testing.T) {
	t.Chdir(t.TempDir())
	h := frontendMux()
	empty := httptest.NewRecorder()
	h.ServeHTTP(empty, httptest.NewRequest(http.MethodGet, "/", nil))
	var message struct{ Message string }
	if err := json.Unmarshal(empty.Body.Bytes(), &message); err != nil || empty.Code != 200 || message.Message != "Frontend not found. Run: cd frontend && npm run build" {
		t.Errorf("missing frontend: got %d %q", empty.Code, empty.Body.String())
	}
	writeFixture(t, "static/index.html", "legacy index")
	checkFrontend(t, h, "/", 200, "legacy index", "")
	writeFixture(t, "static/dashboard.html", "legacy dashboard")
	checkFrontend(t, h, "/", 200, "legacy dashboard", "")
	checkFrontend(t, h, "/settings", 404, notFoundBody, "")

	writeFixture(t, "frontend/dist/index.html", "SPA")
	writeFixture(t, "frontend/dist/docs/example.txt", "document")
	writeFixture(t, "frontend/dist/assets/nested/app.js", "asset")
	writeFixture(t, "static/nested/app.js", "static")
	for _, path := range []string{"/", "/settings", "/settings/", "/client/route?view=1", "/docs", "/docs/", "/docs/example.txt/route"} {
		checkFrontend(t, h, path, 200, "SPA", "")
	}
	checkFrontend(t, h, "/docs/example.txt", 200, "document", "")
	checkFrontend(t, h, "/static/nested/app.js", 200, "static", "")
	checkFrontend(t, h, "/assets/nested/app.js", 200, "asset", "public, max-age=31536000, immutable")
	for _, prefix := range []string{"/assets/", "/static/"} {
		for _, name := range []string{"", "nested", "nested/", "missing.js"} {
			checkFrontend(t, h, prefix+name, 404, notFoundBody, "")
		}
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/assets/nested/app.js", nil)
	req.Header.Set("Range", "bytes=0-1")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusPartialContent || w.Body.String() != "as" || w.Header().Get("Last-Modified") == "" {
		t.Errorf("range response: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
}

func TestFrontendRejectsInvalidPaths(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFixture(t, "frontend/dist/index.html", "SPA")
	writeFixture(t, "frontend/dist/fixture.txt", "document")
	writeFixture(t, "static/fixture.txt", "static")
	writeFixture(t, "frontend/dist/assets/fixture.txt", "asset")
	for prefix, handler := range map[string]http.HandlerFunc{
		"/": serveSPA, "/assets/": serveSPAAssets, "/static/": serveStatic,
	} {
		// Call the handlers directly: ServeMux canonicalizes some paths before routing.
		for _, name := range []string{"../fixture.txt", "%2e%2e/fixture.txt", "%2e/fixture.txt", "/fixture.txt", `..%5cfixture.txt`, "fixture%00.txt"} {
			checkFrontend(t, handler, prefix+name, 404, notFoundBody, "")
		}
	}
}

func linkFixture(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(filepath.FromSlash(target), link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlinks unavailable: %v", err)
		}
		t.Fatal(err)
	}
}

func TestFrontendRootConfinement(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFixture(t, "frontend/dist/index.html", "SPA")
	writeFixture(t, "frontend/dist/doc.txt", "document")
	writeFixture(t, "frontend/dist/assets/bundle.js", "bundle")
	writeFixture(t, "static/doc.txt", "static")
	writeFixture(t, "other/doc.txt", "outside fixture")
	linkFixture(t, "doc.txt", "frontend/dist/alias.txt")
	linkFixture(t, "../../other", "frontend/dist/other")
	linkFixture(t, "../doc.txt", "frontend/dist/assets/alias.txt")
	linkFixture(t, "../other/doc.txt", "static/alias.txt")
	linkFixture(t, "../other/doc.txt", "static/dashboard.html")
	h := frontendMux()
	checkFrontend(t, h, "/alias.txt", 200, "document", "")
	for _, path := range []string{"/other/doc.txt", "/assets/alias.txt", "/assets%2falias.txt", "/static/alias.txt"} {
		checkFrontend(t, h, path, 404, notFoundBody, "")
	}

	// A symlink in place of a mount directory must not publish its target.
	if err := os.Rename("frontend/dist/assets", "frontend/dist/moved"); err != nil {
		t.Fatal(err)
	}
	linkFixture(t, "moved", "frontend/dist/assets")
	checkFrontend(t, h, "/assets/bundle.js", 404, notFoundBody, "")

	if err := os.Rename("frontend/dist/index.html", "frontend/dist/previous.html"); err != nil {
		t.Fatal(err)
	}
	linkFixture(t, "../../other/doc.txt", "frontend/dist/index.html")
	writeFixture(t, "static/index.html", "legacy index")
	checkFrontend(t, h, "/", 200, "legacy index", "")
}
