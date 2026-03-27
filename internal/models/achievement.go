package models

import "time"

// Achievement represents a game achievement that players can earn
type Achievement struct {
	ID          int64     `json:"id"`
	GameID      int64     `json:"game_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Icon        string    `json:"icon,omitempty"`
	Rule        string    `json:"rule"` // Rule expression for earning this achievement
	Points      int       `json:"points"`
	CreatedAt   time.Time `json:"created_at"`
}

// LevelUnlock represents conditions to unlock a new level
type LevelUnlock struct {
	ID          int64     `json:"id"`
	GameID      int64     `json:"game_id"`
	LevelNumber int       `json:"level_number"`
	LevelName   string    `json:"level_name"`
	Rule        string    `json:"rule"` // Rule expression to unlock this level
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// PlayerAchievement tracks which achievements a player has earned
type PlayerAchievement struct {
	ID            int64     `json:"id"`
	PlayerID      int64     `json:"player_id"`
	AchievementID int64     `json:"achievement_id"`
	EarnedAt      time.Time `json:"earned_at"`
	// Joined fields
	AchievementName string `json:"achievement_name,omitempty"`
	Points          int    `json:"points,omitempty"`
}

// PlayerLevelUnlock tracks which levels a player has unlocked
type PlayerLevelUnlock struct {
	ID          int64     `json:"id"`
	PlayerID    int64     `json:"player_id"`
	LevelNumber int       `json:"level_number"`
	UnlockedAt  time.Time `json:"unlocked_at"`
	// Joined fields
	LevelName string `json:"level_name,omitempty"`
}

// PlayerStats aggregates all player metrics for rule evaluation
type PlayerStats struct {
	// Basic player info
	PlayerID int64  `json:"player_id"`
	Username string `json:"username"`

	// Scoreboard-based stats (populated dynamically)
	CoinsCollected int64 `json:"coins_collected"`
	TimeToSolve    int64 `json:"time_to_solve"` // in seconds
	MovesMade      int64 `json:"moves_made"`
	HintsUsed      int64 `json:"hints_used"`

	// Aggregated stats
	TotalScore       int64 `json:"total_score"`
	LevelsCompleted  int   `json:"levels_completed"`
	PerfectSolves    int   `json:"perfect_solves"`    // solved without hints
	FastSolves       int   `json:"fast_solves"`       // solved under time threshold
	ConsecutiveWins  int   `json:"consecutive_wins"`
	TotalPlayTime    int64 `json:"total_play_time"`   // in minutes
	AchievementsEarned int `json:"achievements_earned"`
}

// CreateAchievementRequest for creating new achievements
type CreateAchievementRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon,omitempty"`
	Rule        string `json:"rule"`
	Points      int    `json:"points"`
}

// CreateLevelUnlockRequest for creating level unlock conditions
type CreateLevelUnlockRequest struct {
	LevelNumber int    `json:"level_number"`
	LevelName   string `json:"level_name"`
	Rule        string `json:"rule"`
	Description string `json:"description"`
}

// AchievementCheckResult represents the result of checking achievements
type AchievementCheckResult struct {
	NewAchievements []PlayerAchievement `json:"new_achievements"`
	AllAchievements []PlayerAchievement `json:"all_achievements"`
	TotalPoints     int                 `json:"total_points"`
}

// LevelUnlockCheckResult represents the result of checking level unlocks
type LevelUnlockCheckResult struct {
	NewlyUnlocked []PlayerLevelUnlock `json:"newly_unlocked"`
	AllUnlocked   []PlayerLevelUnlock `json:"all_unlocked"`
	NextLocked    *LevelUnlock        `json:"next_locked,omitempty"`
}

// RuleEvaluationResult represents a single rule evaluation
type RuleEvaluationResult struct {
	RuleID      string `json:"rule_id"`
	Name        string `json:"name"`
	Passed      bool   `json:"passed"`
	FailedCondition string `json:"failed_condition,omitempty"`
	FailurePosition int    `json:"failure_position,omitempty"`
}
