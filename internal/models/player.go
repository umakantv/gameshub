package models

import "time"

type Player struct {
	ID        int64     `json:"id"`
	GameID    int64     `json:"game_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	LastSeen  time.Time `json:"last_seen"`
}

type CreatePlayerRequest struct {
	Username string `json:"username"`
}

type UpdatePlayerRequest struct {
	Username string `json:"username,omitempty"`
}
