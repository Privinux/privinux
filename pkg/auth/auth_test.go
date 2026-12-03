package auth

import (
	"crypto/rand"
	"encoding/base64"
	"os"
	"testing"
	"time"
)

// TestMain configures a random, per-run signing secret so the tests never depend on a
// production default. Tests that need a different state (unset, short, rotated) change it
// through withSecret and withoutSecret and restore it afterwards.
func TestMain(m *testing.M) {
	if err := SetSecret(randomSecret(48)); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// randomSecret returns n cryptographically random bytes, base64-encoded to printable text,
// so the result is always a valid secret of exactly n bytes.
func randomSecret(n int) []byte {
	raw := make([]byte, n)
	if _, err := rand.Read(raw); err != nil {
		panic(err)
	}
	return []byte(base64.RawStdEncoding.EncodeToString(raw)[:n])
}

// The JWT expiry and the cookie lifetime must be the same value.
func TestTokenExpiryMatchesLifetime(t *testing.T) {
	tok, err := GenerateJWT("user-id", "alice")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ValidateJWT(tok)
	if err != nil {
		t.Fatal(err)
	}
	remaining := time.Until(claims.ExpiresAt.Time)
	if remaining > TokenLifetime || remaining < TokenLifetime-time.Minute {
		t.Fatalf("token expires in %v, want about %v", remaining, TokenLifetime)
	}
}
