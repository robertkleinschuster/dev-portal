package server

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/access"
)

type ctxKey struct{}

// reqInfo is what the guard settled for a request: the access decision and the base its links name.
type reqInfo struct {
	d    access.Decision
	base string
}

func info(r *http.Request) reqInfo {
	i, _ := r.Context().Value(ctxKey{}).(reqInfo)
	return i
}

// decision is the access decision the guard made for this request.
func decision(r *http.Request) access.Decision { return info(r).d }

// base is the portal's URL as this request's links name it ("" while unknown).
func base(r *http.Request) string { return info(r).base }

// withBase is r as the guard hands it on (tests use it to skip the guard).
func withBase(r *http.Request, d access.Decision, b string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), ctxKey{}, reqInfo{d: d, base: b}))
}

// mux is every route; GET patterns answer HEAD too (iOS's installer asks for the package's size first).
func (s *Server) mux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.catalog)
	mux.HandleFunc("GET /apps/{bundle}", s.appPage)
	mux.HandleFunc("GET /apps/{bundle}/manifest.plist", s.manifest)
	mux.HandleFunc("GET /apps/{bundle}/builds/{build}/manifest.plist", s.manifest)
	mux.HandleFunc("GET /apps/{bundle}/install", s.install)
	mux.HandleFunc("GET /apps/{bundle}/builds/{build}/install", s.install)
	mux.HandleFunc("GET /apps/{bundle}/{file}", s.appFile)
	mux.HandleFunc("GET /api/apps", s.apiApps)
	mux.HandleFunc("GET /api/apps/{bundle}", s.apiApp)
	mux.HandleFunc("GET /api/profile", s.apiProfile)
	mux.HandleFunc("GET /enroll.mobileconfig", s.enrollProfile)
	mux.HandleFunc("POST /enroll", s.enroll)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	return mux
}

// guarded answers every request only for admitted devices; the API with JSON errors, pages with HTML.
// src tells who a client is; baseFor names the base for the request's links; viaNode marks the node's
// listener, where an admitted device confirms the move.
func (s *Server) guarded(src access.Source, viaNode bool, baseFor func() string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		ap, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "bad peer address", http.StatusBadRequest)
			return
		}
		d := s.guard.Decide(r.Context(), src, ap)
		b := baseFor()
		if d.Verdict != access.Allowed || (b == "" && !d.Local) {
			s.refuse(w, r, d, strings.HasPrefix(r.URL.Path, "/api/"))
			return
		}
		if viaNode && !d.Local {
			s.confirmMove(d)
		}
		next.ServeHTTP(w, withBase(r, d, b))
	})
}

// movedPages: at the old address, once the node is the portal's address, the pages a person opens in
// Safari move there (308), and the log names each device still using it (at most hourly). The API, the install redirect, the manifests and packages and enrollment keep
// answering: builds made before the move check for updates here, and their links now name the node.
func (s *Server) movedPages(next http.Handler) http.Handler {
	var mu sync.Mutex
	seen := map[string]time.Time{} // device -> last logged
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := base(r)
		if b != s.oldBase() {
			if p := decision(r).Peer; p != nil {
				mu.Lock()
				if time.Since(seen[p.Name]) > time.Hour {
					seen[p.Name] = time.Now()
					log.Printf("old address: %s %s %s", p.Name, r.Method, r.URL.Path)
				}
				mu.Unlock()
			}
		}
		if r.Method == http.MethodGet && isPage(r.URL.Path) && b != s.oldBase() {
			w.Header().Set("Location", b[:len(b)-1]+r.URL.RequestURI())
			w.WriteHeader(http.StatusPermanentRedirect)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// oldBase is the old address's base ("" while unknown).
func (s *Server) oldBase() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hostBase
}

// isPage: the catalog and an app's page.
func isPage(path string) bool {
	if path == "/" {
		return true
	}
	rest, ok := strings.CutPrefix(path, "/apps/")
	return ok && rest != "" && !strings.Contains(rest, "/")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // the install link keeps its "&"
	enc.Encode(v)
}

// refuse: 403 not_allowed with the reason, or 503 not_ready while the device isn't known yet.
func (s *Server) refuse(w http.ResponseWriter, r *http.Request, d access.Decision, api bool) {
	if d.Verdict == access.Refused {
		if api {
			writeJSON(w, http.StatusForbidden, map[string]string{"code": "not_allowed", "message": d.Reason})
			return
		}
		s.render(w, http.StatusForbidden, "refused", pageData{Title: "Kein Zugang", Reason: d.Reason})
		return
	}
	w.Header().Set("Retry-After", "3")
	if api {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"code": "not_ready"})
		return
	}
	s.render(w, http.StatusServiceUnavailable, "waiting", pageData{Title: "Zugang wird geprüft"})
}
