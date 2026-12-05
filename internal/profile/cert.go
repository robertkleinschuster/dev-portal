package profile

import (
	"crypto/x509"
	"time"
)

// certNotAfter is a DER certificate's expiry.
func certNotAfter(der []byte) (time.Time, error) {
	c, err := x509.ParseCertificate(der)
	if err != nil {
		return time.Time{}, err
	}
	return c.NotAfter, nil
}
