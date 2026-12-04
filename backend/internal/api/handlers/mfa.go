package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/pquerna/otp/totp"
	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// generateRecoveryCodes generates n random recovery codes.
func generateRecoveryCodes(n int) ([]string, error) {
	codes := make([]string, n)
	for i := 0; i < n; i++ {
		// Generate 8 bytes = 16 hex chars per code
		b := make([]byte, 8)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		codes[i] = "privinux-" + hex.EncodeToString(b)
	}
	return codes, nil
}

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

	// Store the secret on the user (but don't enable MFA yet - wait for verify)
	user.TotpSecret = key.Secret()
	if err := db.DB.Model(&user).Update("totp_secret", user.TotpSecret).Error; err != nil {
		http.Error(w, "Error saving TOTP secret", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"secret": key.Secret(),
		"url":    key.URL(),
	})
}

func VerifyMFA(w http.ResponseWriter, r *http.Request) {
	// Require authentication
	var userID string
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

	var req struct {
		Code   string `json:"code"`
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	code, secret := req.Code, req.Secret

	if code == "" || secret == "" {
		http.Error(w, "Code and secret are required", http.StatusBadRequest)
		return
	}

	if !totp.Validate(code, secret) {
		http.Error(w, "Invalid code", http.StatusUnauthorized)
		return
	}

	// Verify the secret matches what's stored
	var user models.User
	if err := db.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	if user.TotpSecret != secret {
		http.Error(w, "Secret mismatch", http.StatusBadRequest)
		return
	}

	// Generate recovery codes
	recoveryCodes, err := generateRecoveryCodes(10)
	if err != nil {
		http.Error(w, "Error generating recovery codes", http.StatusInternalServerError)
		return
	}
	recoveryCodesJSON, _ := json.Marshal(recoveryCodes)

	// Enable MFA and store recovery codes
	user.MfaEnabled = true
	user.RecoveryCodes = string(recoveryCodesJSON)
	if err := db.DB.Model(&user).Updates(map[string]any{
		"mfa_enabled":    true,
		"recovery_codes": user.RecoveryCodes,
	}).Error; err != nil {
		http.Error(w, "Error enabling MFA", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"valid":          "true",
		"recovery_codes": string(recoveryCodesJSON),
	})
}
