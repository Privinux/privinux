package auth

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// withSecret installs secret for the duration of the test and restores the previous one.
func withSecret(t *testing.T, secret []byte) {
	t.Helper()
	secretMu.RLock()
	prev := jwtSecret
	secretMu.RUnlock()
	if err := SetSecret(secret); err != nil {
		t.Fatalf("SetSecret: %v", err)
	}
	t.Cleanup(func() {
		secretMu.Lock()
		jwtSecret = prev
		secretMu.Unlock()
	})
}

// withoutSecret simulates a process where no secret was ever configured.
func withoutSecret(t *testing.T) {
	t.Helper()
	secretMu.Lock()
	prev := jwtSecret
	jwtSecret = nil
	secretMu.Unlock()
	t.Cleanup(func() {
		secretMu.Lock()
		jwtSecret = prev
		secretMu.Unlock()
	})
}

// signWith signs claims with an arbitrary key and method, the way an attacker (or another
// service) would, without going through GenerateJWT.
func signWith(t *testing.T, key []byte, method jwt.SigningMethod, claims jwt.Claims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return s
}

func validClaims() *Claims {
	return &Claims{
		UserID:   "00000000-0000-0000-0000-000000000001",
		Username: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
}

// RFC 7518 section 3.2: an HS256 key must be at least 256 bits. Anything shorter, empty, or
// obviously a placeholder must be refused.
func TestSetSecretRejectsUnsafeSecrets(t *testing.T) {
	cases := []struct {
		name   string
		secret string
		want   error
	}{
		{"empty", "", ErrSecretTooShort},
		{"one byte", "a", ErrSecretTooShort},
		{"the old hard-coded secret", "your-secret-key", ErrSecretTooShort},
		{"31 random-looking bytes", string(randomSecret(31)), ErrSecretTooShort},
		{"one repeated byte", strings.Repeat("a", 64), ErrSecretWeak},
		{"two alternating bytes", strings.Repeat("ab", 32), ErrSecretWeak},
		{"the previous dev fallback prefix", "dev-secret-change-in-production-", ErrSecretWeak},
		{"placeholder padded past 32 bytes", "your-secret-key-0123456789abcdefg", ErrSecretWeak},
		{"changeme padded past 32 bytes", "ChangeMe-xyz0123456789abcdefghijk", ErrSecretWeak},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := SetSecret([]byte(tc.secret))
			if !errors.Is(err, tc.want) {
				t.Fatalf("SetSecret(%q) = %v, want %v", tc.secret, err, tc.want)
			}
		})
	}
}

func TestSetSecretAcceptsStrongSecrets(t *testing.T) {
	cases := map[string][]byte{
		"exactly 32 random bytes":   randomSecret(MinSecretBytes),
		"64 random bytes":           randomSecret(64),
		"64 hex characters":         []byte("9f2b7c1d4e6a8f03b5d7e9c1a3f5b7d90246813579acebdf02468ace13579bdf"),
		"a long passphrase":         []byte("correct horse battery staple, with enough extra words to be long"),
		"base64 of 32 random bytes": []byte(base64.StdEncoding.EncodeToString(randomSecret(32))),
	}
	for name, secret := range cases {
		t.Run(name, func(t *testing.T) {
			withSecret(t, secret)
			tok, err := GenerateJWT("id", "alice")
			if err != nil {
				t.Fatalf("GenerateJWT: %v", err)
			}
			if _, err := ValidateJWT(tok); err != nil {
				t.Fatalf("ValidateJWT: %v", err)
			}
		})
	}
}

// A rejected secret must never silently replace a working one, and must never leave the
// process without one.
func TestSetSecretFailureKeepsCurrentSecret(t *testing.T) {
	good := randomSecret(40)
	withSecret(t, good)
	before, err := GenerateJWT("id", "alice")
	if err != nil {
		t.Fatal(err)
	}

	if err := SetSecret([]byte("short")); err == nil {
		t.Fatal("short secret accepted")
	}
	if _, err := ValidateJWT(before); err != nil {
		t.Fatalf("token signed before the failed SetSecret no longer validates: %v", err)
	}
}

