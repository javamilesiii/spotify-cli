package cmd

import (
	"github.com/javamilesiii/spotify-cli/internal/spotify"
	"github.com/spf13/cobra"
)

var topCmd = &cobra.Command{Use: "top", Short: "Show your top tracks or artists"}
var topTracksCmd = &cobra.Command{Use: "tracks", Short: "Show your top 5 tracks", Run: func(cmd *cobra.Command, args []string) {
	var client = spotify.NewClient()
	spotify.GetTopTracks(client)
}}
var topArtistsCmd = &cobra.Command{Use: "artists", Short: "Show your top 5 artists", Run: func(cmd *cobra.Command, args []string) {
	var client = spotify.NewClient()
	spotify.GetTopArtists(client)
}}

func init() {
	rootCmd.AddCommand(topCmd)
	topCmd.AddCommand(topTracksCmd)
	topCmd.AddCommand(topArtistsCmd)
}
