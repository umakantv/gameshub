// Package tests contains integration tests for the achievement and level unlock system.
// This test replicates the scenario described in tests/test-achievements.md,
// using a Racing Game with scoreboards: lap_time, speed, accuracy, nitro_picks,
// total_score, levels_completed, perfect_runs.
//
// NOTE on data-to-rule mismatches fixed vs the .md script:
//   - Step 7 sets speed=150, but "Speed Racer" requires speed>=200 → NOT earned at step 7.
//     Level 2 ("The Track", speed>=100) IS unlocked.
//   - Step 8 sets lap_time=25 → "Speed Demon" earned. "Combo Master" needs accuracy>=90
//     which is not set yet → NOT earned at step 8.
//   - Step 9 sets accuracy=95 → "Precision Driver" earned AND "Combo Master" now qualifies.
//   - "Speed Racer" (speed>=200) is never earned because speed stays at 150.
//   - Level 3 ("The Circuit") needs levels_completed>=1 which is never set → never unlocked.
package tests

import (
	"testing"

	"gameshub/internal/database"
	"gameshub/internal/models"
	"gameshub/internal/services"
	"gameshub/internal/utils"
)

// setupRacingGame initialises an in-memory DB, creates the Racing Game, its player,
// all seven scoreboards, seven achievements, and four level-unlock conditions.
// It returns the db, rule-engine service, game, player, and a map of scoreboard name → ID.
func setupRacingGame(t *testing.T) (
	*database.DB,
	*services.RuleEngineService,
	*models.Game,
	*models.Player,
	map[string]int64,
) {
	t.Helper()

	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("failed to create in-memory DB: %v", err)
	}

	// --- Game ---
	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, err := db.CreateGame("Racing Game", apiKey, apiSecret)
	if err != nil {
		t.Fatalf("failed to create game: %v", err)
	}

	// --- Player ---
	player, err := db.CreatePlayer(game.ID, "speedy_gonzales")
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	// --- Scoreboards ---
	scoreboardDefs := []struct {
		name, description string
	}{
		{"lap_time", "Best lap time in seconds"},
		{"speed", "Maximum speed achieved (km/h)"},
		{"accuracy", "Corner accuracy percentage"},
		{"nitro_picks", "Nitro power-ups collected"},
		{"total_score", "Total game score"},
		{"levels_completed", "Number of levels completed"},
		{"perfect_runs", "Races completed without errors"},
	}

	sbIDs := make(map[string]int64)
	for _, def := range scoreboardDefs {
		sb, err := db.CreateScoreboard(game.ID, def.name, def.description)
		if err != nil {
			t.Fatalf("failed to create scoreboard %q: %v", def.name, err)
		}
		sbIDs[def.name] = sb.ID
	}

	// --- Achievements ---
	achievementDefs := []struct {
		name, description, rule string
		points                  int
	}{
		{"Speed Demon", "Complete a lap in under 30 seconds", "lap_time <= 30", 25},
		{"Speed Racer", "Achieve a speed over 200 km/h", "speed >= 200", 20},
		{"Precision Driver", "Achieve 90% or higher corner accuracy", "accuracy >= 90", 30},
		{"Nitro Hunter", "Collect 10 nitro power-ups", "nitro_picks >= 10", 15},
		{"High Scorer", "Reach 5000 total points", "total_score >= 5000", 40},
		{"Perfect Racer", "Complete 5 races without errors", "perfect_runs >= 5", 35},
		{"Combo Master", "Achieve both Speed Demon and Precision Driver", "lap_time <= 30 AND accuracy >= 90", 50},
	}

	for _, def := range achievementDefs {
		_, err := db.CreateAchievement(game.ID, def.name, def.description, "", def.rule, def.points)
		if err != nil {
			t.Fatalf("failed to create achievement %q: %v", def.name, err)
		}
	}

	// --- Level Unlocks ---
	levelDefs := []struct {
		number                  int
		name, rule, description string
	}{
		{2, "The Track", "speed >= 100", "Achieve 100 km/h speed to unlock"},
		{3, "The Circuit", "levels_completed >= 1 AND lap_time <= 60", "Complete 1 level and lap under 60s"},
		{4, "The Grand Prix", "speed >= 180 AND accuracy >= 80 AND nitro_picks >= 5", "Reach 180 km/h, 80% accuracy, 5 nitros"},
		{5, "Championship", "total_score >= 3000 AND perfect_runs >= 2", "Score 3000+ and 2 perfect runs"},
	}

	for _, def := range levelDefs {
		_, err := db.CreateLevelUnlock(game.ID, def.number, def.name, def.rule, def.description)
		if err != nil {
			t.Fatalf("failed to create level unlock %d: %v", def.number, err)
		}
	}

	svc := services.NewRuleEngineService(db)
	return db, svc, game, player, sbIDs
}

