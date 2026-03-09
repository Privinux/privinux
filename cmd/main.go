package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/handlers"
	"github.com/privinux/privinux/pkg/middleware"
	"github.com/privinux/privinux/pkg/web"
)

var rootCmd = &cobra.Command{
	Use:   "privinux",
	Short: "Privinux - Linux-native IAM and PAM",
	Long:  "Privinux is a modern IAM and PAM platform for Linux environments.",
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Privinux server",
	Run: func(cmd *cobra.Command, args []string) {
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			dsn = "host=localhost user=privinux password=privinux dbname=privinux port=5432 sslmode=disable"
		}
		db.InitDB(dsn)

		r := gin.Default()
		web.SetupRoutes(r)

		// API routes
		api := r.Group("/api")
		api.POST("/register", gin.WrapF(handlers.Register))
		api.POST("/login", gin.WrapF(handlers.Login))
		api.GET("/profile", middleware.GinJWTMiddleware(), gin.WrapF(handlers.GetProfile))
		api.POST("/roles", middleware.GinJWTMiddleware(), gin.WrapF(handlers.CreateRole))
		api.POST("/assign-role", middleware.GinJWTMiddleware(), gin.WrapF(handlers.AssignRole))
		api.POST("/ssh-cert", middleware.GinJWTMiddleware(), gin.WrapF(handlers.RequestSSHCert))
		api.POST("/enable-mfa", middleware.GinJWTMiddleware(), gin.WrapF(handlers.EnableMFA))
		api.POST("/verify-mfa", gin.WrapF(handlers.VerifyMFA))

		fmt.Println("Starting Privinux server on :8080...")
		log.Fatal(r.Run(":8080"))
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
