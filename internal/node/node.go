// Package node is the portal's own Tailscale node (tailscale.com/tsnet): a userspace node next to the
// host's Tailscale, named "apps" by default, so the portal has its own MagicDNS name and serves on the
// standard ports (https://apps.<tailnet>.ts.net/). Its state lives in <data>/tsnet; the host's Tailscale
// is never touched.
//
// The node is tagged (tag:devportal by default): it belongs to no person, its key doesn't expire, and the
// tailnet policy decides who reaches it. It logs in with an auth key from ~/.config/dev-portal/authkey
// (removed once the node is in) or, failing that, through the login URL Tailscale hands out (logged and
// shown by `devportal status`).
//
// It is also the access.Source for its connections: WhoIs on each connection's remote address.
package node

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/netip"
	"os"
	"reflect"
	"strings"
	"sync"
	"time"

	"tailscale.com/client/local"
	"tailscale.com/envknob"
	"tailscale.com/ipn"
	"tailscale.com/tsnet"

	"github.com/robertkleinschuster/dev-portal/internal/access"
	"github.com/robertkleinschuster/dev-portal/internal/config"
)

const (
	askTimeout = 10 * time.Second // a LocalAPI question; it answers in-process
	retryLogin = 5 * time.Minute  // a refused auth key is tried again this often (the policy may have changed)
)

// Status is what the node reports; the portal writes it to <data>/node.json for `devportal status`.
type Status struct {
	State      string    `json:"state"`             // Tailscale's: NoState, NeedsLogin, NeedsMachineAuth, Starting, Running, Stopped
	AuthURL    string    `json:"authURL,omitempty"` // while NeedsLogin: where to log the node in
	Name       string    `json:"name,omitempty"`    // full MagicDNS name, without the trailing dot
	CertDomain string    `json:"certDomain,omitempty"`
	IPs        []string  `json:"ips,omitempty"`
	Tags       []string  `json:"tags,omitempty"`
	Health     []string  `json:"health,omitempty"`
	Error      string    `json:"error,omitempty"`
	Updated    time.Time `json:"updated"`
}

// Running: the node is in the tailnet and has a name.
func (s Status) Running() bool { return s.State == ipn.Running.String() && s.Name != "" }

// Node runs the tsnet server.
type Node struct {
	dir, hostname       string
	tags                []string
	keyFile, statusFile string
	onStart             func(*tsnet.Server) error // listens on each new server

	mu      sync.Mutex
	srv     *tsnet.Server
	lc      *local.Client
	key     string    // the auth key srv started with
	started time.Time // when srv started
	st      Status
}

// New prepares the node; onStart is called with each started tsnet server to open its listeners.
func New(dir, hostname string, tags []string, keyFile, statusFile string, onStart func(*tsnet.Server) error) *Node {
	// Like the host's tailscaled (--no-logs-no-support): no log upload to Tailscale.
	envknob.SetNoLogsNoSupport()
	return &Node{dir: dir, hostname: hostname, tags: tags, keyFile: keyFile, statusFile: statusFile, onStart: onStart}
}

// ReadStatus reads the status the running portal last wrote (ok false: none yet).
func ReadStatus(file string) (st Status, ok bool, err error) {
	ok, err = config.ReadJSON(file, &st)
	return st, ok, err
}

// Status is the latest status.
func (n *Node) Status() Status {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.st
}

// Maintain starts the node (again, when an auth key arrives while it isn't logged in), takes its
// status, and removes the auth key file once the node is in.
func (n *Node) Maintain(ctx context.Context) Status {
	key, err := readKey(n.keyFile)
	if err != nil {
		log.Printf("node: auth key: %v", err)
	}
	n.mu.Lock()
	srv, startedWith, since := n.srv, n.key, time.Since(n.started)
	n.mu.Unlock()
	running := n.Status().Running()
	switch {
	case srv == nil:
		n.start(key)
	case key != "" && key != startedWith && !running:
		log.Printf("node: an auth key arrived - starting the node with it")
		n.Close()
		n.start(key)
	case key != "" && !running && since >= retryLogin: // quietly: a new refusal reason is logged below
		n.Close()
		n.start(key)
	}

	st := n.ask(ctx)
	n.mu.Lock()
	prev := n.st
	n.st = st
	n.mu.Unlock()
	if st.AuthURL != "" && st.AuthURL != prev.AuthURL {
		log.Printf("node: not logged in - put an auth key in %s, or open %s", n.keyFile, st.AuthURL)
	}
	if h := strings.Join(st.Health, "; "); h != "" && h != strings.Join(prev.Health, "; ") {
		log.Printf("node: %s", h)
	}
	if st.Running() && !prev.Running() {
		log.Printf("node: %s is in the tailnet (%s; tags %v)", st.Name, strings.Join(st.IPs, ", "), st.Tags)
	}
	if st.Running() && key != "" {
		if err := os.Remove(n.keyFile); err == nil {
			log.Printf("node: logged in - removed the auth key %s", n.keyFile)
		}
	}
	if !sameStatus(prev, st) {
		if err := config.WriteJSON(n.statusFile, st, 0o600); err != nil {
			log.Printf("node: %v", err)
		}
	}
	return st
}

