package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/privinux/privinux/backend/internal/api/middleware"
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
	api.POST("/ssh-cert", jwt, gin.WrapF(RequestSSHCert))
	api.POST("/enable-mfa", jwt, gin.WrapF(EnableMFA))
	api.POST("/profile/password", jwt, ChangePassword)
	api.GET("/activity", jwt, GetActivity)

	// Admin-only role management
	admin := api.Group("", jwt, middleware.RequireAdmin())
	admin.GET("/roles", gin.WrapF(ListRoles))
	admin.POST("/roles", gin.WrapF(CreateRole))
	admin.POST("/assign-role", gin.WrapF(AssignRole))
	admin.DELETE("/assign-role", gin.WrapF(RemoveRoleAssignment))

	// Admin (authenticated; RequireAdmin enforces admin role)
	adminAPI := api.Group("/admin", jwt, middleware.RequireAdmin())
	adminAPI.GET("/users", APIListUsers)
	adminAPI.GET("/users/:id", GetAdminUser)
	adminAPI.PATCH("/users/:id", UpdateAdminUser)
	adminAPI.DELETE("/users/:id", DeleteAdminUser)
	adminAPI.GET("/audit", APIListAuditLogs)
}
