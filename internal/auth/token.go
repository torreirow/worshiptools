// Package auth handles WorshipTools authentication. It loads the weAuthToken
// (shared with the Python scripts through token.txt) and exchanges it for a
// short-lived Firebase ID token used to reach the Firestore REST API.
package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// ErrMissingToken is returned when the token file is absent or empty.
var ErrMissingToken = errors.New("no weAuthToken found (run: python get_token.py)")

// TokenFunc returns the current weAuthToken. Clients call it per request so a
// refreshed token (e.g. after re-login) is picked up without reconstruction.
type TokenFunc func() (string, error)

// Store loads and persists the weAuthToken. The on-disk format is a single
// trimmed token string, identical to what get_token.py writes, so the Go and
// Python tools share one token.txt.
type Store struct {
	Path string
}

// NewStore returns a Store backed by the given token file path.
func NewStore(path string) *Store { return &Store{Path: path} }

// Load returns the stored weAuthToken, trimmed of surrounding whitespace. It
// returns ErrMissingToken if the file does not exist or is empty.
func (s *Store) Load() (string, error) {
	b, err := os.ReadFile(s.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrMissingToken
		}
		return "", fmt.Errorf("read %s: %w", s.Path, err)
	}
	t := strings.TrimSpace(string(b))
	if t == "" {
		return "", ErrMissingToken
	}
	return t, nil
}

// Save writes the weAuthToken to disk with 0600 permissions. A trailing newline
// is added to match get_token.py's output.
func (s *Store) Save(token string) error {
	return os.WriteFile(s.Path, []byte(strings.TrimSpace(token)+"\n"), 0o600)
}

// Expiry extracts the exp claim (as a time) from a JWT without verifying its
// signature. The exp claim may be fractional; the fraction is preserved.
func Expiry(jwt string) (time.Time, error) {
	parts := strings.Split(jwt, ".")
	if len(parts) < 2 {
		return time.Time{}, errors.New("not a JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("decode JWT payload: %w", err)
	}
	var claims struct {
		Exp float64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}, err
	}
	if claims.Exp == 0 {
		return time.Time{}, errors.New("JWT has no exp claim")
	}
	sec := int64(claims.Exp)
	nsec := int64((claims.Exp - float64(sec)) * 1e9)
	return time.Unix(sec, nsec), nil
}

// Valid reports whether jwt carries an exp claim strictly after now. A token
// that cannot be parsed is treated as invalid.
func Valid(jwt string, now time.Time) bool {
	exp, err := Expiry(jwt)
	if err != nil {
		return false
	}
	return exp.After(now)
}
