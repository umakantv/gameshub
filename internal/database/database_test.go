package database

import (
	"testing"

	"gameshub/internal/utils"
)

// setupTestDB creates an in-memory database for testing
func setupTestDB(t *testing.T) *DB {
	db, err := New(":memory:", "development")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	return db
}

// TestNew tests database initialization
func TestNew(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	if db == nil {
		t.Error("Expected database to be created")
	}

	if db.conn == nil {
		t.Error("Expected database connection to be established")
	}
}

// TestCreateGame tests creating a game
func TestCreateGame(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()

	game, err := db.CreateGame("Test Game", apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create game: %v", err)
	}

	if game.ID == 0 {
		t.Error("Expected game to have an ID")
	}

	if game.Name != "Test Game" {
		t.Errorf("Expected name 'Test Game', got '%s'", game.Name)
	}

	if game.APIKey != apiKey {
		t.Errorf("Expected API key '%s', got '%s'", apiKey, game.APIKey)
	}

	if game.APISecret != apiSecret {
		t.Errorf("Expected API secret '%s', got '%s'", apiSecret, game.APISecret)
	}
}

// TestGetGameByID tests retrieving a game by ID
func TestGetGameByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()

	created, err := db.CreateGame("Test Game", apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create game: %v", err)
	}

	retrieved, err := db.GetGameByID(created.ID)
	if err != nil {
		t.Fatalf("Failed to get game: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Expected to retrieve game")
	}

	if retrieved.ID != created.ID {
		t.Errorf("Expected ID %d, got %d", created.ID, retrieved.ID)
	}

	if retrieved.Name != created.Name {
		t.Errorf("Expected name '%s', got '%s'", created.Name, retrieved.Name)
	}
}

// TestGetGameByID_NotFound tests retrieving a non-existent game
func TestGetGameByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	game, err := db.GetGameByID(999)
	if err != nil {
		t.Fatalf("Failed to get game: %v", err)
	}

	if game != nil {
		t.Error("Expected nil for non-existent game")
	}
}

// TestGetGameByAPIKey tests retrieving a game by API key
func TestGetGameByAPIKey(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()

	created, err := db.CreateGame("Test Game", apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create game: %v", err)
	}

	retrieved, err := db.GetGameByAPIKey(apiKey)
	if err != nil {
		t.Fatalf("Failed to get game: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Expected to retrieve game")
	}

	if retrieved.ID != created.ID {
		t.Errorf("Expected ID %d, got %d", created.ID, retrieved.ID)
	}

	if retrieved.APIKey != apiKey {
		t.Errorf("Expected API key '%s', got '%s'", apiKey, retrieved.APIKey)
	}
}

// TestGetGameByAPIKey_NotFound tests retrieving a game with non-existent API key
func TestGetGameByAPIKey_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	game, err := db.GetGameByAPIKey("nonexistentkey")
	if err != nil {
		t.Fatalf("Failed to get game: %v", err)
	}

	if game != nil {
		t.Error("Expected nil for non-existent API key")
	}
}

// TestGetAllGames tests retrieving all games
func TestGetAllGames(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create multiple games
	apiKey1, _ := utils.GenerateAPIKey()
	apiSecret1, _ := utils.GenerateAPISecret()
	_, err := db.CreateGame("Game 1", apiKey1, apiSecret1)
	if err != nil {
		t.Fatalf("Failed to create game 1: %v", err)
	}

	apiKey2, _ := utils.GenerateAPIKey()
	apiSecret2, _ := utils.GenerateAPISecret()
	_, err = db.CreateGame("Game 2", apiKey2, apiSecret2)
	if err != nil {
		t.Fatalf("Failed to create game 2: %v", err)
	}

	games, err := db.GetAllGames()
	if err != nil {
		t.Fatalf("Failed to get games: %v", err)
	}

	if len(games) != 2 {
		t.Errorf("Expected 2 games, got %d", len(games))
	}

	// Verify order (newest first)
	if games[0].Name != "Game 2" {
		t.Errorf("Expected first game to be 'Game 2', got '%s'", games[0].Name)
	}

	if games[1].Name != "Game 1" {
		t.Errorf("Expected second game to be 'Game 1', got '%s'", games[1].Name)
	}
}

// TestGetAllGames_Empty tests retrieving all games when none exist
func TestGetAllGames_Empty(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	games, err := db.GetAllGames()
	if err != nil {
		t.Fatalf("Failed to get games: %v", err)
	}

	if len(games) != 0 {
		t.Errorf("Expected 0 games, got %d", len(games))
	}
}

// TestDeleteGame tests deleting a game
func TestDeleteGame(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()

	created, err := db.CreateGame("Game to Delete", apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create game: %v", err)
	}

	err = db.DeleteGame(created.ID)
	if err != nil {
		t.Fatalf("Failed to delete game: %v", err)
	}

	// Verify game is deleted
	game, err := db.GetGameByID(created.ID)
	if err != nil {
		t.Fatalf("Failed to get game after delete: %v", err)
	}

	if game != nil {
		t.Error("Expected game to be deleted")
	}
}

// TestDeleteGame_NotFound tests deleting a non-existent game
func TestDeleteGame_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	err := db.DeleteGame(999)
	if err == nil {
		t.Error("Expected error when deleting non-existent game")
	}

	if err.Error() != "game not found" {
		t.Errorf("Expected error 'game not found', got '%s'", err.Error())
	}
}

// TestDuplicateAPIKey tests that duplicate API keys are not allowed
func TestDuplicateAPIKey(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret1, _ := utils.GenerateAPISecret()
	apiSecret2, _ := utils.GenerateAPISecret()

	_, err := db.CreateGame("Game 1", apiKey, apiSecret1)
	if err != nil {
		t.Fatalf("Failed to create first game: %v", err)
	}

	// Try to create another game with the same API key
	_, err = db.CreateGame("Game 2", apiKey, apiSecret2)
	if err == nil {
		t.Error("Expected error when creating game with duplicate API key")
	}
}

// TestIntegration_CRUD tests a full CRUD workflow
func TestIntegration_CRUD(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create
	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, err := db.CreateGame("CRUD Test Game", apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create game: %v", err)
	}

	// Read
	retrieved, err := db.GetGameByID(game.ID)
	if err != nil {
		t.Fatalf("Failed to get game: %v", err)
	}
	if retrieved.Name != "CRUD Test Game" {
		t.Errorf("Expected name 'CRUD Test Game', got '%s'", retrieved.Name)
	}

	// Read by API key
	byAPIKey, err := db.GetGameByAPIKey(apiKey)
	if err != nil {
		t.Fatalf("Failed to get game by API key: %v", err)
	}
	if byAPIKey.ID != game.ID {
		t.Errorf("Expected ID %d, got %d", game.ID, byAPIKey.ID)
	}

	// Get all games
	games, err := db.GetAllGames()
	if err != nil {
		t.Fatalf("Failed to get all games: %v", err)
	}
	if len(games) != 1 {
		t.Errorf("Expected 1 game, got %d", len(games))
	}

	// Delete
	err = db.DeleteGame(game.ID)
	if err != nil {
		t.Fatalf("Failed to delete game: %v", err)
	}

	// Verify deletion
	deleted, err := db.GetGameByID(game.ID)
	if err != nil {
		t.Fatalf("Failed to check deleted game: %v", err)
	}
	if deleted != nil {
		t.Error("Expected game to be deleted")
	}
}
