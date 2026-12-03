package middleware

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// GinJWTMiddleware authenticates API requests using either the Authorization bearer
// header or the session cookie (see auth.TokenFromRequest).
func GinJWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := auth.TokenFromRequest(c.Request)
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
			c.Abort()
			return
		}

		claims, err := auth.ValidateJWT(tokenString)
		if err != nil {
			// Return the actual error message (safe for auth errors like "token has been revoked")
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

// RequireAdmin guards admin-only API routes. It must run after GinJWTMiddleware.
//
// The user's roles are read from the database on every request, never from the token, so
// removing the admin role takes effect immediately. The outcomes are:
//
//	401  no authenticated user in the request context
//	403  the user does not exist or does not hold the admin role
//	500  the roles could not be read (never treated as "not an admin" and never as access)
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		value, _ := c.Get("userID")
		idString, ok := value.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		userID, err := uuid.Parse(idString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
			c.Abort()
			return
		}

		var user models.User
		switch err := db.DB.Preload("Roles").First(&user, "id = ?", userID).Error; {
		case errors.Is(err, gorm.ErrRecordNotFound):
			c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
			c.Abort()
			return
		case err != nil:
			log.Printf("RequireAdmin: could not load user %s: %v", userID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			c.Abort()
			return
		}

		for _, role := range user.Roles {
			if role.Name == models.AdminRoleName {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
		c.Abort()
	}
}
