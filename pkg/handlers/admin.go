package handlers

import (
	"net/http"
	"strconv"

	"github.com/privinux/privinux/pkg/auth"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
)

func ListUsers(w http.ResponseWriter, r *http.Request) {
	// Check authentication
	cookie, err := r.Cookie("token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	claims, err := auth.ValidateJWT(cookie.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Get current user to check if admin
	var currentUser models.User
	if err := db.DB.Where("id = ?", claims.UserID).First(&currentUser).Error; err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Check if user has admin role (for now, just check if they can access this)
	// TODO: Implement proper role checking

	// Get pagination parameters
	pageStr := r.URL.Query().Get("page")
	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	perPage := 20
	offset := (page - 1) * perPage

	var users []models.User
	var total int64

	// Get total count
	db.DB.Model(&models.User{}).Count(&total)

	// Get users with pagination
	if err := db.DB.Preload("Roles").Limit(perPage).Offset(offset).Find(&users).Error; err != nil {
		http.Error(w, "Error fetching users", http.StatusInternalServerError)
		return
	}

	// For web requests, redirect to HTML page (we'll create this)
	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

func ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	// Check authentication
	cookie, err := r.Cookie("token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	_, err = auth.ValidateJWT(cookie.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Get pagination parameters
	pageStr := r.URL.Query().Get("page")
	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	perPage := 50
	offset := (page - 1) * perPage

	var logs []models.AuditLog
	var total int64

	// Get total count
	db.DB.Model(&models.AuditLog{}).Count(&total)

	// Get logs with pagination, ordered by timestamp desc
	if err := db.DB.Order("timestamp desc").Limit(perPage).Offset(offset).Find(&logs).Error; err != nil {
		http.Error(w, "Error fetching audit logs", http.StatusInternalServerError)
		return
	}

	// For web requests, redirect to HTML page (we'll create this)
	http.Redirect(w, r, "/admin/audit", http.StatusSeeOther)
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// Check authentication
	cookie, err := r.Cookie("token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	claims, err := auth.ValidateJWT(cookie.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := db.DB.Where("id = ?", claims.UserID).First(&user).Error; err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Update allowed fields
	user.FirstName = r.FormValue("firstName")
	user.LastName = r.FormValue("lastName")
	user.Email = r.FormValue("email")

	if err := db.DB.Save(&user).Error; err != nil {
		http.Error(w, "Error updating profile", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/profile?success=Profile updated successfully", http.StatusSeeOther)
}
