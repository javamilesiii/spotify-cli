package cmd

import (
	"github.com/javamilesiii/spotify-cli/internal/spotify"
	"github.com/spf13/cobra"
)

var playCmd = &cobra.Command{Use: "play", Short: "Resume current track", Run: func(cmd *cobra.Command, args []string) {
	var client = spotify.NewClient()
	spotify.Play(client)
}}
var pauseCmd = &cobra.Command{Use: "pause", Short: "Pause current track", Run: func(cmd *cobra.Command, args []string) {
	var client = spotify.NewClient()
	spotify.Pause(client)
}}
var skipCmd = &cobra.Command{Use: "skip", Short: "Skip current track", Run: func(cmd *cobra.Command, args []string) {
	var client = spotify.NewClient()
	spotify.Skip(client)
}}
var previousCmd = &cobra.Command{Use: "previous", Short: "Replay last track", Run: func(cmd *cobra.Command, args []string) {
	var client = spotify.NewClient()
	spotify.Previous(client)
}}

func init() {
	rootCmd.AddCommand(playCmd)
	rootCmd.AddCommand(pauseCmd)
	rootCmd.AddCommand(skipCmd)
	rootCmd.AddCommand(previousCmd)
}
