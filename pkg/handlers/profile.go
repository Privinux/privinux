package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/privinux/privinux/pkg/auth"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
)

func GetProfile(w http.ResponseWriter, r *http.Request) {
	var userID string

	// Check for JWT token in Authorization header (API)
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		tokenString := authHeader
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		}
		claims, err := auth.ValidateJWT(tokenString)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		userID = claims.UserID
	} else {
		// Check for token in cookie (web session)
		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "No authentication token", http.StatusUnauthorized)
			return
		}
		claims, err := auth.ValidateJWT(cookie.Value)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		userID = claims.UserID
	}

	var user models.User
	if err := db.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// For web requests, render HTML page
	if r.Header.Get("Accept") == "text/html" || r.Header.Get("Accept") == "*/*" {
		// Redirect to a profile HTML page (we'll create this)
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	// For API requests, return JSON
	json.NewEncoder(w).Encode(user)
}
