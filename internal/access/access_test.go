package access

import (
	"net/netip"
	"testing"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/tailnet"
)

func TestJudge(t *testing.T) {
	ip := netip.MustParseAddr
	snap := &tailnet.Snapshot{Taken: time.Now(), Peers: map[netip.Addr]tailnet.Peer{
		ip("100.64.0.2"): {Name: "ipad", Login: "owner@example"},
		ip("100.64.0.3"): {Name: "other", Login: "friend@example"},
		ip("100.64.0.4"): {Name: "guest", Login: "owner@example", Shared: true},
		ip("100.64.0.5"): {Name: "srv", Tagged: true},
	}}
	cases := map[string]Verdict{"100.64.0.2": Allowed, "100.64.0.3": Refused, "100.64.0.4": Refused,
		"100.64.0.5": Refused, "100.64.0.9": Refused}
	for addr, want := range cases {
		if d := judge(snap, "owner@example", ip(addr)); d.Verdict != want || (want == Refused && d.Reason == "") {
			t.Errorf("%s: %+v", addr, d)
		}
	}
	if d := judge(nil, "owner@example", ip("100.64.0.2")); d.Verdict != Unknown {
		t.Errorf("no snapshot must be Unknown, got %+v", d)
	}
	if d := judge(snap, "", ip("100.64.0.2")); d.Verdict != Refused {
		t.Errorf("no owner must refuse, got %+v", d)
	}
}