// setScore is a helper that creates or updates a score for a player on a scoreboard.
func setScore(t *testing.T, db *database.DB, sbID, playerID, score int64) {
	t.Helper()
	existing, err := db.GetScore(sbID, playerID)
	if err != nil {
		t.Fatalf("failed to get existing score: %v", err)
	}
	if existing == nil {
		_, err = db.CreateScore(sbID, playerID, score)
	} else {
		_, err = db.UpdateScore(sbID, playerID, score)
	}
	if err != nil {
		t.Fatalf("failed to set score: %v", err)
	}
}

// achievementNames extracts achievement names from a slice of PlayerAchievement.
func achievementNames(pas []models.PlayerAchievement) []string {
	names := make([]string, len(pas))
	for i, pa := range pas {
		names[i] = pa.AchievementName
	}
	return names
}

// containsAchievement returns true if the slice contains an achievement with the given name.
func containsAchievement(pas []models.PlayerAchievement, name string) bool {
	for _, pa := range pas {
		if pa.AchievementName == name {
			return true
		}
	}
	return false
}

// containsLevel returns true if the slice contains a PlayerLevelUnlock with the given level number.
func containsLevel(plus []models.PlayerLevelUnlock, levelNumber int) bool {
	for _, plu := range plus {
		if plu.LevelNumber == levelNumber {
			return true
		}
	}
	return false
}

// --------------------------------------------------------------------------
// Step 6: Initial state – no scores set
// --------------------------------------------------------------------------

func TestStep6_InitialState_NoAchievements(t *testing.T) {
	db, svc, _, player, _ := setupRacingGame(t)
	defer db.Close()

	result, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("CheckAchievements failed: %v", err)
	}

	if len(result.NewAchievements) != 0 {
		t.Errorf("expected 0 new achievements, got %d: %v", len(result.NewAchievements), achievementNames(result.NewAchievements))
	}
	if len(result.AllAchievements) != 0 {
		t.Errorf("expected 0 all achievements, got %d", len(result.AllAchievements))
	}
	if result.TotalPoints != 0 {
		t.Errorf("expected total_points=0, got %d", result.TotalPoints)
	}
}

func TestStep6_InitialState_NoLevelUnlocks(t *testing.T) {
	db, svc, _, player, _ := setupRacingGame(t)
	defer db.Close()

	result, err := svc.CheckLevelUnlocks(player.ID)
	if err != nil {
		t.Fatalf("CheckLevelUnlocks failed: %v", err)
	}

	if len(result.NewlyUnlocked) != 0 {
		t.Errorf("expected 0 newly unlocked levels, got %d", len(result.NewlyUnlocked))
	}
	if len(result.AllUnlocked) != 0 {
		t.Errorf("expected 0 all unlocked levels, got %d", len(result.AllUnlocked))
	}
}

// --------------------------------------------------------------------------
// Step 7: Set speed = 150 km/h
// Achievement: Speed Racer needs speed>=200, so it should NOT unlock (data mismatch in .md).
// Level 2 ("The Track") needs speed>=100, so it SHOULD unlock.
// Level 3 ("The Circuit") needs levels_completed>=1 AND lap_time<=60 → NOT met.
// --------------------------------------------------------------------------

func TestStep7_Speed150_NoAchievements(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)

	result, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("CheckAchievements failed: %v", err)
	}

	// Speed Racer requires speed >= 200, speed is only 150 → no new achievements
	if len(result.NewAchievements) != 0 {
		t.Errorf("expected 0 new achievements (speed=150 < 200), got %d: %v",
			len(result.NewAchievements), achievementNames(result.NewAchievements))
	}
	if result.TotalPoints != 0 {
		t.Errorf("expected total_points=0, got %d", result.TotalPoints)
	}
}

