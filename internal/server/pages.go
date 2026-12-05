package server

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/devices"
	"github.com/robertkleinschuster/dev-portal/internal/store"
	"github.com/robertkleinschuster/dev-portal/internal/web"
)

// appView is one release as the pages show it.
type appView struct {
	*store.Release
	Install template.URL // itms-services: html/template would refuse the scheme as a plain string
	Safari  template.URL // x-safari-https:// of its install page (for browsers that don't hand itms-services on)
	Page    string
	Icon    string // "" = none: the page draws the initial
	Initial string
	Devices string // "iPhone und iPad"
}

type deviceView struct {
	devices.Device
	Covered []string // apps whose current build runs on it
	Missing []string // apps whose current build doesn't name it (rebuild after `devportal devices add`)
}

type pageData struct {
	Title    string
	Reason   string
	Device   string // the visitor's tailnet device name
	Apps     []appView
	App      *appView
	Previous *appView
	Devices  []deviceView
	Updated  time.Time // devices.json
	Enrolled []devices.Enrolled
	Just     string // UDID just enrolled
	Expiry   time.Time
	CertEnd  time.Time
	Base     string
	// NotSafari: the page is viewed in another browser on iOS (Firefox, Chrome, Edge, Opera): those don't
	// hand the itms-services link to iOS's installer, so "Installieren" opens the install page in Safari
	NotSafari bool
}

func (s *Server) render(w http.ResponseWriter, status int, page string, d pageData) {
	var b bytes.Buffer
	if err := web.Render(&b, page, d); err != nil {
		log.Printf("page %s: %v", page, err)
		http.Error(w, "Seite konnte nicht erstellt werden.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write(b.Bytes())
}

func view(base string, r *store.Release, current bool) appView {
	// the link is built here from a validated bundle id and build, not from client input
	v := appView{Release: r, Install: template.URL(installLink(manifestURL(base, r, current))), Page: "/apps/" + r.Bundle,
		Safari: template.URL(safariLink(base, r, current))}
	if r.HasIcon {
		v.Icon = "/apps/" + r.Bundle + "/" + r.Build + ".png"
	}
	if n := []rune(r.Name); len(n) > 0 {
		v.Initial = strings.ToUpper(string(n[0]))
	}
	has := map[int]bool{}
	for _, f := range r.Families {
		has[f] = true
	}
	switch {
	case has[1] && has[2]:
		v.Devices = "iPhone und iPad"
	case has[2]:
		v.Devices = "iPad"
	case has[1]:
		v.Devices = "iPhone"
	}
	return v
}

// safariLink is the release's install page as x-safari-https:// (iOS 17+: always Safari, whatever the
// default browser); "" without a base.
func safariLink(base string, r *store.Release, current bool) string {
	rest, ok := strings.CutPrefix(base, "https://")
	if !ok {
		return ""
	}
	path := "apps/" + r.Bundle + "/install"
	if !current {
		path = "apps/" + r.Bundle + "/builds/" + r.Build + "/install"
	}
	return "x-safari-https://" + rest + path
}

// iOS browsers that aren't Safari name themselves in the user agent - there is no feature to detect
// whether a browser hands itms-services to iOS's installer, so the documented tokens are the only signal
// (a browser with Safari's exact user agent, e.g. Brave, can't be told apart: it gets the itms link).
var otherIOSBrowsers = []string{"FxiOS/", "CriOS/", "EdgiOS/", "OPiOS/", "OPT/"}

func notSafari(ua string) bool {
	if !strings.Contains(ua, "iPhone") && !strings.Contains(ua, "iPad") && !strings.Contains(ua, "iPod") {
		return false
	}
	for _, t := range otherIOSBrowsers {
		if strings.Contains(ua, t) {
			return true
		}
	}
	return false
}

func (s *Server) pageBase(r *http.Request) pageData {
	d := pageData{Base: base(r), NotSafari: notSafari(r.UserAgent())}
	if p := decision(r).Peer; p != nil {
		d.Device = p.Name
	}
	return d
}

// GET / - the catalog, the devices and how to add one.
func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.List()
	if err != nil {
		log.Printf("catalog: %v", err)
	}
	d := s.pageBase(r)
	d.Title = "Entwickler-Portal"
	d.Just = r.URL.Query().Get("angemeldet")
	for _, rel := range list {
		d.Apps = append(d.Apps, view(d.Base, rel, true))
		if d.Expiry.IsZero() || rel.Profile.Expires.Before(d.Expiry) {
			d.Expiry = rel.Profile.Expires
		}
		if !rel.Profile.CertExpires.IsZero() && (d.CertEnd.IsZero() || rel.Profile.CertExpires.Before(d.CertEnd)) {
			d.CertEnd = rel.Profile.CertExpires
		}
	}
	cache, err := devices.LoadCache()
	if err != nil {
		log.Printf("devices.json: %v", err)
		cache = &devices.Cache{}
	}
	d.Updated = cache.Updated
	for _, dev := range cache.Devices {
		if !dev.IOS() {
			continue
		}
		v := deviceView{Device: dev}
		for _, rel := range list {
			if covers(rel, dev.UDID) {
				v.Covered = append(v.Covered, rel.Name)
			} else {
				v.Missing = append(v.Missing, rel.Name)
			}
		}
		d.Devices = append(d.Devices, v)
	}
	sort.Slice(d.Devices, func(i, j int) bool { return d.Devices[i].Name < d.Devices[j].Name })
	enrolled, err := devices.NewEnrollments(s.cfg.DataDir).List()
	if err != nil {
		log.Printf("enrolled.json: %v", err)
	}
	for _, e := range enrolled {
		if cache.ByUDID(e.UDID) == nil { // registered ones are in the list above
			d.Enrolled = append(d.Enrolled, e)
		}
	}
	s.render(w, http.StatusOK, "catalog", d)
}

func covers(r *store.Release, udid string) bool {
	for _, u := range r.Profile.Devices {
		if strings.EqualFold(u, udid) {
			return true
		}
	}
	return false
}

// GET /apps/{bundle} - one app: notes, details, the previous build.
func (s *Server) appPage(w http.ResponseWriter, r *http.Request) {
	cur, prev, err := s.store.Get(r.PathValue("bundle"))
	if err != nil {
		if !errors.Is(err, store.ErrNotPublished) {
			log.Printf("app page: %v", err)
		}
		d := s.pageBase(r)
		d.Title, d.Reason = "Nicht gefunden", "Diese App ist hier nicht veröffentlicht."
		s.render(w, http.StatusNotFound, "refused", d)
		return
	}
	d := s.pageBase(r)
	v := view(d.Base, cur, true)
	d.App, d.Title = &v, cur.Name
	if prev != nil {
		p := view(d.Base, prev, false)
		d.Previous = &p
	}
	d.Expiry, d.CertEnd = cur.Profile.Expires, cur.Profile.CertExpires
	s.render(w, http.StatusOK, "app", d)
}
