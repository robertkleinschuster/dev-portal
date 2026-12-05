// Package server is the portal's web server: the app catalog, the install manifests and packages, the
// API for the apps' update check, and device enrollment. It serves on its own Tailscale node (package
// node: https on 443, http on 80 redirecting there), on loopback for the Mac itself, and - during the
// move - at the old address on the Mac's own tailnet addresses (package legacy). It admits devices by
// Tailscale identity (package access).
package server

import (
	"context"
	"crypto/tls"
	"errors"
	"log"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"time"

	"tailscale.com/tsnet"

	"github.com/robertkleinschuster/dev-portal/internal/access"
	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/installs"
	"github.com/robertkleinschuster/dev-portal/internal/legacy"
	"github.com/robertkleinschuster/dev-portal/internal/node"
	"github.com/robertkleinschuster/dev-portal/internal/store"
)

const (
	tick      = 60 * time.Second // node status, old address, loopback: checked this often
	quick     = 5 * time.Second  // ... while the node isn't in the tailnet yet
	nodeTLS   = ":443"
	nodePlain = ":80"
)

// Server is the running portal.
type Server struct {
	cfg      *config.Config
	store    store.Store
	installs *installs.Book // which build each device reported (api/apps/<bundle>?installed=)
	guard *access.Guard
	node  *node.Node
	host  *legacy.Host
	web   *http.Server // the node's https and loopback
	plain *http.Server // the node's http: a redirect
	tls   *tls.Config

	mu       sync.Mutex
	nodeBase string // https://<node name>/ ("" while the node isn't in)
	hostBase string // the old https://<the Mac's name>:<port>/ ("" while unknown)
	moved    bool   // a device reached the portal through the node: the node is the portal's address
	loop     map[netip.Addr]net.Listener
}

// New prepares the server from the configuration.
func New(cfg *config.Config) *Server {
	s := &Server{cfg: cfg, store: store.Store{Dir: cfg.AppsDir()}, installs: installs.Open(cfg.Installs()),
		guard: access.New(cfg.DataDir, cfg.Owner), loop: map[netip.Addr]net.Listener{}}
	var m struct{ At time.Time }
	if ok, _ := config.ReadJSON(cfg.Moved(), &m); ok {
		s.moved = true
	}
	s.node = node.New(cfg.NodeDir(), cfg.NodeName, cfg.NodeTags, config.File("authkey"), cfg.NodeStatus(), s.serveNode)
	s.host = legacy.NewHost(legacy.CLI{Path: cfg.Tailscale}, cfg.Port, cfg.TLSDir(),
		s.guarded(hostSource{s}, false, s.hostBaseFor, s.movedPages(s.mux())), s.hostBaseFor)
	s.tls = &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: s.certificate}
	s.web = newHTTP(s.guarded(s.node, true, s.nodeBaseFor, s.mux()))
	s.web.TLSConfig = s.tls
	s.plain = newHTTP(http.HandlerFunc(s.redirectPlain))
	return s
}

// hostSource is the old address's source; it defers to s.host, which is made with the handler that needs it.
type hostSource struct{ s *Server }

func (h hostSource) WhoIs(ctx context.Context, c netip.AddrPort) (access.Peer, access.Lookup) {
	return h.s.host.WhoIs(ctx, c)
}

func newHTTP(h http.Handler) *http.Server {
	return &http.Server{Handler: h, ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 120 * time.Second, ErrorLog: log.Default()}
}

// nodeBaseFor: requests through the node and loopback name the node (the old address until it is in).
func (s *Server) nodeBaseFor() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nodeBase != "" {
		return s.nodeBase
	}
	return s.hostBase
}

// hostBaseFor: requests at the old address name the node once a device reached it, the old address before.
func (s *Server) hostBaseFor() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.moved && s.nodeBase != "" {
		return s.nodeBase
	}
	return s.hostBase
}

// certificate: the node's certificate; until the node has one, the Mac's (loopback before the node is in).
func (s *Server) certificate(hi *tls.ClientHelloInfo) (*tls.Certificate, error) {
	if c, err := s.node.GetCertificate(hi); err == nil {
		return c, nil
	}
	return s.host.GetCertificate(hi)
}

// serveNode opens the node's listeners: https on 443, http on 80. tsnet closes them with the node.
func (s *Server) serveNode(srv *tsnet.Server) error {
	ln, err := srv.Listen("tcp", nodeTLS)
	if err != nil {
		return err
	}
	pl, err := srv.Listen("tcp", nodePlain)
	if err != nil {
		ln.Close()
		return err
	}
	go serve(s.web, tls.NewListener(ln, s.tls))
	go serve(s.plain, pl)
	return nil
}

