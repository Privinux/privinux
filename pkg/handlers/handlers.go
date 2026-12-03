package handlers

import (
	"encoding/json"
	"mime"
	"net/http"

	"github.com/privinux/privinux/pkg/audit"
	"github.com/privinux/privinux/pkg/auth"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
)

// isJSONRequest reports whether the request body is declared as JSON.
func isJSONRequest(r *http.Request) bool {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mt == "application/json"
}

func Register(w http.ResponseWriter, r *http.Request) {
	var user models.User
	var password string
	if isJSONRequest(r) {
		var req struct {
			Username  string `json:"username"`
			Email     string `json:"email"`
			Password  string `json:"password"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		user = models.User{Username: req.Username, Email: req.Email, FirstName: req.FirstName, LastName: req.LastName}
		password = req.Password
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		user = models.User{
			Username:  r.FormValue("username"),
			Email:     r.FormValue("email"),
			FirstName: r.FormValue("firstName"),
			LastName:  r.FormValue("lastName"),
		}
		password = r.FormValue("password")
	}

	if password == "" {
		http.Error(w, "Password is required", http.StatusBadRequest)
		return
	}

	hashed, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, "Error hashing password", http.StatusInternalServerError)
		return
	}
	user.Password = hashed

	if err := db.DB.Create(&user).Error; err != nil {
		http.Error(w, "Error creating user", http.StatusInternalServerError)
		return
	}

	// Log the registration
	audit.LogAction(user.ID, "register", "user", r.RemoteAddr, "User registered successfully")

	// For web forms, redirect to login page on success
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		http.Redirect(w, r, "/login?success=1", http.StatusSeeOther)
		return
	}

	// For API calls, return JSON (DTO: never includes the password hash)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(toProfileDTO(user))
}

func Login(w http.ResponseWriter, r *http.Request) {
	var username, password string
	if isJSONRequest(r) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		username, password = req.Username, req.Password
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		username = r.FormValue("username")
		password = r.FormValue("password")
	}

	if username == "" || password == "" {
		http.Error(w, "Username and password are required", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := db.DB.Where("username = ?", username).First(&user).Error; err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	if !auth.CheckPassword(user.Password, password) {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := auth.GenerateJWT(user.ID.String(), user.Username)
	if err != nil {
		http.Error(w, "Error generating token", http.StatusInternalServerError)
		return
	}

	// Log the login
	audit.LogAction(user.ID, "login", "auth", r.RemoteAddr, "User logged in successfully")

	// For web forms, redirect to profile/dashboard
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		// Set token in cookie for web sessions
		http.SetCookie(w, &http.Cookie{
			Name:     auth.CookieName,
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   3600, // 1 hour
		})
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	// For API calls: set the session cookie (used by the SPA) and also return the token
	// in the body (used by PAM/CLI clients).
	auth.SetAuthCookie(w, r, token)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
