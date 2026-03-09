package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/privinux/privinux/pkg/auth"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
	"github.com/privinux/privinux/pkg/sshca"

	"golang.org/x/crypto/ssh"
)

var caCert, caKey []byte

func init() {
	var err error
	caCert, caKey, err = sshca.GenerateCACert()
	if err != nil {
		panic("Failed to generate CA cert")
	}
}

func RequestSSHCert(w http.ResponseWriter, r *http.Request) {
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

	var publicKey string
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		// Web form input
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		publicKey = r.FormValue("publicKey")
	} else {
		// JSON API input
		var req struct {
			PublicKey string `json:"public_key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		publicKey = req.PublicKey
	}

	if publicKey == "" {
		http.Error(w, "Public key is required", http.StatusBadRequest)
		return
	}

	pubKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(publicKey))
	if err != nil {
		http.Error(w, "Invalid public key", http.StatusBadRequest)
		return
	}

	cert, err := sshca.SignUserCert(caCert, caKey, user.Username, pubKey)
	if err != nil {
		http.Error(w, "Error signing cert", http.StatusInternalServerError)
		return
	}

	// For web requests, redirect back with success message
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		// In a real app, you'd save the cert or send it to the user
		http.Redirect(w, r, "/ssh-cert?success=SSH certificate generated successfully", http.StatusSeeOther)
		return
	}

	// For API requests, return JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"certificate": string(cert),
	})
}
