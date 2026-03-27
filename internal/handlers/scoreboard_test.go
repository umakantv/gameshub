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

// setupScoreboardTest creates a test game and returns handler, db, and game
func setupScoreboardTest(t *testing.T) (*ScoreboardHandler, *database.DB, *models.Game) {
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

	handler := NewScoreboardHandler(db)
	return handler, db, game
}

// createTestScoreboard creates a scoreboard for testing
func createTestScoreboard(t *testing.T, db *database.DB, gameID int64, name string) *models.Scoreboard {
	scoreboard, err := db.CreateScoreboard(gameID, name, "Test description")
	if err != nil {
		t.Fatalf("Failed to create test scoreboard: %v", err)
	}
	return scoreboard
}

// TestCreateScoreboard_Success tests successful scoreboard creation
func TestCreateScoreboard_Success(t *testing.T) {
	handler, db, game := setupScoreboardTest(t)
	defer db.Close()

	reqBody := `{"name": "Leaderboard", "description": "Main leaderboard"}`
	req := httptest.NewRequest(http.MethodPost, "/scoreboard", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateScoreboard(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var response models.Scoreboard
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != "Leaderboard" {
		t.Errorf("Expected name 'Leaderboard', got '%s'", response.Name)
	}

	if response.GameID != game.ID {
		t.Errorf("Expected game_id %d, got %d", game.ID, response.GameID)
	}
}

// TestCreateScoreboard_MissingName tests creation with missing name
func TestCreateScoreboard_MissingName(t *testing.T) {
	handler, db, game := setupScoreboardTest(t)
	defer db.Close()

	reqBody := `{}`
	req := httptest.NewRequest(http.MethodPost, "/scoreboard", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateScoreboard(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestCreateScoreboard_DuplicateName tests duplicate name rejection
func TestCreateScoreboard_DuplicateName(t *testing.T) {
	handler, db, game := setupScoreboardTest(t)
	defer db.Close()

	createTestScoreboard(t, db, game.ID, "UniqueBoard")

	reqBody := `{"name": "UniqueBoard"}`
	req := httptest.NewRequest(http.MethodPost, "/scoreboard", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreateScoreboard(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("Expected status %d, got %d", http.StatusConflict, rr.Code)
	}
}

// TestGetScoreboard_Success tests getting a scoreboard
func TestGetScoreboard_Success(t *testing.T) {
	handler, db, game := setupScoreboardTest(t)
	defer db.Close()

	scoreboard := createTestScoreboard(t, db, game.ID, "TestBoard")

	req := httptest.NewRequest(http.MethodGet, "/scoreboard/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetScoreboard(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.Scoreboard
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != "TestBoard" {
		t.Errorf("Expected name 'TestBoard', got '%s'", response.Name)
	}

	if response.ID != scoreboard.ID {
		t.Errorf("Expected ID %d, got %d", scoreboard.ID, response.ID)
	}
}

// TestGetScoreboard_WrongGame tests cross-game access prevention
func TestGetScoreboard_WrongGame(t *testing.T) {
	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	apiKey1, _ := utils.GenerateAPIKey()
	apiSecret1, _ := utils.GenerateAPISecret()
	game1, _ := db.CreateGame("Game 1", apiKey1, apiSecret1)

	apiKey2, _ := utils.GenerateAPIKey()
	apiSecret2, _ := utils.GenerateAPISecret()
	game2, _ := db.CreateGame("Game 2", apiKey2, apiSecret2)

	handler := NewScoreboardHandler(db)
	createTestScoreboard(t, db, game1.ID, "Game1Board")

	req := httptest.NewRequest(http.MethodGet, "/scoreboard/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game2)
	rr := httptest.NewRecorder()

	handler.GetScoreboard(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestGetScoreboards_Success tests listing scoreboards
func TestGetScoreboards_Success(t *testing.T) {
	handler, db, game := setupScoreboardTest(t)
	defer db.Close()

	createTestScoreboard(t, db, game.ID, "Board1")
	createTestScoreboard(t, db, game.ID, "Board2")

	req := httptest.NewRequest(http.MethodGet, "/scoreboards", nil)
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetScoreboards(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.Scoreboard
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Expected 2 scoreboards, got %d", len(response))
	}
}

// TestUpdateScoreboard_Success tests updating a scoreboard
func TestUpdateScoreboard_Success(t *testing.T) {
	handler, db, game := setupScoreboardTest(t)
	defer db.Close()

	createTestScoreboard(t, db, game.ID, "OldName")

	reqBody := `{"name": "NewName", "description": "Updated description"}`
	req := httptest.NewRequest(http.MethodPut, "/scoreboard/1", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdateScoreboard(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.Scoreboard
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != "NewName" {
		t.Errorf("Expected name 'NewName', got '%s'", response.Name)
	}
}

// TestUpdateScoreboard_NameConflict tests name conflict detection
func TestUpdateScoreboard_NameConflict(t *testing.T) {
	handler, db, game := setupScoreboardTest(t)
	defer db.Close()

	createTestScoreboard(t, db, game.ID, "BoardA")
	createTestScoreboard(t, db, game.ID, "BoardB")

	reqBody := `{"name": "BoardA"}`
	req := httptest.NewRequest(http.MethodPut, "/scoreboard/2", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "2"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdateScoreboard(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("Expected status %d, got %d", http.StatusConflict, rr.Code)
	}
}

// TestScoreboardIntegration_FullWorkflow tests complete workflow
func TestScoreboardIntegration_FullWorkflow(t *testing.T) {
	handler, db, game := setupScoreboardTest(t)
	defer db.Close()

	// Create
	reqBody := `{"name": "RacingTrack", "description": "Speed racing track"}`
	req := httptest.NewRequest(http.MethodPost, "/scoreboard", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()
	handler.CreateScoreboard(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create failed: expected %d, got %d", http.StatusCreated, rr.Code)
	}

	var created models.Scoreboard
	json.Unmarshal(rr.Body.Bytes(), &created)

	// Get
	req = httptest.NewRequest(http.MethodGet, "/scoreboard/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetScoreboard(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	// List
	req = httptest.NewRequest(http.MethodGet, "/scoreboards", nil)
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetScoreboards(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("List failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	// Update
	updateBody := `{"name": "DragRacing"}`
	req = httptest.NewRequest(http.MethodPut, "/scoreboard/1", strings.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.UpdateScoreboard(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Update failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var updated models.Scoreboard
	json.Unmarshal(rr.Body.Bytes(), &updated)

	if updated.Name != "DragRacing" {
		t.Errorf("Expected name 'DragRacing', got '%s'", updated.Name)
	}
}
