package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestRegister(t *testing.T) {
	// Setup test DB
	testDB, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.DB = testDB
	db.DB.AutoMigrate(&models.User{}, &models.Role{}, &models.Policy{}, &models.AuditLog{})

	req := httptest.NewRequest("POST", "/register", strings.NewReader(`{"username":"test","email":"test@example.com","password":"pass"}`))
	w := httptest.NewRecorder()
	Register(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d", w.Code)
	}
}
