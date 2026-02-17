package spotify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/javamilesiii/spotify-cli/internal/auth"
)

type Artist struct {
	Name string `json:"name"`
}
type Track struct {
	Name    string   `json:"name"`
	Artists []Artist `json:"artists"`
	URI     string   `json:"uri"`
}
type NowPlayingResponse struct {
	Item Track `json:"item"`
}
type TopTracksResponse struct {
	Items []Track `json:"items"`
}
type TopArtistsResponse struct {
	Items []Artist `json:"items"`
}
type PlayList struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}
type PlaylistsResponse struct {
	Items []PlayList `json:"items"`
}
type PlaylistTrackItem struct {
	Track Track `json:"item"`
}
type PlaylistTrackResponse struct {
	Items []PlaylistTrackItem `json:"items"`
}
type SearchTracksResult struct {
	Items []Track `json:"items"`
}
type SearchResponse struct {
	Tracks SearchTracksResult `json:"tracks"`
}

func NewClient() *http.Client {
	var token, err = auth.LoadToken()
	if err != nil {
		fmt.Println(err)
		return &http.Client{}
	}
	var config = auth.GetConfig()
	if config == nil {
		fmt.Println("Unable to load Config")
		return nil
	}
	return config.Client(context.Background(), token)
}

func GetNowPlaying(client *http.Client) {
	var response, err = client.Get("https://api.spotify.com/v1/me/player/currently-playing")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNoContent {
		fmt.Println("Nothing playing right now")
		return
	}
	var body, err2 = io.ReadAll(response.Body)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	var variable = &NowPlayingResponse{}
	var err3 = json.Unmarshal(body, &variable)
	if err3 != nil {
		fmt.Println(err3)
		return
	}
	fmt.Println("Track: ", variable.Item.Name)
	fmt.Println("Artists: {")
	for _, artist := range variable.Item.Artists {
		fmt.Println(" ", artist.Name)
	}
	fmt.Println("}")
}

func GetTopTracks(client *http.Client) {
	var response, err = client.Get("https://api.spotify.com/v1/me/top/tracks?limit=5&time_range=short_term")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	var body, err2 = io.ReadAll(response.Body)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	var variable = &TopTracksResponse{}
	var err3 = json.Unmarshal(body, &variable)
	if err3 != nil {
		fmt.Println(err3)
		return
	}
	for _, track := range variable.Items {
		fmt.Println("{")
		fmt.Println(" Track:", track.Name+",")
		fmt.Println(" Artists: {")
		for _, artist := range track.Artists {
			fmt.Println(" ", artist.Name+",")
		}
		fmt.Println(" },")
		fmt.Println("},")
	}
}

func GetTopArtists(client *http.Client) {
	var response, err = client.Get("https://api.spotify.com/v1/me/top/artists?limit=5&time_range=short_term")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	var body, err2 = io.ReadAll(response.Body)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	var variable = &TopArtistsResponse{}
	var err3 = json.Unmarshal(body, &variable)
	if err3 != nil {
		fmt.Println(err3)
		return
	}
	for _, artist := range variable.Items {
		fmt.Println("{")
		fmt.Println(" Artist:", artist.Name+",")
		fmt.Println("}")
	}
}

