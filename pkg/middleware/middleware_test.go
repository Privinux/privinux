package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/privinux/privinux/pkg/auth"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
)

const testPassword = "test-password"

func setupMiddlewareTest(t *testing.T) (*gin.Engine, func()) {
	gin.SetMode(gin.TestMode)

	testDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB, _ := testDB.DB()
	sqlDB.SetMaxOpenConns(1)
	if err := testDB.AutoMigrate(&models.User{}, &models.Role{}); err != nil {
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
	tok, _ := auth.GenerateJWT(fakeID, "ghost")

	w := doReq(r, "GET", "/admin-only", tok)
	if w.Code != http.StatusForbidden {
		t.Errorf("non-existent user: expected 403, got %d: %s", w.Code, w.Body.String())
	}
}