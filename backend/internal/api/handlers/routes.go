package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/privinux/privinux/backend/internal/api/middleware"
)

// RegisterAPIRoutes registers all /api routes on the given group.
func RegisterAPIRoutes(api *gin.RouterGroup) {
	jwt := middleware.GinJWTMiddleware()

	// Rate limiter for auth endpoints (5 req/15min per IP)
	authRateLimit := middleware.NewRateLimiter(middleware.DefaultAuthRateLimiterConfig())

	// Public with rate limiting
	auth := api.Group("", authRateLimit.Middleware())
	auth.POST("/register", gin.WrapF(Register))
	auth.POST("/login", gin.WrapF(Login))
	auth.POST("/verify-mfa", gin.WrapF(VerifyMFA))
	auth.POST("/enable-mfa", jwt, gin.WrapF(EnableMFA))

	// Logout is intentionally unauthenticated and not rate limited (must work when already logged out)
	api.POST("/logout", APILogout)

	// Authenticated (bearer header or session cookie)
	api.GET("/profile", jwt, GetProfile)
	api.PUT("/profile", jwt, APIUpdateProfile)
	api.POST("/ssh-cert", jwt, gin.WrapF(RequestSSHCert))

	// Admin-only role management
	admin := api.Group("", jwt, middleware.RequireAdmin())
	admin.POST("/roles", gin.WrapF(CreateRole))
	admin.POST("/assign-role", gin.WrapF(AssignRole))

	// Admin (authenticated; RequireAdmin enforces admin role)
	adminAPI := api.Group("/admin", jwt, middleware.RequireAdmin())
	adminAPI.GET("/users", APIListUsers)
	adminAPI.GET("/audit", APIListAuditLogs)
}