func Play(client *http.Client) {
	var request, err = http.NewRequest("PUT", "https://api.spotify.com/v1/me/player/play", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	var response, err2 = client.Do(request)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	if response.StatusCode != http.StatusOK {
		fmt.Println(response.StatusCode)
		return
	}
	fmt.Println("Success")
}

func Pause(client *http.Client) {
	var request, err = http.NewRequest("PUT", "https://api.spotify.com/v1/me/player/pause", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	var response, err2 = client.Do(request)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	if response.StatusCode != http.StatusOK {
		fmt.Println(response.StatusCode)
		return
	}
	fmt.Println("Success")
}

func Skip(client *http.Client) {
	var request, err = http.NewRequest("POST", "https://api.spotify.com/v1/me/player/next", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	var response, err2 = client.Do(request)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	if response.StatusCode != http.StatusOK {
		fmt.Println(response.StatusCode)
		return
	}
	fmt.Println("Success")
}

func Previous(client *http.Client) {
	var request, err = http.NewRequest("POST", "https://api.spotify.com/v1/me/player/previous", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	var response, err2 = client.Do(request)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	if response.StatusCode != http.StatusOK {
		fmt.Println(response.StatusCode)
		return
	}
	fmt.Println("Success")
}

func GetPlaylists(client *http.Client) {
	var response, err = client.Get("https://api.spotify.com/v1/me/playlists?limit=10")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	var body, err2 = io.ReadAll(response.Body)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	var variable = &PlaylistsResponse{}
	var err3 = json.Unmarshal(body, &variable)
	if err3 != nil {
		fmt.Println(err3)
		return
	}
	for _, playlist := range variable.Items {
		fmt.Println("{")
		fmt.Println(" Playlist:", playlist.Name+",")
		fmt.Println("}")
	}
}

func GetPlaylistTracks(client *http.Client, name string) {
	var response, err = client.Get("https://api.spotify.com/v1/me/playlists")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	var body, err2 = io.ReadAll(response.Body)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	var variable = &PlaylistsResponse{}
	var err3 = json.Unmarshal(body, &variable)
	if err3 != nil {
		fmt.Println(err3)
		return
	}
	var playlistId = ""
	for _, playlist := range variable.Items {
		if playlist.Name == name {
			playlistId = playlist.ID
			break
		}
	}
	if playlistId == "" {
		fmt.Println("Playlist not found")
		return
	}
	var response2, err4 = client.Get("https://api.spotify.com/v1/playlists/" + playlistId + "/items?limit=20")
	if err4 != nil {
		fmt.Println(err4)
		return
	}
	defer response2.Body.Close()
	var body2, err5 = io.ReadAll(response2.Body)
	if err5 != nil {
		fmt.Println(err5)
		return
	}
	var variable2 = &PlaylistTrackResponse{}
	var err6 = json.Unmarshal(body2, &variable2)
	if err6 != nil {
		fmt.Println(err6)
		return
	}
	for _, track := range variable2.Items {
		fmt.Println("{")
		fmt.Println(" Track:", track.Track.Name+",")
		fmt.Println(" Artists: {")
		for _, artist := range track.Track.Artists {
			fmt.Println(" ", artist.Name+",")
		}
		fmt.Println(" },")
		fmt.Println("},")
	}
}

func AddPlaylistTrack(client *http.Client, name string, rawQuery string) {
	var response, err = client.Get("https://api.spotify.com/v1/me/playlists")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	var body, err2 = io.ReadAll(response.Body)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	var variable = &PlaylistsResponse{}
	var err3 = json.Unmarshal(body, &variable)
	if err3 != nil {
		fmt.Println(err3)
		return
	}
	var playlistId = ""
	for _, playlist := range variable.Items {
		if playlist.Name == name {
			playlistId = playlist.ID
			break
		}
	}
	if playlistId == "" {
		fmt.Println("Playlist not found")
		return
	}
	var query = url.QueryEscape(rawQuery)
	var response2, err4 = client.Get("https://api.spotify.com/v1/search?q=" + query + "&type=track&limit=1")
	if err4 != nil {
		fmt.Println(err4)
		return
	}
	defer response2.Body.Close()
	var body2, err5 = io.ReadAll(response2.Body)
	if err5 != nil {
		fmt.Println(err5)
		return
	}
	var variable2 = &SearchResponse{}
	var err6 = json.Unmarshal(body2, &variable2)
	if err6 != nil {
		fmt.Println(err6)
		return
	}
	if len(variable2.Tracks.Items) == 0 {
		fmt.Println("Track not found")
		return
	}
	var trackUri = variable2.Tracks.Items[0].URI
	var uriMap = map[string]interface{}{
		"uris": []string{trackUri},
	}
	var data, error1 = json.Marshal(uriMap)
	if error1 != nil {
		fmt.Println(error1)
		return
	}
	var body3 = bytes.NewBuffer(data)
	var request, err7 = http.NewRequest("POST", "https://api.spotify.com/v1/playlists/"+playlistId+"/items", body3)
	if err7 != nil {
		fmt.Println(err7)
		return
	}
	request.Header.Set("Content-Type", "application/json")
	var response3, err8 = client.Do(request)
	if err8 != nil {
		fmt.Println(err8)
		return
	}
	if response3.StatusCode != http.StatusCreated {
		fmt.Println(response3.StatusCode)
		return
	}
	fmt.Println("Success")
}

func RemovePlaylistTrack(client *http.Client, name string, rawQuery string) {
	var response, err = client.Get("https://api.spotify.com/v1/me/playlists")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer response.Body.Close()
	var body, err2 = io.ReadAll(response.Body)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	var variable = &PlaylistsResponse{}
	var err3 = json.Unmarshal(body, &variable)
	if err3 != nil {
		fmt.Println(err3)
		return
	}
	var playlistId = ""
	for _, playlist := range variable.Items {
		if playlist.Name == name {
			playlistId = playlist.ID
			break
		}
	}
	if playlistId == "" {
		fmt.Println("Playlist not found")
		return
	}
	var query = url.QueryEscape(rawQuery)
	var response2, err4 = client.Get("https://api.spotify.com/v1/search?q=" + query + "&type=track&limit=1")
	if err4 != nil {
		fmt.Println(err4)
		return
	}
	defer response2.Body.Close()
	var body2, err5 = io.ReadAll(response2.Body)
	if err5 != nil {
		fmt.Println(err5)
		return
	}
	var variable2 = &SearchResponse{}
	var err6 = json.Unmarshal(body2, &variable2)
	if err6 != nil {
		fmt.Println(err6)
		return
	}
	if len(variable2.Tracks.Items) == 0 {
		fmt.Println("Track not found")
		return
	}
	var trackUri = variable2.Tracks.Items[0].URI
	var uriMap = map[string]interface{}{
		"items": []map[string]string{{
			"uri": trackUri,
		}},
	}
	var data, error1 = json.Marshal(uriMap)
	if error1 != nil {
		fmt.Println(error1)
		return
	}
	var body3 = bytes.NewBuffer(data)
	var request, err7 = http.NewRequest("DELETE", "https://api.spotify.com/v1/playlists/"+playlistId+"/items", body3)
	if err7 != nil {
		fmt.Println(err7)
		return
	}
	request.Header.Set("Content-Type", "application/json")
	var response3, err8 = client.Do(request)
	if err8 != nil {
		fmt.Println(err8)
		return
	}
	if response3.StatusCode != http.StatusOK {
		fmt.Println(response3.StatusCode)
		return
	}
	fmt.Println("Success")
}
