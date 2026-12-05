// Package devices: the developer account's devices as `devportal devices` last read them from App Store
// Connect (~/.config/dev-portal/devices.json), and devices that announced their UDID to the portal
// (enrollment, <data>/enrolled.json) but aren't registered yet.
package devices

import (
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/config"
)

// Device is one registered device.
type Device struct {
	ID       string `json:"id"` // App Store Connect id
	Name     string `json:"name"`
	UDID     string `json:"udid"`
	Model    string `json:"model"`
	Class    string `json:"class"`    // IPHONE, IPAD, MAC, ...
	Platform string `json:"platform"` // IOS, MAC_OS
	Status   string `json:"status"`   // ENABLED, DISABLED
}

// IOS: a device that runs iOS/iPadOS apps (what development profiles for iOS can name).
func (d Device) IOS() bool {
	return d.Platform == "IOS" && d.Status == "ENABLED" && (d.Class == "IPHONE" || d.Class == "IPAD" || d.Class == "IPOD")
}

// Cache is devices.json.
type Cache struct {
	Updated time.Time `json:"updated"`
	Devices []Device  `json:"devices"`
}

// LoadCache reads devices.json (empty when it was never written).
func LoadCache() (*Cache, error) {
	c := &Cache{}
	_, err := config.ReadJSON(config.File("devices.json"), c)
	return c, err
}

// Save writes devices.json.
func (c *Cache) Save() error { return config.WriteJSON(config.File("devices.json"), c, 0o600) }

// ByUDID finds a device.
func (c *Cache) ByUDID(udid string) *Device {
	for i := range c.Devices {
		if strings.EqualFold(c.Devices[i].UDID, udid) {
			return &c.Devices[i]
		}
	}
	return nil
}

// Enrolled is a device that sent its UDID through the enrollment profile.
type Enrolled struct {
	UDID    string    `json:"udid"`
	Product string    `json:"product"` // e.g. iPad13,18
	Version string    `json:"version"` // iOS build
	Name    string    `json:"name"`    // DEVICE_NAME, when the device sends it
	Tailnet string    `json:"tailnet"` // the tailnet device it came from
	At      time.Time `json:"at"`
}

// Enrollments is <data>/enrolled.json.
type Enrollments struct {
	file string
	mu   sync.Mutex
}

// NewEnrollments for a data folder.
func NewEnrollments(dataDir string) *Enrollments {
	return &Enrollments{file: filepath.Join(dataDir, "enrolled.json")}
}

// List returns the enrolled devices, newest first.
func (e *Enrollments) List() ([]Enrolled, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var list []Enrolled
	_, err := config.ReadJSON(e.file, &list)
	return list, err
}

// Add records (or updates) a device by UDID.
func (e *Enrollments) Add(d Enrolled) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	var list []Enrolled
	if _, err := config.ReadJSON(e.file, &list); err != nil {
		return err
	}
	out := []Enrolled{d}
	for _, x := range list {
		if !strings.EqualFold(x.UDID, d.UDID) {
			out = append(out, x)
		}
	}
	return config.WriteJSON(e.file, out, 0o600)
}
