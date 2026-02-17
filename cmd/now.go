package cmd

import (
	"github.com/javamilesiii/spotify-cli/internal/spotify"
	"github.com/spf13/cobra"
)

var nowCmd = &cobra.Command{Use: "now", Short: "Show currently playing track", Run: func(cmd *cobra.Command, args []string) {
	var client = spotify.NewClient()
	spotify.GetNowPlaying(client)
}}

func init() {
	rootCmd.AddCommand(nowCmd)
}
