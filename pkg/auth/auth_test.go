package auth

import (
	"testing"
	"time"
)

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