// The caller must not be able to change the key after handing it over.
func TestSetSecretCopiesItsInput(t *testing.T) {
	secret := randomSecret(40)
	withSecret(t, secret)
	tok, err := GenerateJWT("id", "alice")
	if err != nil {
		t.Fatal(err)
	}
	for i := range secret {
		secret[i] = 'z'
	}
	if _, err := ValidateJWT(tok); err != nil {
		t.Fatalf("mutating the caller's slice changed the active key: %v", err)
	}
}

func TestLoadSecretFromEnv(t *testing.T) {
	t.Run("unset is refused", func(t *testing.T) {
		withSecret(t, randomSecret(40))
		t.Setenv("JWT_SECRET", "")
		if err := LoadSecretFromEnv(); !errors.Is(err, ErrSecretNotConfigured) {
			t.Fatalf("got %v, want ErrSecretNotConfigured", err)
		}
	})
	t.Run("short is refused", func(t *testing.T) {
		withSecret(t, randomSecret(40))
		t.Setenv("JWT_SECRET", "too-short")
		if err := LoadSecretFromEnv(); !errors.Is(err, ErrSecretTooShort) {
			t.Fatalf("got %v, want ErrSecretTooShort", err)
		}
	})
	t.Run("whitespace only is refused", func(t *testing.T) {
		withSecret(t, randomSecret(40))
		t.Setenv("JWT_SECRET", "   \n\t ")
		if err := LoadSecretFromEnv(); !errors.Is(err, ErrSecretNotConfigured) {
			t.Fatalf("got %v, want ErrSecretNotConfigured", err)
		}
	})
	t.Run("a valid value is the key that signs tokens", func(t *testing.T) {
		secret := string(randomSecret(48))
		withSecret(t, randomSecret(40)) // restore point
		t.Setenv("JWT_SECRET", secret)
		if err := LoadSecretFromEnv(); err != nil {
			t.Fatalf("LoadSecretFromEnv: %v", err)
		}
		tok, err := GenerateJWT("id", "alice")
		if err != nil {
			t.Fatal(err)
		}
		// Independently verify the signature with the exact bytes from the environment.
		parsed, err := jwt.ParseWithClaims(tok, &Claims{}, func(*jwt.Token) (any, error) { return []byte(secret), nil })
		if err != nil || !parsed.Valid {
			t.Fatalf("token is not signed with JWT_SECRET: %v", err)
		}
	})
	t.Run("surrounding whitespace from a mounted secret file is trimmed", func(t *testing.T) {
		secret := string(randomSecret(48))
		withSecret(t, randomSecret(40))
		t.Setenv("JWT_SECRET", secret+"\n")
		if err := LoadSecretFromEnv(); err != nil {
			t.Fatalf("LoadSecretFromEnv: %v", err)
		}
		tok, err := GenerateJWT("id", "alice")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := jwt.ParseWithClaims(tok, &Claims{}, func(*jwt.Token) (any, error) { return []byte(secret), nil }); err != nil {
			t.Fatalf("trimmed secret did not sign the token: %v", err)
		}
	})
}

// With no secret there is no safe default: signing and validating must both fail rather than
// fall back to an empty or built-in key.
func TestNoSecretFailsClosed(t *testing.T) {
	withoutSecret(t)

	if _, err := GenerateJWT("id", "alice"); !errors.Is(err, ErrSecretNotConfigured) {
		t.Fatalf("GenerateJWT without a secret: got %v, want ErrSecretNotConfigured", err)
	}

	// A token forged with an empty key must not validate against an unconfigured server.
	forged := signWith(t, []byte{}, jwt.SigningMethodHS256, validClaims())
	if _, err := ValidateJWT(forged); !errors.Is(err, ErrSecretNotConfigured) {
		t.Fatalf("ValidateJWT with no secret: got %v, want ErrSecretNotConfigured", err)
	}
}

