package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/ipa"
)

// Publish makes the package at file the app's current release; the release it replaces becomes the
// previous one (a republish of the same build replaces it in place and keeps the previous one).
// Packages of older builds are removed.
func (s Store) Publish(file string, notes *string) (*Release, error) {
	app, err := ipa.Read(file)
	if err != nil {
		return nil, err
	}
	if app.Profile.Expires.Before(time.Now()) {
		return nil, fmt.Errorf("the app's profile %q expired on %s", app.Profile.Name, app.Profile.Expires.Format("2006-01-02"))
	}
	unlock, err := s.lock(app.Bundle)
	if err != nil {
		return nil, err
	}
	defer unlock()

	r := &Release{
		Bundle: app.Bundle, Name: app.Name, Version: app.Version, Build: app.Build, Notes: notes,
		Published: time.Now().UTC().Truncate(time.Second), MinOS: app.MinOS, Families: app.Families,
		HasIcon: app.Icon != nil,
		Profile: Profile{Name: app.Profile.Name, Expires: app.Profile.Expires, CertExpires: app.Profile.CertExpires,
			Devices: app.Profile.Devices},
	}
	dir := s.appDir(app.Bundle)
	if r.Size, err = copyFile(file, s.Package(r)); err != nil {
		return nil, fmt.Errorf("copying the package: %w", err)
	}
	if app.Icon != nil {
		if err := writeFile(s.Icon(r), app.Icon); err != nil {
			return nil, fmt.Errorf("writing the icon: %w", err)
		}
	}
	cur, prev, err := s.Get(app.Bundle)
	if err != nil && !errors.Is(err, ErrNotPublished) {
		return nil, err
	}
	if cur != nil && cur.Build != r.Build {
		prev = cur
		if err := writeRelease(filepath.Join(dir, "previous.json"), prev); err != nil {
			return nil, err
		}
	}
	if err := writeRelease(filepath.Join(dir, "current.json"), r); err != nil {
		return nil, err
	}
	s.prune(r, prev)
	return r, nil
}

// Rollback makes the previous release current again (and the current one previous).
func (s Store) Rollback(bundle string) (*Release, error) {
	unlock, err := s.lock(bundle)
	if err != nil {
		return nil, err
	}
	defer unlock()
	cur, prev, err := s.Get(bundle)
	if err != nil {
		return nil, err
	}
	if prev == nil {
		return nil, fmt.Errorf("%s has no previous build to go back to", bundle)
	}
	if _, err := os.Stat(s.Package(prev)); err != nil {
		return nil, fmt.Errorf("the previous build's package: %w", err)
	}
	dir := s.appDir(bundle)
	if err := writeRelease(filepath.Join(dir, "previous.json"), cur); err != nil {
		return nil, err
	}
	if err := writeRelease(filepath.Join(dir, "current.json"), prev); err != nil {
		return nil, err
	}
	return prev, nil
}

// prune removes packages and icons of builds that are neither current nor previous. A failure is only
// left-over disk space: it is reported, not fatal.
func (s Store) prune(cur, prev *Release) {
	keep := map[string]bool{cur.Build: true}
	if prev != nil {
		keep[prev.Build] = true
	}
	entries, err := os.ReadDir(s.appDir(cur.Bundle))
	if err != nil {
		fmt.Fprintf(os.Stderr, "devportal: pruning old builds: %v\n", err)
		return
	}
	for _, e := range entries {
		name := e.Name()
		ext := filepath.Ext(name)
		if ext != ".ipa" && ext != ".png" {
			continue
		}
		if build := strings.TrimSuffix(name, ext); ipa.ValidBuild(build) && !keep[build] {
			if err := os.Remove(filepath.Join(s.appDir(cur.Bundle), name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				fmt.Fprintf(os.Stderr, "devportal: removing %s: %v\n", name, err)
			}
		}
	}
}
