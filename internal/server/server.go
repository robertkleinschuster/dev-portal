// Package server is the portal's HTTPS server: the app catalog, the install manifests and packages,
// the API for the apps' update check, and device enrollment. It listens only on this Mac's tailnet
// addresses and loopback, with the Mac's tailnet certificate, and admits devices by Tailscale identity
// (package access).
package server

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/access"
	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/store"
	"github.com/robertkleinschuster/dev-portal/internal/tailnet"
)

const (
	tick        = 60 * time.Second    // snapshot, listeners, certificate: checked this often
	renewBefore = 14 * 24 * time.Hour // a certificate this close to its end is fetched again
)

// Server is the running portal.
type Server struct {
	cfg   *config.Config
	store store.Store
	guard *access.Guard
	cli   tailnet.CLI
	http  *http.Server
	ls    *listeners

	mu       sync.Mutex
	cert     *tls.Certificate
	certName string
	base     string // https://<full name>:<port>/ ("" while the name is unknown)
}

// New prepares the server from the configuration.
func New(cfg *config.Config) *Server {
	cli := tailnet.CLI{Path: cfg.Tailscale}
	s := &Server{cfg: cfg, store: store.Store{Dir: cfg.AppsDir()}, cli: cli, guard: access.New(cli, cfg.DataDir, cfg.Owner)}
	s.http = &http.Server{
		Handler:           s.routes(),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: s.getCertificate},
		ErrorLog:          log.Default(),
	}
	s.ls = newListeners(s)
	return s
}

// Base is the portal's URL as the apps know it ("" while unknown).
func (s *Server) Base() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.base
}

func (s *Server) getCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cert == nil {
		return nil, fmt.Errorf("no certificate yet")
	}
	return s.cert, nil
}

// Run serves until ctx ends.
func (s *Server) Run(ctx context.Context) error {
	for {
		s.maintain(ctx)
		select {
		case <-ctx.Done():
			s.ls.closeAll()
			shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return s.http.Shutdown(shut)
		case <-time.After(tick):
		}
	}
}

// maintain: a fresh snapshot, then the certificate, the portal.json for the apps' builds, the listeners.
func (s *Server) maintain(ctx context.Context) {
	s.guard.Refresh(ctx)
	snap := s.guard.Snapshot()
	if snap == nil {
		s.ls.reconcile(nil) // loopback only until Tailscale answers
		return
	}
	s.ensureCertificate(ctx, snap.CertDomain)
	if snap.DNSName != "" {
		base := fmt.Sprintf("https://%s:%d/", snap.DNSName, s.cfg.Port)
		s.mu.Lock()
		changed := s.base != base
		s.base = base
		s.mu.Unlock()
		if changed {
			if err := config.WriteJSON(config.File("portal.json"), map[string]string{"url": base}, 0o644); err != nil {
				log.Printf("portal.json: %v", err)
			}
			log.Printf("portal: %s", base)
		}
	}
	s.ls.reconcile(snap.IPs)
}

// ensureCertificate loads the tailnet certificate, fetching it when missing or near its end.
func (s *Server) ensureCertificate(ctx context.Context, domain string) {
	if domain == "" {
		return
	}
	certFile := filepath.Join(s.cfg.TLSDir(), "cert.pem")
	keyFile := filepath.Join(s.cfg.TLSDir(), "key.pem")
	s.mu.Lock()
	have, name := s.cert, s.certName
	s.mu.Unlock()
	if have == nil || name != domain {
		if c, err := loadPair(certFile, keyFile, domain); err == nil {
			s.setCert(c, domain)
			have = c
		}
	}
	if have != nil && time.Until(have.Leaf.NotAfter) > renewBefore && name == domain {
		return
	}
	if err := s.cli.Cert(ctx, domain, certFile, keyFile); err != nil {
		log.Printf("certificate: %v", err)
		return
	}
	c, err := loadPair(certFile, keyFile, domain)
	if err != nil {
		log.Printf("certificate: %v", err)
		return
	}
	s.setCert(c, domain)
	log.Printf("certificate for %s until %s", domain, c.Leaf.NotAfter.Format(time.RFC3339))
}

func (s *Server) setCert(c *tls.Certificate, domain string) {
	s.mu.Lock()
	s.cert, s.certName = c, domain
	s.mu.Unlock()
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
