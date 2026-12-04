package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// setupMFATest creates a fresh test environment for MFA tests.
// It uses the same test helpers as handlers_test.go but ensures RevokedToken is migrated.
func setupMFATest(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	// The auth secret is already set in handlers_test.go init()
	// But we need our own DB
	testDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB, err := testDB.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := testDB.AutoMigrate(&models.User{}, &models.Role{}, &models.Policy{}, &models.AuditLog{}, &models.RevokedToken{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	db.DB = testDB
	t.Cleanup(func() { sqlDB.Close() })

	r := gin.New()
	RegisterAPIRoutes(r.Group("/api"))
	return r
}

// Re-export test helpers from handlers_test.go for use in MFA tests.
// Note: baseTime, mkUser, tokenFor, do, bearer, cookie, decode are defined in handlers_test.go
// and are accessible since they're in the same package.

// TestEnableMFAStoresSecret verifies that EnableMFA persists the secret to the user.
func TestEnableMFAStoresSecret(t *testing.T) {
	r := setupMFATest(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	tok := tokenFor(t, u)

	w := do(r, "POST", "/api/enable-mfa", "", bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	resp := decode[map[string]string](t, w)
	if resp["secret"] == "" {
		t.Fatal("expected secret in response")
	}
	if resp["url"] == "" {
		t.Fatal("expected url in response")
	}

	// Verify secret was stored in database
	var stored models.User
	db.DB.First(&stored, "id = ?", u.ID)
	if stored.TotpSecret == "" {
		t.Fatal("expected TotpSecret to be stored in database")
	}
	if stored.TotpSecret != resp["secret"] {
		t.Errorf("stored secret mismatch: got %s, want %s", stored.TotpSecret, resp["secret"])
	}
	if stored.MfaEnabled {
		t.Errorf("expected MfaEnabled to be false after enable-mfa (not yet verified)")
	}
}

// TestVerifyMFARequiresAuth verifies that VerifyMFA requires authentication.
func TestVerifyMFARequiresAuth(t *testing.T) {
	r := setupMFATest(t)

	// Enable MFA first
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	tok := tokenFor(t, u)
	w := do(r, "POST", "/api/enable-mfa", "", bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("enable-mfa failed: %s", w.Body.String())
	}
	resp := decode[map[string]string](t, w)
	secret := resp["secret"]

	// Try to verify without auth
	code := generateTOTPCode(t, secret)
	w = do(r, "POST", "/api/verify-mfa", `{"code":"`+code+`","secret":"`+secret+`"}`, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 without auth, got %d: %s", w.Code, w.Body.String())
	}
}

// TestVerifyMFAEnablesMFA verifies that successful VerifyMFA marks MFA as enabled.
func TestVerifyMFAEnablesMFA(t *testing.T) {
	r := setupMFATest(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	tok := tokenFor(t, u)

	// Enable MFA
	w := do(r, "POST", "/api/enable-mfa", "", bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("enable-mfa failed: %s", w.Body.String())
	}
	resp := decode[map[string]string](t, w)
	secret := resp["secret"]

	// Verify with auth
	code := generateTOTPCode(t, secret)
	w = do(r, "POST", "/api/verify-mfa", `{"code":"`+code+`","secret":"`+secret+`"}`, bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Verify MFA is now enabled
	var stored models.User
	db.DB.First(&stored, "id = ?", u.ID)
	if !stored.MfaEnabled {
		t.Fatal("expected MfaEnabled to be true after verify-mfa")
	}
	if stored.TotpSecret != secret {
		t.Errorf("secret changed after verify: got %s, want %s", stored.TotpSecret, secret)
	}
}

// TestLoginEnforcesMFA verifies that login requires MFA when enabled.
func TestLoginEnforcesMFA(t *testing.T) {
	r := setupMFATest(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)

	// Enable and verify MFA
	tok := tokenFor(t, u)
	w := do(r, "POST", "/api/enable-mfa", "", bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("enable-mfa failed: %s", w.Body.String())
	}
	resp := decode[map[string]string](t, w)
	secret := resp["secret"]
	code := generateTOTPCode(t, secret)
	w = do(r, "POST", "/api/verify-mfa", `{"code":"`+code+`","secret":"`+secret+`"}`, bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("verify-mfa failed: %s", w.Body.String())
	}

	// Try login without MFA code
	w = do(r, "POST", "/api/login", `{"username":"alice","password":"s3cret-pass"}`, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 without MFA code, got %d: %s", w.Code, w.Body.String())
	}
	var errResp map[string]string
	json.Unmarshal(w.Body.Bytes(), &errResp)
	if errResp["error"] != "MFA required" {
		t.Errorf("expected 'MFA required' error, got %s", w.Body.String())
	}

	// Try login with invalid MFA code
	w = do(r, "POST", "/api/login", `{"username":"alice","password":"s3cret-pass","mfa_code":"000000"}`, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 with invalid MFA code, got %d", w.Code)
	}

	// Login with valid MFA code
	validCode := generateTOTPCode(t, secret)
	w = do(r, "POST", "/api/login", `{"username":"alice","password":"s3cret-pass","mfa_code":"`+validCode+`"}`, nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 with valid MFA code, got %d: %s", w.Code, w.Body.String())
	}
	var loginResp map[string]string
	json.Unmarshal(w.Body.Bytes(), &loginResp)
	if loginResp["token"] == "" {
		t.Errorf("expected token in response")
	}
}

// TestRecoveryCodesGenerated verifies that recovery codes are generated on verify-mfa.
func TestRecoveryCodesGenerated(t *testing.T) {
	r := setupMFATest(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	tok := tokenFor(t, u)

	w := do(r, "POST", "/api/enable-mfa", "", bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("enable-mfa failed: %s", w.Body.String())
	}
	resp := decode[map[string]string](t, w)
	secret := resp["secret"]
	code := generateTOTPCode(t, secret)

	w = do(r, "POST", "/api/verify-mfa", `{"code":"`+code+`","secret":"`+secret+`"}`, bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("verify-mfa failed: %s", w.Body.String())
	}

	// Check recovery codes were returned
	resp = decode[map[string]string](t, w)
	if resp["recovery_codes"] == "" {
		t.Fatal("expected recovery_codes in verify-mfa response")
	}

	// Verify recovery codes stored in database
	var stored models.User
	db.DB.First(&stored, "id = ?", u.ID)
	if stored.RecoveryCodes == "" {
		t.Fatal("expected RecoveryCodes to be stored in database")
	}
}

// TestRecoveryCodeLogin verifies that recovery codes can be used for login.
func TestRecoveryCodeLogin(t *testing.T) {
	r := setupMFATest(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	tok := tokenFor(t, u)

	w := do(r, "POST", "/api/enable-mfa", "", bearer(tok))
	resp := decode[map[string]string](t, w)
	secret := resp["secret"]
	code := generateTOTPCode(t, secret)

	w = do(r, "POST", "/api/verify-mfa", `{"code":"`+code+`","secret":"`+secret+`"}`, bearer(tok))
	resp = decode[map[string]string](t, w)
	recoveryCodes := resp["recovery_codes"]

	// Use first recovery code to login
	// Parse the recovery codes JSON array
	var codes []string
	json.Unmarshal([]byte(recoveryCodes), &codes)
	if len(codes) == 0 {
		t.Fatal("no recovery codes generated")
	}

	w = do(r, "POST", "/api/login", `{"username":"alice","password":"s3cret-pass","mfa_code":"`+codes[0]+`"}`, nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 with recovery code, got %d: %s", w.Code, w.Body.String())
	}

	// Same recovery code should not work again (single use)
	w = do(r, "POST", "/api/login", `{"username":"alice","password":"s3cret-pass","mfa_code":"`+codes[0]+`"}`, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 with used recovery code, got %d", w.Code)
	}
}

// TestRecoveryCodesRegenerated verifies that new recovery codes can be generated.
func TestRecoveryCodesRegenerated(t *testing.T) {
	r := setupMFATest(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	tok := tokenFor(t, u)

	w := do(r, "POST", "/api/enable-mfa", "", bearer(tok))
	resp := decode[map[string]string](t, w)
	secret := resp["secret"]
	code := generateTOTPCode(t, secret)

	w = do(r, "POST", "/api/verify-mfa", `{"code":"`+code+`","secret":"`+secret+`"}`, bearer(tok))
	resp = decode[map[string]string](t, w)
	oldCodes := resp["recovery_codes"]

	// Re-enable MFA should generate new recovery codes
	w = do(r, "POST", "/api/enable-mfa", "", bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("re-enable-mfa failed: %s", w.Body.String())
	}
	resp = decode[map[string]string](t, w)
	newSecret := resp["secret"]
	if newSecret == secret {
		t.Errorf("expected new secret on re-enable")
	}

	// Verify new recovery codes are different
	w = do(r, "POST", "/api/verify-mfa", `{"code":"`+generateTOTPCode(t, newSecret)+`","secret":"`+newSecret+`"}`, bearer(tok))
	resp = decode[map[string]string](t, w)
	newCodes := resp["recovery_codes"]
	if newCodes == oldCodes {
		t.Errorf("expected new recovery codes on re-enable")
	}
}

func generateTOTPCode(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return code
}
