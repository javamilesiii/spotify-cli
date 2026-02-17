package auth

import (
	"encoding/json"
	"fmt"
	"os"

	"golang.org/x/oauth2"
)

func SaveToken(token *oauth2.Token) {
	var data, err = json.MarshalIndent(token, "", "  ")
	if err != nil {
		fmt.Println(err)
		return
	}
	var err2 = os.WriteFile(".spotify-token.json", data, 0600)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
}

func LoadToken() (*oauth2.Token, error) {
	var data, err = os.ReadFile(".spotify-token.json")
	if err != nil {
		fmt.Println(err)
		return &oauth2.Token{}, err
	}
	var token = &oauth2.Token{}
	var err2 = json.Unmarshal(data, &token)
	return token, err2
}
