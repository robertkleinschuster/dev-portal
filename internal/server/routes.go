package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"

	"github.com/robertkleinschuster/dev-portal/internal/access"
)

type ctxKey struct{}

// decision is the access decision the middleware made for this request.
func decision(r *http.Request) access.Decision {
	d, _ := r.Context().Value(ctxKey{}).(access.Decision)
	return d
}

func (s *Server) routes() http.Handler { return s.guarded(s.mux()) }

// mux is every route; GET patterns answer HEAD too (iOS's installer asks for the package's size first).
func (s *Server) mux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.catalog)
	mux.HandleFunc("GET /apps/{bundle}", s.appPage)
	mux.HandleFunc("GET /apps/{bundle}/manifest.plist", s.manifest)
	mux.HandleFunc("GET /apps/{bundle}/builds/{build}/manifest.plist", s.manifest)
	mux.HandleFunc("GET /apps/{bundle}/install", s.install)
	mux.HandleFunc("GET /apps/{bundle}/{file}", s.appFile)
	mux.HandleFunc("GET /api/apps", s.apiApps)
	mux.HandleFunc("GET /api/apps/{bundle}", s.apiApp)
	mux.HandleFunc("GET /enroll.mobileconfig", s.enrollProfile)
	mux.HandleFunc("POST /enroll", s.enroll)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	return mux
}

// guarded answers every request only for admitted devices; the API with JSON errors, pages with HTML.
func (s *Server) guarded(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		ap, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "bad peer address", http.StatusBadRequest)
			return
		}
		d := s.guard.Decide(r.Context(), ap.Addr())
		if d.Verdict != access.Allowed || (s.Base() == "" && !d.Local) {
			api := len(r.URL.Path) >= 5 && r.URL.Path[:5] == "/api/"
			s.refuse(w, r, d, api)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, d)))
	})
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
