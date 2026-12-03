// Package cli holds the privinux command tree: serve and the admin commands.
package cli

import (
	"log"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "privinux",
	Short: "Privinux - Linux-native IAM and PAM",
	Long:  "Privinux is a modern IAM and PAM platform for Linux environments.",
}

// Main runs the command named on the command line and exits with status 1 if it fails.
func Main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
