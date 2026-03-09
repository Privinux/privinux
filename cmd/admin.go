package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/privinux/privinux/pkg/db"
)

var adminCmd = &cobra.Command{
	Use:   "admin",
	Short: "Admin commands",
}

var createUserCmd = &cobra.Command{
	Use:   "create-user [username] [email] [password]",
	Short: "Create a new user",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		dsn := "host=localhost user=privinux password=password dbname=privinux port=5432 sslmode=disable"
		db.InitDB(dsn)

		// Create user logic here
		fmt.Println("User created:", args[0])
	},
}

func init() {
	adminCmd.AddCommand(createUserCmd)
	rootCmd.AddCommand(adminCmd)
}
