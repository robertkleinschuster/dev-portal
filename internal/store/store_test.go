package store

import (
	"archive/zip"
	"encoding/asn1"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/plist"
)

// fakeProfile: a CMS SignedData around the plist (unsigned - the portal reads only the content).
func fakeProfile(t *testing.T, bundle string) []byte {
	pl, _ := plist.EncodeXML(map[string]any{"Name": "Test Dev", "UUID": "u", "TeamIdentifier": []any{"TEAM"},
		"ExpirationDate":     time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second),
		"Entitlements":       map[string]any{"application-identifier": "TEAM." + bundle},
		"ProvisionedDevices": []any{"00008101-000000000000001E"}})
	type encap struct {
		Type    asn1.ObjectIdentifier
		Content []byte `asn1:"explicit,tag:0"`
	}
	type sd struct {
		Version int
		Digests asn1.RawValue
		Encap   encap
	}
	inner, err := asn1.Marshal(sd{1, asn1.RawValue{Class: 0, Tag: 17, IsCompound: true, Bytes: nil},
		encap{asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}, pl}})
	if err != nil {
		t.Fatal(err)
	}
	der, err := asn1.Marshal(struct {
		Type    asn1.ObjectIdentifier
		Content asn1.RawValue // [0] EXPLICIT, written out: Marshal ignores tags on a RawValue
	}{oidSignedData(), asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: inner}})
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func oidSignedData() asn1.ObjectIdentifier { return asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2} }

func fakeIPA(t *testing.T, dir, bundle, build string) string {
	info, _ := plist.EncodeXML(map[string]any{"CFBundleIdentifier": bundle, "CFBundleName": "Test",
		"CFBundleShortVersionString": "1.0", "CFBundleVersion": build, "UIDeviceFamily": []any{int64(2)}})
	file := filepath.Join(dir, build+".ipa")
	f, _ := os.Create(file)
	z := zip.NewWriter(f)
	for name, data := range map[string][]byte{"Payload/Test.app/Info.plist": info,
		"Payload/Test.app/embedded.mobileprovision":     fakeProfile(t, bundle),
		"Payload/Test.app/_CodeSignature/CodeResources": []byte("x"), "Payload/Test.app/Test": []byte("bin")} {
		w, _ := z.Create(name)
		w.Write(data)
	}
	z.Close()
	f.Close()
	return file
}

func TestPublishRollbackPrune(t *testing.T) {
	tmp := t.TempDir()
	s := Store{Dir: filepath.Join(tmp, "apps")}
	const b = "tools.example.test"
	notes := "Neu"
	for _, build := range []string{"1", "2", "3"} {
		if _, err := s.Publish(fakeIPA(t, tmp, b, build), &notes); err != nil {
			t.Fatal(err)
		}
	}
	cur, prev, err := s.Get(b)
	if err != nil || cur.Build != "3" || prev == nil || prev.Build != "2" || *cur.Notes != "Neu" || cur.Families[0] != 2 {
		t.Fatalf("after 3 publishes: %+v %+v %v", cur, prev, err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, b, "1.ipa")); !os.IsNotExist(err) {
		t.Fatal("build 1 not pruned")
	}
	if r, err := s.Rollback(b); err != nil || r.Build != "2" {
		t.Fatalf("rollback: %+v %v", r, err)
	}
	cur, prev, _ = s.Get(b)
	if cur.Build != "2" || prev.Build != "3" {
		t.Fatalf("after rollback: %s %s", cur.Build, prev.Build)
	}
	if list, _ := s.List(); len(list) != 1 || list[0].Bundle != b {
		t.Fatalf("list: %+v", list)
	}
	if _, _, err := s.Get("../etc"); err != ErrNotPublished {
		t.Fatalf("bad bundle id: %v", err)
	}
}
