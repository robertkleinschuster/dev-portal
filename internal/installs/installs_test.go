package installs

import (
	"path/filepath"
	"testing"
	"time"
)

func TestRecordKeepsTheLatestBuildPerDeviceAndSurvivesARestart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "installs.json")
	b := Open(file)
	t0 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	ipad := Who{ID: "nA", Name: "ipad", OS: "iOS", Model: "iPad13,18"}
	if err := b.Record(ipad, "org.example.app", "7", t0); err != nil {
		t.Fatal(err)
	}
	b.Record(ipad, "org.example.app", "8", t0.Add(time.Minute))
	b.Record(Who{ID: "nB", Name: "phone", OS: "iOS"}, "org.example.app", "6", t0)
	b.Record(Who{ID: "nA", Name: "ipad-renamed", OS: "iOS"}, "org.example.other", "3", t0.Add(2*time.Minute))

	for _, got := range [][]*Device{b.Devices(), Open(file).Devices()} {
		if len(got) != 2 || got[0].Name != "ipad-renamed" || got[1].Name != "phone" {
			t.Fatalf("devices: %+v", got)
		}
		a := got[0]
		if a.Model != "iPad13,18" || a.Apps["org.example.app"].Build != "8" || a.Apps["org.example.other"].Build != "3" {
			t.Fatalf("ipad: %+v", a)
		}
		if !a.Seen.Equal(t0.Add(2 * time.Minute)) {
			t.Fatalf("seen: %v", a.Seen)
		}
	}
}

func TestATimeOnlyReportIsWrittenAtMostHourly(t *testing.T) {
	file := filepath.Join(t.TempDir(), "installs.json")
	b := Open(file)
	t0 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	w := Who{ID: "n", Name: "phone"}
	b.Record(w, "org.example.app", "7", t0)
	b.Record(w, "org.example.app", "7", t0.Add(10*time.Minute))
	if got := Open(file).Devices()[0].Apps["org.example.app"].At; !got.Equal(t0) {
		t.Fatalf("written again within the hour: %v", got)
	}
	if got := b.Devices()[0].Apps["org.example.app"].At; !got.Equal(t0.Add(10 * time.Minute)) {
		t.Fatalf("memory keeps the exact time: %v", got)
	}
	b.Record(w, "org.example.app", "7", t0.Add(61*time.Minute))
	if got := Open(file).Devices()[0].Apps["org.example.app"].At; !got.Equal(t0.Add(61 * time.Minute)) {
		t.Fatalf("not refreshed after an hour: %v", got)
	}
}

func TestAnUnnamedReporterIsIgnored(t *testing.T) {
	b := Open(filepath.Join(t.TempDir(), "installs.json"))
	b.Record(Who{}, "org.example.app", "7", time.Now())
	if len(b.Devices()) != 0 {
		t.Fatal("recorded a device without identity")
	}
}