func serve(h *http.Server, ln net.Listener) {
	if err := h.Serve(ln); err != nil && !errors.Is(err, net.ErrClosed) && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("serve %s: %v", ln.Addr(), err)
	}
}

// redirectPlain: http://apps/… (Safari tries plain HTTP first) -> the same path over HTTPS at the node's
// full name. No identity is needed for a redirect; the HTTPS side decides.
func (s *Server) redirectPlain(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	base := s.nodeBase
	s.mu.Unlock()
	if base == "" {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Location", base[:len(base)-1]+r.URL.RequestURI())
	w.WriteHeader(http.StatusPermanentRedirect)
}

// Run serves until ctx ends.
func (s *Server) Run(ctx context.Context) error {
	var lastFull time.Time
	for {
		full := time.Since(lastFull) >= tick
		if full {
			lastFull = time.Now()
		}
		running := s.maintain(ctx, full)
		wait := tick
		if !running {
			wait = quick
		}
		select {
		case <-ctx.Done():
			s.host.Close()
			s.closeLoopback()
			s.node.Close()
			shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			s.plain.Shutdown(shut)
			return s.web.Shutdown(shut)
		case <-time.After(wait):
		}
	}
}

// maintain: the node; on a full tick also the old address (the host's CLI), the owner, portal.json and
// loopback. It reports whether the node is in.
func (s *Server) maintain(ctx context.Context, full bool) bool {
	st := s.node.Maintain(ctx)
	if !full && !st.Running() {
		return false
	}
	hostBase, people := s.host.Maintain(ctx)
	nodeBase := ""
	if st.Running() {
		nodeBase = "https://" + st.Name + "/"
		if p := s.node.People(ctx); len(p) > 0 {
			people = p
		}
	}
	if people != nil {
		s.guard.Settle(people)
	}
	s.mu.Lock()
	if nodeBase != "" && nodeBase != s.nodeBase {
		log.Printf("portal: %s", nodeBase)
	}
	if nodeBase != "" { // a node that is momentarily out keeps its name
		s.nodeBase = nodeBase
	}
	s.hostBase = hostBase
	s.mu.Unlock()
	s.writePortalJSON()
	s.listenLoopback()
	return st.Running()
}

// writePortalJSON keeps portal.json (the URL the apps' builds bake in) at the portal's address: the node
// once a device reached it, the old address before.
func (s *Server) writePortalJSON() {
	base := s.hostBaseFor()
	if base == "" {
		return
	}
	file := config.File("portal.json")
	var cur struct{ URL string }
	if ok, _ := config.ReadJSON(file, &cur); ok && cur.URL == base {
		return
	}
	if err := config.WriteJSON(file, map[string]string{"url": base}, 0o644); err != nil {
		log.Printf("portal.json: %v", err)
		return
	}
	log.Printf("portal.json: %s", base)
}

// confirmMove: an owner's device reached the portal through the node - the tailnet policy lets the
// devices in, so the node becomes the portal's address (portal.json, links at the old address).
func (s *Server) confirmMove(d access.Decision) {
	s.mu.Lock()
	if s.moved {
		s.mu.Unlock()
		return
	}
	s.moved = true
	s.mu.Unlock()
	rec := struct {
		At     time.Time `json:"at"`
		Device string    `json:"device"`
	}{time.Now().UTC(), d.Peer.Name}
	if err := config.WriteJSON(s.cfg.Moved(), rec, 0o600); err != nil {
		log.Printf("moved.json: %v", err)
	}
	log.Printf("portal: %s reached the node - the node is the portal's address now", d.Peer.Name)
	s.writePortalJSON()
}

var loopback = []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("::1")}

// listenLoopback keeps https on loopback at the configured port: the Mac itself (tagged, so the tailnet
// policy keeps it from the node) reaches the portal there.
func (s *Server) listenLoopback() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range loopback {
		if s.loop[a] != nil {
			continue
		}
		addr := netip.AddrPortFrom(a, uint16(s.cfg.Port)).String()
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			continue // tried again at the next tick
		}
		s.loop[a] = ln
		log.Printf("listen: %s", addr)
		go serve(s.web, tls.NewListener(ln, s.tls))
	}
}

func (s *Server) closeLoopback() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for a, ln := range s.loop {
		ln.Close()
		delete(s.loop, a)
	}
}
