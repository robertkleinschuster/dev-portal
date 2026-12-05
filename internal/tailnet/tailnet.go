// Package tailnet asks the Tailscale CLI (read-only: `status --json`, and `cert` for this Mac's own
// certificate) who is who in the tailnet. It never changes Tailscale's state - no up/down/serve/logout.
package tailnet

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	statusTimeout = 15 * time.Second
	certTimeout   = 180 * time.Second // ACME through the coordination server
)

// Peer is one device as the snapshot names it.
type Peer struct {
	Node   string `json:"node"` // stable node id
	Name   string `json:"name"` // MagicDNS short name
	Host   string `json:"host"` // the device's own host name
	OS     string `json:"os"`
	Login  string `json:"login"`  // the owner's login ("" for a tagged device)
	Tagged bool   `json:"tagged"` // belongs to no person
	Shared bool   `json:"shared"` // shared in from another tailnet
	Online bool   `json:"online"`
}

// Snapshot is one `tailscale status --json`.
type Snapshot struct {
	Taken      time.Time
	DNSName    string              // this Mac's full MagicDNS name, without the trailing dot
	CertDomain string              // the name `tailscale cert` issues for
	IPs        []netip.Addr        // this Mac's tailnet addresses
	People     []string            // logins owning untagged, non-shared devices
	Peers      map[netip.Addr]Peer // every device (this Mac too) by each of its addresses
}

// CLI runs the tailscale command line tool.
type CLI struct{ Path string }

// Status takes a snapshot; an error when Tailscale doesn't answer or isn't running.
func (c CLI) Status(ctx context.Context) (*Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, c.Path, "status", "--json").Output()
	if err != nil {
		return nil, fmt.Errorf("tailscale status: %w", err)
	}
	return parseStatus(out)
}

type statusJSON struct {
	BackendState string
	Self         *nodeJSON
	Peer         map[string]*nodeJSON
	User         map[string]struct{ LoginName string }
	CertDomains  []string
}

type nodeJSON struct {
	ID           string
	HostName     string
	DNSName      string
	OS           string
	UserID       json.Number
	TailscaleIPs []string
	Tags         []string
	ShareeNode   bool
	Online       bool
}

func parseStatus(out []byte) (*Snapshot, error) {
	var st statusJSON
	dec := json.NewDecoder(strings.NewReader(string(out)))
	dec.UseNumber()
	if err := dec.Decode(&st); err != nil {
		return nil, fmt.Errorf("tailscale status: %w", err)
	}
	if st.BackendState != "Running" || st.Self == nil {
		return nil, fmt.Errorf("tailscale is %q", st.BackendState)
	}
	s := &Snapshot{Taken: time.Now(), DNSName: strings.TrimSuffix(st.Self.DNSName, "."), Peers: map[netip.Addr]Peer{}}
	if len(st.CertDomains) > 0 {
		s.CertDomain = st.CertDomains[0]
	}
	for _, ip := range st.Self.TailscaleIPs {
		if a, err := netip.ParseAddr(ip); err == nil {
			s.IPs = append(s.IPs, a)
		}
	}
	people := map[string]bool{}
	nodes := []*nodeJSON{st.Self}
	for _, p := range st.Peer {
		nodes = append(nodes, p)
	}
	for _, n := range nodes {
		if n == nil || n.ID == "" {
			continue
		}
		name, _, _ := strings.Cut(n.DNSName, ".")
		if name == "" {
			name = n.HostName
		}
		p := Peer{Node: n.ID, Name: name, Host: n.HostName, OS: n.OS, Login: st.User[n.UserID.String()].LoginName,
			Tagged: len(n.Tags) > 0, Shared: n.ShareeNode, Online: n.Online || n == st.Self}
		if p.Tagged {
			p.Login = "" // a tagged device belongs to no person (Tailscale lists it under a pseudo-user)
		}
		for _, ip := range n.TailscaleIPs {
			if a, err := netip.ParseAddr(ip); err == nil {
				s.Peers[a] = p
			}
		}
		if !p.Tagged && !p.Shared && p.Login != "" && !people[p.Login] {
			people[p.Login] = true
			s.People = append(s.People, p.Login)
		}
	}
	return s, nil
}

// Cert fetches the tailnet certificate for domain into certFile/keyFile. It is written next to them
// first, so a failed or partial run never replaces a working pair.
func (c CLI) Cert(ctx context.Context, domain, certFile, keyFile string) error {
	ctx, cancel := context.WithTimeout(ctx, certTimeout)
	defer cancel()
	if err := os.MkdirAll(filepath.Dir(certFile), 0o700); err != nil {
		return err
	}
	tmpCert, tmpKey := certFile+".new", keyFile+".new"
	out, err := exec.CommandContext(ctx, c.Path, "cert", "--cert-file", tmpCert, "--key-file", tmpKey, domain).CombinedOutput()
	if err != nil {
		os.Remove(tmpCert)
		os.Remove(tmpKey)
		return fmt.Errorf("tailscale cert: %w: %s", err, strings.TrimSpace(string(out)))
	}
	if err := os.Chmod(tmpKey, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpKey, keyFile); err != nil {
		return err
	}
	return os.Rename(tmpCert, certFile)
}

var (
	tailnet4 = netip.MustParsePrefix("100.64.0.0/10")
	tailnet6 = netip.MustParsePrefix("fd7a:115c:a1e0::/48")
)

// IsTailnet: a Tailscale address (CGNAT range or Tailscale's ULA prefix).
func IsTailnet(a netip.Addr) bool {
	a = a.Unmap()
	return tailnet4.Contains(a) || tailnet6.Contains(a)
}

// HostPort is the listening address for ip and port ("[v6]:port" for IPv6).
func HostPort(ip netip.Addr, port int) string {
	return netip.AddrPortFrom(ip, uint16(port)).String()
}
