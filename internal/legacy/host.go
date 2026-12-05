package legacy

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"path/filepath"
	"sync"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/access"
)

const (
	snapshotFor = 5 * time.Minute     // a snapshot answers for this long
	freshFor    = 10 * time.Second    // an address it lacks: refresh, unless it is this young; least time between attempts
	renewBefore = 14 * 24 * time.Hour // a certificate this close to its end is fetched again
)

// Host serves the old address: the portal's routes on the Mac's tailnet addresses at port, with the
// Mac's certificate; plain HTTP on the port is redirected. It is also the access.Source for those
// connections (a status snapshot, as before the move).
type Host struct {
	cli      CLI
	port     int
	tlsDir   string
	http     *http.Server
	redirect func() string // the base plain HTTP is sent to
	ls       *listeners

	mu       sync.Mutex
	snap     *Snapshot
	tried    time.Time
	inflight chan struct{} // closed when the running refresh ends; nil = none running
	cert     *tls.Certificate
	certName string
}

// NewHost prepares the old address; handler answers its requests, redirect names the base for plain HTTP.
func NewHost(cli CLI, port int, tlsDir string, handler http.Handler, redirect func() string) *Host {
	h := &Host{cli: cli, port: port, tlsDir: tlsDir, redirect: redirect}
	h.http = &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: h.GetCertificate},
		ErrorLog:          log.Default(),
	}
	h.ls = newListeners(h)
	return h
}

// Maintain takes a fresh snapshot, then the certificate and the listeners; it returns the old base
// ("https://<the Mac's name>:<port>/", "" while Tailscale hasn't answered) and the tailnet's people.
func (h *Host) Maintain(ctx context.Context) (base string, people []string) {
	h.refresh()
	h.mu.Lock()
	snap := h.snap
	h.mu.Unlock()
	if snap == nil {
		return "", nil
	}
	h.ensureCertificate(ctx, snap.CertDomain)
	h.ls.reconcile(snap.IPs)
	if snap.DNSName == "" {
		return "", snap.People
	}
	return fmt.Sprintf("https://%s:%d/", snap.DNSName, h.port), snap.People
}

// Close stops listening.
func (h *Host) Close() { h.ls.closeAll() }

// WhoIs answers from the snapshot; an address it lacks makes it ask Tailscale again (at most every freshFor).
func (h *Host) WhoIs(ctx context.Context, client netip.AddrPort) (access.Peer, access.Lookup) {
	a := client.Addr().Unmap()
	h.mu.Lock()
	snap, tried := h.snap, h.tried
	h.mu.Unlock()
	known := false
	age := time.Duration(1<<63 - 1)
	if snap != nil {
		_, known = snap.Peers[a]
		age = time.Since(snap.Taken)
	}
	triedNow := !tried.IsZero() && time.Since(tried) < freshFor
	if !triedNow && (age >= snapshotFor || (!known && age >= freshFor)) {
		h.refreshWait(ctx)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.snap == nil {
		return access.Peer{}, access.NotReady
	}
	p, ok := h.snap.Peers[a]
	if !ok {
		return access.Peer{}, access.NotFound
	}
	return p, access.Found
}

// refreshWait refreshes, or waits for the refresh already running (or ctx).
func (h *Host) refreshWait(ctx context.Context) {
	done := make(chan struct{})
	go func() { h.refresh(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// refresh takes a new snapshot (one at a time; a caller while one runs waits for it).
func (h *Host) refresh() {
	h.mu.Lock()
	if ch := h.inflight; ch != nil {
		h.mu.Unlock()
		<-ch
		return
	}
	ch := make(chan struct{})
	h.inflight, h.tried = ch, time.Now()
	h.mu.Unlock()

	snap, err := h.cli.Status(context.Background()) // the CLI has its own timeout
	h.mu.Lock()
	if err != nil {
		log.Printf("legacy: %v - who a device is stays open", err)
	} else {
		h.snap = snap
	}
	h.inflight = nil
	h.mu.Unlock()
	close(ch)
}

// GetCertificate is the Mac's tailnet certificate.
func (h *Host) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.cert == nil {
		return nil, fmt.Errorf("no certificate yet")
	}
	return h.cert, nil
}

// ensureCertificate loads the Mac's tailnet certificate, fetching it when missing or near its end.
func (h *Host) ensureCertificate(ctx context.Context, domain string) {
	if domain == "" {
		return
	}
	certFile := filepath.Join(h.tlsDir, "cert.pem")
	keyFile := filepath.Join(h.tlsDir, "key.pem")
	h.mu.Lock()
	have, name := h.cert, h.certName
	h.mu.Unlock()
	if have == nil || name != domain {
		if c, err := loadPair(certFile, keyFile, domain); err == nil {
			h.setCert(c, domain)
			have, name = c, domain
		}
	}
	if have != nil && time.Until(have.Leaf.NotAfter) > renewBefore && name == domain {
		return
	}
	if err := h.cli.Cert(ctx, domain, certFile, keyFile); err != nil {
		log.Printf("legacy certificate: %v", err)
		return
	}
	c, err := loadPair(certFile, keyFile, domain)
	if err != nil {
		log.Printf("legacy certificate: %v", err)
		return
	}
	h.setCert(c, domain)
	log.Printf("legacy certificate for %s until %s", domain, c.Leaf.NotAfter.Format(time.RFC3339))
}

func (h *Host) setCert(c *tls.Certificate, domain string) {
	h.mu.Lock()
	h.cert, h.certName = c, domain
	h.mu.Unlock()
}

// loadPair reads a certificate pair and checks it is for domain.
func loadPair(certFile, keyFile, domain string) (*tls.Certificate, error) {
	c, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}
	leaf, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		return nil, err
	}
	if err := leaf.VerifyHostname(domain); err != nil {
		return nil, err
	}
	c.Leaf = leaf
	return &c, nil
}
