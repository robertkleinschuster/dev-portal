// Package legacy is the portal's old address, kept for a transition (README "Moving from the old
// address"): https://<the Mac's MagicDNS name>:8443/ on the Mac's own tailnet addresses, with the Mac's
// certificate, through the host's Tailscale. Builds made before the move carry that URL; once they are
// replaced, this package and the "port" listener on the host addresses go.
//
// It asks the host's Tailscale CLI, read-only (`status --json` for who is who and the Mac's addresses,
// `cert` for the Mac's certificate). It never changes Tailscale's state - no up/down/serve/set/logout.
package legacy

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

	"github.com/robertkleinschuster/dev-portal/internal/access"
)

const (
	statusTimeout = 15 * time.Second
	certTimeout   = 180 * time.Second // ACME through the coordination server
)

// Snapshot is one `tailscale status --json`.
type Snapshot struct {
	Taken      time.Time
	DNSName    string                     // this Mac's full MagicDNS name, without the trailing dot
	CertDomain string                     // the name `tailscale cert` issues for
	IPs        []netip.Addr               // this Mac's tailnet addresses
	People     []string                   // logins owning untagged, non-shared devices
	Peers      map[netip.Addr]access.Peer // every device (this Mac too) by each of its addresses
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
	OS           string
	DNSName      string
	UserID       json.Number
	TailscaleIPs []string
	Tags         []string
	ShareeNode   bool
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
	s := &Snapshot{Taken: time.Now(), DNSName: strings.TrimSuffix(st.Self.DNSName, "."), Peers: map[netip.Addr]access.Peer{}}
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
		p := access.Peer{ID: n.ID, Name: name, OS: n.OS, Login: st.User[n.UserID.String()].LoginName, Tagged: len(n.Tags) > 0, Shared: n.ShareeNode}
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

// hostPort is the listening address for ip and port ("[v6]:port" for IPv6).
func hostPort(ip netip.Addr, port int) string {
	return netip.AddrPortFrom(ip, uint16(port)).String()
}
