// Package ipa reads what the portal needs from an iOS app package: Payload/<App>.app's Info.plist
// (bundle id, name, version, build, icons), its embedded provisioning profile and its icon.
package ipa

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"

	"github.com/robertkleinschuster/dev-portal/internal/plist"
	"github.com/robertkleinschuster/dev-portal/internal/profile"
)

// App describes one package.
type App struct {
	Bundle   string // CFBundleIdentifier
	Name     string // CFBundleDisplayName, else CFBundleName
	Version  string // CFBundleShortVersionString
	Build    string // CFBundleVersion
	MinOS    string // MinimumOSVersion
	Families []int  // UIDeviceFamily: 1 iPhone, 2 iPad
	Profile  *profile.Profile
	Icon     []byte // the largest icon PNG the package names; nil when it has none readable
}

// A build number goes into file names and URLs: digits and dots only (as CFBundleVersion allows).
var buildPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,2}$`)

// ValidBuild tells whether s can be a CFBundleVersion here.
func ValidBuild(s string) bool { return buildPattern.MatchString(s) }

// A bundle id goes into paths and URLs: reverse-DNS letters, digits, hyphens and dots.
var bundlePattern = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)

// ValidBundle tells whether s can be a bundle id here.
func ValidBundle(s string) bool { return bundlePattern.MatchString(s) }

const maxEntry = 64 << 20 // Info.plist, profile, icon: far below; a bigger entry is no app's metadata

// Read opens the package at file.
func Read(file string) (*App, error) {
	zr, err := zip.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("ipa: %w", err)
	}
	defer zr.Close()
	return read(&zr.Reader)
}

func read(zr *zip.Reader) (*App, error) {
	// exactly one Payload/<Name>.app/ directory holds the app
	var appDir string
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
		parts := strings.Split(f.Name, "/")
		if len(parts) >= 3 && parts[0] == "Payload" && strings.HasSuffix(parts[1], ".app") {
			dir := "Payload/" + parts[1] + "/"
			if appDir != "" && appDir != dir {
				return nil, fmt.Errorf("ipa: more than one app in Payload/ (%s, %s)", appDir, dir)
			}
			appDir = dir
		}
	}
	if appDir == "" {
		return nil, fmt.Errorf("ipa: no Payload/<App>.app")
	}
	entry := func(name string) ([]byte, error) {
		f := files[appDir+name]
		if f == nil {
			return nil, nil
		}
		if f.UncompressedSize64 > maxEntry {
			return nil, fmt.Errorf("ipa: %s is %d bytes", name, f.UncompressedSize64)
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer r.Close()
		return io.ReadAll(io.LimitReader(r, maxEntry))
	}

	infoData, err := entry("Info.plist")
	if err != nil || infoData == nil {
		return nil, fmt.Errorf("ipa: no Info.plist (%v)", err)
	}
	info, err := plist.Dict(infoData)
	if err != nil {
		return nil, fmt.Errorf("ipa: Info.plist: %w", err)
	}
	a := &App{
		Bundle:  plist.String(info, "CFBundleIdentifier"),
		Name:    plist.String(info, "CFBundleDisplayName"),
		Version: plist.String(info, "CFBundleShortVersionString"),
		Build:   plist.String(info, "CFBundleVersion"),
		MinOS:   plist.String(info, "MinimumOSVersion"),
	}
	if a.Name == "" {
		a.Name = plist.String(info, "CFBundleName")
	}
	if fams, ok := info["UIDeviceFamily"].([]any); ok {
		for _, f := range fams {
			if n, ok := f.(int64); ok {
				a.Families = append(a.Families, int(n))
			}
		}
	}
	switch {
	case !ValidBundle(a.Bundle):
		return nil, fmt.Errorf("ipa: bundle id %q", a.Bundle)
	case !ValidBuild(a.Build):
		return nil, fmt.Errorf("ipa: build %q (digits and dots, as CFBundleVersion)", a.Build)
	case a.Version == "":
		return nil, fmt.Errorf("ipa: no CFBundleShortVersionString")
	case a.Name == "":
		a.Name = strings.TrimSuffix(path.Base(appDir), ".app")
	}

	provData, err := entry("embedded.mobileprovision")
	if err != nil || provData == nil {
		return nil, fmt.Errorf("ipa: no embedded.mobileprovision (%v) - not a development-signed app", err)
	}
	if a.Profile, err = profile.Parse(provData); err != nil {
		return nil, err
	}
	if !matchesBundle(a.Profile.Bundle, a.Bundle) {
		return nil, fmt.Errorf("ipa: profile is for %s, the app is %s", a.Profile.Bundle, a.Bundle)
	}
	if files[appDir+"_CodeSignature/CodeResources"] == nil {
		return nil, fmt.Errorf("ipa: not signed (no _CodeSignature/CodeResources)")
	}
	a.Icon = icon(info, files, appDir)
	return a, nil
}

// matchesBundle: a profile's app id may end in a wildcard ("tools.robs.*" or "*").
func matchesBundle(pattern, bundle string) bool {
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(bundle, strings.TrimSuffix(pattern, "*"))
	}
	return pattern == bundle
}

// icon: of the files CFBundleIcons(~ipad) names (base names, iOS adds @2x/@3x/~ipad and .png), the one
// with the most pixels. Plain PNGs only: Xcode's "crushed" CgBI PNGs (no Xcode here) are not decoded.
func icon(info map[string]any, files map[string]*zip.File, appDir string) []byte {
	var names []string
	for _, key := range []string{"CFBundleIcons", "CFBundleIcons~ipad"} {
		names = append(names, plist.Strings(plist.Map(plist.Map(info, key), "CFBundlePrimaryIcon"), "CFBundleIconFiles")...)
	}
	names = append(names, plist.Strings(info, "CFBundleIconFiles")...)
	var best []byte
	bestPixels := 0
	for _, base := range names {
		base = strings.TrimSuffix(base, ".png")
		for _, suffix := range []string{"", "@2x", "@3x", "~ipad", "@2x~ipad", "@3x~ipad"} {
			f := files[appDir+base+suffix+".png"]
			if f == nil || f.UncompressedSize64 > maxEntry {
				continue
			}
			r, err := f.Open()
			if err != nil {
				continue
			}
			data, err := io.ReadAll(io.LimitReader(r, maxEntry))
			r.Close()
			if err != nil {
				continue
			}
			if w, h, ok := pngSize(data); ok && w*h > bestPixels {
				best, bestPixels = data, w*h
			}
		}
	}
	return best
}

// pngSize reads a plain PNG's IHDR; ok is false for anything else (CgBI included: its first chunk is CgBI).
func pngSize(b []byte) (w, h int, ok bool) {
	sig := []byte("\x89PNG\r\n\x1a\n")
	if len(b) < 24 || !bytes.Equal(b[:8], sig) || string(b[12:16]) != "IHDR" {
		return 0, 0, false
	}
	w = int(b[16])<<24 | int(b[17])<<16 | int(b[18])<<8 | int(b[19])
	h = int(b[20])<<24 | int(b[21])<<16 | int(b[22])<<8 | int(b[23])
	return w, h, w > 0 && h > 0
}
