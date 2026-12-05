package server

import (
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/devices"
	"github.com/robertkleinschuster/dev-portal/internal/installs"
	"github.com/robertkleinschuster/dev-portal/internal/ipa"
	"github.com/robertkleinschuster/dev-portal/internal/store"
)

// The catalog API for the Portal app (docs/api.md "Catalog"): GET api/apps with the details the pages
// show and which build each device reported, GET api/profile with the development profile's devices.
// Both only add to what older clients read.

// apiPrevious is the build before the current one (what a rollback would install).
type apiPrevious struct {
	Version   string    `json:"version"`
	Build     string    `json:"build"`
	Notes     *string   `json:"notes"`
	Published time.Time `json:"published"`
	Install   string    `json:"install"`
}

// apiInstall is one device's reported build of an app.
type apiInstall struct {
	Device string    `json:"device"` // an id of the answer's "devices"
	Build  string    `json:"build"`
	At     time.Time `json:"at"`
}

// apiCatalogApp is apiRelease plus what the catalog shows.
type apiCatalogApp struct {
	apiRelease
	Published      time.Time    `json:"published"`
	Size           int64        `json:"size"`
	MinOS          *string      `json:"minOS"`
	Families       []int        `json:"families"` // 1 iPhone, 2 iPad
	Icon           *string      `json:"icon"`
	ProfileExpires time.Time    `json:"profileExpires"`
	Previous       *apiPrevious `json:"previous"`
	Installs       []apiInstall `json:"installs"`
}

// apiDevice is a device that reported builds (by its Tailscale identity).
type apiDevice struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	OS    string    `json:"os"`
	Model string    `json:"model"`
	Seen  time.Time `json:"seen"`
}

// who is the asking device for the install book (nil: the Mac over loopback, or not known).
func who(r *http.Request) *installs.Who {
	d := decision(r)
	if d.Local || d.Peer == nil {
		return nil
	}
	return &installs.Who{ID: d.Peer.ID, Name: d.Peer.Name, OS: d.Peer.OS, Model: d.Peer.Model}
}

// recordInstalled: ?installed=<build> - the asking device runs that build of bundle.
func (s *Server) recordInstalled(r *http.Request, bundle string) {
	build := r.URL.Query().Get("installed")
	w := who(r)
	if build == "" || w == nil || s.installs == nil || !ipa.ValidBuild(build) {
		return
	}
	if err := s.installs.Record(*w, bundle, build, time.Now()); err != nil {
		log.Printf("installs: %v", err)
	}
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func catalogApp(base string, cur, prev *store.Release, book []*installs.Device) apiCatalogApp {
	a := apiCatalogApp{apiRelease: apiFor(base, cur), Published: cur.Published, Size: cur.Size,
		MinOS: optional(cur.MinOS), Families: cur.Families, ProfileExpires: cur.Profile.Expires, Installs: []apiInstall{}}
	if a.Families == nil {
		a.Families = []int{}
	}
	if cur.HasIcon {
		icon := base + "apps/" + cur.Bundle + "/" + cur.Build + ".png"
		a.Icon = &icon
	}
	if prev != nil {
		a.Previous = &apiPrevious{Version: prev.Version, Build: prev.Build, Notes: prev.Notes,
			Published: prev.Published, Install: installLink(manifestURL(base, prev, false))}
	}
	for _, d := range book {
		if in, ok := d.Apps[cur.Bundle]; ok {
			a.Installs = append(a.Installs, apiInstall{Device: d.ID, Build: in.Build, At: in.At})
		}
	}
	return a
}

// GET /api/apps - every published app with its details and the builds devices reported; "device" is
// the asking device's id when it has reported anything (null otherwise), "devices" every reporting device.
func (s *Server) apiApps(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.List()
	if err != nil {
		log.Printf("api: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"code": "internal"})
		return
	}
	var book []*installs.Device
	if s.installs != nil {
		book = s.installs.Devices()
	}
	out := []apiCatalogApp{}
	for _, rel := range list {
		cur, prev, err := s.store.Get(rel.Bundle)
		if err != nil {
			log.Printf("api: %v", err)
			continue
		}
		out = append(out, catalogApp(base(r), cur, prev, book))
	}
	devs := []apiDevice{}
	var self *string
	me := who(r)
	for _, d := range book {
		devs = append(devs, apiDevice{ID: d.ID, Name: d.Name, OS: d.OS, Model: d.Model, Seen: d.Seen})
		if me != nil && (d.ID == me.ID || (me.ID == "" && d.ID == "name:"+me.Name)) {
			id := d.ID
			self = &id
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"apps": out, "device": self, "devices": devs})
}

// apiProfileDevice is a device the account registered, and which apps' current builds name it.
type apiProfileDevice struct {
	Name    string   `json:"name"`
	UDID    string   `json:"udid"`
	Model   string   `json:"model"`
	Class   string   `json:"class"`   // IPHONE, IPAD, IPOD
	Tailnet *string  `json:"tailnet"` // its tailnet name, when it enrolled through the portal
	Apps    []string `json:"apps"`    // bundle ids whose current build runs on it
}

// GET /api/profile - the development profile: the account's iOS devices (devices.json, as `devportal
// devices` last read them), which current builds name each, and when the earliest of the current builds'
// profiles and signing certificates expire (null with nothing published).
func (s *Server) apiProfile(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.List()
	if err != nil {
		log.Printf("api: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"code": "internal"})
		return
	}
	var expires, certExpires *time.Time
	for _, rel := range list {
		if e := rel.Profile.Expires; !e.IsZero() && (expires == nil || e.Before(*expires)) {
			expires = &e
		}
		if e := rel.Profile.CertExpires; !e.IsZero() && (certExpires == nil || e.Before(*certExpires)) {
			certExpires = &e
		}
	}
	cache, err := devices.LoadCache()
	if err != nil {
		log.Printf("devices.json: %v", err)
		cache = &devices.Cache{}
	}
	tailnet := map[string]string{} // UDID (upper case) -> tailnet name, from enrollments
	if s.cfg != nil {
		enrolled, err := devices.NewEnrollments(s.cfg.DataDir).List()
		if err != nil {
			log.Printf("enrolled.json: %v", err)
		}
		for _, e := range enrolled {
			if e.Tailnet != "" {
				tailnet[strings.ToUpper(e.UDID)] = e.Tailnet
			}
		}
	}
	devs := []apiProfileDevice{}
	for _, d := range cache.Devices {
		if !d.IOS() {
			continue
		}
		v := apiProfileDevice{Name: d.Name, UDID: d.UDID, Model: d.Model, Class: d.Class, Apps: []string{}}
		if t, ok := tailnet[strings.ToUpper(d.UDID)]; ok {
			v.Tailnet = &t
		}
		for _, rel := range list {
			if covers(rel, d.UDID) {
				v.Apps = append(v.Apps, rel.Bundle)
			}
		}
		devs = append(devs, v)
	}
	sort.Slice(devs, func(i, j int) bool { return devs[i].Name < devs[j].Name })
	var updated *time.Time
	if !cache.Updated.IsZero() {
		updated = &cache.Updated
	}
	writeJSON(w, http.StatusOK, map[string]any{"expires": expires, "certExpires": certExpires,
		"devices": devs, "updated": updated})
}
