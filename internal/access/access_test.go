package access

import (
	"context"
	"net/netip"
	"testing"
)

// fakeSource answers from a table; ready=false is a source that can't answer yet.
type fakeSource struct {
	ready bool
	peers map[netip.Addr]Peer
}

func (f fakeSource) WhoIs(_ context.Context, c netip.AddrPort) (Peer, Lookup) {
	if !f.ready {
		return Peer{}, NotReady
	}
	p, ok := f.peers[c.Addr()]
	if !ok {
		return Peer{}, NotFound
	}
	return p, Found
}

func TestDecide(t *testing.T) {
	ip := netip.MustParseAddr
	src := fakeSource{ready: true, peers: map[netip.Addr]Peer{
		ip("100.64.0.2"):        {Name: "ipad", Login: "owner@example"},
		ip("100.64.0.3"):        {Name: "other", Login: "friend@example"},
		ip("100.64.0.4"):        {Name: "guest", Login: "owner@example", Shared: true},
		ip("100.64.0.5"):        {Name: "srv", Tagged: true},
		ip("fd7a:115c:a1e0::2"): {Name: "ipad", Login: "owner@example"},
	}}
	g := &Guard{owner: "owner@example"}
	cases := map[string]Verdict{"100.64.0.2": Allowed, "100.64.0.3": Refused, "100.64.0.4": Refused,
		"100.64.0.5": Refused, "100.64.0.9": Refused, "192.168.1.5": Refused, "127.0.0.1": Allowed,
		"::ffff:100.64.0.2": Allowed, "fd7a:115c:a1e0::2": Allowed}
	for addr, want := range cases {
		d := g.Decide(context.Background(), src, netip.AddrPortFrom(ip(addr), 50000))
		if d.Verdict != want || (want == Refused && d.Reason == "") {
			t.Errorf("%s: %+v", addr, d)
		}
	}
	if d := g.Decide(context.Background(), fakeSource{}, netip.MustParseAddrPort("100.64.0.2:1")); d.Verdict != Unknown {
		t.Errorf("a source not ready must be Unknown, got %+v", d)
	}
	if d := (&Guard{}).Decide(context.Background(), src, netip.MustParseAddrPort("100.64.0.2:1")); d.Verdict != Refused {
		t.Errorf("no owner must refuse, got %+v", d)
	}
}

func TestSettle(t *testing.T) {
	g := New(t.TempDir(), "")
	g.Settle([]string{"a@example", "b@example"})
	if g.Owner() != "" {
		t.Fatalf("two people must not settle, got %q", g.Owner())
	}
	g.Settle([]string{"a@example"})
	g.Settle([]string{"b@example"})
	if g.Owner() != "a@example" {
		t.Fatalf("owner %q, want the first only person", g.Owner())
	}
}

func TestIsTailnet(t *testing.T) {
	for addr, want := range map[string]bool{"100.64.0.1": true, "100.127.255.255": true, "100.128.0.1": false,
		"192.168.1.2": false, "fd7a:115c:a1e0::5": true, "::ffff:100.70.1.1": true, "fe80::1": false} {
		if got := IsTailnet(netip.MustParseAddr(addr)); got != want {
			t.Errorf("%s: %v", addr, got)
		}
	}
}