func TestStep7_Speed150_Level2Unlocked(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)

	result, err := svc.CheckLevelUnlocks(player.ID)
	if err != nil {
		t.Fatalf("CheckLevelUnlocks failed: %v", err)
	}

	// Level 2: speed >= 100 → should unlock
	if !containsLevel(result.NewlyUnlocked, 2) {
		t.Errorf("expected Level 2 ('The Track') to be newly unlocked, got: %v", result.NewlyUnlocked)
	}

	// Level 3: levels_completed >= 1 AND lap_time <= 60 → not met
	if containsLevel(result.NewlyUnlocked, 3) {
		t.Errorf("Level 3 should NOT be unlocked (levels_completed not set and lap_time not set)")
	}

	// Next locked should be Level 3
	if result.NextLocked == nil {
		t.Error("expected a next locked level, got nil")
	} else if result.NextLocked.LevelNumber != 3 {
		t.Errorf("expected next locked level to be 3, got %d", result.NextLocked.LevelNumber)
	}

	if len(result.AllUnlocked) != 1 {
		t.Errorf("expected 1 total unlocked level, got %d", len(result.AllUnlocked))
	}
}

// --------------------------------------------------------------------------
// Step 8: Set lap_time = 25 seconds
// Speed Demon (lap_time <= 30) → earned.
// Combo Master (lap_time <= 30 AND accuracy >= 90) → NOT yet (no accuracy score).
// --------------------------------------------------------------------------

func TestStep8_LapTime25_SpeedDemonEarned(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)

	result, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("CheckAchievements failed: %v", err)
	}

	// Speed Demon should be newly earned
	if !containsAchievement(result.NewAchievements, "Speed Demon") {
		t.Errorf("expected 'Speed Demon' in new achievements, got: %v", achievementNames(result.NewAchievements))
	}

	// Combo Master should NOT be earned yet (accuracy not set)
	if containsAchievement(result.NewAchievements, "Combo Master") {
		t.Error("'Combo Master' should NOT be earned yet (accuracy not set)")
	}

	// Total points: Speed Demon = 25
	if result.TotalPoints != 25 {
		t.Errorf("expected total_points=25, got %d", result.TotalPoints)
	}
}

// --------------------------------------------------------------------------
// Step 9: Set accuracy = 95%
// Precision Driver (accuracy >= 90) → earned.
// Combo Master (lap_time <= 30 AND accuracy >= 90) → NOW earned (lap_time=25, accuracy=95).
// Total: Speed Demon(25) + Precision Driver(30) + Combo Master(50) = 105
// --------------------------------------------------------------------------

func TestStep9_Accuracy95_PrecisionDriverAndComboMaster(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)

	// Earn Speed Demon first (step 8)
	_, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("step 8 CheckAchievements failed: %v", err)
	}

	// Step 9: set accuracy
	setScore(t, db, sbIDs["accuracy"], player.ID, 95)

	result, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("CheckAchievements failed: %v", err)
	}

	if !containsAchievement(result.NewAchievements, "Precision Driver") {
		t.Errorf("expected 'Precision Driver' in new achievements, got: %v", achievementNames(result.NewAchievements))
	}
	if !containsAchievement(result.NewAchievements, "Combo Master") {
		t.Errorf("expected 'Combo Master' in new achievements (lap_time=25, accuracy=95), got: %v", achievementNames(result.NewAchievements))
	}

	// Total: Speed Demon(25) + Precision Driver(30) + Combo Master(50) = 105
	if result.TotalPoints != 105 {
		t.Errorf("expected total_points=105, got %d", result.TotalPoints)
	}
}

// --------------------------------------------------------------------------
// Step 10: Set nitro_picks = 10
// Nitro Hunter (nitro_picks >= 10) → earned. Total = 105 + 15 = 120.
// Level 4 ("Grand Prix"): speed>=180 AND accuracy>=80 AND nitro_picks>=5
//   speed=150 < 180 → NOT unlocked.
// --------------------------------------------------------------------------

