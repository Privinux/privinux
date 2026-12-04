package cli

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/api/handlers"
	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

const goodPassword = "correct horse battery staple"

// newTestDB returns a fresh in-memory database and also installs it as db.DB, which the audit
// package and the HTTP handlers use.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := gdb.AutoMigrate(&models.User{}, &models.Role{}, &models.Policy{}, &models.AuditLog{}, &models.RevokedToken{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	db.DB = gdb
	t.Cleanup(func() { sqlDB.Close() })
	return gdb
}

func countRows(t *testing.T, gdb *gorm.DB, model any, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := gdb.Unscoped().Model(model).Where(query, args...).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCreateUserStoresAHashedPasswordAndNoRoles(t *testing.T) {
	gdb := newTestDB(t)

	user, err := createUser(gdb, newUser{Username: "alice", Email: "alice@example.com", Password: goodPassword})
	if err != nil {
		t.Fatalf("createUser: %v", err)
	}

	var stored models.User
	if err := gdb.Preload("Roles").First(&stored, "username = ?", "alice").Error; err != nil {
		t.Fatalf("user not stored: %v", err)
	}
	if stored.ID != user.ID || stored.Email != "alice@example.com" {
		t.Errorf("unexpected stored user: %+v", stored)
	}
	if stored.Password == goodPassword || strings.Contains(stored.Password, goodPassword) {
		t.Fatal("the password is stored in plain text")
	}
	if !auth.CheckPassword(stored.Password, goodPassword) {
		t.Error("the stored hash does not verify against the password")
	}
	if len(stored.Roles) != 0 {
		t.Errorf("a user created without --admin has roles: %+v", stored.Roles)
	}
}

func TestCreateAdminGrantsTheAdminRole(t *testing.T) {
	gdb := newTestDB(t)

	if _, err := createUser(gdb, newUser{Username: "root", Email: "root@example.com", Password: goodPassword, Admin: true}); err != nil {
		t.Fatalf("createUser: %v", err)
	}

	var stored models.User
	if err := gdb.Preload("Roles").First(&stored, "username = ?", "root").Error; err != nil {
		t.Fatal(err)
	}
	if len(stored.Roles) != 1 || stored.Roles[0].Name != models.AdminRoleName {
		t.Fatalf("roles = %+v, want exactly the admin role", stored.Roles)
	}
}

// Running the command twice must not create a second admin role.
func TestCreateAdminReusesTheExistingAdminRole(t *testing.T) {
	gdb := newTestDB(t)
	existing := models.Role{Name: models.AdminRoleName, Description: "Administrators"}
	if err := gdb.Create(&existing).Error; err != nil {
		t.Fatal(err)
	}

	for _, u := range []string{"root", "second"} {
		if _, err := createUser(gdb, newUser{Username: u, Email: u + "@example.com", Password: goodPassword, Admin: true}); err != nil {
			t.Fatalf("createUser(%s): %v", u, err)
		}
	}

	if n := countRows(t, gdb, &models.Role{}, "name = ?", models.AdminRoleName); n != 1 {
		t.Fatalf("%d admin roles exist, want exactly 1", n)
	}
	var users []models.User
	if err := gdb.Preload("Roles").Find(&users).Error; err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		if len(u.Roles) != 1 || u.Roles[0].ID != existing.ID {
			t.Errorf("%s does not hold the existing admin role: %+v", u.Username, u.Roles)
		}
	}
}

func TestCreateUserWritesAnAuditEntry(t *testing.T) {
	gdb := newTestDB(t)
	user, err := createUser(gdb, newUser{Username: "root", Email: "root@example.com", Password: goodPassword, Admin: true})
	if err != nil {
		t.Fatal(err)
	}
	var entry models.AuditLog
	if err := gdb.First(&entry, "user_id = ? AND action = ?", user.ID, "admin_create_user").Error; err != nil {
		t.Fatalf("no audit entry for the new user: %v", err)
	}
	if entry.IPAddress != "cli" {
		t.Errorf("audit address = %q, want %q", entry.IPAddress, "cli")
	}
	if strings.Contains(entry.Details, goodPassword) {
		t.Error("the audit entry contains the password")
	}
}

func TestCreateUserRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		in   newUser
	}{
		{"empty username", newUser{Username: "", Email: "a@example.com", Password: goodPassword}},
		{"blank username", newUser{Username: "   ", Email: "a@example.com", Password: goodPassword}},
		{"empty email", newUser{Username: "alice", Email: "", Password: goodPassword}},
		{"email without @", newUser{Username: "alice", Email: "alice.example.com", Password: goodPassword}},
		{"empty password", newUser{Username: "alice", Email: "a@example.com", Password: ""}},
		{"short password", newUser{Username: "alice", Email: "a@example.com", Password: "short-pass1"}},
		{"password over bcrypt's 72 bytes", newUser{Username: "alice", Email: "a@example.com", Password: strings.Repeat("x", 73)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gdb := newTestDB(t)
			tc.in.Admin = true
			if _, err := createUser(gdb, tc.in); err == nil {
				t.Fatal("invalid input was accepted")
			}
			// A rejected request must leave no trace, including no admin role.
			if n := countRows(t, gdb, &models.User{}, "1 = 1"); n != 0 {
				t.Errorf("%d users were created", n)
			}
			if n := countRows(t, gdb, &models.Role{}, "1 = 1"); n != 0 {
				t.Errorf("%d roles were created", n)
			}
		})
	}
}

func TestCreateUserAcceptsPasswordsAtTheLimits(t *testing.T) {
	for name, pw := range map[string]string{
		"exactly 12 characters":     strings.Repeat("a", 6) + strings.Repeat("b", 6),
		"exactly 72 bytes":          strings.Repeat("x", 72),
		"spaces and symbols inside": "pass word! with spaces 123",
	} {
		t.Run(name, func(t *testing.T) {
			gdb := newTestDB(t)
			if _, err := createUser(gdb, newUser{Username: "alice", Email: "a@example.com", Password: pw}); err != nil {
				t.Fatalf("password rejected: %v", err)
			}
		})
	}
}

func TestCreateUserRefusesDuplicates(t *testing.T) {
	cases := map[string]newUser{
		"same username":                {Username: "alice", Email: "other@example.com", Password: goodPassword},
		"same email":                   {Username: "other", Email: "alice@example.com", Password: goodPassword},
		"same username and admin flag": {Username: "alice", Email: "other@example.com", Password: goodPassword, Admin: true},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			gdb := newTestDB(t)
			if _, err := createUser(gdb, newUser{Username: "alice", Email: "alice@example.com", Password: goodPassword}); err != nil {
				t.Fatal(err)
			}
			_, err := createUser(gdb, in)
			if !errors.Is(err, errUserExists) {
				t.Fatalf("got %v, want errUserExists", err)
			}
			if n := countRows(t, gdb, &models.User{}, "1 = 1"); n != 1 {
				t.Errorf("%d users exist, want 1", n)
			}
			// The failed attempt must not have created the admin role as a side effect.
			if n := countRows(t, gdb, &models.Role{}, "name = ?", models.AdminRoleName); n != 0 {
				t.Errorf("a failed create-user left %d admin roles behind", n)
			}
		})
	}
}

// A deleted user still occupies the unique username and email, so it must be reported as a
// duplicate rather than failing with a raw constraint error.
func TestCreateUserTreatsSoftDeletedUsersAsDuplicates(t *testing.T) {
	gdb := newTestDB(t)
	first, err := createUser(gdb, newUser{Username: "alice", Email: "alice@example.com", Password: goodPassword})
	if err != nil {
		t.Fatal(err)
	}
	if err := gdb.Delete(&models.User{}, "id = ?", first.ID).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := createUser(gdb, newUser{Username: "alice", Email: "new@example.com", Password: goodPassword}); !errors.Is(err, errUserExists) {
		t.Fatalf("got %v, want errUserExists", err)
	}
}

