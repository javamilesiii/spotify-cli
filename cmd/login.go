package cmd

import (
	"github.com/javamilesiii/spotify-cli/internal/auth"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{Use: "login", Short: "Authenticate with Spotify", Run: func(cmd *cobra.Command, args []string) { auth.Login() }}

func init() {
	rootCmd.AddCommand(loginCmd)
}
