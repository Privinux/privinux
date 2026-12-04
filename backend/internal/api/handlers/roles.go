package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

func CreateRole(w http.ResponseWriter, r *http.Request) {
	var role models.Role
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		jsonError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	if role.Name == "" {
		jsonError(w, http.StatusBadRequest, "Role name is required")
		return
	}

	if err := db.DB.Create(&role).Error; err != nil {
		jsonError(w, http.StatusInternalServerError, "Error creating role")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(role)
}

func AssignRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID uuid.UUID `json:"user_id"`
		RoleID uuid.UUID `json:"role_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "Invalid input")
		return
	}
	var user models.User
	var role models.Role
	if err := db.DB.First(&user, req.UserID).Error; err != nil {
		jsonError(w, http.StatusNotFound, "User not found")
		return
	}
	if err := db.DB.First(&role, req.RoleID).Error; err != nil {
		jsonError(w, http.StatusNotFound, "Role not found")
		return
	}
	if err := db.DB.Model(&user).Association("Roles").Append(&role); err != nil {
		jsonError(w, http.StatusInternalServerError, "Error assigning role")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Role assigned"})
}
