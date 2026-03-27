package models

import "time"

type Game struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	APIKey     string    `json:"api_key"`
	APISecret  string    `json:"api_secret"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateGameRequest struct {
	Name string `json:"name"`
}

type GameResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	APIKey    string    `json:"api_key"`
	APISecret string    `json:"api_secret"`
	CreatedAt time.Time `json:"created_at"`
}
