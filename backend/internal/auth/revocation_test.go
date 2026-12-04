package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/glebarez/sqlite"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

func setupRevocationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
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
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Logf("failed to close test db: %v", err)
		}
	})
	return testDB
}

func TestGenerateJWTIncludesJTI(t *testing.T) {
	setupRevocationTestDB(t)
	tok, err := GenerateJWT("user-id", "alice")
	if err != nil {
		t.Fatal(err)
	}

	// Parse without validation to check claims
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	claims := &Claims{}
	_, _, err = parser.ParseUnverified(tok, claims)
	if err != nil {
		t.Fatal(err)
	}
	if claims.ID == "" {
		t.Fatal("expected JWT to have a non-empty jti (ID) claim")
	}
	// Verify it's a valid UUID
	if _, err := uuid.Parse(claims.ID); err != nil {
		t.Errorf("jti claim is not a valid UUID: %v", err)
	}
}

func TestValidateJWTRejectsRevokedToken(t *testing.T) {
	setupRevocationTestDB(t)

	tok, err := GenerateJWT("user-id", "alice")
	if err != nil {
		t.Fatal(err)
	}

	// Parse to get the JTI
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	claims := &Claims{}
	_, _, err = parser.ParseUnverified(tok, claims)
	if err != nil {
		t.Fatal(err)
	}
	jti := claims.ID

	// Revoke the token
	if err := RevokeToken(jti, time.Now().Add(TokenLifetime)); err != nil {
		t.Fatalf("failed to revoke token: %v", err)
	}

	// Validate should now reject
	_, err = ValidateJWT(tok)
	if err == nil {
		t.Fatal("expected revoked token to be rejected")
	}
}

func TestValidateJWTAcceptsNonRevokedToken(t *testing.T) {
	setupRevocationTestDB(t)

	tok, err := GenerateJWT("user-id", "alice")
	if err != nil {
		t.Fatal(err)
	}

	// Should accept non-revoked token
	claims, err := ValidateJWT(tok)
	if err != nil {
		t.Fatalf("expected non-revoked token to be accepted: %v", err)
	}
	if claims.UserID != "user-id" || claims.Username != "alice" {
		t.Errorf("unexpected claims: %+v", claims)
	}
}

func TestRevokeTokenPersistsToDatabase(t *testing.T) {
	setupRevocationTestDB(t)

	tok, err := GenerateJWT("user-id", "alice")
	if err != nil {
		t.Fatal(err)
	}

	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	claims := &Claims{}
	_, _, err = parser.ParseUnverified(tok, claims)
	if err != nil {
		t.Fatal(err)
	}
	jti := claims.ID
	expiresAt := time.Now().Add(TokenLifetime)

	if err := RevokeToken(jti, expiresAt); err != nil {
		t.Fatalf("failed to revoke token: %v", err)
	}

	// Verify it's in the database
	var rt models.RevokedToken
	if err := db.DB.Where("jti = ?", jti).First(&rt).Error; err != nil {
		t.Fatalf("revoked token not found in database: %v", err)
	}
	if rt.JTI != jti {
		t.Errorf("jti mismatch: got %s, want %s", rt.JTI, jti)
	}
	if rt.ExpiresAt.Before(expiresAt.Add(-time.Second)) || rt.ExpiresAt.After(expiresAt.Add(time.Second)) {
		t.Errorf("expires_at mismatch: got %v, want ~%v", rt.ExpiresAt, expiresAt)
	}
}

func TestPruneExpiredRevokedTokens(t *testing.T) {
	setupRevocationTestDB(t)

	// Create a token that expires soon
	tok, err := GenerateJWT("user-id", "alice")
	if err != nil {
		t.Fatal(err)
	}
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	claims := &Claims{}
	_, _, err = parser.ParseUnverified(tok, claims)
	if err != nil {
		t.Fatal(err)
	}
	jti := claims.ID

	// Revoke with past expiry
	if err := RevokeToken(jti, time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("failed to revoke token: %v", err)
	}

	// Verify it exists
	var count int64
	db.DB.Model(&models.RevokedToken{}).Where("jti = ?", jti).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 revoked token, got %d", count)
	}

	// Prune expired
	if err := PruneExpiredRevokedTokens(); err != nil {
		t.Fatalf("prune failed: %v", err)
	}

	// Should be gone
	db.DB.Model(&models.RevokedToken{}).Where("jti = ?", jti).Count(&count)
	if count != 0 {
		t.Errorf("expected 0 revoked tokens after prune, got %d", count)
	}
}

func TestPruneExpiredRevokedTokensKeepsValid(t *testing.T) {
	setupRevocationTestDB(t)

	tok, err := GenerateJWT("user-id", "alice")
	if err != nil {
		t.Fatal(err)
	}
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	claims := &Claims{}
	_, _, err = parser.ParseUnverified(tok, claims)
	if err != nil {
		t.Fatal(err)
	}
	jti := claims.ID

	// Revoke with future expiry
	if err := RevokeToken(jti, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("failed to revoke token: %v", err)
	}

	// Prune expired
	if err := PruneExpiredRevokedTokens(); err != nil {
		t.Fatalf("prune failed: %v", err)
	}

	// Should still exist
	var count int64
	db.DB.Model(&models.RevokedToken{}).Where("jti = ?", jti).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 revoked token after prune, got %d", count)
	}
}