func (n *Node) start(key string) {
	srv := &tsnet.Server{
		Dir:           n.dir,
		Hostname:      n.hostname,
		Ephemeral:     false,
		AuthKey:       key,
		AdvertiseTags: n.tags,
		UserLogf:      onceLogf(),
		// Logf (the backend's verbose log) stays unset: discarded.
	}
	if err := os.MkdirAll(n.dir, 0o700); err != nil {
		n.setError(err)
		return
	}
	if err := srv.Start(); err != nil {
		n.setError(fmt.Errorf("start: %w", err))
		return
	}
	lc, err := srv.LocalClient()
	if err != nil {
		srv.Close()
		n.setError(err)
		return
	}
	if err := n.onStart(srv); err != nil {
		srv.Close()
		n.setError(fmt.Errorf("listen: %w", err))
		return
	}
	n.mu.Lock()
	n.srv, n.lc, n.key, n.started = srv, lc, key, time.Now()
	n.st.Error = ""
	n.mu.Unlock()
}

func (n *Node) setError(err error) {
	log.Printf("node: %v", err)
	n.mu.Lock()
	n.st.Error = err.Error()
	n.mu.Unlock()
}

// Close stops the node (its state stays for the next start).
func (n *Node) Close() {
	n.mu.Lock()
	srv := n.srv
	n.srv, n.lc, n.key = nil, nil, ""
	n.mu.Unlock()
	if srv != nil {
		srv.Close()
	}
}

func (n *Node) client() *local.Client {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.lc
}

// ask takes the node's status from its LocalAPI.
func (n *Node) ask(ctx context.Context) Status {
	st := Status{Updated: time.Now().UTC().Truncate(time.Second)}
	lc := n.client()
	if lc == nil {
		n.mu.Lock()
		st.State, st.Error = "NoState", n.st.Error
		n.mu.Unlock()
		return st
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	s, err := lc.StatusWithoutPeers(ctx)
	if err != nil {
		st.State, st.Error = "NoState", err.Error()
		return st
	}
	st.State, st.AuthURL, st.Health = s.BackendState, s.AuthURL, s.Health
	if len(s.CertDomains) > 0 {
		st.CertDomain = s.CertDomains[0]
	}
	if s.Self != nil {
		st.Name = strings.TrimSuffix(s.Self.DNSName, ".")
		for _, ip := range s.Self.TailscaleIPs {
			st.IPs = append(st.IPs, ip.String())
		}
		if s.Self.Tags != nil {
			st.Tags = s.Self.Tags.AsSlice()
		}
	}
	return st
}

// People are the logins owning untagged, non-shared devices the node sees (for settling the owner).
func (n *Node) People(ctx context.Context) []string {
	lc := n.client()
	if lc == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	s, err := lc.Status(ctx)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var people []string
	for _, p := range s.Peer {
		if p.IsTagged() || p.ShareeNode {
			continue
		}
		if login := s.User[p.UserID].LoginName; login != "" && !seen[login] {
			seen[login] = true
			people = append(people, login)
		}
	}
	return people
}

// WhoIs asks the node who is behind a connection's remote address.
func (n *Node) WhoIs(ctx context.Context, client netip.AddrPort) (access.Peer, access.Lookup) {
	lc := n.client()
	if lc == nil || !n.Status().Running() {
		return access.Peer{}, access.NotReady
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	who, err := lc.WhoIs(ctx, client.String())
	switch {
	case errors.Is(err, local.ErrPeerNotFound):
		return access.Peer{}, access.NotFound
	case err != nil:
		log.Printf("node: whois %s: %v", client, err)
		return access.Peer{}, access.NotReady
	case who.Node == nil:
		return access.Peer{}, access.NotFound
	}
	nd := who.Node
	name, _, _ := strings.Cut(nd.Name, ".")
	if name == "" {
		name = nd.ComputedName
	}
	p := access.Peer{ID: string(nd.StableID), Name: name, Tagged: nd.IsTagged(),
		Shared: nd.Sharer != 0 || (nd.Hostinfo.Valid() && nd.Hostinfo.ShareeNode())}
	if nd.Hostinfo.Valid() {
		p.OS, p.Model = nd.Hostinfo.OS(), nd.Hostinfo.DeviceModel()
	}
	if !p.Tagged && who.UserProfile != nil {
		p.Login = who.UserProfile.LoginName
	}
	return p, access.Found
}

// GetCertificate is the node's tailnet certificate (Let's Encrypt through the coordination server, kept
// and renewed by tsnet in its state). A client naming no or another server name gets it too.
func (n *Node) GetCertificate(hi *tls.ClientHelloInfo) (*tls.Certificate, error) {
	lc := n.client()
	st := n.Status()
	if lc == nil || st.CertDomain == "" {
		return nil, errors.New("node: no certificate yet")
	}
	if hi.ServerName != st.CertDomain {
		h := *hi
		h.ServerName = st.CertDomain
		hi = &h
	}
	return lc.GetCertificate(hi)
}

// readKey reads the auth key file ("" when there is none).
func readKey(file string) (string, error) {
	b, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// onceLogf logs tsnet's user-facing lines, each only when it differs from the one before (tsnet repeats
// the login URL every few seconds).
func onceLogf() func(string, ...any) {
	var mu sync.Mutex
	last := ""
	return func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		mu.Lock()
		defer mu.Unlock()
		if msg == last {
			return
		}
		last = msg
		log.Printf("tsnet: %s", msg)
	}
}

func sameStatus(a, b Status) bool {
	a.Updated, b.Updated = time.Time{}, time.Time{}
	return reflect.DeepEqual(a, b)
}
