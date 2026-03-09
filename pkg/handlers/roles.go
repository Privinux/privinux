package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
)

func CreateRole(w http.ResponseWriter, r *http.Request) {
	var role models.Role

	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		// Web form input
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		role.Name = r.FormValue("name")
		role.Description = r.FormValue("description")
	} else {
		// JSON API input
		if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
	}

	if role.Name == "" {
		http.Error(w, "Role name is required", http.StatusBadRequest)
		return
	}

	if err := db.DB.Create(&role).Error; err != nil {
		http.Error(w, "Error creating role", http.StatusInternalServerError)
		return
	}

	// For web requests, redirect back with success
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		http.Redirect(w, r, "/roles?success=Role created successfully", http.StatusSeeOther)
		return
	}

	// For API requests, return JSON
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(role)
}

func AssignRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID uuid.UUID `json:"user_id"`
		RoleID uuid.UUID `json:"role_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	var user models.User
	var role models.Role
	if err := db.DB.First(&user, req.UserID).Error; err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	if err := db.DB.First(&role, req.RoleID).Error; err != nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}
	if err := db.DB.Model(&user).Association("Roles").Append(&role); err != nil {
		http.Error(w, "Error assigning role", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Role assigned"})
}
