package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
	"github.com/privinux/privinux/backend/internal/sshca"

	"golang.org/x/crypto/ssh"
)

// loadCA loads the SSH CA from the database, generating one if needed.
func loadCA() ([]byte, []byte, error) {
	return sshca.LoadOrGenerateCA()
}

func RequestSSHCert(c *gin.Context) {
	var userID string

	// Check for JWT token in Authorization header (API)
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		tokenString := authHeader
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		}
		claims, err := auth.ValidateJWT(tokenString)
		if err != nil {
			apiError(c, http.StatusUnauthorized, "Invalid token")
			return
		}
		userID = claims.UserID
	} else {
		// Check for token in cookie (web session)
		cookie, err := c.Cookie("token")
		if err != nil {
			apiError(c, http.StatusUnauthorized, "No authentication token")
			return
		}
		claims, err := auth.ValidateJWT(cookie)
		if err != nil {
			apiError(c, http.StatusUnauthorized, "Invalid token")
			return
		}
		userID = claims.UserID
	}

	var user models.User
	if err := db.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		apiError(c, http.StatusNotFound, "User not found")
		return
	}

	var req struct {
		PublicKey string `json:"public_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apiError(c, http.StatusBadRequest, "Invalid input")
		return
	}
	publicKey := req.PublicKey

	if publicKey == "" {
		apiError(c, http.StatusBadRequest, "Public key is required")
		return
	}

	caCert, caKey, err := loadCA()
	if err != nil {
		apiError(c, http.StatusInternalServerError, "Error loading SSH CA")
		return
	}

	pubKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(publicKey))
	if err != nil {
		apiError(c, http.StatusBadRequest, "Invalid public key")
		return
	}

	cert, err := sshca.SignUserCert(caCert, caKey, user.Username, pubKey)
	if err != nil {
		apiError(c, http.StatusInternalServerError, "Error signing cert")
		return
	}

	c.JSON(http.StatusOK, map[string]string{
		"certificate": string(cert),
	})
}

// GetSSHCA handles GET /api/ssh-ca - returns the CA public key in OpenSSH authorized_keys format.
func GetSSHCA(c *gin.Context) {
	pubKeyLine, err := sshca.GetCAPublicKey()
	if err != nil {
		apiError(c, http.StatusInternalServerError, "SSH CA not available")
		return
	}

	c.JSON(http.StatusOK, map[string]string{
		"public_key": pubKeyLine,
	})
}
