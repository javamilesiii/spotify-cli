package cmd

import (
	"fmt"

	"github.com/javamilesiii/spotify-cli/internal/spotify"
	"github.com/spf13/cobra"
)

var playlistCmd = &cobra.Command{Use: "playlist"}
var playlistListCmd = &cobra.Command{Use: "list", Run: func(cmd *cobra.Command, args []string) {
	var client = spotify.NewClient()
	spotify.GetPlaylists(client)
}}
var playlistViewCmd = &cobra.Command{Use: "view", Run: func(cmd *cobra.Command, args []string) {
	if len(args) < 1 {
		fmt.Println("Please provide a playlist name")
		return
	}
	var client = spotify.NewClient()
	spotify.GetPlaylistTracks(client, args[0])
}}
var playlistAddCmd = &cobra.Command{Use: "add", Run: func(cmd *cobra.Command, args []string) {
	if len(args) < 2 {
		fmt.Println("Please provide a playlist name and a track name")
		return
	}
	var client = spotify.NewClient()
	spotify.AddPlaylistTrack(client, args[0], args[1])
}}
var playlistRemoveCmd = &cobra.Command{Use: "remove", Run: func(cmd *cobra.Command, args []string) {
	if len(args) < 2 {
		fmt.Println("Please provide a playlist name and a track name")
		return
	}
	var client = spotify.NewClient()
	spotify.RemovePlaylistTrack(client, args[0], args[1])
}}

func init() {
	rootCmd.AddCommand(playlistCmd)
	playlistCmd.AddCommand(playlistListCmd)
	playlistCmd.AddCommand(playlistViewCmd)
	playlistCmd.AddCommand(playlistAddCmd)
	playlistCmd.AddCommand(playlistRemoveCmd)
}
