package models

import "time"

// Scoreboard represents a leaderboard/category for tracking scores
// Examples: leagues, tournaments, game tracks (drag, accuracy, speed)
type Scoreboard struct {
	ID          int64     `json:"id"`
	GameID      int64     `json:"game_id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateScoreboardRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type UpdateScoreboardRequest struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

// Score represents a player's score on a specific scoreboard
type Score struct {
	ID           int64     `json:"id"`
	ScoreboardID int64     `json:"scoreboard_id"`
	PlayerID     int64     `json:"player_id"`
	PlayerName   string    `json:"player_name,omitempty"` // Joined field
	Score        int64     `json:"score"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateScoreRequest struct {
	PlayerID int64 `json:"player_id"`
	Score    int64 `json:"score"`
}

type UpdateScoreRequest struct {
	Score int64 `json:"score"`
}

// ScoreResponse includes player details for leaderboard display
type ScoreResponse struct {
	ID         int64     `json:"id"`
	PlayerID   int64     `json:"player_id"`
	PlayerName string    `json:"player_name"`
	Score      int64     `json:"score"`
	UpdatedAt  time.Time `json:"updated_at"`
}