// The whole point of issue #9's bootstrap: a user created by the CLI with --admin can sign in
// and use the admin API, and one created without it cannot.
func TestBootstrappedAdminCanUseTheAdminAPI(t *testing.T) {
	gdb := newTestDB(t)
	gin.SetMode(gin.TestMode)

	raw := make([]byte, 48)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	if err := auth.SetSecret([]byte(base64.RawURLEncoding.EncodeToString(raw))); err != nil {
		t.Fatal(err)
	}

	if _, err := createUser(gdb, newUser{Username: "root", Email: "root@example.com", Password: goodPassword, Admin: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := createUser(gdb, newUser{Username: "plain", Email: "plain@example.com", Password: goodPassword}); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	handlers.RegisterAPIRoutes(router.Group("/api"))

	call := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	login := func(username string) string {
		w := call("POST", "/api/login", `{"username":"`+username+`","password":"`+goodPassword+`"}`, "")
		if w.Code != http.StatusOK {
			t.Fatalf("login as %s: %d %s", username, w.Code, w.Body.String())
		}
		var body struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Token == "" {
			t.Fatalf("login as %s returned no token: %s", username, w.Body.String())
		}
		return body.Token
	}

	if w := call("GET", "/api/admin/users", "", login("root")); w.Code != http.StatusOK {
		t.Errorf("CLI-created admin on /api/admin/users: got %d, want 200: %s", w.Code, w.Body.String())
	}
	if w := call("GET", "/api/admin/users", "", login("plain")); w.Code != http.StatusForbidden {
		t.Errorf("CLI-created non-admin on /api/admin/users: got %d, want 403", w.Code)
	}
}

// The command line itself: how the password is supplied, and what happens before the database.
func TestCreateUserCommand(t *testing.T) {
	t.Run("the password is read from stdin and the database is only reached after validation", func(t *testing.T) {
		res := runChild(t, []string{"admin", "create-user", "alice", "alice@example.com", "--admin", "--password-stdin"}, goodPassword+"\n", nil)
		if res.timedOut {
			t.Fatalf("command hung:\n%s", res.output)
		}
		if res.exitCode == 0 {
			t.Fatalf("expected failure on the unreachable database:\n%s", res.output)
		}
		if !strings.Contains(res.output, "Failed to connect to database") {
			t.Fatalf("a valid request should get as far as the database:\n%s", res.output)
		}
	})

	t.Run("a password on the command line is refused", func(t *testing.T) {
		res := runChild(t, []string{"admin", "create-user", "alice", "alice@example.com", goodPassword}, "", nil)
		if res.exitCode == 0 || strings.Contains(res.output, "Failed to connect to database") {
			t.Fatalf("expected a usage error before the database:\n%s", res.output)
		}
	})

	t.Run("a missing password stops before the database", func(t *testing.T) {
		res := runChild(t, []string{"admin", "create-user", "alice", "alice@example.com", "--password-stdin"}, "", nil)
		if res.exitCode == 0 {
			t.Fatalf("expected failure:\n%s", res.output)
		}
		if strings.Contains(res.output, "Failed to connect to database") {
			t.Fatalf("reached the database without a password:\n%s", res.output)
		}
		if !strings.Contains(strings.ToLower(res.output), "password") {
			t.Fatalf("the error does not mention the password:\n%s", res.output)
		}
	})

	t.Run("running without --password-stdin explains how to supply the password", func(t *testing.T) {
		res := runChild(t, []string{"admin", "create-user", "alice", "alice@example.com"}, "", nil)
		if res.exitCode == 0 || strings.Contains(res.output, "Failed to connect to database") {
			t.Fatalf("expected a usage error before the database:\n%s", res.output)
		}
		if !strings.Contains(res.output, "--password-stdin") {
			t.Fatalf("the error does not mention --password-stdin:\n%s", res.output)
		}
	})

	t.Run("a weak password stops before the database", func(t *testing.T) {
		res := runChild(t, []string{"admin", "create-user", "alice", "alice@example.com", "--password-stdin"}, "short\n", nil)
		if res.exitCode == 0 || strings.Contains(res.output, "Failed to connect to database") {
			t.Fatalf("expected a validation error before the database:\n%s", res.output)
		}
	})

	t.Run("Windows line endings are not part of the password", func(t *testing.T) {
		res := runChild(t, []string{"admin", "create-user", "alice", "alice@example.com", "--password-stdin"}, goodPassword+"\r\n", nil)
		if !strings.Contains(res.output, "Failed to connect to database") {
			t.Fatalf("a valid password with CRLF was rejected:\n%s", res.output)
		}
	})
}
