// Package access decides who may use the portal, by Tailscale identity - the same model as Sofa
// (docs/api.md "Access"): no token, no pairing. A device may when it is an untagged, non-shared device
// of the owner. The owner is config.json's "owner", else settled once - the tailnet's only person when
// the portal first sees the tailnet - and kept in <data>/owner.json, so who joins later changes nothing.
//
// Not yet known is no "no": while there is no snapshot (Tailscale not answering, the first one not
// taken) the answer is Unknown, which the API returns as 503 not_ready.
package access

import (
	"context"
	"log"
	"net/netip"
	"path/filepath"
	"sync"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/tailnet"
)

const (
	snapshotFor = 5 * time.Minute  // a snapshot answers for this long
	freshFor    = 10 * time.Second // an address it lacks: refresh, unless it is this young; least time between attempts
)

// Verdict is the answer for one client.
type Verdict int

const (
	Unknown Verdict = iota // no snapshot yet: ask again shortly
	Allowed
	Refused
)

// Decision is a verdict with its reason (German, shown to the user) and the device, when known.
type Decision struct {
	Verdict Verdict
	Reason  string
	Peer    *tailnet.Peer
	Local   bool // the Mac itself over loopback
}

// Guard holds the latest snapshot and the owner.
type Guard struct {
	cli       tailnet.CLI
	ownerFile string
	fixed     string // config.json's owner

	mu       sync.Mutex
	snap     *tailnet.Snapshot
	owner    string
	tried    time.Time
	inflight chan struct{} // closed when the running refresh ends; nil = none running
}

// New makes a guard; ownerFixed is config.json's owner ("" = settle from the tailnet).
func New(cli tailnet.CLI, dataDir, ownerFixed string) *Guard {
	g := &Guard{cli: cli, ownerFile: filepath.Join(dataDir, "owner.json"), fixed: ownerFixed}
	if ownerFixed != "" {
		g.owner = ownerFixed
	} else {
		var o struct{ Login string }
		if ok, err := config.ReadJSON(g.ownerFile, &o); err != nil {
			log.Printf("access: %v", err)
		} else if ok {
			g.owner = o.Login
		}
	}
	return g
}

// Snapshot returns the latest snapshot (nil: none yet).
func (g *Guard) Snapshot() *tailnet.Snapshot {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.snap
}

// Owner is the admitted login ("" while not settled).
func (g *Guard) Owner() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.owner
}

// Refresh takes a new snapshot (one at a time; a caller while one runs waits for it).
func (g *Guard) Refresh(ctx context.Context) {
	g.mu.Lock()
	if ch := g.inflight; ch != nil {
		g.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
		}
		return
	}
	ch := make(chan struct{})
	g.inflight, g.tried = ch, time.Now()
	g.mu.Unlock()

	snap, err := g.cli.Status(context.Background()) // not ctx: waiters share it; the CLI has its own timeout
	g.mu.Lock()
	if err != nil {
		log.Printf("access: %v - who a device is stays open", err)
	} else {
		g.snap = snap
		g.settleOwner(snap)
	}
	g.inflight = nil
	g.mu.Unlock()
	close(ch)
}

// settleOwner: the tailnet's only person becomes the owner, once (mu held).
func (g *Guard) settleOwner(s *tailnet.Snapshot) {
	if g.owner != "" || len(s.People) != 1 {
		if g.owner == "" {
			log.Printf("access: %d people in the tailnet - set \"owner\" in config.json", len(s.People))
		}
		return
	}
	g.owner = s.People[0]
	if err := config.WriteJSON(g.ownerFile, struct{ Login string }{g.owner}, 0o600); err != nil {
		log.Printf("access: keeping the owner: %v", err)
	}
	log.Printf("access: owner settled: %s", g.owner)
}

// Decide answers for a client address.
func (g *Guard) Decide(ctx context.Context, client netip.Addr) Decision {
	client = client.Unmap()
	if client.IsLoopback() {
		return Decision{Verdict: Allowed, Local: true}
	}
	if !tailnet.IsTailnet(client) {
		return Decision{Verdict: Refused, Reason: "Das Portal ist nur im Tailnet erreichbar."}
	}
	g.mu.Lock()
	snap, tried := g.snap, g.tried
	g.mu.Unlock()
	known := false
	if snap != nil {
		_, known = snap.Peers[client]
	}
	age := time.Duration(1<<63 - 1)
	if snap != nil {
		age = time.Since(snap.Taken)
	}
	triedNow := !tried.IsZero() && time.Since(tried) < freshFor
	if !triedNow && (age >= snapshotFor || (!known && age >= freshFor)) {
		g.Refresh(ctx)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return judge(g.snap, g.owner, client)
}

func judge(s *tailnet.Snapshot, owner string, client netip.Addr) Decision {
	if s == nil {
		return Decision{Verdict: Unknown}
	}
	p, ok := s.Peers[client]
	if !ok {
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
