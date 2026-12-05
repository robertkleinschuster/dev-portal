package tailnet

import (
	"net/netip"
	"testing"
)

// A made-up tailnet: this Mac (tagged), two devices of one person, one shared in, one tagged server.
const status = `{"BackendState":"Running","CertDomains":["mac.example.ts.net"],
 "Self":{"ID":"n1","HostName":"mac","DNSName":"mac.example.ts.net.","OS":"macOS","UserID":1,"TailscaleIPs":["100.64.0.1","fd7a:115c:a1e0::1"],"Tags":["tag:server"]},
 "Peer":{
  "k2":{"ID":"n2","HostName":"localhost","DNSName":"ipad.example.ts.net.","OS":"iOS","UserID":2,"TailscaleIPs":["100.64.0.2"],"Online":true},
  "k3":{"ID":"n3","HostName":"phone","DNSName":"phone.example.ts.net.","OS":"iOS","UserID":2,"TailscaleIPs":["100.64.0.3"]},
  "k4":{"ID":"n4","HostName":"guest","DNSName":"guest.example.ts.net.","OS":"iOS","UserID":3,"TailscaleIPs":["100.64.0.4"],"ShareeNode":true},
  "k5":{"ID":"n5","HostName":"srv","DNSName":"srv.example.ts.net.","OS":"linux","UserID":1,"TailscaleIPs":["100.64.0.5"],"Tags":["tag:server"]}},
 "User":{"1":{"LoginName":"tagged-devices"},"2":{"LoginName":"owner@example"},"3":{"LoginName":"friend@example"}}}`

func TestParseStatus(t *testing.T) {
	s, err := parseStatus([]byte(status))
	if err != nil {
		t.Fatal(err)
	}
	if s.DNSName != "mac.example.ts.net" || s.CertDomain != "mac.example.ts.net" || len(s.IPs) != 2 {
		t.Fatalf("self: %+v", s)
	}
	if len(s.People) != 1 || s.People[0] != "owner@example" {
		t.Fatalf("people: %v", s.People)
	}
	ipad := s.Peers[netip.MustParseAddr("100.64.0.2")]
	if ipad.Name != "ipad" || ipad.Login != "owner@example" || ipad.Tagged || ipad.Shared {
		t.Fatalf("ipad: %+v", ipad)
	}
	if srv := s.Peers[netip.MustParseAddr("100.64.0.5")]; !srv.Tagged || srv.Login != "" {
		t.Fatalf("tagged server: %+v", srv)
	}
	if !s.Peers[netip.MustParseAddr("100.64.0.4")].Shared {
		t.Fatal("shared device not marked")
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