func TestStep10_NitroPicks10_NitroHunterEarned(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)
	setScore(t, db, sbIDs["accuracy"], player.ID, 95)

	// Steps 7-9: earn Speed Demon, Precision Driver, Combo Master
	svc.CheckLevelUnlocks(player.ID) // unlock level 2
	svc.CheckAchievements(player.ID)
	svc.CheckAchievements(player.ID)

	// Step 10: set nitro_picks
	setScore(t, db, sbIDs["nitro_picks"], player.ID, 10)

	result, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("CheckAchievements failed: %v", err)
	}

	if !containsAchievement(result.NewAchievements, "Nitro Hunter") {
		t.Errorf("expected 'Nitro Hunter' in new achievements, got: %v", achievementNames(result.NewAchievements))
	}

	// Total: 25 + 30 + 50 + 15 = 120
	if result.TotalPoints != 120 {
		t.Errorf("expected total_points=120, got %d", result.TotalPoints)
	}
}

func TestStep10_NitroPicks10_Level4NotUnlocked(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150) // speed=150, but need >=180 for level 4
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)
	setScore(t, db, sbIDs["accuracy"], player.ID, 95)
	setScore(t, db, sbIDs["nitro_picks"], player.ID, 10)

	svc.CheckLevelUnlocks(player.ID) // unlock level 2

	result, err := svc.CheckLevelUnlocks(player.ID)
	if err != nil {
		t.Fatalf("CheckLevelUnlocks failed: %v", err)
	}

	// Level 4: speed>=180 fails (speed=150) → should NOT unlock
	if containsLevel(result.NewlyUnlocked, 4) {
		t.Error("Level 4 should NOT be unlocked (speed=150 < 180)")
	}
}

// --------------------------------------------------------------------------
// Step 11: Set total_score = 6000
// High Scorer (total_score >= 5000) → earned. Total = 120 + 40 = 160.
// --------------------------------------------------------------------------

func TestStep11_TotalScore6000_HighScorerEarned(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)
	setScore(t, db, sbIDs["accuracy"], player.ID, 95)
	setScore(t, db, sbIDs["nitro_picks"], player.ID, 10)

	svc.CheckLevelUnlocks(player.ID)
	svc.CheckAchievements(player.ID) // Speed Demon
	svc.CheckAchievements(player.ID) // Precision Driver + Combo Master
	svc.CheckAchievements(player.ID) // Nitro Hunter

	// Step 11
	setScore(t, db, sbIDs["total_score"], player.ID, 6000)

	result, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("CheckAchievements failed: %v", err)
	}

	if !containsAchievement(result.NewAchievements, "High Scorer") {
		t.Errorf("expected 'High Scorer' in new achievements, got: %v", achievementNames(result.NewAchievements))
	}

	// Total: 25 + 30 + 50 + 15 + 40 = 160
	if result.TotalPoints != 160 {
		t.Errorf("expected total_points=160, got %d", result.TotalPoints)
	}
}

// --------------------------------------------------------------------------
// Step 12: Set perfect_runs = 5
// Perfect Racer (perfect_runs >= 5) → earned. Total = 160 + 35 = 195.
// Level 5 ("Championship"): total_score>=3000 AND perfect_runs>=2 → NOW qualifies.
// --------------------------------------------------------------------------

func TestStep12_PerfectRuns5_PerfectRacerEarned(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)
	setScore(t, db, sbIDs["accuracy"], player.ID, 95)
	setScore(t, db, sbIDs["nitro_picks"], player.ID, 10)
	setScore(t, db, sbIDs["total_score"], player.ID, 6000)

	svc.CheckLevelUnlocks(player.ID)
	svc.CheckAchievements(player.ID) // Speed Demon
	svc.CheckAchievements(player.ID) // Precision Driver + Combo Master
	svc.CheckAchievements(player.ID) // Nitro Hunter
	svc.CheckAchievements(player.ID) // High Scorer

	// Step 12
	setScore(t, db, sbIDs["perfect_runs"], player.ID, 5)

	result, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("CheckAchievements failed: %v", err)
	}

	if !containsAchievement(result.NewAchievements, "Perfect Racer") {
		t.Errorf("expected 'Perfect Racer' in new achievements, got: %v", achievementNames(result.NewAchievements))
	}

	// Total: 25 + 30 + 50 + 15 + 40 + 35 = 195
	if result.TotalPoints != 195 {
		t.Errorf("expected total_points=195, got %d", result.TotalPoints)
	}
}

