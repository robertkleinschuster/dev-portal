// Package store keeps the published builds: per app (bundle id) the current build and the one before it
// (for a rollback), as files the server reads per request - so publishing needs no running server and
// never talks to it.
//
//	<data>/apps/<bundle>/current.json    the release offered (Release)
//	<data>/apps/<bundle>/previous.json   the one before (optional)
//	<data>/apps/<bundle>/<build>.ipa     the packages of both
//	<data>/apps/<bundle>/<build>.png     their icons (optional)
//
// Every file is written next to its target and renamed into place, and current.json is written last:
// a reader sees the old release or the new one, never a release without its package.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/ipa"
)

// Release is one published build.
type Release struct {
	Bundle    string    `json:"bundle"`
	Name      string    `json:"name"`
	Version   string    `json:"version"`
	Build     string    `json:"build"`
	Notes     *string   `json:"notes"`
	Published time.Time `json:"published"`
	Size      int64     `json:"size"`
	MinOS     string    `json:"minOS,omitempty"`
	Families  []int     `json:"families,omitempty"`
	HasIcon   bool      `json:"hasIcon"`
	Profile   Profile   `json:"profile"`
}

// Profile is what the release's embedded development profile allows.
type Profile struct {
	Name        string    `json:"name"`
	Expires     time.Time `json:"expires"`
	CertExpires time.Time `json:"certExpires"`
	Devices     []string  `json:"devices"`
}

// Store is the data folder's apps/.
type Store struct{ Dir string }

// ErrNotPublished: nothing published for the bundle id.
var ErrNotPublished = errors.New("not published")

func (s Store) appDir(bundle string) string { return filepath.Join(s.Dir, bundle) }

// Package is the path of a release's .ipa.
func (s Store) Package(r *Release) string { return filepath.Join(s.appDir(r.Bundle), r.Build+".ipa") }

// Icon is the path of a release's icon (exists only when HasIcon).
func (s Store) Icon(r *Release) string { return filepath.Join(s.appDir(r.Bundle), r.Build+".png") }

func readRelease(file string) (*Release, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var r Release
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return &r, nil
}

// Get returns the current release and the previous one (nil when there is none).
func (s Store) Get(bundle string) (cur, prev *Release, err error) {
	if !ipa.ValidBundle(bundle) {
		return nil, nil, ErrNotPublished
	}
	cur, err = readRelease(filepath.Join(s.appDir(bundle), "current.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, ErrNotPublished
	}
	if err != nil {
		return nil, nil, err
	}
	prev, err = readRelease(filepath.Join(s.appDir(bundle), "previous.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return cur, nil, nil
	}
	return cur, prev, err
}

// List returns every app's current release, by name.
func (s Store) List() ([]*Release, error) {
	entries, err := os.ReadDir(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*Release
	for _, e := range entries {
		if !e.IsDir() || !ipa.ValidBundle(e.Name()) {
			continue
		}
		cur, _, err := s.Get(e.Name())
		if errors.Is(err, ErrNotPublished) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, cur)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// lock serializes publish and rollback per app (flock: released when the process ends, however it ends).
func (s Store) lock(bundle string) (unlock func(), err error) {
	if err := os.MkdirAll(s.appDir(bundle), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(s.appDir(bundle), ".lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}

// writeFile writes data next to file and renames it into place.
func writeFile(file string, data []byte) error {
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, file)
}

func writeRelease(file string, r *Release) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(file, append(b, '\n'))
}

func copyFile(from, to string) (int64, error) {
	in, err := os.Open(from)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	tmp := to + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, to)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return n, err
}
