package cli

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/privinux/privinux/backend/internal/api/handlers"
	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/config"
	"github.com/privinux/privinux/backend/internal/db"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the Privinux server",
	Run: func(cmd *cobra.Command, args []string) {
		// Refuse to start without a usable signing secret. This runs before the database is
		// touched so a misconfigured deployment fails immediately and clearly.
		if err := auth.LoadSecretFromEnv(); err != nil {
			log.Fatalf("Cannot start the server: %v\nSet %s to a random value of at least %d bytes, for example: openssl rand -base64 48",
				err, auth.SecretEnvVar, auth.MinSecretBytes)
		}

		cfg := config.Load()
		db.InitDB(cfg.DatabaseURL)

		r := gin.Default()

		// The React frontend is served separately and proxies /api here.
		api := r.Group("/api")
		handlers.RegisterAPIRoutes(api)

		fmt.Printf("Starting Privinux server on %s...\n", cfg.ListenAddr)
		log.Fatal(r.Run(cfg.ListenAddr))
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
