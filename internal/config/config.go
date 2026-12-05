// Package config: where the portal keeps its local settings and data. Nothing of it is in the repo -
// the repo is public; names of the tailnet, devices and keys live only on this Mac.
//
//	~/.config/dev-portal/config.json     settings (optional, every field has a default)
//	~/.config/dev-portal/portal.json     {"url": "https://<MagicDNS name>:<port>/"} for the apps' builds
//	~/.config/dev-portal/devices.json    the developer account's devices (written by `devportal devices`)
//	~/.config/dev-portal/profiles.json   the development profiles `devportal profile` manages
//	~/Library/Application Support/DevPortal/   published builds (apps/), TLS certificate (tls/), owner
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Config is config.json.
type Config struct {
	Port        int    `json:"port"`        // default 8443
	DataDir     string `json:"dataDir"`     // default ~/Library/Application Support/DevPortal
	Owner       string `json:"owner"`       // Tailscale login admitted; default: the tailnet's only person
	ASCKey      string `json:"ascKey"`      // App Store Connect API key (issuer_id, key_id, private_key)
	SigningCert string `json:"signingCert"` // PEM with the Apple Development certificate builds are signed with
	Tailscale   string `json:"tailscale"`   // the CLI; default /opt/local/bin/tailscale
}

// Home is $HOME (the LaunchDaemon sets it: a daemon has no login environment).
func Home() (string, error) {
	h := os.Getenv("HOME")
	if h == "" {
		return "", errors.New("HOME is not set")
	}
	return h, nil
}

// Dir is ~/.config/dev-portal.
func Dir() (string, error) {
	h, err := Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".config", "dev-portal"), nil
}

func expand(p, home string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[1:])
	}
	return p
}

// Load reads config.json and fills in the defaults.
func Load() (*Config, error) {
	home, err := Home()
	if err != nil {
		return nil, err
	}
	dir, _ := Dir()
	c := &Config{}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(b, c); err != nil {
			return nil, fmt.Errorf("config.json: %w", err)
		}
	}
	if c.Port == 0 {
		c.Port = 8443
	}
	if c.DataDir == "" {
		c.DataDir = filepath.Join(home, "Library", "Application Support", "DevPortal")
	}
	if c.ASCKey == "" {
		c.ASCKey = filepath.Join(dir, "asc-key.json")
	}
	if c.SigningCert == "" {
		c.SigningCert = filepath.Join(dir, "signing.pem")
	}
	if c.Tailscale == "" {
		c.Tailscale = "/opt/local/bin/tailscale"
	}
	c.DataDir, c.ASCKey, c.SigningCert = expand(c.DataDir, home), expand(c.ASCKey, home), expand(c.SigningCert, home)
	return c, nil
}

// AppsDir is where the store keeps the published builds.
func (c *Config) AppsDir() string { return filepath.Join(c.DataDir, "apps") }

// TLSDir holds the tailnet certificate.
func (c *Config) TLSDir() string { return filepath.Join(c.DataDir, "tls") }

// File is a file in ~/.config/dev-portal.
func File(name string) string {
	dir, err := Dir()
	if err != nil {
		return name
	}
	return filepath.Join(dir, name)
}

// WriteJSON writes v as JSON to path (next to it first, then renamed), creating the folder.
func WriteJSON(path string, v any, mode os.FileMode) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), mode); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// ReadJSON reads path into v; ok is false when it does not exist.
func ReadJSON(path string, v any) (ok bool, err error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	return true, nil
}
