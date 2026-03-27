package handlers

import (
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

// setupPlayerTest creates a test game and returns handler, db, and game
func setupPlayerTest(t *testing.T) (*PlayerHandler, *database.DB, *models.Game) {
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

	handler := NewPlayerHandler(db)
	return handler, db, game
}

// createTestPlayer creates a player for testing
func createTestPlayer(t *testing.T, db *database.DB, gameID int64, username string) *models.Player {
	player, err := db.CreatePlayer(gameID, username)
	if err != nil {
		t.Fatalf("Failed to create test player: %v", err)
	}
	return player
}

// requestWithGame creates a request with the game in context
func requestWithGame(req *http.Request, game *models.Game) *http.Request {
	return req.WithContext(middleware.WithGame(req.Context(), game))
}

// TestCreatePlayer_Success tests successful player creation
func TestCreatePlayer_Success(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	reqBody := `{"username": "testplayer"}`
	req := httptest.NewRequest(http.MethodPost, "/player", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreatePlayer(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var response models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Username != "testplayer" {
		t.Errorf("Expected username 'testplayer', got '%s'", response.Username)
	}

	if response.GameID != game.ID {
		t.Errorf("Expected game_id %d, got %d", game.ID, response.GameID)
	}

	if response.ID == 0 {
		t.Error("Expected non-zero ID")
	}
}

// TestCreatePlayer_NoAuth tests player creation without authentication
func TestCreatePlayer_NoAuth(t *testing.T) {
	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	handler := NewPlayerHandler(db)

	reqBody := `{"username": "testplayer"}`
	req := httptest.NewRequest(http.MethodPost, "/player", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	// No game in context
	rr := httptest.NewRecorder()

	handler.CreatePlayer(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}
}

// TestCreatePlayer_MissingUsername tests player creation with missing username
func TestCreatePlayer_MissingUsername(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	reqBody := `{}`
	req := httptest.NewRequest(http.MethodPost, "/player", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreatePlayer(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["error"] != "username is required" {
		t.Errorf("Expected error 'username is required', got '%s'", response["error"])
	}
}

// TestCreatePlayer_InvalidJSON tests player creation with invalid JSON
func TestCreatePlayer_InvalidJSON(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	reqBody := `invalid json`
	req := httptest.NewRequest(http.MethodPost, "/player", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreatePlayer(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestCreatePlayer_DuplicateUsername tests player creation with duplicate username
func TestCreatePlayer_DuplicateUsername(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	// Create first player
	createTestPlayer(t, db, game.ID, "uniqueplayer")

	// Try to create second player with same username
	reqBody := `{"username": "uniqueplayer"}`
	req := httptest.NewRequest(http.MethodPost, "/player", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.CreatePlayer(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("Expected status %d, got %d", http.StatusConflict, rr.Code)
	}
}

// TestCreatePlayer_SameUsernameDifferentGame tests that same username can exist in different games
func TestCreatePlayer_SameUsernameDifferentGame(t *testing.T) {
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

	handler := NewPlayerHandler(db)

	// Create player in first game
	createTestPlayer(t, db, game1.ID, "sharedname")

	// Create player with same username in second game (should succeed)
	reqBody := `{"username": "sharedname"}`
	req := httptest.NewRequest(http.MethodPost, "/player", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game2)
	rr := httptest.NewRecorder()

	handler.CreatePlayer(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var response models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.GameID != game2.ID {
		t.Errorf("Expected game_id %d, got %d", game2.ID, response.GameID)
	}
}

// TestGetPlayer_Success tests getting a specific player
func TestGetPlayer_Success(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	player := createTestPlayer(t, db, game.ID, "testplayer")

	req := httptest.NewRequest(http.MethodGet, "/player/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetPlayer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Username != "testplayer" {
		t.Errorf("Expected username 'testplayer', got '%s'", response.Username)
	}

	if response.ID != player.ID {
		t.Errorf("Expected ID %d, got %d", player.ID, response.ID)
	}
}

// TestGetPlayer_NotFound tests getting a non-existent player
func TestGetPlayer_NotFound(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/player/999", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "999"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetPlayer(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestGetPlayer_WrongGame tests getting a player from a different game
func TestGetPlayer_WrongGame(t *testing.T) {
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

	handler := NewPlayerHandler(db)

	// Create player in game1
	player := createTestPlayer(t, db, game1.ID, "player1")

	// Try to access player from game2
	req := httptest.NewRequest(http.MethodGet, "/player/"+string(rune('0'+byte(player.ID))), nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game2)
	rr := httptest.NewRecorder()

	handler.GetPlayer(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestGetPlayer_InvalidID tests getting a player with invalid ID
func TestGetPlayer_InvalidID(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/player/invalid", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "invalid"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetPlayer(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestGetPlayer_NoAuth tests getting a player without authentication
func TestGetPlayer_NoAuth(t *testing.T) {
	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	handler := NewPlayerHandler(db)

	req := httptest.NewRequest(http.MethodGet, "/player/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	// No game in context
	rr := httptest.NewRecorder()

	handler.GetPlayer(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}
}

// TestGetPlayers_Success tests getting all players for a game
func TestGetPlayers_Success(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	// Create multiple players
	createTestPlayer(t, db, game.ID, "player1")
	createTestPlayer(t, db, game.ID, "player2")
	createTestPlayer(t, db, game.ID, "player3")

	req := httptest.NewRequest(http.MethodGet, "/players", nil)
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetPlayers(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 3 {
		t.Errorf("Expected 3 players, got %d", len(response))
	}
}

// TestGetPlayers_Empty tests getting players when none exist
func TestGetPlayers_Empty(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	req := httptest.NewRequest(http.MethodGet, "/players", nil)
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.GetPlayers(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var response []models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 0 {
		t.Errorf("Expected 0 players, got %d", len(response))
	}
}

// TestGetPlayers_NoAuth tests getting players without authentication
func TestGetPlayers_NoAuth(t *testing.T) {
	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	handler := NewPlayerHandler(db)

	req := httptest.NewRequest(http.MethodGet, "/players", nil)
	// No game in context
	rr := httptest.NewRecorder()

	handler.GetPlayers(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}
}

// TestGetPlayers_OnlyOwnPlayers tests that only own game's players are returned
func TestGetPlayers_OnlyOwnPlayers(t *testing.T) {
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

	handler := NewPlayerHandler(db)

	// Create players in both games
	createTestPlayer(t, db, game1.ID, "game1player")
	createTestPlayer(t, db, game2.ID, "game2player1")
	createTestPlayer(t, db, game2.ID, "game2player2")

	// Get players for game2
	req := httptest.NewRequest(http.MethodGet, "/players", nil)
	req = requestWithGame(req, game2)
	rr := httptest.NewRecorder()

	handler.GetPlayers(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response []models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Expected 2 players, got %d", len(response))
	}

	// Verify all returned players belong to game2
	for _, player := range response {
		if player.GameID != game2.ID {
			t.Errorf("Expected player game_id %d, got %d", game2.ID, player.GameID)
		}
	}
}

// TestUpdatePlayer_Success tests successful player update
func TestUpdatePlayer_Success(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	player := createTestPlayer(t, db, game.ID, "oldname")

	reqBody := `{"username": "newname"}`
	req := httptest.NewRequest(http.MethodPut, "/player/1", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Username != "newname" {
		t.Errorf("Expected username 'newname', got '%s'", response.Username)
	}

	if response.ID != player.ID {
		t.Errorf("Expected ID %d, got %d", player.ID, response.ID)
	}
}

// TestUpdatePlayer_NotFound tests updating a non-existent player
func TestUpdatePlayer_NotFound(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	reqBody := `{"username": "newname"}`
	req := httptest.NewRequest(http.MethodPut, "/player/999", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "999"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestUpdatePlayer_WrongGame tests updating a player from a different game
func TestUpdatePlayer_WrongGame(t *testing.T) {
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

	handler := NewPlayerHandler(db)

	// Create player in game1
	createTestPlayer(t, db, game1.ID, "player1")

	// Try to update player from game2
	reqBody := `{"username": "hackedname"}`
	req := httptest.NewRequest(http.MethodPut, "/player/1", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game2)
	rr := httptest.NewRecorder()

	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

// TestUpdatePlayer_DuplicateUsername tests updating to a duplicate username
func TestUpdatePlayer_DuplicateUsername(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	// Create two players
	createTestPlayer(t, db, game.ID, "player1")
	player2 := createTestPlayer(t, db, game.ID, "player2")

	// Try to update player2 to player1's username
	reqBody := `{"username": "player1"}`
	req := httptest.NewRequest(http.MethodPut, "/player/"+string(rune('0'+byte(player2.ID))), strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "2"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("Expected status %d, got %d", http.StatusConflict, rr.Code)
	}
}

// TestUpdatePlayer_SameUsername tests updating with the same username (should succeed)
func TestUpdatePlayer_SameUsername(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	player := createTestPlayer(t, db, game.ID, "samename")

	// Update with same username
	reqBody := `{"username": "samename"}`
	req := httptest.NewRequest(http.MethodPut, "/player/1", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var response models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Username != "samename" {
		t.Errorf("Expected username 'samename', got '%s'", response.Username)
	}

	if response.ID != player.ID {
		t.Errorf("Expected ID %d, got %d", player.ID, response.ID)
	}
}

// TestUpdatePlayer_MissingUsername tests updating with missing username
func TestUpdatePlayer_MissingUsername(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	createTestPlayer(t, db, game.ID, "player1")

	reqBody := `{}`
	req := httptest.NewRequest(http.MethodPut, "/player/1", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestUpdatePlayer_InvalidID tests updating with invalid ID
func TestUpdatePlayer_InvalidID(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	reqBody := `{"username": "newname"}`
	req := httptest.NewRequest(http.MethodPut, "/player/invalid", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "invalid"})
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()

	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestUpdatePlayer_NoAuth tests updating without authentication
func TestUpdatePlayer_NoAuth(t *testing.T) {
	db, err := database.New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer db.Close()

	handler := NewPlayerHandler(db)

	reqBody := `{"username": "newname"}`
	req := httptest.NewRequest(http.MethodPut, "/player/1", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	// No game in context
	rr := httptest.NewRecorder()

	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}
}

// TestPlayerIntegration_FullWorkflow tests a complete player workflow
func TestPlayerIntegration_FullWorkflow(t *testing.T) {
	handler, db, game := setupPlayerTest(t)
	defer db.Close()

	// 1. Create a player
	createBody := `{"username": "workflowplayer"}`
	req := httptest.NewRequest(http.MethodPost, "/player", strings.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	req = requestWithGame(req, game)
	rr := httptest.NewRecorder()
	handler.CreatePlayer(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("Create player failed: expected %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var createdPlayer models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &createdPlayer); err != nil {
		t.Fatalf("Failed to unmarshal created player: %v", err)
	}

	// 2. Get the player
	req = httptest.NewRequest(http.MethodGet, "/player/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetPlayer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get player failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	// 3. Get all players
	req = httptest.NewRequest(http.MethodGet, "/players", nil)
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetPlayers(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get players failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var players []models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &players); err != nil {
		t.Fatalf("Failed to unmarshal players: %v", err)
	}

	if len(players) != 1 {
		t.Errorf("Expected 1 player, got %d", len(players))
	}

	// 4. Update the player
	updateBody := `{"username": "updatedname"}`
	req = httptest.NewRequest(http.MethodPut, "/player/1", strings.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.UpdatePlayer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Update player failed: expected %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var updatedPlayer models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &updatedPlayer); err != nil {
		t.Fatalf("Failed to unmarshal updated player: %v", err)
	}

	if updatedPlayer.Username != "updatedname" {
		t.Errorf("Expected username 'updatedname', got '%s'", updatedPlayer.Username)
	}

	// Verify updated_at is different from created_at (or at least set)
	if updatedPlayer.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}

	// 5. Verify we can still get the player with new name
	req = httptest.NewRequest(http.MethodGet, "/player/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	req = requestWithGame(req, game)
	rr = httptest.NewRecorder()
	handler.GetPlayer(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Get updated player failed: expected %d, got %d", http.StatusOK, rr.Code)
	}

	var retrievedPlayer models.Player
	if err := json.Unmarshal(rr.Body.Bytes(), &retrievedPlayer); err != nil {
		t.Fatalf("Failed to unmarshal retrieved player: %v", err)
	}

	if retrievedPlayer.Username != "updatedname" {
		t.Errorf("Expected username 'updatedname', got '%s'", retrievedPlayer.Username)
	}
}