// The original vulnerability: anyone who read the repository could sign tokens for any user.
// Every secret that has ever been published in this repository must be useless.
func TestTokensSignedWithPublishedSecretsAreRejected(t *testing.T) {
	withSecret(t, randomSecret(48))

	published := map[string]string{
		"original hard-coded secret":        "your-secret-key",
		"dev fallback (HOSTNAME unset)":     "dev-secret-change-in-production-",
		"dev fallback (HOSTNAME=localhost)": "dev-secret-change-in-production-localhost",
		"empty key":                         "",
	}
	for name, key := range published {
		t.Run(name, func(t *testing.T) {
			forged := signWith(t, []byte(key), jwt.SigningMethodHS256, validClaims())
			if claims, err := ValidateJWT(forged); err == nil {
				t.Fatalf("forged token accepted for user %q", claims.Username)
			}
		})
	}
}

func TestTokenSignedWithAnotherSecretIsRejected(t *testing.T) {
	withSecret(t, randomSecret(48))
	other := randomSecret(48)
	forged := signWith(t, other, jwt.SigningMethodHS256, validClaims())
	if _, err := ValidateJWT(forged); err == nil {
		t.Fatal("token signed with a different secret was accepted")
	}
}

// Rotating the secret must invalidate every token signed with the old one.
func TestRotatingTheSecretInvalidatesOldTokens(t *testing.T) {
	withSecret(t, randomSecret(48))
	old, err := GenerateJWT("id", "alice")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateJWT(old); err != nil {
		t.Fatalf("fresh token rejected: %v", err)
	}

	withSecret(t, randomSecret(48))
	if _, err := ValidateJWT(old); err == nil {
		t.Fatal("token signed before rotation still validates")
	}
}

// Changing any claim after signing must break the signature (privilege-escalation attempt:
// edit the username in the payload and keep the old signature).
func TestTamperedPayloadIsRejected(t *testing.T) {
	withSecret(t, randomSecret(48))
	tok, err := GenerateJWT("00000000-0000-0000-0000-000000000002", "regular")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("unexpected token shape: %d parts", len(parts))
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(payload), `"username":"regular"`, `"username":"admin"`, 1)
	if edited == string(payload) {
		t.Fatal("test setup: payload did not contain the username to edit")
	}
	parts[1] = base64.RawURLEncoding.EncodeToString([]byte(edited))
	if _, err := ValidateJWT(strings.Join(parts, ".")); err == nil {
		t.Fatal("token with an edited payload was accepted")
	}
}

// Only HS256 is allowed. A token that claims another algorithm, including "none", must be
// rejected even when it is otherwise well-formed.
func TestOnlyHS256IsAccepted(t *testing.T) {
	secret := randomSecret(48)
	withSecret(t, secret)

	t.Run("HS512 signed with the real secret", func(t *testing.T) {
		tok := signWith(t, secret, jwt.SigningMethodHS512, validClaims())
		if _, err := ValidateJWT(tok); err == nil {
			t.Fatal("HS512 token accepted")
		}
	})
	t.Run("alg none", func(t *testing.T) {
		tok, err := jwt.NewWithClaims(jwt.SigningMethodNone, validClaims()).SignedString(jwt.UnsafeAllowNoneSignatureType)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		if _, err := ValidateJWT(tok); err == nil {
			t.Fatal("unsigned token accepted")
		}
	})
}

func TestExpiredTokenIsRejected(t *testing.T) {
	secret := randomSecret(48)
	withSecret(t, secret)
	c := validClaims()
	c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	tok := signWith(t, secret, jwt.SigningMethodHS256, c)
	if _, err := ValidateJWT(tok); err == nil {
		t.Fatal("expired token accepted")
	}
}
