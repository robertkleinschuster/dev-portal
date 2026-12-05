package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/robertkleinschuster/dev-portal/internal/access"
	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/store"
)

const (
	testBase = "https://apps.example.ts.net/"
	oldBase  = "https://mac.example.ts.net:8443/"
)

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
	s := &Server{store: store.Store{Dir: filepath.Dir(dir)}, nodeBase: testBase, hostBase: oldBase}
	return s, pkg
}

// do serves one request as the guard hands it on: admitted, with b as its base.
func doAt(h http.Handler, b, method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, withBase(httptest.NewRequest(method, path, nil), access.Decision{Verdict: access.Allowed}, b))
	return w
}

func do(s *Server, method, path string) *httptest.ResponseRecorder {
	return doAt(s.mux(), testBase, method, path)
}

func TestInstallRedirectsToTheCurrentBuildsInstallLink(t *testing.T) {
	s, _ := testServer(t)
	w := do(s, http.MethodGet, "/apps/org.example.app/install")
	want := "itms-services://?action=download-manifest&url=https%3A%2F%2Fapps.example.ts.net%2Fapps%2Forg.example.app%2Fmanifest.plist"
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

func TestThePreviousBuildsInstallRedirectsToItsManifest(t *testing.T) {
	s, _ := testServer(t)
	dir := filepath.Join(s.store.Dir, "org.example.app")
	prev := `{"bundle":"org.example.app","name":"Example","version":"0.9","build":"6","notes":null}`
	if err := os.WriteFile(filepath.Join(dir, "previous.json"), []byte(prev), 0o644); err != nil {
		t.Fatal(err)
	}
	w := do(s, http.MethodGet, "/apps/org.example.app/builds/6/install")
	want := "itms-services://?action=download-manifest&url=https%3A%2F%2Fapps.example.ts.net%2Fapps%2Forg.example.app%2Fbuilds%2F6%2Fmanifest.plist"
	if w.Code != http.StatusFound || w.Header().Get("Location") != want {
		t.Fatalf("got %d %q, want 302 %q", w.Code, w.Header().Get("Location"), want)
	}
	if w := do(s, http.MethodGet, "/apps/org.example.app/builds/5/install"); w.Code != http.StatusNotFound {
		t.Fatalf("an unknown build: %d", w.Code)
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

func TestTheOldAddressMovesPagesButKeepsTheAPI(t *testing.T) {
	s, _ := testServer(t)
	old := s.movedPages(s.mux())
	// before the move: everything answers at the old address, links name it
	if w := doAt(old, oldBase, http.MethodGet, "/apps/org.example.app"); w.Code != http.StatusOK {
		t.Fatalf("app page before the move: %d", w.Code)
	}
	// after: pages move to the node, the API answers here with links to the node
	for _, p := range []string{"/", "/apps/org.example.app", "/apps/org.example.app?x=1"} {
		w := doAt(old, testBase, http.MethodGet, p)
		if w.Code != http.StatusPermanentRedirect || w.Header().Get("Location") != testBase[:len(testBase)-1]+p {
			t.Errorf("%s: %d %q", p, w.Code, w.Header().Get("Location"))
		}
	}
	w := doAt(old, testBase, http.MethodGet, "/api/apps/org.example.app")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"page":"https://apps.example.ts.net/apps/org.example.app"`) {
		t.Fatalf("api after the move: %d %s", w.Code, w.Body.String())
	}
	for _, p := range []string{"/apps/org.example.app/install", "/apps/org.example.app/manifest.plist", "/apps/org.example.app/7.ipa"} {
		if w := doAt(old, testBase, http.MethodGet, p); w.Code/100 == 3 && w.Code != http.StatusFound {
			t.Errorf("%s must not move: %d", p, w.Code)
		}
	}
}

func TestPlainHTTPRedirectsToTheNode(t *testing.T) {
	s, _ := testServer(t)
	w := httptest.NewRecorder()
	s.redirectPlain(w, httptest.NewRequest(http.MethodGet, "http://apps/apps/org.example.app?a=b", nil))
	if w.Code != http.StatusPermanentRedirect || w.Header().Get("Location") != "https://apps.example.ts.net/apps/org.example.app?a=b" {
		t.Fatalf("got %d %q", w.Code, w.Header().Get("Location"))
	}
	s.nodeBase = ""
	w = httptest.NewRecorder()
	s.redirectPlain(w, httptest.NewRequest(http.MethodGet, "http://apps/", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("no node yet: %d", w.Code)
	}
}

func TestOtherIOSBrowsersInstallThroughSafari(t *testing.T) {
	const (
		safari  = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1"
		firefox = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) FxiOS/133.0 Mobile/15E148 Safari/605.1.15"
		chrome  = "Mozilla/5.0 (iPad; CPU OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/131.0 Mobile/15E148 Safari/604.1"
		mac     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Firefox/133.0 FxiOS/1"
	)
	if notSafari(safari) || !notSafari(firefox) || !notSafari(chrome) || notSafari(mac) {
		t.Fatal("user agents")
	}
	t.Setenv("HOME", t.TempDir()) // the catalog reads devices.json from there
	s, _ := testServer(t)
	s.cfg = &config.Config{DataDir: t.TempDir()}
	page := func(ua, path string) string {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("User-Agent", ua)
		s.mux().ServeHTTP(w, withBase(r, access.Decision{Verdict: access.Allowed}, testBase))
		return w.Body.String()
	}
	const viaSafari = `href="x-safari-https://apps.example.ts.net/apps/org.example.app/install"`
	for _, p := range []string{"/", "/apps/org.example.app"} {
		if b := page(firefox, p); !strings.Contains(b, viaSafari) || !strings.Contains(b, "nur in Safari") || strings.Contains(b, "itms-services") {
			t.Errorf("%s in Firefox: %s", p, b)
		}
		if b := page(safari, p); strings.Contains(b, "x-safari-https") || !strings.Contains(b, "itms-services://") {
			t.Errorf("%s in Safari", p)
		}
	}
}
