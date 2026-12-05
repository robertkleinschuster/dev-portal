package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/robertkleinschuster/dev-portal/internal/store"
)

const testBase = "https://portal.example.ts.net:8443/"

// testServer: the routes (without the guard, tested in package access) over a store with one release.
func testServer(t *testing.T) (*Server, []byte) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "apps", "org.example.app")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	release := `{"bundle":"org.example.app","name":"Example","version":"1.0","build":"7","notes":null}`
	pkg := []byte("not really a zip, but bytes to serve")
	for name, data := range map[string][]byte{"current.json": []byte(release), "7.ipa": pkg} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := &Server{store: store.Store{Dir: filepath.Dir(dir)}, base: testBase}
	return s, pkg
}

func do(s *Server, method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.mux().ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestInstallRedirectsToTheCurrentBuildsInstallLink(t *testing.T) {
	s, _ := testServer(t)
	w := do(s, http.MethodGet, "/apps/org.example.app/install")
	want := "itms-services://?action=download-manifest&url=https%3A%2F%2Fportal.example.ts.net%3A8443%2Fapps%2Forg.example.app%2Fmanifest.plist"
	if w.Code != http.StatusFound || w.Header().Get("Location") != want {
		t.Fatalf("got %d %q, want 302 %q", w.Code, w.Header().Get("Location"), want)
	}
}

func TestInstallOfAnUnpublishedAppIsNotFound(t *testing.T) {
	s, _ := testServer(t)
	if w := do(s, http.MethodGet, "/apps/org.example.none/install"); w.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", w.Code)
	}
}

func TestThePackageAnswersHeadWithItsLength(t *testing.T) {
	s, pkg := testServer(t)
	w := do(s, http.MethodHead, "/apps/org.example.app/7.ipa")
	if w.Code != http.StatusOK || w.Header().Get("Content-Length") != strconv.Itoa(len(pkg)) || w.Body.Len() != 0 {
		t.Fatalf("got %d, Content-Length %q, %d body bytes", w.Code, w.Header().Get("Content-Length"), w.Body.Len())
	}
	if w := do(s, http.MethodGet, "/apps/org.example.app/7.ipa"); w.Code != http.StatusOK || w.Body.String() != string(pkg) {
		t.Fatalf("GET: %d", w.Code)
	}
}
