package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/privinux/privinux/pkg/middleware"
)

// RegisterAPIRoutes registers all /api routes on the given group.
func RegisterAPIRoutes(api *gin.RouterGroup) {
	jwt := middleware.GinJWTMiddleware()

	// Public
	api.POST("/register", gin.WrapF(Register))
	api.POST("/login", gin.WrapF(Login))
	api.POST("/logout", APILogout) // intentionally unauthenticated: must work when already logged out
	api.POST("/verify-mfa", gin.WrapF(VerifyMFA))

	// Authenticated (bearer header or session cookie)
	api.GET("/profile", jwt, GetProfile)
	api.PUT("/profile", jwt, APIUpdateProfile)
	api.POST("/roles", jwt, gin.WrapF(CreateRole))
	api.POST("/assign-role", jwt, gin.WrapF(AssignRole))
	api.POST("/ssh-cert", jwt, gin.WrapF(RequestSSHCert))
	api.POST("/enable-mfa", jwt, gin.WrapF(EnableMFA))

	// Admin (authenticated; RequireAdmin is the TODO(rbac) hook)
	admin := api.Group("/admin", jwt, middleware.RequireAdmin())
	admin.GET("/users", APIListUsers)
	admin.GET("/audit", APIListAuditLogs)
}
