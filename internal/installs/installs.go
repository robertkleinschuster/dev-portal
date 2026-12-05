// Package installs keeps which build of which app each device runs, as the apps themselves report it:
// their update check asks GET api/apps/<bundle>?installed=<build> (docs/api.md), and the portal knows the
// asking device by its Tailscale identity. iOS lets no app see the others, so this book is the only place
// that knows the whole picture.
//
//	<data>/installs.json   {"devices": [Device, ...]}
//
// A device is keyed by Tailscale's stable node id (its name can change; the latest is kept). What a
// device reports replaces what it reported before for that app; nothing is guessed - an app a device
// never reported is simply not in its list.
package installs

import (
	"log"
	"sort"
	"sync"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/config"
)

// refresh: a report that changes only the time is written at most this often (the time in memory is exact).
const refresh = time.Hour

// Who is the reporting device as Tailscale names it.
type Who struct {
	ID    string // stable node id; "" falls back to the name
	Name  string // MagicDNS short name
	OS    string // "iOS", ...
	Model string // "iPhone13,4", "iPad13,18"; "" when unknown
}

// Install is the build of one app on one device.
type Install struct {
	Build string    `json:"build"`
	At    time.Time `json:"at"` // when the device last reported it
}

// Device is one device and what it runs.
type Device struct {
	ID    string             `json:"id"`
	Name  string             `json:"name"`
	OS    string             `json:"os,omitempty"`
	Model string             `json:"model,omitempty"`
	Seen  time.Time          `json:"seen"` // its latest report of any app
	Apps  map[string]Install `json:"apps"` // by bundle id
}

// Book is installs.json, in memory once read.
type Book struct {
	file string

	mu      sync.Mutex
	devices map[string]*Device
	written map[string]time.Time // key+bundle -> when last written with that time
}

type fileJSON struct {
	Devices []*Device `json:"devices"`
}

// Open reads the book (empty when the file isn't there or can't be read - the log says why).
func Open(file string) *Book {
	b := &Book{file: file, devices: map[string]*Device{}, written: map[string]time.Time{}}
	var f fileJSON
	if _, err := config.ReadJSON(file, &f); err != nil {
		log.Printf("installs: %v", err)
	}
	for _, d := range f.Devices {
		if d == nil || d.ID == "" {
			continue
		}
		if d.Apps == nil {
			d.Apps = map[string]Install{}
		}
		b.devices[d.ID] = d
		for bundle, in := range d.Apps {
			b.written[d.ID+" "+bundle] = in.At
		}
	}
	return b
}

func key(w Who) string {
	if w.ID != "" {
		return w.ID
	}
	return "name:" + w.Name
}

// Record notes that the device runs build of bundle (both validated by the caller).
func (b *Book) Record(w Who, bundle, build string, now time.Time) error {
	if w.Name == "" && w.ID == "" {
		return nil
	}
	now = now.UTC()
	k := key(w)
	b.mu.Lock()
	defer b.mu.Unlock()
	d := b.devices[k]
	if d == nil {
		d = &Device{ID: k, Apps: map[string]Install{}}
		b.devices[k] = d
	}
	changed := d.Name != w.Name || d.OS != w.OS || (w.Model != "" && d.Model != w.Model) || d.Apps[bundle].Build != build
	d.Name, d.OS = w.Name, w.OS
	if w.Model != "" {
		d.Model = w.Model
	}
	d.Seen = now
	d.Apps[bundle] = Install{Build: build, At: now}
	wk := k + " " + bundle
	if !changed && now.Sub(b.written[wk]) < refresh {
		return nil
	}
	b.written[wk] = now
	return config.WriteJSON(b.file, b.snapshotLocked(), 0o600)
}

func (b *Book) snapshotLocked() fileJSON {
	f := fileJSON{Devices: []*Device{}}
	for _, d := range b.devices {
		c := *d
		c.Apps = make(map[string]Install, len(d.Apps))
		for k, v := range d.Apps {
			c.Apps[k] = v
		}
		f.Devices = append(f.Devices, &c)
	}
	sort.Slice(f.Devices, func(i, j int) bool {
		if f.Devices[i].Name != f.Devices[j].Name {
			return f.Devices[i].Name < f.Devices[j].Name
		}
		return f.Devices[i].ID < f.Devices[j].ID
	})
	return f
}

// Devices returns a copy of every device, by name.
func (b *Book) Devices() []*Device {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.snapshotLocked().Devices
}