func TestStep12_PerfectRuns5_Level5Unlocked(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)
	setScore(t, db, sbIDs["accuracy"], player.ID, 95)
	setScore(t, db, sbIDs["nitro_picks"], player.ID, 10)
	setScore(t, db, sbIDs["total_score"], player.ID, 6000)
	setScore(t, db, sbIDs["perfect_runs"], player.ID, 5)

	// CheckLevelUnlocks evaluates ALL levels in one pass.
	// With all scores above set, both Level 2 (speed>=100 ✓) and
	// Level 5 (total_score>=3000 ✓, perfect_runs>=2 ✓) qualify on the first call.
	result, err := svc.CheckLevelUnlocks(player.ID)
	if err != nil {
		t.Fatalf("CheckLevelUnlocks failed: %v", err)
	}

	// Level 2 and Level 5 should both be newly unlocked in the first check
	if !containsLevel(result.NewlyUnlocked, 2) {
		t.Errorf("expected Level 2 ('The Track') to be newly unlocked, got: %v", result.NewlyUnlocked)
	}
	if !containsLevel(result.NewlyUnlocked, 5) {
		t.Errorf("expected Level 5 ('Championship') to be newly unlocked, got: %v", result.NewlyUnlocked)
	}

	// Level 4 should NOT unlock (speed=150 < 180)
	if containsLevel(result.NewlyUnlocked, 4) {
		t.Error("Level 4 should NOT be unlocked (speed=150 < 180)")
	}

	// All unlocked: Level 2 and Level 5 = 2 total
	if len(result.AllUnlocked) != 2 {
		t.Errorf("expected 2 total unlocked levels (2 and 5), got %d: %v",
			len(result.AllUnlocked), result.AllUnlocked)
	}

	// Next locked should be Level 3 (first failing level, ordered by level_number)
	if result.NextLocked == nil {
		t.Error("expected a next locked level to be Level 3, got nil")
	} else if result.NextLocked.LevelNumber != 3 {
		t.Errorf("expected next locked level to be 3, got %d", result.NextLocked.LevelNumber)
	}
}

// --------------------------------------------------------------------------
// Step 13: Final state summary
// --------------------------------------------------------------------------

func TestStep13_FinalState_AllAchievements(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	// Set all scores
	setScore(t, db, sbIDs["speed"], player.ID, 150)
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)
	setScore(t, db, sbIDs["accuracy"], player.ID, 95)
	setScore(t, db, sbIDs["nitro_picks"], player.ID, 10)
	setScore(t, db, sbIDs["total_score"], player.ID, 6000)
	setScore(t, db, sbIDs["perfect_runs"], player.ID, 5)

	// Run all checks
	svc.CheckLevelUnlocks(player.ID)
	svc.CheckAchievements(player.ID)
	svc.CheckAchievements(player.ID)
	svc.CheckAchievements(player.ID)
	svc.CheckAchievements(player.ID)
	svc.CheckAchievements(player.ID)

	// Final achievement check (should return no new ones)
	result, err := svc.CheckAchievements(player.ID)
	if err != nil {
		t.Fatalf("final CheckAchievements failed: %v", err)
	}

	if len(result.NewAchievements) != 0 {
		t.Errorf("expected 0 new achievements in final check, got %d: %v",
			len(result.NewAchievements), achievementNames(result.NewAchievements))
	}

	// 6 achievements should be earned:
	// Speed Demon, Precision Driver, Combo Master, Nitro Hunter, High Scorer, Perfect Racer
	// Speed Racer (speed>=200) is NOT earned because speed=150.
	expectedAchievements := []string{
		"Speed Demon",
		"Precision Driver",
		"Combo Master",
		"Nitro Hunter",
		"High Scorer",
		"Perfect Racer",
	}
	if len(result.AllAchievements) != len(expectedAchievements) {
		t.Errorf("expected %d all achievements, got %d: %v",
			len(expectedAchievements), len(result.AllAchievements), achievementNames(result.AllAchievements))
	}
	for _, name := range expectedAchievements {
		if !containsAchievement(result.AllAchievements, name) {
			t.Errorf("expected achievement %q in all achievements", name)
		}
	}
	// Speed Racer must NOT be in the list
	if containsAchievement(result.AllAchievements, "Speed Racer") {
		t.Error("'Speed Racer' should NOT be earned (speed=150 < 200)")
	}

	// Total: 25 + 30 + 50 + 15 + 40 + 35 = 195
	if result.TotalPoints != 195 {
		t.Errorf("expected final total_points=195, got %d", result.TotalPoints)
	}
}

