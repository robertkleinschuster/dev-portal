package asc

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
)

// Device is a registered device.
type Device struct {
	ID         string
	Attributes struct {
		Name        string
		UDID        string `json:"udid"`
		Platform    string
		DeviceClass string
		Model       string
		Status      string
	}
}

// Devices lists every registered device.
func (c *Client) Devices() ([]Device, error) {
	var out []Device
	next := "/v1/devices?limit=200"
	for next != "" {
		var page struct {
			Data  []Device
			Links struct{ Next string }
		}
		if err := c.do("GET", next, nil, &page); err != nil {
			return nil, err
		}
		out = append(out, page.Data...)
		next = strings.TrimPrefix(page.Links.Next, api)
	}
	return out, nil
}

// RegisterDevice adds an iOS device (iPhone, iPad).
func (c *Client) RegisterDevice(name, udid string) (*Device, error) {
	body := map[string]any{"data": map[string]any{"type": "devices",
		"attributes": map[string]string{"name": name, "udid": udid, "platform": "IOS"}}}
	var out struct{ Data Device }
	if err := c.do("POST", "/v1/devices", body, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// BundleID is an App ID.
type BundleID struct {
	ID         string
	Attributes struct{ Identifier, Name, Platform string }
}

// FindBundleID returns the App ID with exactly this identifier (nil: none).
func (c *Client) FindBundleID(identifier string) (*BundleID, error) {
	var page struct{ Data []BundleID }
	if err := c.do("GET", "/v1/bundleIds?limit=200&filter[identifier]="+url.QueryEscape(identifier), nil, &page); err != nil {
		return nil, err
	}
	for i := range page.Data {
		if page.Data[i].Attributes.Identifier == identifier { // the filter also matches longer ids
			return &page.Data[i], nil
		}
	}
	return nil, nil
}

// RegisterBundleID creates an explicit iOS App ID.
func (c *Client) RegisterBundleID(identifier, name string) (*BundleID, error) {
	body := map[string]any{"data": map[string]any{"type": "bundleIds",
		"attributes": map[string]string{"identifier": identifier, "name": name, "platform": "IOS"}}}
	var out struct{ Data BundleID }
	if err := c.do("POST", "/v1/bundleIds", body, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// Certificate is a signing certificate.
type Certificate struct {
	ID         string
	Attributes struct {
		Name            string
		CertificateType string
		SerialNumber    string
		ExpirationDate  string
	}
}

// DevelopmentCertificates lists the Apple Development / iOS Development certificates.
func (c *Client) DevelopmentCertificates() ([]Certificate, error) {
	var page struct{ Data []Certificate }
	err := c.do("GET", "/v1/certificates?limit=200&filter[certificateType]=DEVELOPMENT,IOS_DEVELOPMENT", nil, &page)
	return page.Data, err
}

// Profile is a provisioning profile.
type Profile struct {
	ID         string
	Attributes struct {
		Name           string
		ProfileType    string
		ProfileState   string
		ExpirationDate string
		ProfileContent string // base64 .mobileprovision
		UUID           string `json:"uuid"`
	}
}

// Content is the .mobileprovision file.
func (p *Profile) Content() ([]byte, error) {
	return base64.StdEncoding.DecodeString(p.Attributes.ProfileContent)
}

// FindProfiles returns the profiles with exactly this name.
func (c *Client) FindProfiles(name string) ([]Profile, error) {
	var page struct{ Data []Profile }
	if err := c.do("GET", "/v1/profiles?limit=200&filter[name]="+url.QueryEscape(name), nil, &page); err != nil {
		return nil, err
	}
	var out []Profile
	for _, p := range page.Data {
		if p.Attributes.Name == name {
			out = append(out, p)
		}
	}
	return out, nil
}

// DeleteProfile removes a profile (installed apps keep the copy they carry until it expires).
func (c *Client) DeleteProfile(id string) error { return c.do("DELETE", "/v1/profiles/"+id, nil, nil) }

// CreateDevelopmentProfile makes an iOS development profile for the App ID, certificate and devices.
func (c *Client) CreateDevelopmentProfile(name, bundleID, certID string, deviceIDs []string) (*Profile, error) {
	if len(deviceIDs) == 0 {
		return nil, fmt.Errorf("no devices for profile %q", name)
	}
	devs := []map[string]string{}
	for _, id := range deviceIDs {
		devs = append(devs, map[string]string{"type": "devices", "id": id})
	}
	body := map[string]any{"data": map[string]any{
		"type":       "profiles",
		"attributes": map[string]string{"name": name, "profileType": "IOS_APP_DEVELOPMENT"},
		"relationships": map[string]any{
			"bundleId":     map[string]any{"data": map[string]string{"type": "bundleIds", "id": bundleID}},
			"certificates": map[string]any{"data": []map[string]string{{"type": "certificates", "id": certID}}},
			"devices":      map[string]any{"data": devs},
		},
	}}
	var out struct{ Data Profile }
	if err := c.do("POST", "/v1/profiles", body, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}
