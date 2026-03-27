package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"gameshub/internal/database"
	"gameshub/internal/models"
	"gameshub/internal/utils"
)

// setupScoreTest creates a test environment with game, player, and scoreboard
func setupScoreTest(t *testing.T) (*ScoreHandler, *database.DB, *models.Game, *models.Player, *models.Scoreboard) {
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

	scoreboard, err := db.CreateScoreboard(game.ID, "TestBoard", "Test description")
	if err != nil {
		t.Fatalf("Failed to create test scoreboard: %v", err)
	}

	handler := NewScoreHandler(db)
	return handler, db, game, player, scoreboard
}

// TestCreateScore_Success tests successful score creation
func TestCreateScore_Success(t *testing.T) {
	handler, db, game, player, _ := setupScoreTest(t)
	defer db.Close()

	reqBody := `{"player_id": 1, "score": 1000}`
	req := httptest.NewRequest(http.MethodPost, "/scoreboard/1/score", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateScore(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var response models.Score
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Score != 1000 {
		t.Errorf("Expected score 1000, got %d", response.Score)
	}

	if response.PlayerID != player.ID {
		t.Errorf("Expected player_id %d, got %d", player.ID, response.PlayerID)
	}
}

// TestCreateScore_Duplicate tests duplicate score rejection
func TestCreateScore_Duplicate(t *testing.T) {
	handler, db, game, player, scoreboard := setupScoreTest(t)
	defer db.Close()

	// Create first score
	db.CreateScore(scoreboard.ID, player.ID, 500)

	// Try to create second score
	reqBody := `{"player_id": 1, "score": 1000}`
	req := httptest.NewRequest(http.MethodPost, "/scoreboard/1/score", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateScore(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("Expected status %d, got %d", http.StatusConflict, rr.Code)
	}
}

// TestCreateScore_InvalidPlayer tests score creation with invalid player
func TestCreateScore_InvalidPlayer(t *testing.T) {
	handler, db, game, _, _ := setupScoreTest(t)
	defer db.Close()

	reqBody := `{"player_id": 999, "score": 1000}`
	req := httptest.NewRequest(http.MethodPost, "/scoreboard/1/score", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateScore(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestCreateScore_WrongGamePlayer tests player from different game
func TestCreateScore_WrongGamePlayer(t *testing.T) {
	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	// Create two games
	apiKey1, _ := utils.GenerateAPIKey()
	apiSecret1, _ := utils.GenerateAPISecret()
	game1, _ := db.CreateGame("Game 1", apiKey1, apiSecret1)

	apiKey2, _ := utils.GenerateAPIKey()
	apiSecret2, _ := utils.GenerateAPISecret()
	game2, _ := db.CreateGame("Game 2", apiKey2, apiSecret2)

	// Create player in game2
	player2, _ := db.CreatePlayer(game2.ID, "game2player")

	// Create scoreboard in game1
	scoreboard1, _ := db.CreateScoreboard(game1.ID, "Board1", "")

	handler := NewScoreHandler(db)

	// Try to add game2's player to game1's scoreboard (player ID will be 1)
	reqBody := `{"player_id": 1, "score": 1000}`
	req := httptest.NewRequest(http.MethodPost, "/scoreboard/1/score", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game1)
	rr := httptest.NewRecorder()

	handler.CreateScore(rr, req)

	// Should fail because player with ID 1 belongs to game2, not game1
	_ = player2
	_ = scoreboard1
	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestGetScoresByScoreboard_Success tests getting leaderboard
func TestGetScoresByScoreboard_Success(t *testing.T) {
	handler, db, game, player, scoreboard := setupScoreTest(t)
	defer db.Close()

	// Create multiple scores
	db.CreateScore(scoreboard.ID, player.ID, 500)

	// Create another player and score
	player2, _ := db.CreatePlayer(game.ID, "player2")
	db.CreateScore(scoreboard.ID, player2.ID, 1000)

	req := httptest.NewRequest(http.MethodGet, "/scoreboard/1/scores", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetScoresByScoreboard(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.Score
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Expected 2 scores, got %d", len(response))
	}

	// Should be sorted by score DESC, so player2 with 1000 should be first
	if response[0].Score != 1000 {
		t.Errorf("Expected highest score first, got %d", response[0].Score)
	}
}

// TestGetScoresByPlayer_Success tests getting player's scores
func TestGetScoresByPlayer_Success(t *testing.T) {
	handler, db, game, player, scoreboard := setupScoreTest(t)
	defer db.Close()

	// Create score
	db.CreateScore(scoreboard.ID, player.ID, 750)

	// Create another scoreboard and score
	scoreboard2, _ := db.CreateScoreboard(game.ID, "Board2", "")
	db.CreateScore(scoreboard2.ID, player.ID, 500)

	req := httptest.NewRequest(http.MethodGet, "/player/1/scores", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetScoresByPlayer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.Score
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Expected 2 scores, got %d", len(response))
	}
}

// TestUpdateScore_Success tests updating a score
func TestUpdateScore_Success(t *testing.T) {
	handler, db, game, player, scoreboard := setupScoreTest(t)
	defer db.Close()

	// Create initial score
	db.CreateScore(scoreboard.ID, player.ID, 500)

	reqBody := `{"score": 1500}`
	req := httptest.NewRequest(http.MethodPut, "/scoreboard/1/score?player_id=1", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdateScore(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.Score
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Score != 1500 {
		t.Errorf("Expected score 1500, got %d", response.Score)
	}
}

// TestUpdateScore_NotFound tests updating non-existent score
func TestUpdateScore_NotFound(t *testing.T) {
	handler, db, game, _, _ := setupScoreTest(t)
	defer db.Close()

	// Create a player but no score
	player2, _ := db.CreatePlayer(game.ID, "player2")
	_ = player2

	reqBody := `{"score": 1500}`
	req := httptest.NewRequest(http.MethodPut, "/scoreboard/1/score?player_id=2", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdateScore(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestDeleteScore_Success tests deleting a score
func TestDeleteScore_Success(t *testing.T) {
	handler, db, game, player, scoreboard := setupScoreTest(t)
	defer db.Close()

	// Create score
	db.CreateScore(scoreboard.ID, player.ID, 500)

	req := httptest.NewRequest(http.MethodDelete, "/scoreboard/1/score?player_id=1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.DeleteScore(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	// Verify deletion
	score, _ := db.GetScore(scoreboard.ID, player.ID)
	if score != nil {
		t.Error("Expected score to be deleted")
	}
}

// TestScoreIntegration_FullWorkflow tests complete score workflow
func TestScoreIntegration_FullWorkflow(t *testing.T) {
	handler, db, game, player, _ := setupScoreTest(t)
	defer db.Close()

	// 1. Create score
	reqBody := fmt.Sprintf(`{"player_id": %d, "score": 100}`, player.ID)
	req := httptest.NewRequest(http.MethodPost, "/scoreboard/1/score", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()
	handler.CreateScore(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create failed: expected %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var created models.Score
	json.Unmarshal(rr.Body.Bytes(), &created)

	// 2. Get leaderboard
	req = httptest.NewRequest(http.MethodGet, "/scoreboard/1/scores", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetScoresByScoreboard(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get leaderboard failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	// 3. Update score
	updateBody := `{"score": 200}`
	req = httptest.NewRequest(http.MethodPut, "/scoreboard/1/score?player_id=1", strings.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.UpdateScore(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Update failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var updated models.Score
	json.Unmarshal(rr.Body.Bytes(), &updated)

	if updated.Score != 200 {
		t.Errorf("Expected score 200, got %d", updated.Score)
	}

	// 4. Get player scores
	req = httptest.NewRequest(http.MethodGet, "/player/1/scores", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetScoresByPlayer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get player scores failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	// 5. Delete score
	req = httptest.NewRequest(http.MethodDelete, "/scoreboard/1/score?player_id=1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.DeleteScore(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Delete failed: expected %d, got %d", http.StatusOK, rr.Code)
	}
}
