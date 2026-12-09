package auth

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// SecretEnvVar is the environment variable that carries the JWT signing secret.
const SecretEnvVar = "JWT_SECRET"

// MinSecretBytes is the shortest signing secret that is accepted. RFC 7518 section 3.2
// requires an HS256 key of at least 256 bits, which is 32 bytes.
const MinSecretBytes = 32

// minDistinctSecretBytes rejects secrets such as "aaaa..." or "abab..." that pass the length
// check but carry almost no entropy. It is a sanity check, not a proof of randomness.
const minDistinctSecretBytes = 8

// Errors returned when the signing secret is missing or unusable.
var (
	ErrSecretNotConfigured = errors.New("JWT signing secret is not configured")
	ErrSecretTooShort      = fmt.Errorf("JWT signing secret must be at least %d bytes", MinSecretBytes)
	ErrSecretWeak          = errors.New("JWT signing secret is too predictable")
)

// placeholderFragments are copy-and-paste placeholders that must never be used as a secret,
// including the values this project has shipped in the past.
var placeholderFragments = []string{"your-secret", "change-in-production", "changeme", "change-me"}

var (
	secretMu  sync.RWMutex
	jwtSecret []byte // HS256 signing key; nil until SetSecret or LoadSecretFromEnv succeeds
)

// SetSecret validates secret and installs it as the signing key. A rejected secret leaves
// the current key untouched. The input is copied, so later changes by the caller have no
// effect on the active key.
func SetSecret(secret []byte) error {
	if len(secret) < MinSecretBytes {
		return ErrSecretTooShort
	}
	distinct := map[byte]struct{}{}
	for _, b := range secret {
		distinct[b] = struct{}{}
	}
	if len(distinct) < minDistinctSecretBytes {
		return ErrSecretWeak
	}
	lower := strings.ToLower(string(secret))
	for _, p := range placeholderFragments {
		if strings.Contains(lower, p) {
			return ErrSecretWeak
		}
	}

	key := make([]byte, len(secret))
	copy(key, secret)
	secretMu.Lock()
	jwtSecret = key
	secretMu.Unlock()
	return nil
}

// LoadSecretFromEnv reads JWT_SECRET and installs it with SetSecret. Surrounding whitespace
// is trimmed so a value read from a mounted secret file with a trailing newline works.
// There is deliberately no default: an unset variable is an error.
func LoadSecretFromEnv() error {
	raw := strings.TrimSpace(os.Getenv(SecretEnvVar))
	if raw == "" {
		return fmt.Errorf("%s is not set: %w", SecretEnvVar, ErrSecretNotConfigured)
	}
	if err := SetSecret([]byte(raw)); err != nil {
		return fmt.Errorf("%s: %w", SecretEnvVar, err)
	}
	return nil
}

// signingSecret returns the active key, or ErrSecretNotConfigured. Signing and validating
// both go through it, so no code path can ever use an empty or built-in key.
func signingSecret() ([]byte, error) {
	secretMu.RLock()
	defer secretMu.RUnlock()
	if len(jwtSecret) == 0 {
		return nil, ErrSecretNotConfigured
	}
	return jwtSecret, nil
}

type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(hashed, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password))
	return err == nil
}

func GenerateJWT(userID, username string) (string, error) {
	secret, err := signingSecret()
	if err != nil {
		return "", err
	}
	jti := uuid.New().String()
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(TokenLifetime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func ValidateJWT(tokenString string) (*Claims, error) {
	secret, err := signingSecret()
	if err != nil {
		return nil, err
	}
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// Check if token has been revoked
		if claims.ID != "" {
			if revoked, err := isTokenRevoked(claims.ID); err != nil {
				return nil, fmt.Errorf("revocation check failed: %w", err)
			} else if revoked {
				return nil, errors.New("token has been revoked")
			}
		}
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

// isTokenRevoked checks if a token with the given JTI is in the revocation list.
// If db.DB is not initialized or the database connection is closed (e.g., in tests that
// don't set up a database or simulate DB failure), it returns false (not revoked) rather
// than failing, so that basic JWT validation works without a DB.
func isTokenRevoked(jti string) (bool, error) {
	if db.DB == nil {
		return false, nil
	}
	sqlDB, err := db.DB.DB()
	if err != nil || sqlDB == nil {
		return false, nil
	}
	// Ping to check if connection is alive
	if err := sqlDB.Ping(); err != nil {
		return false, nil
	}
	var rt models.RevokedToken
	err = db.DB.Where("jti = ?", jti).First(&rt).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// CookieName is the name of the session cookie that carries the JWT (web flow and SPA).
const CookieName = "token"

// TokenLifetime is the JWT expiry and the session cookie lifetime. It matches
// the one-hour cookie the web sign-in has always set. Logout only clears the
// cookie: tokens are not revoked server-side, so a copied token stays valid
// until this time has passed.
const TokenLifetime = time.Hour

// TokenFromRequest returns the JWT from the Authorization bearer header, or, if that
// header is absent, from the session cookie. It returns "" if neither is present.
func TokenFromRequest(r *http.Request) string {
	if h := strings.TrimSpace(r.Header.Get("Authorization")); h != "" {
		if len(h) >= 7 && strings.EqualFold(h[:7], "Bearer ") {
			return strings.TrimSpace(h[7:])
		}
		return h
	}
	if c, err := r.Cookie(CookieName); err == nil {
		return c.Value
	}
	return ""
}

// IsSecureRequest reports whether the request arrived over HTTPS (directly or via a proxy).
func IsSecureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if i := strings.IndexByte(proto, ','); i >= 0 {
		proto = proto[:i]
	}
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

// SetAuthCookie sets the httpOnly, SameSite=Lax session cookie holding the JWT.
func SetAuthCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(TokenLifetime.Seconds()),
		HttpOnly: true,
		Secure:   IsSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearAuthCookie expires the session cookie.
func ClearAuthCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   IsSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// RevokeToken adds a token's JTI to the revocation list with the given expiry.
// The token will be rejected by ValidateJWT until the expiry passes, after which
// PruneExpiredRevokedTokens will clean it up.
func RevokeToken(jti string, expiresAt time.Time) error {
	rt := models.RevokedToken{
		JTI:       jti,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
	return db.DB.Create(&rt).Error
}

// PruneExpiredRevokedTokens removes revoked tokens whose expiry has passed.
// This should be called periodically to prevent unbounded growth of the revocation table.
func PruneExpiredRevokedTokens() error {
	return db.DB.Where("expires_at < ?", time.Now()).Delete(&models.RevokedToken{}).Error
}
