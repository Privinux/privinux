package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/privinux/privinux/pkg/auth"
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
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

// RequireAdmin guards admin-only API routes.
//
// TODO(rbac): real admin RBAC does not exist yet (docs/PROJECT_STATUS.md, P1). This is the
// single place a role check belongs: load the user (c.GetString("userID")), verify they
// hold an admin role, otherwise respond 403 {"error": "Forbidden"} and c.Abort().
// Until then any authenticated user passes, same as the existing /admin/* HTML routes.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
