package server

import (
	"bufio"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"sync"

	"github.com/robertkleinschuster/dev-portal/internal/tailnet"
)

// listeners keeps one listening socket per wanted address: loopback always, and this Mac's tailnet
// addresses as the latest snapshot names them. An address that isn't there yet (Tailscale still
// starting after a boot) is tried again at the next tick; one that went away is closed.
type listeners struct {
	s      *Server
	mu     sync.Mutex
	active map[netip.Addr]net.Listener
	failed map[netip.Addr]string // the last error per address: logged once, not every minute
}

func newListeners(s *Server) *listeners {
	return &listeners{s: s, active: map[netip.Addr]net.Listener{}, failed: map[netip.Addr]string{}}
}

var loopback = []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("::1")}

func (l *listeners) reconcile(tailnetIPs []netip.Addr) {
	want := map[netip.Addr]bool{}
	for _, a := range loopback {
		want[a] = true
	}
	for _, a := range tailnetIPs {
		if tailnet.IsTailnet(a) { // never the guest network: only what Tailscale assigned
			want[a] = true
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for a, ln := range l.active {
		if !want[a] {
			ln.Close()
			delete(l.active, a)
			log.Printf("listen: closed %s", tailnet.HostPort(a, l.s.cfg.Port))
		}
	}
	for a := range want {
		if l.active[a] != nil {
			continue
		}
		addr := tailnet.HostPort(a, l.s.cfg.Port)
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			if l.failed[a] != err.Error() {
				l.failed[a] = err.Error()
				log.Printf("listen: %s: %v (tried again every minute)", addr, err)
			}
			continue
		}
		delete(l.failed, a)
		l.active[a] = ln
		log.Printf("listen: %s", addr)
		go l.serve(ln)
	}
}

func (l *listeners) serve(ln net.Listener) {
	err := l.s.http.Serve(&sniffing{Listener: ln, s: l.s})
	if err != nil && !errors.Is(err, net.ErrClosed) && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("serve %s: %v", ln.Addr(), err)
	}
}

func (l *listeners) closeAll() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for a, ln := range l.active {
		ln.Close()
		delete(l.active, a)
	}
}

// sniffing hands TLS connections on as TLS and answers plain HTTP on the same port with a redirect to
// the HTTPS address (typing "<mac>:8443" in Safari asks over HTTP first). Peers outside the tailnet and
// loopback are dropped before a byte is read.
type sniffing struct {
	net.Listener
	s *Server
}

func (l *sniffing) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		ap, err := netip.ParseAddrPort(c.RemoteAddr().String())
		if err != nil || !(ap.Addr().Unmap().IsLoopback() || tailnet.IsTailnet(ap.Addr())) {
			c.Close()
			continue
		}
		return &peekConn{Conn: c, r: bufio.NewReader(c), s: l.s, tlsConfig: l.s.http.TLSConfig}, nil
	}
}

// peekConn decides on its first Read whether the client speaks TLS (a handshake record starts 0x16).
type peekConn struct {
	net.Conn
	r         *bufio.Reader
	s         *Server
	tlsConfig *tls.Config
	once      sync.Once
	conn      net.Conn // the TLS side, once known
	plain     bool
}

func (c *peekConn) decide() {
	c.once.Do(func() {
		b, err := c.r.Peek(1)
		if err != nil || b[0] != 0x16 {
			c.plain = true
			return
		}
		c.conn = tls.Server(&bufferedConn{Conn: c.Conn, r: c.r}, c.tlsConfig)
	})
}

func (c *peekConn) Read(p []byte) (int, error) {
	c.decide()
	if c.plain {
		c.redirect()
		return 0, net.ErrClosed
	}
	return c.conn.Read(p)
}

func (c *peekConn) Write(p []byte) (int, error) {
	c.decide()
	if c.plain {
		return 0, net.ErrClosed
	}
	return c.conn.Write(p)
}

func (c *peekConn) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return c.Conn.Close()
}

// ConnectionState lets net/http see the TLS state (r.TLS) through the wrapper.
func (c *peekConn) ConnectionState() tls.ConnectionState {
	c.decide()
	if t, ok := c.conn.(*tls.Conn); ok {
		return t.ConnectionState()
	}
	return tls.ConnectionState{}
}

// redirect answers one plain HTTP request with 308 to the same path over HTTPS, then closes.
func (c *peekConn) redirect() {
	defer c.Conn.Close()
	req, err := http.ReadRequest(c.r)
	if err != nil {
		return
	}
	base := c.s.Base()
	if base == "" {
		fmt.Fprintf(c.Conn, "HTTP/1.1 503 Service Unavailable\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		return
	}
	target := base[:len(base)-1] + req.URL.RequestURI()
	fmt.Fprintf(c.Conn, "HTTP/1.1 308 Permanent Redirect\r\nLocation: %s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", target)
}

// bufferedConn reads through the bufio.Reader that peeked.
type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (b *bufferedConn) Read(p []byte) (int, error) { return b.r.Read(p) }
