// Package access decides who may use the portal, by Tailscale identity - the same model as Sofa
// (docs/api.md "Access"): no token, no pairing. A device may when it is an untagged, non-shared device
// of the owner. The owner is config.json's "owner", else settled once - the tailnet's only person when
// the portal first sees the tailnet - and kept in <data>/owner.json, so who joins later changes nothing.
//
// Who a device is comes from a Source: the portal's own Tailscale node answers WhoIs for each
// connection (package node). Not yet known is no "no": while the source cannot answer (the node still
// starting) the answer is Unknown, which the API returns as 503 not_ready.
package access

import (
	"context"
	"log"
	"net/netip"
	"path/filepath"
	"sync"

	"github.com/robertkleinschuster/dev-portal/internal/config"
)

// Verdict is the answer for one client.
type Verdict int

const (
	Unknown Verdict = iota // the source can't answer yet: ask again shortly
	Allowed
	Refused
)

// Peer is a device as Tailscale names it.
type Peer struct {
	ID     string // Tailscale's stable node id ("" when the source doesn't say)
	Name   string // MagicDNS short name
	OS     string // Tailscale's name of its OS ("iOS", "macOS", ...; "" when unknown)
	Model  string // the device's model identifier ("iPhone13,4"; "" when the source doesn't say)
	Login  string // its owner's login ("" for a tagged device)
	Tagged bool   // belongs to no person
	Shared bool   // shared in from, or connecting from, another tailnet
}

// Lookup is what a source knows about an address.
type Lookup int

const (
	NotReady Lookup = iota // the source can't answer yet
	Found
	NotFound // not a device of this tailnet as the source sees it
)

// Source tells who is behind a tailnet address.
type Source interface {
	WhoIs(ctx context.Context, client netip.AddrPort) (Peer, Lookup)
}

// Decision is a verdict with its reason (German, shown to the user) and the device, when known.
type Decision struct {
	Verdict Verdict
	Reason  string
	Peer    *Peer
	Local   bool // the Mac itself over loopback
}

// Guard holds the owner and decides with it.
type Guard struct {
	ownerFile string

	mu    sync.Mutex
	owner string
}

// New makes a guard; ownerFixed is config.json's owner ("" = settle from the tailnet).
func New(dataDir, ownerFixed string) *Guard {
	g := &Guard{ownerFile: filepath.Join(dataDir, "owner.json"), owner: ownerFixed}
	if ownerFixed == "" {
		var o struct{ Login string }
		if ok, err := config.ReadJSON(g.ownerFile, &o); err != nil {
			log.Printf("access: %v", err)
		} else if ok {
			g.owner = o.Login
		}
	}
	return g
}

// Owner is the admitted login ("" while not settled).
func (g *Guard) Owner() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.owner
}

// Settle makes the tailnet's only person the owner, once; people are the logins owning untagged,
// non-shared devices.
func (g *Guard) Settle(people []string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.owner != "" {
		return
	}
	if len(people) != 1 {
		log.Printf("access: %d people in the tailnet - set \"owner\" in config.json", len(people))
		return
	}
	g.owner = people[0]
	if err := config.WriteJSON(g.ownerFile, struct{ Login string }{g.owner}, 0o600); err != nil {
		log.Printf("access: keeping the owner: %v", err)
	}
	log.Printf("access: owner settled: %s", g.owner)
}

// Decide answers for a client, asking src who it is.
func (g *Guard) Decide(ctx context.Context, src Source, client netip.AddrPort) Decision {
	a := client.Addr().Unmap()
	if a.IsLoopback() {
		return Decision{Verdict: Allowed, Local: true}
	}
	if !IsTailnet(a) {
		return Decision{Verdict: Refused, Reason: "Das Portal ist nur im Tailnet erreichbar."}
	}
	p, l := src.WhoIs(ctx, netip.AddrPortFrom(a, client.Port()))
	return judge(p, l, g.Owner())
}

func judge(p Peer, l Lookup, owner string) Decision {
	switch l {
	case NotReady:
		return Decision{Verdict: Unknown}
	case NotFound:
		return Decision{Verdict: Refused, Reason: "Dieses Gerät ist im Tailnet nicht bekannt."}
	}
	d := Decision{Verdict: Refused, Peer: &p}
	switch {
	case p.Tagged:
		d.Reason = "Getaggte Geräte gehören keiner Person und erhalten hier keine Apps."
	case p.Shared:
		d.Reason = "Geräte, die aus einem anderen Tailnet geteilt sind, erhalten hier keine Apps."
	case owner == "":
		d.Reason = "Für dieses Portal ist noch kein Besitzer festgelegt."
	case p.Login != owner:
		d.Reason = "Dieses Gerät gehört nicht dem Besitzer dieses Portals."
	default:
		d.Verdict = Allowed
	}
	return d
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
