package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite" // pure-Go sqlite driver: no CGO required
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

const testPassword = "s3cret-pass"

var testPasswordHash string

func init() {
	gin.SetMode(gin.TestMode)
	testPasswordHash, _ = auth.HashPassword(testPassword)

	// Tokens need an explicitly configured signing secret. Use a random one per test run so
	// no secret is ever committed or shared between runs.
	raw := make([]byte, 48)
	if _, err := rand.Read(raw); err != nil {
		panic(err)
	}
	if err := auth.SetSecret([]byte(base64.RawURLEncoding.EncodeToString(raw))); err != nil {
		panic(err)
	}
}

// setup creates a fresh in-memory DB and returns a router with the /api routes registered.
func setup(t *testing.T) *gin.Engine {
	t.Helper()
	testDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB, err := testDB.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1) // each connection to :memory: is its own database
	if err := testDB.AutoMigrate(&models.User{}, &models.Role{}, &models.Policy{}, &models.AuditLog{}, &models.RevokedToken{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	db.DB = testDB
	t.Cleanup(func() { sqlDB.Close() })

	r := gin.New()
	RegisterAPIRoutes(r.Group("/api"))
	return r
}

var baseTime = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func mkUser(t *testing.T, username, email string, createdAt time.Time) models.User {
	t.Helper()
	u := models.User{
		Username: username, Email: email, Password: testPasswordHash,
		FirstName: "First", LastName: "Last", CreatedAt: createdAt,
	}
	if err := db.DB.Create(&u).Error; err != nil {
		t.Fatalf("create user: %v", err)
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

func do(r *gin.Engine, method, path, body string, mod func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if mod != nil {
		mod(req)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func bearer(tok string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
}

func cookie(tok string) func(*http.Request) {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: tok}) }
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", w.Body.String(), err)
	}
	return v
}

func findCookie(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestRegister(t *testing.T) {
	r := setup(t)
	w := do(r, "POST", "/api/register",
		`{"username":"test","email":"test@example.com","password":"pass","first_name":"T","last_name":"U"}`, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if strings.Contains(strings.ToLower(w.Body.String()), "password") || strings.Contains(w.Body.String(), "$2a$") {
		t.Errorf("register response leaks the password hash: %s", w.Body.String())
	}
}

func TestLoginSetsCookieAndReturnsToken(t *testing.T) {
	r := setup(t)
	mkUser(t, "alice", "alice@example.com", baseTime)

	login := fmt.Sprintf(`{"username":"alice","password":"%s"}`, testPassword)
	w := do(r, "POST", "/api/login", login, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	body := decode[map[string]string](t, w)
	if body["token"] == "" {
		t.Fatal("expected token in body")
	}
	c := findCookie(w, auth.CookieName)
	if c == nil {
		t.Fatal("expected session cookie")
	}
	if c.Value != body["token"] || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure {
		t.Errorf("unexpected cookie attributes: %+v", c)
	}

	// Secure when behind an HTTPS proxy
	w = do(r, "POST", "/api/login", login, func(req *http.Request) { req.Header.Set("X-Forwarded-Proto", "https") })
	if c := findCookie(w, auth.CookieName); c == nil || !c.Secure {
		t.Errorf("expected Secure cookie with X-Forwarded-Proto=https, got %+v", c)
	}

	// Wrong password: no cookie
	w = do(r, "POST", "/api/login", `{"username":"alice","password":"nope"}`, nil)
	if w.Code != http.StatusUnauthorized || findCookie(w, auth.CookieName) != nil {
		t.Errorf("expected 401 and no cookie, got %d", w.Code)
	}
}

func TestCookieAndBearerAuth(t *testing.T) {
	r := setup(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	tok := tokenFor(t, u)

	if w := do(r, "GET", "/api/profile", "", cookie(tok)); w.Code != http.StatusOK {
		t.Errorf("cookie auth: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w := do(r, "GET", "/api/profile", "", bearer(tok)); w.Code != http.StatusOK {
		t.Errorf("bearer auth: expected 200, got %d", w.Code)
	}
	w := do(r, "GET", "/api/profile", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("no auth: expected 401, got %d", w.Code)
	}
	if e := decode[map[string]string](t, w); e["error"] == "" {
		t.Errorf("expected JSON error body, got %s", w.Body.String())
	}
	if w := do(r, "GET", "/api/profile", "", cookie("garbage")); w.Code != http.StatusUnauthorized {
		t.Errorf("bad cookie: expected 401, got %d", w.Code)
	}
	// Admin routes now require admin role (regular user gets 403)
	if w := do(r, "GET", "/api/admin/users", "", cookie(tok)); w.Code != http.StatusForbidden {
		t.Errorf("admin users with regular user cookie: expected 403, got %d", w.Code)
	}
	if w := do(r, "GET", "/api/admin/users", "", nil); w.Code != http.StatusUnauthorized {
		t.Errorf("admin users without auth: expected 401, got %d", w.Code)
	}
}

func TestLogout(t *testing.T) {
	r := setup(t)
	// Works with no session at all
	w := do(r, "POST", "/api/logout", "", nil)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
	c := findCookie(w, auth.CookieName)
	if c == nil || c.MaxAge >= 0 || c.Value != "" || c.Path != "/" || !c.HttpOnly {
		t.Errorf("expected expired cookie, got %+v", c)
	}
	if !strings.Contains(w.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Errorf("expected Max-Age deletion directive, got %q", w.Header().Get("Set-Cookie"))
	}

	// And with a session
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	if w := do(r, "POST", "/api/logout", "", cookie(tokenFor(t, u))); w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestGetProfileDTO(t *testing.T) {
	r := setup(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	role := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&role)
	db.DB.Model(&u).Association("Roles").Append(&role)

	w := do(r, "GET", "/api/profile", "", bearer(tokenFor(t, u)))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "$2a$") || strings.Contains(strings.ToLower(w.Body.String()), "password") {
		t.Fatalf("profile leaks password: %s", w.Body.String())
	}
	raw := decode[map[string]any](t, w)
	for _, k := range []string{"id", "username", "email", "first_name", "last_name", "roles", "created_at"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("missing key %q in %s", k, w.Body.String())
		}
	}
	if len(raw) != 7 {
		t.Errorf("expected exactly 7 keys, got %d: %s", len(raw), w.Body.String())
	}
	p := decode[ProfileDTO](t, w)
	if p.Username != "alice" || p.Email != "alice@example.com" || len(p.Roles) != 1 || p.Roles[0].Name != "admin" ||
		p.Roles[0].Description != "Administrators" || p.Roles[0].ID == "" {
		t.Errorf("unexpected profile: %+v", p)
	}
}

func TestUpdateProfile(t *testing.T) {
	r := setup(t)
	alice := mkUser(t, "alice", "alice@example.com", baseTime)
	mkUser(t, "bob", "bob@example.com", baseTime.Add(time.Hour))
	tok := bearer(tokenFor(t, alice))

	// Success; username in the body is ignored
	w := do(r, "PUT", "/api/profile",
		`{"email":"alice2@example.com","first_name":"Alicia","last_name":"Smith","username":"hacker"}`, tok)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	p := decode[ProfileDTO](t, w)
	if p.Email != "alice2@example.com" || p.FirstName != "Alicia" || p.LastName != "Smith" || p.Username != "alice" {
		t.Errorf("unexpected profile: %+v", p)
	}
	if strings.Contains(strings.ToLower(w.Body.String()), "password") {
		t.Errorf("response leaks password: %s", w.Body.String())
	}
	// Persisted, password untouched
	var stored models.User
	db.DB.First(&stored, "id = ?", alice.ID)
	if stored.Email != "alice2@example.com" || stored.Username != "alice" || stored.Password != testPasswordHash {
		t.Errorf("unexpected stored user: %+v", stored)
	}

	// Conflict (case-insensitive)
	w = do(r, "PUT", "/api/profile", `{"email":"BOB@example.com","first_name":"A","last_name":"B"}`, tok)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", w.Code, w.Body.String())
	}
	if e := decode[map[string]string](t, w); e["error"] != "Email is already in use" {
		t.Errorf("unexpected error body: %s", w.Body.String())
	}

	// Keeping your own email is fine
	w = do(r, "PUT", "/api/profile", `{"email":"alice2@example.com","first_name":"X","last_name":"Y"}`, tok)
	if w.Code != http.StatusOK {
		t.Errorf("own email: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Empty email, bad JSON, no auth
	if w := do(r, "PUT", "/api/profile", `{"email":"  ","first_name":"A"}`, tok); w.Code != http.StatusBadRequest {
		t.Errorf("empty email: expected 400, got %d", w.Code)
	}
	if w := do(r, "PUT", "/api/profile", `not json`, tok); w.Code != http.StatusBadRequest {
		t.Errorf("bad json: expected 400, got %d", w.Code)
	}
	if w := do(r, "PUT", "/api/profile", `{"email":"z@example.com"}`, nil); w.Code != http.StatusUnauthorized {
		t.Errorf("no auth: expected 401, got %d", w.Code)
	}
}

func TestAdminUsersPaging(t *testing.T) {
	r := setup(t)
	// 5 users; u3 and u4 share a timestamp to exercise the id tie-breaker.
	var users []models.User
	times := []time.Time{baseTime, baseTime.Add(1 * time.Minute), baseTime.Add(2 * time.Minute),
		baseTime.Add(2 * time.Minute), baseTime.Add(3 * time.Minute)}
	for i, ts := range times {
		users = append(users, mkUser(t, fmt.Sprintf("user%d", i), fmt.Sprintf("user%d@example.com", i), ts))
	}
	role := models.Role{Name: "dev", Description: "Developers"}
	db.DB.Create(&role)
	db.DB.Model(&users[4]).Association("Roles").Append(&role)

	// Create admin user for testing admin endpoints
	admin := mkUser(t, "admin", "admin@example.com", baseTime.Add(4*time.Minute))
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	db.DB.Model(&admin).Association("Roles").Append(&adminRole)
	tok := bearer(tokenFor(t, admin))

	type item struct {
		ID        string    `json:"id"`
		Username  string    `json:"username"`
		Email     string    `json:"email"`
		Roles     []RoleDTO `json:"roles"`
		CreatedAt time.Time `json:"created_at"`
	}
	type page struct {
		Items      []item  `json:"items"`
		NextCursor *string `json:"next_cursor"`
	}

	var all []item
	cursor := ""
	pages := 0
	for {
		path := "/api/admin/users?limit=2"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		w := do(r, "GET", path, "", tok)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		if strings.Contains(strings.ToLower(w.Body.String()), "password") {
			t.Fatalf("leaks password: %s", w.Body.String())
		}
		p := decode[page](t, w)
		pages++
		all = append(all, p.Items...)
		if p.NextCursor == nil {
			break
		}
		cursor = *p.NextCursor
		if pages > 10 {
			t.Fatal("paging does not terminate")
		}
	}
	if pages != 3 || len(all) != 6 {
		t.Fatalf("expected 3 pages / 6 items, got %d / %d", pages, len(all))
	}
	seen := map[string]bool{}
	for i, it := range all {
		if seen[it.ID] {
			t.Errorf("duplicate item %s", it.ID)
		}
		seen[it.ID] = true
		if i > 0 && it.CreatedAt.After(all[i-1].CreatedAt) {
			t.Errorf("not newest first at %d", i)
		}
	}
	// Admin user is newest (created last), then user4, user3, user2, user1, user0
	if all[0].Username != "admin" {
		t.Errorf("unexpected first item (expected admin): %+v", all[0])
	}
	if all[1].Username != "user4" || len(all[1].Roles) != 1 || all[1].Roles[0].Name != "dev" {
		t.Errorf("unexpected second item (expected user4): %+v", all[1])
	}
	if all[5].Username != "user0" || all[5].Roles == nil || len(all[5].Roles) != 0 {
		t.Errorf("unexpected last item (expected user0): %+v", all[5])
	}

	// Default limit returns everything, next_cursor is JSON null
	w := do(r, "GET", "/api/admin/users", "", tok)
	if !strings.Contains(w.Body.String(), `"next_cursor":null`) {
		t.Errorf("expected next_cursor null: %s", w.Body.String())
	}

	for _, q := range []string{"?limit=0", "?limit=abc", "?cursor=!!!", "?cursor=" + "bm90LWEtY3Vyc29y"} {
		if w := do(r, "GET", "/api/admin/users"+q, "", tok); w.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", q, w.Code)
		}
	}
	// limit above max is clamped, not rejected
	if w := do(r, "GET", "/api/admin/users?limit=1000", "", tok); w.Code != http.StatusOK {
		t.Errorf("limit=1000: expected 200, got %d", w.Code)
	}
}

func TestAdminAuditPagingAndFilters(t *testing.T) {
	r := setup(t)
	alice := mkUser(t, "Alice", "alice@example.com", baseTime)
	bob := mkUser(t, "bob", "bob@example.com", baseTime)

	// Create admin user for testing admin endpoints
	admin := mkUser(t, "admin", "admin@example.com", baseTime.Add(6*time.Minute))
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	db.DB.Model(&admin).Association("Roles").Append(&adminRole)
	tok := bearer(tokenFor(t, admin))

	mk := func(uid uuid.UUID, action string, at time.Time) {
		l := models.AuditLog{UserID: uid, Action: action, Resource: "auth", IPAddress: "10.0.0.1:1234",
			Details: action + " details", Timestamp: at, CreatedAt: at}
		if err := db.DB.Create(&l).Error; err != nil {
			t.Fatal(err)
		}
	}
	mk(alice.ID, "login", baseTime.Add(1*time.Minute))
	mk(bob.ID, "login", baseTime.Add(2*time.Minute))
	mk(alice.ID, "register", baseTime.Add(3*time.Minute))
	mk(uuid.Nil, "login", baseTime.Add(4*time.Minute)) // no user
	mk(bob.ID, "login", baseTime.Add(5*time.Minute))

	type item struct {
		ID        string    `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		User      *string   `json:"user"`
		Action    string    `json:"action"`
		Resource  string    `json:"resource"`
		IP        string    `json:"ip"`
		Details   string    `json:"details"`
	}
	type page struct {
		Items      []item  `json:"items"`
		NextCursor *string `json:"next_cursor"`
	}
	get := func(q string) page {
		t.Helper()
		w := do(r, "GET", "/api/admin/audit"+q, "", tok)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d: %s", q, w.Code, w.Body.String())
		}
		return decode[page](t, w)
	}

	// Paging, newest first
	var all []item
	cursor := ""
	for i := 0; i < 10; i++ {
		q := "?limit=2"
		if cursor != "" {
			q += "&cursor=" + cursor
		}
		p := get(q)
		all = append(all, p.Items...)
		if p.NextCursor == nil {
			break
		}
		cursor = *p.NextCursor
	}
	if len(all) != 5 {
		t.Fatalf("expected 5 items, got %d", len(all))
	}
	for i := 1; i < len(all); i++ {
		if !all[i].CreatedAt.Before(all[i-1].CreatedAt) {
			t.Errorf("not newest first at %d", i)
		}
	}
	if all[0].User == nil || *all[0].User != "bob" || all[0].Action != "login" || all[0].Resource != "auth" ||
		all[0].IP != "10.0.0.1:1234" || all[0].Details != "login details" || all[0].ID == "" {
		t.Errorf("unexpected first item: %+v", all[0])
	}
	if all[1].User != nil {
		t.Errorf("expected null user for orphan log, got %v", *all[1].User)
	}

	// Filters
	if p := get("?action=register"); len(p.Items) != 1 || p.Items[0].Action != "register" {
		t.Errorf("action filter: %+v", p.Items)
	}
	if p := get("?action=regist"); len(p.Items) != 0 {
		t.Errorf("action filter must be exact: %+v", p.Items)
	}
	if p := get("?user=ALI"); len(p.Items) != 2 || *p.Items[0].User != "Alice" {
		t.Errorf("user substring filter (case-insensitive): %+v", p.Items)
	}
	if p := get("?user=OB&action=login"); len(p.Items) != 2 {
		t.Errorf("combined filter: %+v", p.Items)
	}
	if p := get("?user=%25"); len(p.Items) != 0 {
		t.Errorf("LIKE wildcards must be escaped: %+v", p.Items)
	}
	// Filtered paging keeps the filter
	p := get("?user=bob&limit=1")
	if len(p.Items) != 1 || p.NextCursor == nil {
		t.Fatalf("expected one item and a cursor: %+v", p)
	}
	if p2 := get("?user=bob&limit=1&cursor=" + *p.NextCursor); len(p2.Items) != 1 || p2.NextCursor != nil || p2.Items[0].ID == p.Items[0].ID {
		t.Errorf("unexpected second page: %+v", p2)
	}

	if w := do(r, "GET", "/api/admin/audit?cursor=zzz", "", tok); w.Code != http.StatusBadRequest {
		t.Errorf("bad cursor: expected 400, got %d", w.Code)
	}
	if w := do(r, "GET", "/api/admin/audit", "", nil); w.Code != http.StatusUnauthorized {
		t.Errorf("no auth: expected 401, got %d", w.Code)
	}
}

// TestAdminRBACEnforcement verifies that admin routes require admin role.
func TestAdminRBACEnforcement(t *testing.T) {
	r := setup(t)

	// Create a regular user (no admin role)
	regular := mkUser(t, "regular", "regular@example.com", baseTime)
	regularTok := bearer(tokenFor(t, regular))

	// Create an admin user
	admin := mkUser(t, "admin", "admin@example.com", baseTime.Add(time.Hour))
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	db.DB.Model(&admin).Association("Roles").Append(&adminRole)
	adminTok := bearer(tokenFor(t, admin))

	// Regular user cannot access /api/admin/users
	w := do(r, "GET", "/api/admin/users", "", regularTok)
	if w.Code != http.StatusForbidden {
		t.Errorf("regular user: expected 403, got %d: %s", w.Code, w.Body.String())
	}
	if e := decode[map[string]string](t, w); e["error"] != "Forbidden" {
		t.Errorf("expected error 'Forbidden', got %s", w.Body.String())
	}

	// Regular user cannot access /api/admin/audit
	w = do(r, "GET", "/api/admin/audit", "", regularTok)
	if w.Code != http.StatusForbidden {
		t.Errorf("regular user audit: expected 403, got %d", w.Code)
	}

	// Admin user CAN access /api/admin/users
	w = do(r, "GET", "/api/admin/users", "", adminTok)
	if w.Code != http.StatusOK {
		t.Errorf("admin user: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Admin user CAN access /api/admin/audit
	w = do(r, "GET", "/api/admin/audit", "", adminTok)
	if w.Code != http.StatusOK {
		t.Errorf("admin user audit: expected 200, got %d", w.Code)
	}

	// Unauthenticated requests still get 401
	w = do(r, "GET", "/api/admin/users", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("no auth: expected 401, got %d", w.Code)
	}
}

// TestRoleManagementRBAC verifies that role endpoints require admin role.
func TestRoleManagementRBAC(t *testing.T) {
	r := setup(t)

	// Create a regular user (no admin role)
	regular := mkUser(t, "regular", "regular@example.com", baseTime)
	regularTok := bearer(tokenFor(t, regular))

	// Create an admin user
	admin := mkUser(t, "admin", "admin@example.com", baseTime.Add(time.Hour))
	adminRole := models.Role{Name: "admin", Description: "Administrators"}
	db.DB.Create(&adminRole)
	db.DB.Model(&admin).Association("Roles").Append(&adminRole)
	adminTok := bearer(tokenFor(t, admin))

	// Regular user cannot create a role
	w := do(r, "POST", "/api/roles", `{"name":"test-role","description":"Test"}`, regularTok)
	if w.Code != http.StatusForbidden {
		t.Errorf("regular user create role: expected 403, got %d: %s", w.Code, w.Body.String())
	}

	// Regular user cannot assign a role
	w = do(r, "POST", "/api/assign-role", `{"user_id":"`+regular.ID.String()+`","role_id":"`+adminRole.ID.String()+`"}`, regularTok)
	if w.Code != http.StatusForbidden {
		t.Errorf("regular user assign role: expected 403, got %d: %s", w.Code, w.Body.String())
	}

	// Admin user CAN create a role
	w = do(r, "POST", "/api/roles", `{"name":"new-role","description":"New Role"}`, adminTok)
	if w.Code != http.StatusCreated {
		t.Errorf("admin create role: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createdRole models.Role
	decode[models.Role](t, w)
	db.DB.First(&createdRole, "name = ?", "new-role")
	if createdRole.Name != "new-role" {
		t.Errorf("role not persisted: %+v", createdRole)
	}

	// Admin user CAN assign a role
	anotherUser := mkUser(t, "another", "another@example.com", baseTime.Add(2*time.Hour))
	w = do(r, "POST", "/api/assign-role", `{"user_id":"`+anotherUser.ID.String()+`","role_id":"`+createdRole.ID.String()+`"}`, adminTok)
	if w.Code != http.StatusOK {
		t.Errorf("admin assign role: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	assignedResp := decode[struct {
		Message string `json:"message"`
	}](t, w)
	if assignedResp.Message != "Role assigned" {
		t.Errorf("unexpected response: %s", w.Body.String())
	}

	// Verify role was assigned
	var storedUser models.User
	db.DB.Preload("Roles").First(&storedUser, "id = ?", anotherUser.ID)
	found := false
	for _, r := range storedUser.Roles {
		if r.Name == "new-role" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("role not assigned to user: %+v", storedUser.Roles)
	}

	// Unauthenticated requests get 401
	w = do(r, "POST", "/api/roles", `{"name":"x"}`, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("no auth create role: expected 401, got %d", w.Code)
	}
	w = do(r, "POST", "/api/assign-role", `{}`, nil)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("no auth assign role: expected 401, got %d", w.Code)
	}
}

// TestLogoutRevokesToken verifies that logout invalidates the token server-side.
func TestLogoutRevokesToken(t *testing.T) {
	r := setup(t)
	u := mkUser(t, "alice", "alice@example.com", baseTime)
	tok := tokenFor(t, u)

	// First, verify the token works
	w := do(r, "GET", "/api/profile", "", bearer(tok))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 before logout, got %d: %s", w.Code, w.Body.String())
	}

	// Logout
	w = do(r, "POST", "/api/logout", "", bearer(tok))
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on logout, got %d: %s", w.Code, w.Body.String())
	}

	// Token should now be rejected
	w = do(r, "GET", "/api/profile", "", bearer(tok))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 after logout, got %d: %s", w.Code, w.Body.String())
	}
	if e := decode[map[string]string](t, w); e["error"] != "token has been revoked" {
		t.Errorf("expected 'token has been revoked' error, got %s", w.Body.String())
	}

	// Cookie-based logout also revokes
	u2 := mkUser(t, "bob", "bob@example.com", baseTime.Add(time.Hour))
	tok2 := tokenFor(t, u2)
	w = do(r, "POST", "/api/logout", "", cookie(tok2))
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on cookie logout, got %d", w.Code)
	}
	w = do(r, "GET", "/api/profile", "", cookie(tok2))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 after cookie logout, got %d: %s", w.Code, w.Body.String())
	}
	if e := decode[map[string]string](t, w); e["error"] != "token has been revoked" {
		t.Errorf("expected 'token has been revoked' error, got %s", w.Body.String())
	}

	// Logout without token still works (idempotent)
	w = do(r, "POST", "/api/logout", "", nil)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204 on logout without token, got %d", w.Code)
	}
}
