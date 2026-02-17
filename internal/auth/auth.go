package auth

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

func Login() {
	var config = GetConfig()
	if config == nil {
		fmt.Println("Unable to load config")
		return
	}
	var result = config.AuthCodeURL("state")
	fmt.Printf("\nOpen this URL in your browser: %s \n", result)

	var codeChan = make(chan string)
	http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		var code = r.URL.Query().Get("code")
		fmt.Fprintf(w, "Success")
		codeChan <- code
	})
	go http.ListenAndServe(":8888", nil)
	var code = <-codeChan

	var token, err2 = config.Exchange(context.Background(), code)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	SaveToken(token)
}

func GetConfig() *oauth2.Config {
	var err = godotenv.Load()
	if err != nil {
		fmt.Println(err)
		return nil
	}
	var clientId = os.Getenv("SPOTIFY_CLIENT_ID")
	var clientSecret = os.Getenv("SPOTIFY_CLIENT_SECRET")
	var clientRedirectUri = os.Getenv("SPOTIFY_CLIENT_REDIRECT_URI")
	var config = &oauth2.Config{
		ClientID:     clientId,
		ClientSecret: clientSecret,
		RedirectURL:  clientRedirectUri,
		Scopes: []string{
			"user-read-currently-playing",
			"user-read-playback-state",
			"user-modify-playback-state",
			"user-top-read",
			"playlist-read-private",
			"playlist-modify-public",
			"playlist-modify-private",
		},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.spotify.com/authorize",
			TokenURL: "https://accounts.spotify.com/api/token",
		},
	}
	return config
}
