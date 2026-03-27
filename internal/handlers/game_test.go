package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"gameshub/internal/database"
	"gameshub/internal/middleware"
	"gameshub/internal/models"
	"gameshub/internal/utils"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *database.DB {
	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	return db
}

// setupTestHandler creates a GameHandler with test database
func setupTestHandler(t *testing.T) (*GameHandler, *database.DB) {
	db := setupTestDB(t)
	handler := NewGameHandler(db)
	return handler, db
}

// createTestGame creates a game in the database for testing
func createTestGame(t *testing.T, db *database.DB, name string) *models.Game {
	apiKey, err := utils.GenerateAPIKey()
	if err != nil {
		t.Fatalf("Failed to generate API key: %v", err)
	}
	apiSecret, err := utils.GenerateAPISecret()
	if err != nil {
		t.Fatalf("Failed to generate API secret: %v", err)
	}

	game, err := db.CreateGame(name, apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create test game: %v", err)
	}
	return game
}

// TestCreateGame_Success tests successful game creation
func TestCreateGame_Success(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	reqBody := `{"name": "Test Game"}`
	req := httptest.NewRequest(http.MethodPost, "/game", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateGame(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, rr.Code)
	}

	var response models.Game
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != "Test Game" {
		t.Errorf("Expected name 'Test Game', got '%s'", response.Name)
	}

	if response.ID == 0 {
		t.Error("Expected non-zero ID")
	}

	if response.APIKey == "" {
		t.Error("Expected API key to be generated")
	}

	if response.APISecret == "" {
		t.Error("Expected API secret to be generated")
	}

	if len(response.APIKey) != 32 {
		t.Errorf("Expected API key length 32, got %d", len(response.APIKey))
	}

	if len(response.APISecret) != 64 {
		t.Errorf("Expected API secret length 64, got %d", len(response.APISecret))
	}
}

