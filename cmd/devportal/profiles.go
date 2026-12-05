package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/robertkleinschuster/dev-portal/internal/asc"
	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/devices"
	"github.com/robertkleinschuster/dev-portal/internal/profile"
)

// managed is one entry of profiles.json: a development profile the portal recreates when devices change.
type managed struct {
	Bundle string `json:"bundle"`
	Name   string `json:"name"` // the profile's name at App Store Connect
	File   string `json:"file"` // where the app's build reads it (~ allowed)
}

func (m managed) path() string {
	if strings.HasPrefix(m.File, "~/") {
		home, _ := config.Home()
		return filepath.Join(home, m.File[2:])
	}
	return m.File
}

func loadManaged() ([]managed, error) {
	var list []managed
	_, err := config.ReadJSON(config.File("profiles.json"), &list)
	return list, err
}

// signingCertificate finds the account's certificate the builds sign with: the one in the signing PEM,
// matched by serial number.
func signingCertificate(cfg *config.Config, c *asc.Client) (*asc.Certificate, error) {
	b, err := os.ReadFile(cfg.SigningCert)
	if err != nil {
		return nil, fmt.Errorf("signing certificate: %w", err)
	}
	var serial *big.Int
	for block, rest := pem.Decode(b); block != nil; block, rest = pem.Decode(rest) {
		if block.Type == "CERTIFICATE" {
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return nil, err
			}
			serial = cert.SerialNumber
			break
		}
	}
	if serial == nil {
		return nil, fmt.Errorf("no certificate in %s", cfg.SigningCert)
	}
	certs, err := c.DevelopmentCertificates()
	if err != nil {
		return nil, err
	}
	for i := range certs {
		n, ok := new(big.Int).SetString(certs[i].Attributes.SerialNumber, 16)
		if ok && n.Cmp(serial) == 0 {
			return &certs[i], nil
		}
	}
	return nil, fmt.Errorf("the signing certificate (serial %X) is not among the account's development certificates", serial)
}

func iosDeviceIDs(cache *devices.Cache) []string {
	var ids []string
	for _, d := range cache.Devices {
		if d.IOS() {
			ids = append(ids, d.ID)
		}
	}
	return ids
}

// writeProfile puts a profile where the build reads it; the file it replaces is kept as <file>.prev.
func writeProfile(file string, content []byte) error {
	p, err := profile.Parse(content)
	if err != nil {
		return fmt.Errorf("the new profile: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	tmp := file + ".new"
	if err := os.WriteFile(tmp, content, 0o600); err != nil {
		return err
	}
	if _, err := os.Stat(file); err == nil {
		if err := os.Rename(file, file+".prev"); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, file); err != nil {
		return err
	}
	fmt.Printf("  %s: %s, %d devices, until %s\n", file, p.Name, len(p.Devices), p.Expires.Format("2006-01-02"))
	return nil
}

// makeProfile replaces the profile named m.Name (App Store Connect can't edit one) with a new one for
// every iOS device, and writes it. Delete first: names are unique there. A failure after the delete
// leaves the local file (still valid) - run it again.
func makeProfile(cfg *config.Config, c *asc.Client, cache *devices.Cache, m managed, appName string) error {
	bundle, err := c.FindBundleID(m.Bundle)
	if err != nil {
		return err
	}
	if bundle == nil {
		if appName == "" {
			return fmt.Errorf("App ID %s is not registered (profile create --app-name registers it)", m.Bundle)
		}
		if bundle, err = c.RegisterBundleID(m.Bundle, appName); err != nil {
			return err
		}
		fmt.Printf("registered App ID %s (%s)\n", m.Bundle, bundle.ID)
	}
	cert, err := signingCertificate(cfg, c)
	if err != nil {
		return err
	}
	old, err := c.FindProfiles(m.Name)
	if err != nil {
		return err
	}
	for _, p := range old {
		if err := c.DeleteProfile(p.ID); err != nil {
			return fmt.Errorf("deleting the old %q: %w", m.Name, err)
		}
	}
	p, err := c.CreateDevelopmentProfile(m.Name, bundle.ID, cert.ID, iosDeviceIDs(cache))
	if err != nil {
		return err
	}
	content, err := p.Content()
	if err != nil {
		return err
	}
	return writeProfile(m.path(), content)
}

func renew(cfg *config.Config, c *asc.Client, cache *devices.Cache, list []managed) error {
	for _, m := range list {
		fmt.Printf("renewing %s (%s)\n", m.Name, m.Bundle)
		if err := makeProfile(cfg, c, cache, m, ""); err != nil {
			return fmt.Errorf("%s: %w", m.Name, err)
		}
	}
	return nil
}

func profileCmd(cfg *config.Config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("profile create | renew | list")
	}
	list, err := loadManaged()
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		for _, m := range list {
			line := fmt.Sprintf("%-28s %-26s %s", m.Bundle, m.Name, m.File)
			if b, err := os.ReadFile(m.path()); err == nil {
				if p, err := profile.Parse(b); err == nil {
					line += fmt.Sprintf("  (%d devices, until %s)", len(p.Devices), p.Expires.Format("2006-01-02"))
				}
			} else {
				line += "  (missing)"
			}
			fmt.Println(line)
		}
		return nil
	case "create":
		m, appName, err := parseCreate(args[1:])
		if err != nil {
			return err
		}
		for _, x := range list {
			if x.Bundle == m.Bundle && x.Name != m.Name {
				return fmt.Errorf("%s is managed already as %q", m.Bundle, x.Name)
			}
		}
		c, err := asc.Load(cfg.ASCKey)
		if err != nil {
			return err
		}
		cache, err := syncDevices(c)
		if err != nil {
			return err
		}
		if err := makeProfile(cfg, c, cache, m, appName); err != nil {
			return err
		}
		out := []managed{m}
		for _, x := range list {
			if x.Bundle != m.Bundle {
				out = append(out, x)
			}
		}
		return config.WriteJSON(config.File("profiles.json"), out, 0o600)
	case "renew":
		c, err := asc.Load(cfg.ASCKey)
		if err != nil {
			return err
		}
		cache, err := syncDevices(c)
		if err != nil {
			return err
		}
		pick := list
		if len(args) > 1 {
			pick = nil
			for _, b := range args[1:] {
				found := false
				for _, m := range list {
					if m.Bundle == b {
						pick, found = append(pick, m), true
					}
				}
				if !found {
					return fmt.Errorf("%s is not in profiles.json", b)
				}
			}
		}
		return renew(cfg, c, cache, pick)
	}
	return fmt.Errorf("profile create | renew | list")
}

func parseCreate(args []string) (m managed, appName string, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--") {
			if i+1 >= len(args) {
				return m, "", fmt.Errorf("%s needs a value", a)
			}
			i++
			switch a {
			case "--name":
				m.Name = args[i]
			case "--out":
				m.File = args[i]
			case "--app-name":
				appName = args[i]
			default:
				return m, "", fmt.Errorf("unknown %s", a)
			}
		} else if m.Bundle == "" {
			m.Bundle = a
		} else {
			return m, "", fmt.Errorf("unexpected %q", a)
		}
	}
	if m.Bundle == "" || m.Name == "" || m.File == "" {
		return m, "", fmt.Errorf("profile create BUNDLE-ID --name NAME --out FILE [--app-name NAME]")
	}
	return m, appName, nil
}
