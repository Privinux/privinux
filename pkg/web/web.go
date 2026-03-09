package web

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/privinux/privinux/pkg/auth"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/handlers"
	"github.com/privinux/privinux/pkg/models"
)

func SetupRoutes(r *gin.Engine) {
	// Serve static files
	r.Static("/static", "web/static")

	// Load HTML templates
	r.LoadHTMLGlob("web/templates/*")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"Title": "Home",
		})
	})

	r.GET("/login", func(c *gin.Context) {
		success := c.Query("success") == "1"
		c.HTML(http.StatusOK, "login.html", gin.H{
			"Title":   "Login",
			"Success": success,
		})
	})

	r.GET("/register", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register.html", gin.H{
			"Title": "Register",
		})
	})

	r.GET("/dashboard", auth.AuthMiddleware(), func(c *gin.Context) {
		c.HTML(http.StatusOK, "dashboard.html", gin.H{
			"Title": "Dashboard",
		})
	})

	r.GET("/profile", auth.AuthMiddleware(), func(c *gin.Context) {
		c.HTML(http.StatusOK, "dashboard.html", gin.H{
			"Title": "Profile",
		})
	})

	r.GET("/ssh-cert", auth.AuthMiddleware(), func(c *gin.Context) {
		successMsg := c.Query("success")
		c.HTML(http.StatusOK, "ssh-cert.html", gin.H{
			"Title":   "SSH Certificate",
			"Success": successMsg,
		})
	})

	r.GET("/enable-mfa", auth.AuthMiddleware(), func(c *gin.Context) {
		secret := c.Query("secret")
		errorMsg := c.Query("error")
		successMsg := c.Query("success")
		c.HTML(http.StatusOK, "enable-mfa.html", gin.H{
			"Title":   "Enable MFA",
			"Secret":  secret,
			"Error":   errorMsg,
			"Success": successMsg,
		})
	})

	r.GET("/roles", auth.AuthMiddleware(), func(c *gin.Context) {
		successMsg := c.Query("success")
		c.HTML(http.StatusOK, "roles.html", gin.H{
			"Title":   "Roles",
			"Success": successMsg,
		})
	})

	r.GET("/audit", auth.AuthMiddleware(), func(c *gin.Context) {
		c.HTML(http.StatusOK, "audit.html", gin.H{
			"Title": "Audit Logs",
		})
	})

	r.GET("/admin/users", auth.AuthMiddleware(), func(c *gin.Context) {
		// Get pagination parameters
		pageStr := c.Query("page")
		page := 1
		if pageStr != "" {
			if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
				page = p
			}
		}

		perPage := 20
		offset := (page - 1) * perPage

		var users []models.User
		var total int64

		// Get total count
		db.DB.Model(&models.User{}).Count(&total)

		// Get users with pagination, preload roles
		db.DB.Preload("Roles").Limit(perPage).Offset(offset).Find(&users)

		hasNextPage := int64(offset+perPage) < total
		nextPage := page + 1

		c.HTML(http.StatusOK, "admin-users.html", gin.H{
			"Title":       "User Management",
			"Users":       users,
			"HasNextPage": hasNextPage,
			"NextPage":    nextPage,
			"Total":       total,
		})
	})

	r.GET("/admin/audit", auth.AuthMiddleware(), func(c *gin.Context) {
		// Get pagination parameters
		pageStr := c.Query("page")
		page := 1
		if pageStr != "" {
			if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
				page = p
			}
		}

		perPage := 50
		offset := (page - 1) * perPage

		var logs []models.AuditLog
		var total int64

		// Get total count
		db.DB.Model(&models.AuditLog{}).Count(&total)

		// Get logs with pagination, ordered by timestamp desc
		db.DB.Order("timestamp desc").Limit(perPage).Offset(offset).Find(&logs)

		hasNextPage := int64(offset+perPage) < total
		nextPage := page + 1

		c.HTML(http.StatusOK, "admin-audit.html", gin.H{
			"Title":       "Audit Logs",
			"AuditLogs":   logs,
			"HasNextPage": hasNextPage,
			"NextPage":    nextPage,
			"Total":       total,
		})
	})

	r.GET("/profile/edit", auth.AuthMiddleware(), func(c *gin.Context) {
		// Get user from context (set by middleware)
		userID, exists := c.Get("user_id")
		if !exists {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		var user models.User
		if err := db.DB.Where("id = ?", userID).First(&user).Error; err != nil {
			c.HTML(http.StatusOK, "edit-profile.html", gin.H{
				"Title": "Edit Profile",
				"Error": "User not found",
			})
			return
		}

		successMsg := c.Query("success")
		errorMsg := c.Query("error")

		c.HTML(http.StatusOK, "edit-profile.html", gin.H{
			"Title":   "Edit Profile",
			"User":    user,
			"Success": successMsg,
			"Error":   errorMsg,
		})
	})

	r.GET("/logout", func(c *gin.Context) {
		// Clear the token cookie
		c.SetCookie("token", "", -1, "/", "", false, true)
		c.Redirect(http.StatusSeeOther, "/login")
	})

	r.POST("/login", gin.WrapF(handlers.Login))
	r.POST("/register", gin.WrapF(handlers.Register))
	r.POST("/ssh-cert", gin.WrapF(handlers.RequestSSHCert))
	r.POST("/enable-mfa", gin.WrapF(handlers.EnableMFA))
	r.POST("/verify-mfa", gin.WrapF(handlers.VerifyMFA))
	r.POST("/profile/edit", gin.WrapF(handlers.UpdateProfile))
}
