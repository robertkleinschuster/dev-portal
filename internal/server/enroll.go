package server

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/devices"
	"github.com/robertkleinschuster/dev-portal/internal/plist"
	"github.com/robertkleinschuster/dev-portal/internal/profile"
)

// Enrollment: iOS's "Profile Service" (Apple's Over-the-Air Profile Delivery). The device installs a
// small configuration profile, which makes it POST its UDID, model and version - signed by the device -
// to /enroll; nothing stays installed. The portal records it; registering it with Apple and renewing the
// profiles is `devportal devices add` on the Mac (it spends one of the account's device slots).

func uuid() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return strings.ToUpper(h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:])
}

// GET /enroll.mobileconfig
func (s *Server) enrollProfile(w http.ResponseWriter, r *http.Request) {
	if s.Base() == "" {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	m := map[string]any{
		"PayloadContent": map[string]any{
			"URL":              s.Base() + "enroll",
			"DeviceAttributes": []any{"UDID", "PRODUCT", "VERSION"},
		},
		"PayloadOrganization": "Entwickler-Portal",
		"PayloadDisplayName":  "Gerät beim Entwickler-Portal anmelden",
		"PayloadDescription": "Sendet die Gerätekennung (UDID), das Modell und die iOS-Version an das Entwickler-Portal " +
			"auf deinem Mac, damit Apps für dieses Gerät signiert werden können. Es bleibt nichts installiert.",
		"PayloadVersion":    int64(1),
		"PayloadUUID":       uuid(),
		"PayloadIdentifier": "portal.enroll." + strings.ToLower(uuid()),
		"PayloadType":       "Profile Service",
	}
	b, err := plist.EncodeXML(m)
	if err != nil {
		http.Error(w, "profile", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-apple-aspen-config")
	w.Header().Set("Content-Disposition", `attachment; filename="geraet-anmelden.mobileconfig"`)
	w.Write(b)
}

// POST /enroll - the device's answer: a CMS message around a property list.
func (s *Server) enroll(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "read", http.StatusBadRequest)
		return
	}
	content, err := profile.Content(body)
	if err != nil {
		content = body // a device may send the plist unsigned
	}
	d, err := plist.Dict(content)
	udid := plist.String(d, "UDID")
	if err != nil || udid == "" || len(udid) > 64 {
		log.Printf("enroll: unreadable answer (%v)", err)
		http.Error(w, "no UDID", http.StatusBadRequest)
		return
	}
	e := devices.Enrolled{UDID: udid, Product: plist.String(d, "PRODUCT"), Version: plist.String(d, "VERSION"), At: time.Now().UTC()}
	if p := decision(r).Peer; p != nil {
		e.Tailnet = p.Name
	}
	if err := devices.NewEnrollments(s.cfg.DataDir).Add(e); err != nil {
		log.Printf("enroll: %v", err)
		http.Error(w, "store", http.StatusInternalServerError)
		return
	}
	log.Printf("enroll: %s (%s, %s) from %s", udid, e.Product, e.Version, e.Tailnet)
	// iOS's installer follows a redirect after the profile service step by opening Safari there
	http.Redirect(w, r, fmt.Sprintf("%s?angemeldet=%s#geraete", s.Base(), udid), http.StatusMovedPermanently)
}
