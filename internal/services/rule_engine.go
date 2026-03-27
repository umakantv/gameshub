package services

import (
	"fmt"

	"github.com/umakantv/rule-engine"
	"gameshub/internal/database"
	"gameshub/internal/models"
)

// RuleEngineService handles rule evaluation for achievements and level unlocks
type RuleEngineService struct {
	db *database.DB
}

// NewRuleEngineService creates a new rule engine service
func NewRuleEngineService(db *database.DB) *RuleEngineService {
	return &RuleEngineService{db: db}
}

// EvaluateAchievement checks if a player meets the criteria for an achievement
func (s *RuleEngineService) EvaluateAchievement(playerID int64, achievement *models.Achievement) (*models.RuleEvaluationResult, error) {
	// Get player stats
	stats, err := s.db.GetPlayerStats(playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get player stats: %w", err)
	}

	// Convert stats to map for rule engine
	attributes := statsToMap(stats)

	// Parse and evaluate the rule
	r, err := rule.ParseRule(achievement.Rule)
	if err != nil {
		return nil, fmt.Errorf("failed to parse achievement rule: %w", err)
	}

	result, err := r.EvaluateWithFailure(attributes)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate achievement rule: %w", err)
	}

	return &models.RuleEvaluationResult{
		RuleID:          fmt.Sprintf("achievement_%d", achievement.ID),
		Name:            achievement.Name,
		Passed:          result.Result,
		FailedCondition: result.FailedCondition,
		FailurePosition: result.FailurePosition,
	}, nil
}

// EvaluateLevelUnlock checks if a player meets the criteria to unlock a level
func (s *RuleEngineService) EvaluateLevelUnlock(playerID int64, levelUnlock *models.LevelUnlock) (*models.RuleEvaluationResult, error) {
	// Get player stats
	stats, err := s.db.GetPlayerStats(playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get player stats: %w", err)
	}

	// Convert stats to map for rule engine
	attributes := statsToMap(stats)

	// Parse and evaluate the rule
	r, err := rule.ParseRule(levelUnlock.Rule)
	if err != nil {
		return nil, fmt.Errorf("failed to parse level unlock rule: %w", err)
	}

	result, err := r.EvaluateWithFailure(attributes)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate level unlock rule: %w", err)
	}

	return &models.RuleEvaluationResult{
		RuleID:          fmt.Sprintf("level_%d", levelUnlock.LevelNumber),
		Name:            levelUnlock.LevelName,
		Passed:          result.Result,
		FailedCondition: result.FailedCondition,
		FailurePosition: result.FailurePosition,
	}, nil
}

// CheckAchievements evaluates all unearned achievements for a player
func (s *RuleEngineService) CheckAchievements(playerID int64) (*models.AchievementCheckResult, error) {
	// Get all achievements not yet earned by player
	achievements, err := s.db.GetAchievementsNotEarnedByPlayer(playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get unearned achievements: %w", err)
	}

	var newAchievements []models.PlayerAchievement

	// Evaluate each achievement
	for _, achievement := range achievements {
		result, err := s.EvaluateAchievement(playerID, achievement)
		if err != nil {
			continue // Skip achievements with invalid rules
		}

		if result.Passed {
			// Award the achievement
			pa, err := s.db.AwardAchievement(playerID, achievement.ID)
			if err != nil {
				continue // Skip if already awarded or error
			}
			if pa != nil {
				newAchievements = append(newAchievements, *pa)
			}
		}
	}

	// Get all achievements (earned + newly earned)
	allAchievements, err := s.db.GetPlayerAchievements(playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get player achievements: %w", err)
	}

	// Calculate total points
	totalPoints := 0
	for _, pa := range allAchievements {
		totalPoints += pa.Points
	}

	// Convert to slice of models.PlayerAchievement
	allAchievementsConverted := make([]models.PlayerAchievement, len(allAchievements))
	for i, pa := range allAchievements {
		allAchievementsConverted[i] = *pa
	}

	return &models.AchievementCheckResult{
		NewAchievements: newAchievements,
		AllAchievements: allAchievementsConverted,
		TotalPoints:     totalPoints,
	}, nil
}

