// Package asc talks to the App Store Connect API (devices, bundle ids, certificates, profiles) with the
// team's API key: a JWT signed with ES256 per request burst.
package asc

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const api = "https://api.appstoreconnect.apple.com"

// Client is an authenticated API client.
type Client struct {
	issuer, keyID string
	key           *ecdsa.PrivateKey
	http          *http.Client
}

// Load reads a unified key file {"issuer_id", "key_id", "private_key": PEM}.
func Load(path string) (*Client, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("API key: %w", err)
	}
	var k struct {
		Issuer string `json:"issuer_id"`
		KeyID  string `json:"key_id"`
		Key    string `json:"private_key"`
	}
	if err := json.Unmarshal(b, &k); err != nil {
		return nil, fmt.Errorf("API key %s: %w", path, err)
	}
	// the key as Apple's .p8 (PEM), or its PKCS#8 DER in base64 (rcodesign's unified key file)
	var der []byte
	if block, _ := pem.Decode([]byte(k.Key)); block != nil {
		der = block.Bytes
	} else if der, err = base64.StdEncoding.DecodeString(strings.TrimSpace(k.Key)); err != nil {
		return nil, fmt.Errorf("API key %s: neither PEM nor base64", path)
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, fmt.Errorf("API key: %w", err)
	}
	ec, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("API key: %T, not an EC key", parsed)
	}
	return &Client{issuer: k.Issuer, keyID: k.KeyID, key: ec, http: &http.Client{Timeout: 60 * time.Second}}, nil
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// token is a JWT valid for 15 minutes (Apple allows at most 20).
func (c *Client) token() (string, error) {
	h, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": c.keyID, "typ": "JWT"})
	now := time.Now()
	p, _ := json.Marshal(map[string]any{"iss": c.issuer, "iat": now.Unix(), "exp": now.Add(15 * time.Minute).Unix(), "aud": "appstoreconnect-v1"})
	signing := b64(h) + "." + b64(p)
	sum := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, c.key, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64) // JWS: r and s as two 32-byte big-endian numbers, not ASN.1
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signing + "." + b64(sig), nil
}

// APIError is an error answer of the API.
type APIError struct {
	Status int
	Detail string
}

func (e *APIError) Error() string { return fmt.Sprintf("App Store Connect: %d %s", e.Status, e.Detail) }

// do sends a request; out (may be nil) receives the JSON answer.
func (c *Client) do(method, path string, body, out any) error {
	tok, err := c.token()
	if err != nil {
		return err
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, api+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Errors []struct{ Title, Detail string }
		}
		json.Unmarshal(data, &e)
		var parts []string
		for _, x := range e.Errors {
			parts = append(parts, x.Title+": "+x.Detail)
		}
		if len(parts) == 0 {
			parts = append(parts, strings.TrimSpace(string(data)))
		}
		return &APIError{Status: resp.StatusCode, Detail: strings.Join(parts, "; ")}
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}
