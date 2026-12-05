package profile

import (
	"os"
	"testing"
)

// DEVPORTAL_TEST_PROFILE: a real .mobileprovision (kept outside the repo).
func TestParseReal(t *testing.T) {
	path := os.Getenv("DEVPORTAL_TEST_PROFILE")
	if path == "" {
		t.Skip("DEVPORTAL_TEST_PROFILE not set")
	}
	der, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse(der)
	if err != nil {
		t.Fatal(err)
	}
	if p.Bundle == "" || p.Expires.IsZero() || p.CertExpires.IsZero() {
		t.Fatalf("incomplete: %+v", p)
	}
	t.Logf("%s %s expires %s cert %s devices %d", p.Name, p.Bundle, p.Expires, p.CertExpires, len(p.Devices))
}
