package handlers

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// RoleDTO is the JSON representation of a role.
type RoleDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ProfileDTO is the JSON representation of a user's own profile. It never includes the password hash.
type ProfileDTO struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Roles     []RoleDTO `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
}

func toRoleDTOs(roles []models.Role) []RoleDTO {
	out := make([]RoleDTO, 0, len(roles))
	for _, r := range roles {
		out = append(out, RoleDTO{ID: r.ID.String(), Name: r.Name, Description: r.Description})
	}
	return out
}

func toProfileDTO(u models.User) ProfileDTO {
	return ProfileDTO{
		ID:        u.ID.String(),
		Username:  u.Username,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Roles:     toRoleDTOs(u.Roles),
		CreatedAt: u.CreatedAt.UTC(),
	}
}

// apiError writes the JSON error shape used by the SPA routes: {"error": "message"}.
func apiError(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}

// loadCurrentUser loads the authenticated user (with roles). On failure it writes the JSON error and returns false.
func loadCurrentUser(c *gin.Context) (models.User, bool) {
	var user models.User
	userID := c.GetString("userID")
	if userID == "" {
		apiError(c, http.StatusUnauthorized, "Authentication required")
		return user, false
	}
	if err := db.DB.Preload("Roles").Where("id = ?", userID).First(&user).Error; err != nil {
		// A valid token for a user that no longer exists is treated as unauthenticated.
		apiError(c, http.StatusUnauthorized, "Authentication required")
		return user, false
	}
	return user, true
}

// GetProfile handles GET /api/profile. Requires middleware.GinJWTMiddleware.
func GetProfile(c *gin.Context) {
	user, ok := loadCurrentUser(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, toProfileDTO(user))
}

// APIUpdateProfile handles PUT /api/profile. Username is read-only.
func APIUpdateProfile(c *gin.Context) {
	user, ok := loadCurrentUser(c)
	if !ok {
		return
	}

	var req struct {
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apiError(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	email := strings.TrimSpace(req.Email)
	if email == "" {
		apiError(c, http.StatusBadRequest, "Email is required")
		return
	}

	// Uniqueness is checked case-insensitively and includes soft-deleted users (the unique index does too).
	var count int64
	if err := db.DB.Unscoped().Model(&models.User{}).
		Where("LOWER(email) = LOWER(?) AND id <> ?", email, user.ID).
		Count(&count).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error updating profile")
		return
	}
	if count > 0 {
		apiError(c, http.StatusConflict, "Email is already in use")
		return
	}

	user.Email = email
	user.FirstName = strings.TrimSpace(req.FirstName)
	user.LastName = strings.TrimSpace(req.LastName)
	if err := db.DB.Model(&user).Select("Email", "FirstName", "LastName", "UpdatedAt").Updates(&user).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error updating profile")
		return
	}
	c.JSON(http.StatusOK, toProfileDTO(user))
}

// APILogout handles POST /api/logout. It does not require authentication, so it also
// works when the user is already logged out.
func APILogout(c *gin.Context) {
	// Attempt to revoke the token if present
	if tokenString := auth.TokenFromRequest(c.Request); tokenString != "" {
		// Parse token to get JTI without full validation (we just need the ID)
		parser := jwt.NewParser(jwt.WithoutClaimsValidation())
		claims := &auth.Claims{}
		if _, _, err := parser.ParseUnverified(tokenString, claims); err == nil && claims.ID != "" {
			// Revoke with the token's natural expiry
			if err := auth.RevokeToken(claims.ID, claims.ExpiresAt.Time); err != nil {
				// Log but don't fail the logout - cookie is still cleared
				log.Printf("failed to revoke token %s: %v", claims.ID, err)
			}
		}
	}
	auth.ClearAuthCookie(c.Writer, c.Request)
	c.Status(http.StatusNoContent)
}
