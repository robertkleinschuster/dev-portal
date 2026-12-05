package server

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/robertkleinschuster/dev-portal/internal/ipa"
	"github.com/robertkleinschuster/dev-portal/internal/plist"
	"github.com/robertkleinschuster/dev-portal/internal/store"
)

// apiRelease is the API's answer for one app (docs/api.md - a fixed contract the apps' update checks use).
type apiRelease struct {
	Bundle  string  `json:"bundle"`
	Name    string  `json:"name"`
	Version string  `json:"version"`
	Build   string  `json:"build"`
	Notes   *string `json:"notes"`
	Install string  `json:"install"`
	Page    string  `json:"page"`
}

// queryEscape: everything but RFC 3986's unreserved characters percent-encoded (a URL as a query value).
func queryEscape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(string("0123456789abcdef"[c>>4])+string("0123456789abcdef"[c&15])))
		}
	}
	return b.String()
}

// installLink is the itms-services link that hands iOS's installer a manifest.
func installLink(manifest string) string {
	return "itms-services://?action=download-manifest&url=" + queryEscape(manifest)
}

func manifestURL(base string, r *store.Release, current bool) string {
	if current {
		return base + "apps/" + r.Bundle + "/manifest.plist"
	}
	return base + "apps/" + r.Bundle + "/builds/" + r.Build + "/manifest.plist"
}

func apiFor(base string, r *store.Release) apiRelease {
	return apiRelease{Bundle: r.Bundle, Name: r.Name, Version: r.Version, Build: r.Build, Notes: r.Notes,
		Install: installLink(manifestURL(base, r, true)), Page: base + "apps/" + r.Bundle}
}

// GET /api/apps/{bundle}
func (s *Server) apiApp(w http.ResponseWriter, r *http.Request) {
	cur, _, err := s.store.Get(r.PathValue("bundle"))
	if errors.Is(err, store.ErrNotPublished) {
		writeJSON(w, http.StatusNotFound, map[string]string{"code": "not_published"})
		return
	}
	if err != nil {
		log.Printf("api: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"code": "internal"})
		return
	}
	writeJSON(w, http.StatusOK, apiFor(base(r), cur))
}

// GET /api/apps - every published app.
func (s *Server) apiApps(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.List()
	if err != nil {
		log.Printf("api: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"code": "internal"})
		return
	}
	out := []apiRelease{}
	for _, rel := range list {
		out = append(out, apiFor(base(r), rel))
	}
	writeJSON(w, http.StatusOK, map[string]any{"apps": out})
}

// GET /apps/{bundle}/install - a redirect to the current build's itms-services link. iOS starts the
// install at once when Safari follows it; an app opening the itms-services link itself leaves the
// install "pending" while the app stays in front. The guard already set Cache-Control: no-store.
func (s *Server) install(w http.ResponseWriter, r *http.Request) {
	rel, _ := s.release(r.PathValue("bundle"), "")
	if rel == nil || base(r) == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Location", installLink(manifestURL(base(r), rel, true))) // set directly: http.Redirect would clean the URL
	w.WriteHeader(http.StatusFound)
}

// release finds the current release, or the previous one when build names it.
func (s *Server) release(bundle, build string) (rel *store.Release, current bool) {
	cur, prev, err := s.store.Get(bundle)
	if err != nil {
		if !errors.Is(err, store.ErrNotPublished) {
			log.Printf("store: %v", err)
		}
		return nil, false
	}
	switch build {
	case "", cur.Build:
		return cur, true
	}
	if prev != nil && prev.Build == build {
		return prev, false
	}
	return nil, false
}

// GET /apps/{bundle}/manifest.plist and /apps/{bundle}/builds/{build}/manifest.plist: what iOS's
// installer fetches for the itms-services link.
func (s *Server) manifest(w http.ResponseWriter, r *http.Request) {
	rel, _ := s.release(r.PathValue("bundle"), r.PathValue("build"))
	if rel == nil || base(r) == "" {
		http.NotFound(w, r)
		return
	}
	prefix := base(r) + "apps/" + url.PathEscape(rel.Bundle) + "/" + rel.Build
	assets := []any{map[string]any{"kind": "software-package", "url": prefix + ".ipa"}}
	if rel.HasIcon {
		assets = append(assets,
			map[string]any{"kind": "display-image", "url": prefix + ".png"},
			map[string]any{"kind": "full-size-image", "url": prefix + ".png"})
	}
	m := map[string]any{"items": []any{map[string]any{
		"assets": assets,
		"metadata": map[string]any{"bundle-identifier": rel.Bundle, "bundle-version": rel.Version,
			"kind": "software", "title": rel.Name},
	}}}
	b, err := plist.EncodeXML(m)
	if err != nil {
		log.Printf("manifest: %v", err)
		http.Error(w, "manifest", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml")
	w.Write(b)
}

// GET /apps/{bundle}/{build}.ipa and {build}.png - only the current and previous build exist.
func (s *Server) appFile(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	var build, ext string
	if i := strings.LastIndexByte(file, '.'); i > 0 {
		build, ext = file[:i], file[i:]
	}
	rel, _ := s.release(r.PathValue("bundle"), build)
	if rel == nil || rel.Build != build || !ipa.ValidBuild(build) || (ext != ".ipa" && ext != ".png") {
		http.NotFound(w, r)
		return
	}
	path, ctype := s.store.Package(rel), "application/octet-stream"
	if ext == ".png" {
		if !rel.HasIcon {
			http.NotFound(w, r)
			return
		}
		path, ctype = s.store.Icon(rel), "image/png"
	}
	f, err := os.Open(path)
	if err != nil {
		log.Printf("serve %s: %v", path, err)
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		http.Error(w, "read", http.StatusInternalServerError)
		return
	}
	// the build is in the name, so a file never changes under its URL
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("Content-Type", ctype)
	http.ServeContent(w, r, "", st.ModTime(), f)
}