// CheckLevelUnlocks evaluates all locked levels for a player
func (s *RuleEngineService) CheckLevelUnlocks(playerID int64) (*models.LevelUnlockCheckResult, error) {
	// Get all levels not yet unlocked by player
	levelUnlocks, err := s.db.GetLevelUnlocksNotUnlockedByPlayer(playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get locked levels: %w", err)
	}

	var newlyUnlocked []models.PlayerLevelUnlock
	var nextLocked *models.LevelUnlock

	// Evaluate each level unlock
	for _, levelUnlock := range levelUnlocks {
		result, err := s.EvaluateLevelUnlock(playerID, levelUnlock)
		if err != nil {
			// Set as next locked if we haven't found one yet
			if nextLocked == nil {
				nextLocked = levelUnlock
			}
			continue
		}

		if result.Passed {
			// Unlock the level
			plu, err := s.db.UnlockLevel(playerID, levelUnlock.LevelNumber)
			if err != nil {
				// Set as next locked if unlock failed
				if nextLocked == nil {
					nextLocked = levelUnlock
				}
				continue
			}
			if plu != nil {
				newlyUnlocked = append(newlyUnlocked, *plu)
			}
		} else {
			// Set as next locked if we haven't found one yet
			if nextLocked == nil {
				nextLocked = levelUnlock
			}
		}
	}

	// Get all unlocked levels
	allUnlocked, err := s.db.GetPlayerLevelUnlocks(playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get player level unlocks: %w", err)
	}

	// Convert to slice of models.PlayerLevelUnlock
	allUnlockedConverted := make([]models.PlayerLevelUnlock, len(allUnlocked))
	for i, plu := range allUnlocked {
		allUnlockedConverted[i] = *plu
	}

	return &models.LevelUnlockCheckResult{
		NewlyUnlocked: newlyUnlocked,
		AllUnlocked:   allUnlockedConverted,
		NextLocked:    nextLocked,
	}, nil
}

// EvaluateCustomRule evaluates a custom rule string against player stats
func (s *RuleEngineService) EvaluateCustomRule(playerID int64, ruleStr string) (bool, string, int, error) {
	// Get player stats
	stats, err := s.db.GetPlayerStats(playerID)
	if err != nil {
		return false, "", -1, fmt.Errorf("failed to get player stats: %w", err)
	}

	// Convert stats to map for rule engine
	attributes := statsToMap(stats)

	// Parse and evaluate the rule
	r, err := rule.ParseRule(ruleStr)
	if err != nil {
		return false, "", -1, fmt.Errorf("failed to parse rule: %w", err)
	}

	result, err := r.EvaluateWithFailure(attributes)
	if err != nil {
		return false, "", -1, fmt.Errorf("failed to evaluate rule: %w", err)
	}

	return result.Result, result.FailedCondition, result.FailurePosition, nil
}

// statsToMap converts PlayerStats to a map for the rule engine
func statsToMap(stats *models.PlayerStats) map[string]interface{} {
	return map[string]interface{}{
		"player_id":           stats.PlayerID,
		"username":            stats.Username,
		"coins_collected":     stats.CoinsCollected,
		"time_to_solve":       stats.TimeToSolve,
		"moves_made":          stats.MovesMade,
		"hints_used":          stats.HintsUsed,
		"total_score":         stats.TotalScore,
		"levels_completed":    stats.LevelsCompleted,
		"perfect_solves":      stats.PerfectSolves,
		"fast_solves":         stats.FastSolves,
		"consecutive_wins":    stats.ConsecutiveWins,
		"total_play_time":     stats.TotalPlayTime,
		"achievements_earned": stats.AchievementsEarned,
	}
}

