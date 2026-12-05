package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/robertkleinschuster/dev-portal/internal/access"
	"github.com/robertkleinschuster/dev-portal/internal/installs"
)

// asDevice serves one request as an admitted tailnet device.
func asDevice(s *Server, p access.Peer, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	d := access.Decision{Verdict: access.Allowed, Peer: &p}
	s.mux().ServeHTTP(w, withBase(httptest.NewRequest(http.MethodGet, path, nil), d, testBase))
	return w
}

func withBook(t *testing.T, s *Server) *Server {
	s.installs = installs.Open(filepath.Join(t.TempDir(), "installs.json"))
	return s
}

func TestTheUpdateCheckRecordsTheInstalledBuildAndAnswersAsBefore(t *testing.T) {
	s := withBook(t, func() *Server { s, _ := testServer(t); return s }())
	phone := access.Peer{ID: "nPhone", Name: "phone", OS: "iOS", Model: "iPhone13,4", Login: "o@x"}
	plain := asDevice(s, phone, "/api/apps/org.example.app")
	w := asDevice(s, phone, "/api/apps/org.example.app?installed=6")
	if w.Code != http.StatusOK || w.Body.String() != plain.Body.String() {
		t.Fatalf("answer changed: %d %s", w.Code, w.Body.String())
	}
	asDevice(s, phone, "/api/apps/org.example.app?installed=not-a-build")
	asDevice(s, access.Peer{ID: "nPad", Name: "ipad"}, "/api/apps/org.example.none?installed=1") // 404: not recorded
	devs := s.installs.Devices()
	if len(devs) != 1 || devs[0].Apps["org.example.app"].Build != "6" || devs[0].Model != "iPhone13,4" {
		t.Fatalf("book: %+v", devs)
	}
	// the Mac over loopback reports nothing
	w = httptest.NewRecorder()
	s.mux().ServeHTTP(w, withBase(httptest.NewRequest(http.MethodGet, "/api/apps/org.example.app?installed=9", nil),
		access.Decision{Verdict: access.Allowed, Local: true}, testBase))
	if s.installs.Devices()[0].Apps["org.example.app"].Build != "6" {
		t.Fatal("loopback recorded")
	}
}

func TestTheCatalogListsDetailsInstallsAndTheAskingDevice(t *testing.T) {
	s, _ := testServer(t)
	withBook(t, s)
	dir := filepath.Join(s.store.Dir, "org.example.app")
	prev := `{"bundle":"org.example.app","name":"Example","version":"0.9","build":"6","notes":"alt"}`
	if err := os.WriteFile(filepath.Join(dir, "previous.json"), []byte(prev), 0o644); err != nil {
		t.Fatal(err)
	}
	phone := access.Peer{ID: "nPhone", Name: "phone", OS: "iOS"}
	asDevice(s, phone, "/api/apps/org.example.app?installed=6")
	w := asDevice(s, phone, "/api/apps")
	var got struct {
		Apps []struct {
			Bundle, Build, Install, Page string
			Previous                     *struct{ Build, Install string }
			Installs                     []struct{ Device, Build string }
			Families                     []int
		}
		Device  *string
		Devices []struct{ ID, Name string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
		t.Fatalf("%d %v %s", w.Code, err, w.Body.String())
	}
	a := got.Apps[0]
	if len(got.Apps) != 1 || a.Build != "7" || a.Page != testBase+"apps/org.example.app" || a.Families == nil {
		t.Fatalf("app: %+v", a)
	}
	if a.Previous == nil || a.Previous.Build != "6" || a.Previous.Install == "" {
		t.Fatalf("previous: %+v", a.Previous)
	}
	if len(a.Installs) != 1 || a.Installs[0].Device != "nPhone" || a.Installs[0].Build != "6" {
		t.Fatalf("installs: %+v", a.Installs)
	}
	if got.Device == nil || *got.Device != "nPhone" || len(got.Devices) != 1 || got.Devices[0].Name != "phone" {
		t.Fatalf("device %v devices %+v", got.Device, got.Devices)
	}
	// a device that never reported: no "device"
	w = asDevice(s, access.Peer{ID: "nPad", Name: "ipad"}, "/api/apps")
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Device != nil {
		t.Fatalf("unknown device: %v %v", err, got.Device)
	}
}

func TestTheProfileNamesTheDevicesAndTheEarliestExpiry(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfgDir := filepath.Join(home, ".config", "dev-portal")
	os.MkdirAll(cfgDir, 0o755)
	devs := `{"updated":"2026-12-01T00:00:00Z","devices":[
	 {"name":"iPad","udid":"AAA","model":"iPad","class":"IPAD","platform":"IOS","status":"ENABLED"},
	 {"name":"Mac","udid":"MMM","class":"MAC","platform":"MAC_OS","status":"ENABLED"},
	 {"name":"Phone","udid":"BBB","class":"IPHONE","platform":"IOS","status":"ENABLED"}]}`
	os.WriteFile(filepath.Join(cfgDir, "devices.json"), []byte(devs), 0o600)
	s, _ := testServer(t)
	dir := filepath.Join(s.store.Dir, "org.example.app")
	rel := `{"bundle":"org.example.app","name":"Example","version":"1.0","build":"7","notes":null,
	 "profile":{"expires":"2027-12-05T00:00:00Z","certExpires":"2027-11-01T00:00:00Z","devices":["aaa"]}}`
	os.WriteFile(filepath.Join(dir, "current.json"), []byte(rel), 0o644)
	w := do(s, http.MethodGet, "/api/profile")
	var got struct {
		Expires, CertExpires string
		Devices              []struct {
			Name string
			Apps []string
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK {
		t.Fatalf("%d %v %s", w.Code, err, w.Body.String())
	}
	if got.Expires != "2027-12-05T00:00:00Z" || got.CertExpires != "2027-11-01T00:00:00Z" || len(got.Devices) != 2 {
		t.Fatalf("%+v", got)
	}
	if got.Devices[1].Name != "iPad" || len(got.Devices[1].Apps) != 1 || len(got.Devices[0].Apps) != 0 { // by name, as the catalog page
		t.Fatalf("devices: %+v", got.Devices)
	}
}
