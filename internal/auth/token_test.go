package auth

import (
	"encoding/base64"
	"errors"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// makeJWT builds an unsigned JWT carrying the given exp claim (seconds).
func makeJWT(exp float64) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(
		`{"exp":` + strconv.FormatFloat(exp, 'f', -1, 64) + `}`))
	return "aGVhZGVy." + payload + ".c2ln"
}

func TestStoreLoadSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.txt")
	s := NewStore(path)

	if _, err := s.Load(); !errors.Is(err, ErrMissingToken) {
		t.Fatalf("Load on missing file: want ErrMissingToken, got %v", err)
	}
	if err := s.Save("  abc.def.ghi  "); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != "abc.def.ghi" {
		t.Errorf("Load = %q, want trimmed abc.def.ghi", got)
	}

	// empty file -> ErrMissingToken
	if err := s.Save("   "); err != nil {
		t.Fatalf("Save empty: %v", err)
	}
	if _, err := s.Load(); !errors.Is(err, ErrMissingToken) {
		t.Errorf("Load on empty: want ErrMissingToken, got %v", err)
	}
}

func TestExpiry(t *testing.T) {
	got, err := Expiry(makeJWT(2000000000.5))
	if err != nil {
		t.Fatalf("Expiry: %v", err)
	}
	if got.Unix() != 2000000000 {
		t.Errorf("exp = %d, want 2000000000", got.Unix())
	}
	if _, err := Expiry("garbage"); err == nil {
		t.Error("want error for non-JWT")
	}
}

func TestValid(t *testing.T) {
	now := time.Unix(1_000_000_000, 0)
	if !Valid(makeJWT(1_000_000_600), now) {
		t.Error("future token should be valid")
	}
	if Valid(makeJWT(999_999_999), now) {
		t.Error("past token should be invalid")
	}
	if Valid("not-a-jwt", now) {
		t.Error("garbage token should be invalid")
	}
}
