package plist

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestXMLRoundTrip(t *testing.T) {
	in := map[string]any{"s": "a<b & ü", "i": int64(-3), "f": 1.5, "t": true, "d": []byte{1, 2, 3},
		"a": []any{"x", int64(2)}, "n": map[string]any{"k": "v"}, "date": time.Date(2027, 12, 5, 8, 31, 41, 0, time.UTC)}
	b, err := EncodeXML(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("\n in %#v\nout %#v", in, out)
	}
}

// The binary form as Apple writes it: plutil converts the XML (skipped where there is no plutil).
func TestBinaryFromPlutil(t *testing.T) {
	plutil, err := exec.LookPath("plutil")
	if err != nil {
		t.Skip("no plutil")
	}
	in := map[string]any{"CFBundleIdentifier": "tools.example.app", "UIDeviceFamily": []any{int64(1), int64(2)},
		"big": int64(1) << 40, "neg": int64(-1), "uni": "Grüße ✓", "ok": false, "r": 0.25,
		"CFBundleIcons": map[string]any{"CFBundlePrimaryIcon": map[string]any{"CFBundleIconFiles": []any{"AppIcon60x60"}}}}
	x, _ := EncodeXML(in)
	file := filepath.Join(t.TempDir(), "Info.plist")
	os.WriteFile(file, x, 0o644)
	if out, err := exec.Command(plutil, "-convert", "binary1", file).CombinedOutput(); err != nil {
		t.Fatalf("plutil: %v %s", err, out)
	}
	b, _ := os.ReadFile(file)
	out, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("\n in %#v\nout %#v", in, out)
	}
}