func TestStep13_FinalState_UnlockedLevels(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)
	setScore(t, db, sbIDs["lap_time"], player.ID, 25)
	setScore(t, db, sbIDs["accuracy"], player.ID, 95)
	setScore(t, db, sbIDs["nitro_picks"], player.ID, 10)
	setScore(t, db, sbIDs["total_score"], player.ID, 6000)
	setScore(t, db, sbIDs["perfect_runs"], player.ID, 5)

	svc.CheckLevelUnlocks(player.ID)
	svc.CheckLevelUnlocks(player.ID)

	result, err := svc.CheckLevelUnlocks(player.ID)
	if err != nil {
		t.Fatalf("final CheckLevelUnlocks failed: %v", err)
	}

	// Levels 2 and 5 should be unlocked.
	// Level 3 needs levels_completed>=1 (not set) → NOT unlocked.
	// Level 4 needs speed>=180 (speed=150) → NOT unlocked.
	if len(result.AllUnlocked) != 2 {
		t.Errorf("expected 2 total unlocked levels (2 and 5), got %d: %v",
			len(result.AllUnlocked), result.AllUnlocked)
	}
	if !containsLevel(result.AllUnlocked, 2) {
		t.Error("expected Level 2 to be unlocked")
	}
	if !containsLevel(result.AllUnlocked, 5) {
		t.Error("expected Level 5 to be unlocked")
	}
	if containsLevel(result.AllUnlocked, 3) {
		t.Error("Level 3 should NOT be unlocked (levels_completed not set)")
	}
	if containsLevel(result.AllUnlocked, 4) {
		t.Error("Level 4 should NOT be unlocked (speed=150 < 180)")
	}
}

// --------------------------------------------------------------------------
// Step 14: Rule validation
// --------------------------------------------------------------------------

func TestStep14_ValidateRule_Valid(t *testing.T) {
	db, svc, _, _, _ := setupRacingGame(t)
	defer db.Close()

	err := svc.ValidateRule("speed >= 100 AND accuracy >= 80")
	if err != nil {
		t.Errorf("expected valid rule to pass validation, got error: %v", err)
	}
}

func TestStep14_ValidateRule_Invalid(t *testing.T) {
	db, svc, _, _, _ := setupRacingGame(t)
	defer db.Close()

	// "speed = 100" uses single = which is invalid in the rule engine
	err := svc.ValidateRule("speed = 100")
	if err == nil {
		t.Error("expected invalid rule to fail validation, but it passed")
	}
}

// --------------------------------------------------------------------------
// Step 15: Test rule against player stats
// --------------------------------------------------------------------------

func TestStep15_EvaluateCustomRule_Pass(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["lap_time"], player.ID, 25)

	passed, failedCond, failurePos, err := svc.EvaluateCustomRule(player.ID, "lap_time <= 30")
	if err != nil {
		t.Fatalf("EvaluateCustomRule failed: %v", err)
	}
	if !passed {
		t.Errorf("expected rule 'lap_time <= 30' to pass (lap_time=25)")
	}
	if failedCond != "" {
		t.Errorf("expected empty failed_condition, got %q", failedCond)
	}
	if failurePos != -1 {
		t.Errorf("expected failure_position=-1, got %d", failurePos)
	}
}

func TestStep15_EvaluateCustomRule_Fail(t *testing.T) {
	db, svc, _, player, sbIDs := setupRacingGame(t)
	defer db.Close()

	setScore(t, db, sbIDs["speed"], player.ID, 150)

	passed, failedCond, failurePos, err := svc.EvaluateCustomRule(player.ID, "speed >= 500")
	if err != nil {
		t.Fatalf("EvaluateCustomRule failed: %v", err)
	}
	if passed {
		t.Error("expected rule 'speed >= 500' to fail (speed=150)")
	}
	if failedCond == "" {
		t.Error("expected a non-empty failed_condition")
	}
	if failurePos < 0 {
		t.Errorf("expected failure_position >= 0, got %d", failurePos)
	}
}
