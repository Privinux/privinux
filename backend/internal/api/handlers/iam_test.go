package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// setupIAMTest creates a fresh test environment for IAM tests.
// It uses the same test helpers as handlers_test.go.
func setupIAMTest(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	// The auth secret is already set in handlers_test.go init()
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

// TestListRoles verifies GET /api/roles returns all roles (admin only).
func TestListRoles(t *testing.T) {
	r := setupIAMTest(t)

	// Create roles
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	devRole := models.Role{Name: "developer", Description: "Developers"}
	if err := db.DB.Create(&adminRole).Error; err != nil {
		t.Fatalf("create admin role: %v", err)
	}
	if err := db.DB.Create(&devRole).Error; err != nil {
		t.Fatalf("create dev role: %v", err)
	}

	// Create admin user
	admin := mkUser(t, "admin", "admin@example.com", baseTime)
	if err := db.DB.Model(&admin).Association("Roles").Append(&adminRole); err != nil {
		t.Fatalf("append role: %v", err)
	}
	adminTok := bearer(tokenFor(t, admin))

	// Admin can list roles
	w := do(r, "GET", "/api/roles", "", adminTok)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	roles := decode[[]models.Role](t, w)
	if len(roles) != 2 {
		t.Errorf("expected 2 roles, got %d", len(roles))
	}
}

// TestGetAdminUser verifies GET /api/admin/users/:id returns user details.
func TestGetAdminUser(t *testing.T) {
	r := setupIAMTest(t)

	admin := mkUser(t, "admin", "admin@example.com", baseTime)
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	db.DB.Model(&admin).Association("Roles").Append(&adminRole)
	adminTok := bearer(tokenFor(t, admin))

	target := mkUser(t, "target", "target@example.com", baseTime.Add(time.Hour))
	devRole := models.Role{Name: "developer", Description: "Developers"}
	db.DB.Create(&devRole)
	db.DB.Model(&target).Association("Roles").Append(&devRole)

	w := do(r, "GET", "/api/admin/users/"+target.ID.String(), "", adminTok)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	type userResp struct {
		ID        string    `json:"id"`
		Username  string    `json:"username"`
		Email     string    `json:"email"`
		Roles     []RoleDTO `json:"roles"`
		CreatedAt time.Time `json:"created_at"`
	}
	user := decode[userResp](t, w)
	if user.Username != "target" || user.Email != "target@example.com" || len(user.Roles) != 1 || user.Roles[0].Name != "developer" {
		t.Errorf("unexpected user: %+v", user)
	}

	// Not found
	w = do(r, "GET", "/api/admin/users/"+uuid.New().String(), "", adminTok)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

// TestUpdateAdminUser verifies PATCH /api/admin/users/:id updates user.
func TestUpdateAdminUser(t *testing.T) {
	r := setupIAMTest(t)

	admin := mkUser(t, "admin", "admin@example.com", baseTime)
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	db.DB.Model(&admin).Association("Roles").Append(&adminRole)
	adminTok := bearer(tokenFor(t, admin))

	target := mkUser(t, "target", "target@example.com", baseTime.Add(time.Hour))

	// Update email and name
	w := do(r, "PATCH", "/api/admin/users/"+target.ID.String(),
		`{"email":"new@example.com","first_name":"New","last_name":"Name"}`, adminTok)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	type userUpdateResp struct {
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	user := decode[userUpdateResp](t, w)
	if user.Email != "new@example.com" || user.FirstName != "New" || user.LastName != "Name" {
		t.Errorf("unexpected user: %+v", user)
	}

	// Verify persisted
	var stored models.User
	db.DB.First(&stored, "id = ?", target.ID)
	if stored.Email != "new@example.com" {
		t.Errorf("email not persisted: %s", stored.Email)
	}

	// Conflict email
	_ = mkUser(t, "other", "other@example.com", baseTime.Add(2*time.Hour))
	w = do(r, "PATCH", "/api/admin/users/"+target.ID.String(),
		`{"email":"other@example.com"}`, adminTok)
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

// TestDeleteAdminUser verifies DELETE /api/admin/users/:id deletes user.
func TestDeleteAdminUser(t *testing.T) {
	r := setupIAMTest(t)

	admin := mkUser(t, "admin", "admin@example.com", baseTime)
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	db.DB.Model(&admin).Association("Roles").Append(&adminRole)
	adminTok := bearer(tokenFor(t, admin))

	target := mkUser(t, "target", "target@example.com", baseTime.Add(time.Hour))

	w := do(r, "DELETE", "/api/admin/users/"+target.ID.String(), "", adminTok)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", w.Code, w.Body.String())
	}

	// User should be soft deleted
	var stored models.User
	err := db.DB.Unscoped().First(&stored, "id = ?", target.ID).Error
	if err != nil {
		t.Fatalf("user not found: %v", err)
	}
	if stored.DeletedAt.Time.IsZero() {
		t.Errorf("expected user to be soft deleted")
	}
}

// TestRemoveRoleAssignment verifies DELETE /api/assign-role removes role.
func TestRemoveRoleAssignment(t *testing.T) {
	r := setupIAMTest(t)

	admin := mkUser(t, "admin", "admin@example.com", baseTime)
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	db.DB.Model(&admin).Association("Roles").Append(&adminRole)
	adminTok := bearer(tokenFor(t, admin))

	target := mkUser(t, "target", "target@example.com", baseTime.Add(time.Hour))
	devRole := models.Role{Name: "developer", Description: "Developers"}
	db.DB.Create(&devRole)
	db.DB.Model(&target).Association("Roles").Append(&devRole)

	// Remove role assignment
	w := do(r, "DELETE", "/api/assign-role",
		`{"user_id":"`+target.ID.String()+`","role_id":"`+devRole.ID.String()+`"}`, adminTok)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Verify role removed
	var stored models.User
	db.DB.Preload("Roles").First(&stored, "id = ?", target.ID)
	if len(stored.Roles) != 0 {
		t.Errorf("expected 0 roles, got %d", len(stored.Roles))
	}
}

// TestActivityLog verifies GET /api/activity returns current user's audit logs.
func TestActivityLog(t *testing.T) {
	r := setupIAMTest(t)

	alice := mkUser(t, "alice", "alice@example.com", baseTime)
	bob := mkUser(t, "bob", "bob@example.com", baseTime.Add(time.Hour))

	// Create some audit logs
	mk := func(uid uuid.UUID, action string, at time.Time) {
		l := models.AuditLog{UserID: uid, Action: action, Resource: "auth", IPAddress: "10.0.0.1:1234",
			Details: action + " details", Timestamp: at, CreatedAt: at}
		db.DB.Create(&l)
	}
	mk(alice.ID, "login", baseTime.Add(1*time.Minute))
	mk(alice.ID, "register", baseTime.Add(2*time.Minute))
	mk(bob.ID, "login", baseTime.Add(3*time.Minute))

	aliceTok := bearer(tokenFor(t, alice))
	bobTok := bearer(tokenFor(t, bob))

	// Alice sees only her logs
	w := do(r, "GET", "/api/activity", "", aliceTok)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	type activityPage struct {
		Items []struct {
			Action    string    `json:"action"`
			Resource  string    `json:"resource"`
			CreatedAt time.Time `json:"created_at"`
		} `json:"items"`
	}
	page := decode[activityPage](t, w)
	if len(page.Items) != 2 {
		t.Errorf("expected 2 items for alice, got %d", len(page.Items))
	}
	for _, item := range page.Items {
		if item.Action != "login" && item.Action != "register" {
			t.Errorf("unexpected action: %s", item.Action)
		}
	}

	// Bob sees only his logs
	w = do(r, "GET", "/api/activity", "", bobTok)
	page = decode[activityPage](t, w)
	if len(page.Items) != 1 || page.Items[0].Action != "login" {
		t.Errorf("expected 1 login for bob, got %d", len(page.Items))
	}

	// Unauthenticated
	w = do(r, "GET", "/api/activity", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// TestChangePassword verifies POST /api/profile/password changes password.
func TestChangePassword(t *testing.T) {
	r := setupIAMTest(t)

	alice := mkUser(t, "alice", "alice@example.com", baseTime)
	aliceTok := bearer(tokenFor(t, alice))

	// Valid change
	w := do(r, "POST", "/api/profile/password",
		`{"current_password":"s3cret-pass","new_password":"new-password-123"}`, aliceTok)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Verify new password works
	w = do(r, "POST", "/api/login", `{"username":"alice","password":"new-password-123"}`, nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 with new password, got %d: %s", w.Code, w.Body.String())
	}

	// Wrong current password
	w = do(r, "POST", "/api/profile/password",
		`{"current_password":"wrong","new_password":"another"}`, aliceTok)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 with wrong current password, got %d", w.Code)
	}

	// Empty new password
	w = do(r, "POST", "/api/profile/password",
		`{"current_password":"new-password-123","new_password":""}`, aliceTok)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 with empty new password, got %d", w.Code)
	}

	// Short new password
	w = do(r, "POST", "/api/profile/password",
		`{"current_password":"new-password-123","new_password":"short"}`, aliceTok)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 with short new password, got %d", w.Code)
	}

	// Unauthenticated
	w = do(r, "POST", "/api/profile/password",
		`{"current_password":"x","new_password":"y"}`, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 without auth, got %d", w.Code)
	}
}
