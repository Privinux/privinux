package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/pquerna/otp/totp"
	"github.com/privinux/privinux/backend/internal/audit"
	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// jsonError writes a JSON error response.
func jsonError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func Register(w http.ResponseWriter, r *http.Request) {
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
	user := models.User{Username: req.Username, Email: req.Email, FirstName: req.FirstName, LastName: req.LastName}
	password := req.Password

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

	// DTO: never includes the password hash
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(toProfileDTO(user))
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		MfaCode  string `json:"mfa_code,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "Invalid input")
		return
	}
	username, password, mfaCode := req.Username, req.Password, req.MfaCode

	if username == "" || password == "" {
		jsonError(w, http.StatusBadRequest, "Username and password are required")
		return
	}

	var user models.User
	if err := db.DB.Where("username = ?", username).First(&user).Error; err != nil {
		jsonError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if !auth.CheckPassword(user.Password, password) {
		jsonError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// Check MFA if enabled
	if user.MfaEnabled {
		if mfaCode == "" {
			jsonError(w, http.StatusUnauthorized, "MFA required")
			return
		}
		// Try TOTP first
		valid := false
		if user.TotpSecret != "" {
			valid = totp.Validate(mfaCode, user.TotpSecret)
		}
		// If TOTP failed, try recovery codes
		if !valid && user.RecoveryCodes != "" {
			var codes []string
			if err := json.Unmarshal([]byte(user.RecoveryCodes), &codes); err == nil {
				for i, code := range codes {
					if code == mfaCode {
						valid = true
						// Remove used recovery code
						codes = append(codes[:i], codes[i+1:]...)
						newCodesJSON, _ := json.Marshal(codes)
						user.RecoveryCodes = string(newCodesJSON)
						db.DB.Model(&user).Update("recovery_codes", user.RecoveryCodes)
						break
					}
				}
			}
		}
		if !valid {
			jsonError(w, http.StatusUnauthorized, "Invalid MFA code")
			return
		}
	}

	token, err := auth.GenerateJWT(user.ID.String(), user.Username)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "Error generating token")
		return
	}

	// Log the login
	audit.LogAction(user.ID, "login", "auth", r.RemoteAddr, "User logged in successfully")

	// Set the session cookie (used by the SPA) and also return the token
	// in the body (used by PAM/CLI clients).
	auth.SetAuthCookie(w, r, token)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