// ValidateRule validates a rule string syntax
func (s *RuleEngineService) ValidateRule(ruleStr string) error {
	r, err := rule.ParseRule(ruleStr)
	if err != nil {
		return err
	}
	return r.Validate()
}

// GetExampleAchievements returns example achievement definitions for a puzzle game
func GetExampleAchievements() []models.CreateAchievementRequest {
	return []models.CreateAchievementRequest{
		{
			Name:        "Coin Collector",
			Description: "Collect 100 coins in a single level",
			Icon:        "coin_collector.png",
			Rule:        "coins_collected >= 100",
			Points:      10,
		},
		{
			Name:        "Speed Demon",
			Description: "Complete a level in under 60 seconds",
			Icon:        "speed_demon.png",
			Rule:        "time_to_solve <= 60",
			Points:      20,
		},
		{
			Name:        "Perfect Solve",
			Description: "Complete a level without using hints",
			Icon:        "perfect_solve.png",
			Rule:        "hints_used == 0 AND levels_completed >= 1",
			Points:      30,
		},
		{
			Name:        "Master Strategist",
			Description: "Complete 10 levels with perfect solves",
			Icon:        "master_strategist.png",
			Rule:        "perfect_solves >= 10",
			Points:      50,
		},
		{
			Name:        "Dedicated Player",
			Description: "Play for over 60 minutes total",
			Icon:        "dedicated.png",
			Rule:        "total_play_time >= 60",
			Points:      15,
		},
		{
			Name:        "High Scorer",
			Description: "Achieve a total score of 10,000 or more",
			Icon:        "high_scorer.png",
			Rule:        "total_score >= 10000",
			Points:      40,
		},
		{
			Name:        "Winning Streak",
			Description: "Achieve 5 consecutive wins",
			Icon:        "streak.png",
			Rule:        "consecutive_wins >= 5",
			Points:      25,
		},
		{
			Name:        "Efficiency Expert",
			Description: "Complete a level in under 30 seconds with no hints",
			Icon:        "efficiency.png",
			Rule:        "time_to_solve <= 30 AND hints_used == 0",
			Points:      35,
		},
	}
}

// GetExampleLevelUnlocks returns example level unlock definitions for a puzzle game
func GetExampleLevelUnlocks() []models.CreateLevelUnlockRequest {
	return []models.CreateLevelUnlockRequest{
		{
			LevelNumber: 2,
			LevelName:   "The Dungeon",
			Rule:        "coins_collected >= 50 AND time_to_solve <= 120",
			Description: "Collect 50 coins and solve within 2 minutes to unlock",
		},
		{
			LevelNumber: 3,
			LevelName:   "Crystal Caverns",
			Rule:        "levels_completed >= 2 AND total_score >= 500",
			Description: "Complete 2 levels and score 500+ points to unlock",
		},
		{
			LevelNumber: 4,
			LevelName:   "Lava Pits",
			Rule:        "perfect_solves >= 3 AND hints_used <= 5",
			Description: "Complete 3 perfect solves (no hints) and use less than 5 hints total",
		},
		{
			LevelNumber: 5,
			LevelName:   "Sky Temple",
			Rule:        "total_score >= 2000 OR fast_solves >= 5",
			Description: "Score 2000+ points OR complete 5 fast solves (under 60s) to unlock",
		},
		{
			LevelNumber: 6,
			LevelName:   "Void Realm",
			Rule:        "levels_completed >= 5 AND coins_collected >= 300 AND perfect_solves >= 2",
			Description: "Complete 5 levels, collect 300 coins, and achieve 2 perfect solves",
		},
		{
			LevelNumber: 7,
			LevelName:   "Final Challenge",
			Rule:        "achievements_earned >= 5 AND total_score >= 5000 AND consecutive_wins >= 3",
			Description: "Earn 5 achievements, score 5000+ points, and achieve 3 consecutive wins",
		},
	}
}
