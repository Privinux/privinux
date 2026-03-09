package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/pquerna/otp/totp"
	"github.com/privinux/privinux/pkg/auth"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
)

func EnableMFA(w http.ResponseWriter, r *http.Request) {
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

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Privinux",
		AccountName: user.Email,
	})
	if err != nil {
		http.Error(w, "Error generating TOTP", http.StatusInternalServerError)
		return
	}

	// For web requests, redirect to MFA setup page with secret
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		http.Redirect(w, r, "/enable-mfa?secret="+key.Secret(), http.StatusSeeOther)
		return
	}

	// For API requests, return JSON
	json.NewEncoder(w).Encode(map[string]string{
		"secret": key.Secret(),
		"url":    key.URL(),
	})
}

func VerifyMFA(w http.ResponseWriter, r *http.Request) {
	var code, secret string

	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		// Web form input
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		code = r.FormValue("code")
		secret = r.FormValue("secret")
	} else {
		// JSON API input
		var req struct {
			Code   string `json:"code"`
			Secret string `json:"secret"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		code = req.Code
		secret = req.Secret
	}

	if code == "" || secret == "" {
		http.Error(w, "Code and secret are required", http.StatusBadRequest)
		return
	}

	if totp.Validate(code, secret) {
		// For web requests, redirect with success
		if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
			http.Redirect(w, r, "/enable-mfa?success=MFA enabled successfully", http.StatusSeeOther)
			return
		}
		// For API requests, return JSON
		json.NewEncoder(w).Encode(map[string]string{"valid": "true"})
	} else {
		// For web requests, redirect with error
		if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
			http.Redirect(w, r, "/enable-mfa?secret="+secret+"&error=Invalid verification code", http.StatusSeeOther)
			return
		}
		http.Error(w, "Invalid code", http.StatusUnauthorized)
	}
}
