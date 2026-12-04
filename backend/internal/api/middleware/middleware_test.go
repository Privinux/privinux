package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

const testPassword = "test-password"

// randomSecret returns a printable random secret of n bytes.
func randomSecret(n int) []byte {
	raw := make([]byte, n)
	if _, err := rand.Read(raw); err != nil {
		panic(err)
	}
	return []byte(base64.RawURLEncoding.EncodeToString(raw)[:n])
}

// TestMain configures a random signing secret for this run. Tokens cannot be signed
// without one, and no secret is ever committed.
func TestMain(m *testing.M) {
	if err := auth.SetSecret(randomSecret(48)); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func setupMiddlewareTest(t *testing.T) (*gin.Engine, func()) {
	gin.SetMode(gin.TestMode)

	testDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB, _ := testDB.DB()
	sqlDB.SetMaxOpenConns(1)
	if err := testDB.AutoMigrate(&models.User{}, &models.Role{}, &models.RevokedToken{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	db.DB = testDB

	r := gin.New()
	// Route that requires admin
	r.GET("/admin-only", GinJWTMiddleware(), RequireAdmin(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "admin access granted"})
	})

	cleanup := func() { sqlDB.Close() }
	return r, cleanup
}

func mkUser(t *testing.T, username string, roles ...models.Role) models.User {
	t.Helper()
	hash, _ := auth.HashPassword(testPassword)
	u := models.User{
		Username: username,
		Email:    username + "@example.com",
		Password: hash,
	}
	if err := db.DB.Create(&u).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	if len(roles) > 0 {
		if err := db.DB.Model(&u).Association("Roles").Append(&roles); err != nil {
			t.Fatalf("append roles: %v", err)
		}
	}
	return u
}

func tokenFor(t *testing.T, u models.User) string {
	t.Helper()
	tok, err := auth.GenerateJWT(u.ID.String(), u.Username)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func doReq(r *gin.Engine, method, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRequireAdmin_AllowsAdminUser(t *testing.T) {
	r, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	admin := mkUser(t, "admin", adminRole)
	tok := tokenFor(t, admin)

	w := doReq(r, "GET", "/admin-only", tok)
	if w.Code != http.StatusOK {
		t.Errorf("admin user: expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRequireAdmin_DeniesRegularUser(t *testing.T) {
	r, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	regular := mkUser(t, "regular")
	tok := tokenFor(t, regular)

	w := doReq(r, "GET", "/admin-only", tok)
	if w.Code != http.StatusForbidden {
		t.Errorf("regular user: expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRequireAdmin_DeniesUnauthenticated(t *testing.T) {
	r, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	w := doReq(r, "GET", "/admin-only", "")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("no auth: expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRequireAdmin_DeniesInvalidToken(t *testing.T) {
	r, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	w := doReq(r, "GET", "/admin-only", "invalid-token")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("invalid token: expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRequireAdmin_DeniesUserNotFound(t *testing.T) {
	r, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	// Token for a non-existent user
	fakeID := uuid.New().String()
	tok, err := auth.GenerateJWT(fakeID, "ghost")
	if err != nil {
		t.Fatal(err)
	}

	w := doReq(r, "GET", "/admin-only", tok)
	if w.Code != http.StatusForbidden {
		t.Errorf("non-existent user: expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

// Roles are read from the database on every request, so removing the admin role takes effect
// immediately, even though the user still holds a valid, unexpired token.
func TestRequireAdmin_RevokedAdminLosesAccessImmediately(t *testing.T) {
	r, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	admin := mkUser(t, "admin", adminRole)
	tok := tokenFor(t, admin)

	if w := doReq(r, "GET", "/admin-only", tok); w.Code != http.StatusOK {
		t.Fatalf("admin before revocation: expected 200, got %d", w.Code)
	}
	if err := db.DB.Model(&admin).Association("Roles").Clear(); err != nil {
		t.Fatal(err)
	}
	if w := doReq(r, "GET", "/admin-only", tok); w.Code != http.StatusForbidden {
		t.Errorf("admin after revocation: expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

// Only a role named exactly "admin" grants access. Similar names and other roles do not.
func TestRequireAdmin_OnlyTheExactAdminRoleGrantsAccess(t *testing.T) {
	for _, name := range []string{"Admin", "ADMIN", "administrator", "admin-readonly", "sysadmin", " admin", "developer"} {
		t.Run(name, func(t *testing.T) {
			r, cleanup := setupMiddlewareTest(t)
			defer cleanup()

			role := models.Role{Name: name, Description: "not the admin role"}
			db.DB.Create(&role)
			u := mkUser(t, "user", role)

			if w := doReq(r, "GET", "/admin-only", tokenFor(t, u)); w.Code != http.StatusForbidden {
				t.Errorf("role %q: expected 403, got %d: %s", name, w.Code, w.Body.String())
			}
		})
	}
}

// The attack this issue exists to stop: a valid admin's ID in a token signed with a key the
// attacker chose. The signature, not the claims, decides.
func TestRequireAdmin_RejectsForgedAdminToken(t *testing.T) {
	r, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	admin := mkUser(t, "admin", adminRole)

	for name, key := range map[string]string{
		"the old hard-coded secret": "your-secret-key",
		"an unrelated secret":       string(randomSecret(48)),
	} {
		t.Run(name, func(t *testing.T) {
			claims := auth.Claims{
				UserID:   admin.ID.String(),
				Username: admin.Username,
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				},
			}
			forged, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
			if err != nil {
				t.Fatal(err)
			}
			if w := doReq(r, "GET", "/admin-only", forged); w.Code != http.StatusUnauthorized {
				t.Errorf("forged admin token: expected 401, got %d: %s", w.Code, w.Body.String())
			}
		})
	}
}

// A database failure must not look like "you are not an admin". It is a server error, and it
// must never grant access.
func TestRequireAdmin_DatabaseFailureIsAServerError(t *testing.T) {
	r, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	admin := mkUser(t, "admin", adminRole)
	tok := tokenFor(t, admin)

	sqlDB, err := db.DB.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.Close()

	w := doReq(r, "GET", "/admin-only", tok)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("database down: expected 500, got %d: %s", w.Code, w.Body.String())
	}
}

// RequireAdmin must not panic if an earlier handler stored something other than a string.
func TestRequireAdmin_UnexpectedUserIDTypeIsUnauthorized(t *testing.T) {
	_, cleanup := setupMiddlewareTest(t)
	defer cleanup()

	r := gin.New()
	r.GET("/x", func(c *gin.Context) { c.Set("userID", 42) }, RequireAdmin(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "should not be reached"})
	})

	w := doReq(r, "GET", "/x", "")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("non-string userID: expected 401, got %d: %s", w.Code, w.Body.String())
	}
}
