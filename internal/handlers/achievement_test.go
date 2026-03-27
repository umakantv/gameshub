package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"gameshub/internal/database"
	"gameshub/internal/models"
	"gameshub/internal/utils"
)

// setupAchievementTest creates a test environment for achievement tests
func setupAchievementTest(t *testing.T) (*AchievementHandler, *database.DB, *models.Game, *models.Player) {
	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, err := db.CreateGame("Test Game", apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create test game: %v", err)
	}

	player, err := db.CreatePlayer(game.ID, "testplayer")
	if err != nil {
		t.Fatalf("Failed to create test player: %v", err)
	}

	handler := NewAchievementHandler(db)
	return handler, db, game, player
}

// createTestScoreboardAndScore creates a scoreboard and score for testing
func createTestScoreboardAndScore(t *testing.T, db *database.DB, gameID, playerID int64, name string, score int64) {
	scoreboard, err := db.CreateScoreboard(gameID, name, "Test scoreboard")
	if err != nil {
		t.Fatalf("Failed to create scoreboard: %v", err)
	}
	_, err = db.CreateScore(scoreboard.ID, playerID, score)
	if err != nil {
		t.Fatalf("Failed to create score: %v", err)
	}
}

// TestCreateAchievement_Success tests successful achievement creation
func TestCreateAchievement_Success(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	reqBody := `{"name": "Coin Master", "description": "Collect 100 coins", "rule": "coins_collected >= 100", "points": 10}`
	req := httptest.NewRequest(http.MethodPost, "/achievement", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateAchievement(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var response models.Achievement
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != "Coin Master" {
		t.Errorf("Expected name 'Coin Master', got '%s'", response.Name)
	}

	if response.Rule != "coins_collected >= 100" {
		t.Errorf("Expected rule 'coins_collected >= 100', got '%s'", response.Rule)
	}
}

// TestCreateAchievement_InvalidRule tests achievement creation with invalid rule
func TestCreateAchievement_InvalidRule(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	reqBody := `{"name": "Invalid", "rule": "coins_collected = 100"}`
	req := httptest.NewRequest(http.MethodPost, "/achievement", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateAchievement(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestCreateAchievement_MissingFields tests achievement creation with missing fields
func TestCreateAchievement_MissingFields(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	reqBody := `{"name": "Test"}`
	req := httptest.NewRequest(http.MethodPost, "/achievement", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateAchievement(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestGetAchievements_Success tests listing achievements
func TestGetAchievements_Success(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	// Create achievements
	db.CreateAchievement(game.ID, "Achievement 1", "Desc 1", "", "coins_collected >= 10", 10)
	db.CreateAchievement(game.ID, "Achievement 2", "Desc 2", "", "time_to_solve <= 60", 20)

	req := httptest.NewRequest(http.MethodGet, "/achievements", nil)
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetAchievements(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.Achievement
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Expected 2 achievements, got %d", len(response))
	}
}

// TestGetAchievement_Success tests getting a specific achievement
func TestGetAchievement_Success(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	achievement, _ := db.CreateAchievement(game.ID, "Test Achievement", "Desc", "", "coins_collected >= 50", 15)

	req := httptest.NewRequest(http.MethodGet, "/achievement/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetAchievement(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.Achievement
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != "Test Achievement" {
		t.Errorf("Expected name 'Test Achievement', got '%s'", response.Name)
	}

	if response.ID != achievement.ID {
		t.Errorf("Expected ID %d, got %d", achievement.ID, response.ID)
	}
}

// TestGetAchievement_NotFound tests getting non-existent achievement
func TestGetAchievement_NotFound(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/achievement/999", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "999"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetAchievement(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestCheckAchievements_Success tests checking and awarding achievements
func TestCheckAchievements_Success(t *testing.T) {
	handler, db, game, player := setupAchievementTest(t)
	defer db.Close()

	// Create scoreboards and scores
	createTestScoreboardAndScore(t, db, game.ID, player.ID, "coins_collected", 150)
	createTestScoreboardAndScore(t, db, game.ID, player.ID, "levels_completed", 5)

	// Create achievement
	db.CreateAchievement(game.ID, "Coin Master", "Collect 100 coins", "", "coins_collected >= 100", 10)

	req := httptest.NewRequest(http.MethodPost, "/player/1/check-achievements", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CheckAchievements(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.AchievementCheckResult
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response.NewAchievements) != 1 {
		t.Errorf("Expected 1 new achievement, got %d", len(response.NewAchievements))
	}

	if response.TotalPoints != 10 {
		t.Errorf("Expected 10 total points, got %d", response.TotalPoints)
	}
}

// TestCheckAchievements_NoNewAchievements tests when no new achievements are earned
func TestCheckAchievements_NoNewAchievements(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	// Create achievement with high threshold
	db.CreateAchievement(game.ID, "Coin Master", "Collect 1000 coins", "", "coins_collected >= 1000", 10)

	// Player has no coins
	req := httptest.NewRequest(http.MethodPost, "/player/1/check-achievements", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CheckAchievements(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.AchievementCheckResult
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response.NewAchievements) != 0 {
		t.Errorf("Expected 0 new achievements, got %d", len(response.NewAchievements))
	}
}

// TestGetPlayerAchievements_Success tests getting player's achievements
func TestGetPlayerAchievements_Success(t *testing.T) {
	handler, db, game, player := setupAchievementTest(t)
	defer db.Close()

	// Create and award achievement
	achievement, _ := db.CreateAchievement(game.ID, "Test Achievement", "Desc", "", "coins_collected >= 0", 10)
	db.AwardAchievement(player.ID, achievement.ID)

	req := httptest.NewRequest(http.MethodGet, "/player/1/achievements", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetPlayerAchievements(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.PlayerAchievement
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 1 {
		t.Errorf("Expected 1 achievement, got %d", len(response))
	}
}

// TestCreateLevelUnlock_Success tests successful level unlock creation
func TestCreateLevelUnlock_Success(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	reqBody := `{"level_number": 2, "level_name": "The Dungeon", "rule": "coins_collected >= 50", "description": "Collect 50 coins to unlock"}`
	req := httptest.NewRequest(http.MethodPost, "/level-unlock", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateLevelUnlock(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var response models.LevelUnlock
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.LevelName != "The Dungeon" {
		t.Errorf("Expected level name 'The Dungeon', got '%s'", response.LevelName)
	}

	if response.LevelNumber != 2 {
		t.Errorf("Expected level number 2, got %d", response.LevelNumber)
	}
}

// TestCreateLevelUnlock_InvalidRule tests level unlock creation with invalid rule
func TestCreateLevelUnlock_InvalidRule(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	reqBody := `{"level_number": 2, "level_name": "Test", "rule": "invalid rule syntax"}`
	req := httptest.NewRequest(http.MethodPost, "/level-unlock", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateLevelUnlock(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestGetLevelUnlocks_Success tests listing level unlocks
func TestGetLevelUnlocks_Success(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	// Create level unlocks
	db.CreateLevelUnlock(game.ID, 2, "Level 2", "coins_collected >= 10", "")
	db.CreateLevelUnlock(game.ID, 3, "Level 3", "levels_completed >= 2", "")

	req := httptest.NewRequest(http.MethodGet, "/level-unlocks", nil)
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetLevelUnlocks(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.LevelUnlock
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Expected 2 level unlocks, got %d", len(response))
	}
}

// TestCheckLevelUnlocks_Success tests checking and unlocking levels
func TestCheckLevelUnlocks_Success(t *testing.T) {
	handler, db, game, player := setupAchievementTest(t)
	defer db.Close()

	// Create scoreboards and scores
	createTestScoreboardAndScore(t, db, game.ID, player.ID, "coins_collected", 100)

	// Create level unlock
	db.CreateLevelUnlock(game.ID, 2, "The Dungeon", "coins_collected >= 50", "")

	req := httptest.NewRequest(http.MethodPost, "/player/1/check-levels", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CheckLevelUnlocks(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.LevelUnlockCheckResult
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response.NewlyUnlocked) != 1 {
		t.Errorf("Expected 1 newly unlocked level, got %d", len(response.NewlyUnlocked))
	}
}

// TestGetPlayerLevelUnlocks_Success tests getting player's unlocked levels
func TestGetPlayerLevelUnlocks_Success(t *testing.T) {
	handler, db, game, player := setupAchievementTest(t)
	defer db.Close()

	// Create and unlock level
	db.CreateLevelUnlock(game.ID, 2, "Level 2", "coins_collected >= 0", "")
	db.UnlockLevel(player.ID, 2)

	req := httptest.NewRequest(http.MethodGet, "/player/1/levels", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetPlayerLevelUnlocks(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.PlayerLevelUnlock
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 1 {
		t.Errorf("Expected 1 unlocked level, got %d", len(response))
	}
}

// TestValidateRule_Success tests rule validation with valid rule
func TestValidateRule_Success(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	reqBody := `{"rule": "coins_collected >= 100 AND time_to_solve <= 60"}`
	req := httptest.NewRequest(http.MethodPost, "/rule/validate", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.ValidateRule(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if valid, ok := response["valid"].(bool); !ok || !valid {
		t.Errorf("Expected valid=true, got %v", response["valid"])
	}
}

// TestValidateRule_Invalid tests rule validation with invalid rule
func TestValidateRule_Invalid(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	reqBody := `{"rule": "coins_collected = 100"}`
	req := httptest.NewRequest(http.MethodPost, "/rule/validate", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.ValidateRule(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if valid, ok := response["valid"].(bool); !ok || valid {
		t.Errorf("Expected valid=false, got %v", response["valid"])
	}
}

// TestTestRule_Success tests rule testing endpoint
func TestTestRule_Success(t *testing.T) {
	handler, db, game, player := setupAchievementTest(t)
	defer db.Close()

	// Create scoreboard and score
	createTestScoreboardAndScore(t, db, game.ID, player.ID, "coins_collected", 150)

	reqBody := `{"player_id": 1, "rule": "coins_collected >= 100"}`
	req := httptest.NewRequest(http.MethodPost, "/rule/test", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.TestRule(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if passed, ok := response["passed"].(bool); !ok || !passed {
		t.Errorf("Expected passed=true, got %v", response["passed"])
	}
}

// TestTestRule_Failed tests rule testing when rule fails
func TestTestRule_Failed(t *testing.T) {
	handler, db, game, player := setupAchievementTest(t)
	defer db.Close()

	// Create scoreboard and score
	createTestScoreboardAndScore(t, db, game.ID, player.ID, "coins_collected", 50)

	reqBody := `{"player_id": 1, "rule": "coins_collected >= 100"}`
	req := httptest.NewRequest(http.MethodPost, "/rule/test", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.TestRule(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if passed, ok := response["passed"].(bool); !ok || passed {
		t.Errorf("Expected passed=false, got %v", response["passed"])
	}
}

// TestGetExampleAchievements tests getting example achievements
func TestGetExampleAchievements(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/examples/achievements", nil)
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetExampleAchievements(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.CreateAchievementRequest
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) == 0 {
		t.Error("Expected example achievements, got none")
	}
}

// TestGetExampleLevelUnlocks tests getting example level unlocks
func TestGetExampleLevelUnlocks(t *testing.T) {
	handler, db, game, _ := setupAchievementTest(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/examples/level-unlocks", nil)
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetExampleLevelUnlocks(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.CreateLevelUnlockRequest
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) == 0 {
		t.Error("Expected example level unlocks, got none")
	}
}

// TestAchievementIntegration_FullWorkflow tests complete achievement workflow
func TestAchievementIntegration_FullWorkflow(t *testing.T) {
	handler, db, game, player := setupAchievementTest(t)
	defer db.Close()

	// 1. Create achievement
	reqBody := `{"name": "Speed Runner", "description": "Complete in 60s", "rule": "time_to_solve <= 60", "points": 20}`
	req := httptest.NewRequest(http.MethodPost, "/achievement", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()
	handler.CreateAchievement(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create achievement failed: expected %d, got %d", http.StatusCreated, rr.Code)
	}

	// 2. Set up player stats (time_to_solve = 45 seconds)
	createTestScoreboardAndScore(t, db, game.ID, player.ID, "time_to_solve", 45)

	// 3. Check achievements
	req = httptest.NewRequest(http.MethodPost, "/player/1/check-achievements", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.CheckAchievements(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Check achievements failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var checkResult models.AchievementCheckResult
	json.Unmarshal(rr.Body.Bytes(), &checkResult)

	if len(checkResult.NewAchievements) != 1 {
		t.Errorf("Expected 1 new achievement, got %d", len(checkResult.NewAchievements))
	}

	// 4. Get player achievements
	req = httptest.NewRequest(http.MethodGet, "/player/1/achievements", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetPlayerAchievements(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get player achievements failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var achievements []models.PlayerAchievement
	json.Unmarshal(rr.Body.Bytes(), &achievements)

	if len(achievements) != 1 {
		t.Errorf("Expected 1 achievement, got %d", len(achievements))
	}
}

// TestLevelUnlockIntegration_FullWorkflow tests complete level unlock workflow
func TestLevelUnlockIntegration_FullWorkflow(t *testing.T) {
	handler, db, game, player := setupAchievementTest(t)
	defer db.Close()

	// 1. Create level unlock
	reqBody := `{"level_number": 2, "level_name": "Crystal Cave", "rule": "coins_collected >= 100 AND levels_completed >= 1", "description": "Collect 100 coins and complete 1 level"}`
	req := httptest.NewRequest(http.MethodPost, "/level-unlock", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()
	handler.CreateLevelUnlock(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create level unlock failed: expected %d, got %d", http.StatusCreated, rr.Code)
	}

	// 2. Set up player stats
	createTestScoreboardAndScore(t, db, game.ID, player.ID, "coins_collected", 150)
	createTestScoreboardAndScore(t, db, game.ID, player.ID, "levels_completed", 2)

	// 3. Check level unlocks
	req = httptest.NewRequest(http.MethodPost, "/player/1/check-levels", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.CheckLevelUnlocks(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Check level unlocks failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var checkResult models.LevelUnlockCheckResult
	json.Unmarshal(rr.Body.Bytes(), &checkResult)

	if len(checkResult.NewlyUnlocked) != 1 {
		t.Errorf("Expected 1 newly unlocked level, got %d", len(checkResult.NewlyUnlocked))
	}

	// 4. Get player level unlocks
	req = httptest.NewRequest(http.MethodGet, "/player/1/levels", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetPlayerLevelUnlocks(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get player levels failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var levels []models.PlayerLevelUnlock
	json.Unmarshal(rr.Body.Bytes(), &levels)

	if len(levels) != 1 {
		t.Errorf("Expected 1 unlocked level, got %d", len(levels))
	}
}
