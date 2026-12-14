package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Game struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	Released        string  `json:"released"`
	BackgroundImage string  `json:"background_image"`
	Rating          float64 `json:"rating"`
}

type GamesResponse struct {
	Count   int    `json:"count"`
	Results []Game `json:"results"`
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

func GetGames() (*GamesResponse, error) {
	url := fmt.Sprintf("https://api.rawg.io/api/games?key=%s&page_size=20", apiKey)

	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("API injoignable : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("l'API a répondu avec le code %d", resp.StatusCode)
	}

	var data GamesResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("réponse illisible : %w", err)
	}
	return &data, nil
}
