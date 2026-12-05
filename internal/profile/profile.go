// Package profile reads a provisioning profile (.mobileprovision): a CMS SignedData message whose
// content is an XML property list. Only the content is read - its signature is Apple's and iOS checks it.
package profile

import (
	"encoding/asn1"
	"fmt"
	"strings"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/plist"
)

// Profile is what the portal shows and checks of a development profile.
type Profile struct {
	Name        string
	UUID        string
	Team        string    // TeamIdentifier
	AppID       string    // application-identifier: TEAM.bundle-id
	Bundle      string    // the bundle id the profile is for (may end in "*")
	Expires     time.Time // ExpirationDate
	Devices     []string  // ProvisionedDevices (UDIDs); empty for a distribution profile
	CertExpires time.Time // the earliest expiry of its developer certificates (zero: none parsed)
}

// RFC 5652: ContentInfo { contentType, [0] EXPLICIT content }, SignedData { version, digestAlgorithms,
// encapContentInfo { eContentType, [0] EXPLICIT eContent OCTET STRING }, ... }.
type contentInfo struct {
	Type    asn1.ObjectIdentifier
	Content asn1.RawValue `asn1:"explicit,tag:0"`
}
type signedData struct {
	Version          int
	DigestAlgorithms asn1.RawValue
	Encap            encapContent
	Rest             asn1.RawValue `asn1:"optional"` // certificates, crls, signerInfos: not needed here
}
type encapContent struct {
	Type    asn1.ObjectIdentifier
	Content []byte `asn1:"explicit,tag:0"`
}

var oidSignedData = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}

// Content returns the property list inside a profile's CMS envelope.
func Content(der []byte) ([]byte, error) {
	var ci contentInfo
	if _, err := asn1.Unmarshal(der, &ci); err != nil {
		return nil, fmt.Errorf("profile: not a CMS message: %w", err)
	}
	if !ci.Type.Equal(oidSignedData) {
		return nil, fmt.Errorf("profile: CMS content type %v, not SignedData", ci.Type)
	}
	var sd signedData
	if _, err := asn1.UnmarshalWithParams(ci.Content.Bytes, &sd, ""); err != nil {
		// asn1 parses SET OF fields leniently only as RawValue; anything else is a damaged profile
		return nil, fmt.Errorf("profile: SignedData: %w", err)
	}
	if len(sd.Encap.Content) == 0 {
		return nil, fmt.Errorf("profile: no content")
	}
	return sd.Encap.Content, nil
}

// Parse reads a .mobileprovision file's bytes.
func Parse(der []byte) (*Profile, error) {
	content, err := Content(der)
	if err != nil {
		return nil, err
	}
	d, err := plist.Dict(content)
	if err != nil {
		return nil, fmt.Errorf("profile: %w", err)
	}
	p := &Profile{
		Name:    plist.String(d, "Name"),
		UUID:    plist.String(d, "UUID"),
		Devices: plist.Strings(d, "ProvisionedDevices"),
	}
	if teams := plist.Strings(d, "TeamIdentifier"); len(teams) > 0 {
		p.Team = teams[0]
	}
	p.AppID = plist.String(plist.Map(d, "Entitlements"), "application-identifier")
	p.Bundle = strings.TrimPrefix(p.AppID, p.Team+".")
	p.Expires, _ = d["ExpirationDate"].(time.Time)
	if p.Expires.IsZero() || p.AppID == "" {
		return nil, fmt.Errorf("profile: no expiry or application identifier")
	}
	if certs, ok := d["DeveloperCertificates"].([]any); ok {
		for _, c := range certs {
			if b, ok := c.([]byte); ok {
				if t, err := certNotAfter(b); err == nil && (p.CertExpires.IsZero() || t.Before(p.CertExpires)) {
					p.CertExpires = t
				}
			}
		}
	}
	return p, nil
}

// Covers tells whether the profile lets a device with this UDID run the app.
func (p *Profile) Covers(udid string) bool {
	for _, d := range p.Devices {
		if strings.EqualFold(d, udid) {
			return true
		}
	}
	return false
}