// TestCreateGame_MissingName tests game creation with missing name
func TestCreateGame_MissingName(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	reqBody := `{}`
	req := httptest.NewRequest(http.MethodPost, "/game", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateGame(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "name is required" {
		t.Errorf("Expected error 'name is required', got '%s'", response["error"])
	}
}

// TestCreateGame_InvalidJSON tests game creation with invalid JSON
func TestCreateGame_InvalidJSON(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	reqBody := `invalid json`
	req := httptest.NewRequest(http.MethodPost, "/game", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateGame(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "invalid request body" {
		t.Errorf("Expected error 'invalid request body', got '%s'", response["error"])
	}
}

// TestCreateGame_EmptyName tests game creation with empty name
func TestCreateGame_EmptyName(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	reqBody := `{"name": ""}`
	req := httptest.NewRequest(http.MethodPost, "/game", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateGame(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "name is required" {
		t.Errorf("Expected error 'name is required', got '%s'", response["error"])
	}
}

// TestGetAllGames_Success tests getting all games with valid credentials
func TestGetAllGames_Success(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	// Create test games
	game1 := createTestGame(t, db, "Game 1")
	createTestGame(t, db, "Game 2")

	req := httptest.NewRequest(http.MethodGet, "/games", nil)
	req.Header.Set("Authorization", "Bearer "+game1.APIKey+":"+game1.APISecret)
	rr := httptest.NewRecorder()

	handler.GetAllGames(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var response []models.Game
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Expected 2 games, got %d", len(response))
	}
}

// TestGetAllGames_NoAuth tests getting all games without authentication
func TestGetAllGames_NoAuth(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/games", nil)
	rr := httptest.NewRecorder()

	handler.GetAllGames(rr, req)

	// Note: In real scenario, middleware would block this. 
	// The handler itself doesn't check auth, so it returns 200
	// This test documents that the handler expects auth to be done by middleware
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

// TestGetGame_Success tests getting a specific game
func TestGetGame_Success(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	game := createTestGame(t, db, "Test Game")

	req := httptest.NewRequest(http.MethodGet, "/game/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	handler.GetGame(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var response models.Game
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != "Test Game" {
		t.Errorf("Expected name 'Test Game', got '%s'", response.Name)
	}

	if response.ID != game.ID {
		t.Errorf("Expected ID %d, got %d", game.ID, response.ID)
	}
}

// TestGetGame_NotFound tests getting a non-existent game
func TestGetGame_NotFound(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/game/999", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "999"})
	rr := httptest.NewRecorder()

	handler.GetGame(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "game not found" {
		t.Errorf("Expected error 'game not found', got '%s'", response["error"])
	}
}

// TestGetGame_InvalidID tests getting a game with invalid ID
func TestGetGame_InvalidID(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/game/invalid", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "invalid"})
	rr := httptest.NewRecorder()

	handler.GetGame(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "invalid game id" {
		t.Errorf("Expected error 'invalid game id', got '%s'", response["error"])
	}
}

// TestGetCurrentGame_Success tests getting the current authenticated game
func TestGetCurrentGame_Success(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	game := createTestGame(t, db, "Current Game")

	req := httptest.NewRequest(http.MethodGet, "/game/me", nil)
	req = req.WithContext(middleware.WithGame(req.Context(), game))
	rr := httptest.NewRecorder()

	handler.GetCurrentGame(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var response models.Game
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Name != "Current Game" {
		t.Errorf("Expected name 'Current Game', got '%s'", response.Name)
	}

	if response.ID != game.ID {
		t.Errorf("Expected ID %d, got %d", game.ID, response.ID)
	}
}

// TestGetCurrentGame_NoContext tests getting current game without context
func TestGetCurrentGame_NoContext(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/game/me", nil)
	rr := httptest.NewRecorder()

	handler.GetCurrentGame(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "failed to get game from context" {
		t.Errorf("Expected error 'failed to get game from context', got '%s'", response["error"])
	}
}

// TestDeleteGame_Success tests deleting a game
func TestDeleteGame_Success(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	game := createTestGame(t, db, "Game to Delete")

	req := httptest.NewRequest(http.MethodDelete, "/game/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	handler.DeleteGame(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["message"] != "game deleted successfully" {
		t.Errorf("Expected message 'game deleted successfully', got '%s'", response["message"])
	}

	// Verify game is deleted
	deletedGame, err := db.GetGameByID(game.ID)
	if err != nil {
		t.Fatalf("Error checking deleted game: %v", err)
	}
	if deletedGame != nil {
		t.Error("Expected game to be deleted")
	}
}

// TestDeleteGame_NotFound tests deleting a non-existent game
func TestDeleteGame_NotFound(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodDelete, "/game/999", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "999"})
	rr := httptest.NewRecorder()

	handler.DeleteGame(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "game not found" {
		t.Errorf("Expected error 'game not found', got '%s'", response["error"])
	}
}

// TestDeleteGame_InvalidID tests deleting a game with invalid ID
func TestDeleteGame_InvalidID(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodDelete, "/game/invalid", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "invalid"})
	rr := httptest.NewRecorder()

	handler.DeleteGame(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "invalid game id" {
		t.Errorf("Expected error 'invalid game id', got '%s'", response["error"])
	}
}

// TestIntegration_FullWorkflow tests a complete workflow
func TestIntegration_FullWorkflow(t *testing.T) {
	handler, db := setupTestHandler(t)
	defer db.Close()

	// 1. Create a game
	createBody := `{"name": "Integration Test Game"}`
	req := httptest.NewRequest(http.MethodPost, "/game", strings.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.CreateGame(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create game failed: expected %d, got %d", http.StatusCreated, rr.Code)
	}

	var createdGame models.Game
	if err := json.Unmarshal(rr.Body.Bytes(), &createdGame); err != nil {
		t.Fatalf("Failed to unmarshal created game: %v", err)
	}

	// 2. Get the game by ID
	req = httptest.NewRequest(http.MethodGet, "/game/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr = httptest.NewRecorder()
	handler.GetGame(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get game failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	// 3. Get all games
	req = httptest.NewRequest(http.MethodGet, "/games", nil)
	rr = httptest.NewRecorder()
	handler.GetAllGames(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get all games failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var games []models.Game
	if err := json.Unmarshal(rr.Body.Bytes(), &games); err != nil {
		t.Fatalf("Failed to unmarshal games: %v", err)
	}

	if len(games) != 1 {
		t.Errorf("Expected 1 game, got %d", len(games))
	}

	// 4. Get current game (using context)
	req = httptest.NewRequest(http.MethodGet, "/game/me", nil)
	req = req.WithContext(middleware.WithGame(req.Context(), &createdGame))
	rr = httptest.NewRecorder()
	handler.GetCurrentGame(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get current game failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	// 5. Delete the game
	req = httptest.NewRequest(http.MethodDelete, "/game/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr = httptest.NewRecorder()
	handler.DeleteGame(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Delete game failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	// 6. Verify game is deleted
	req = httptest.NewRequest(http.MethodGet, "/game/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr = httptest.NewRecorder()
	handler.GetGame(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected game to be deleted, got status %d", rr.Code)
	}
}

// Helper function to create JSON request body
func mustJSON(v interface{}) *bytes.Buffer {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return bytes.NewBuffer(b)
}
