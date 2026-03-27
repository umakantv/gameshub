package database

import (
	"testing"

	"gameshub/internal/utils"
)

// TestCreatePlayer tests creating a player
func TestCreatePlayer(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create a game first
	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	player, err := db.CreatePlayer(game.ID, "testplayer")
	if err != nil {
		t.Fatalf("Failed to create player: %v", err)
	}

	if player.ID == 0 {
		t.Error("Expected player to have an ID")
	}

	if player.GameID != game.ID {
		t.Errorf("Expected game_id %d, got %d", game.ID, player.GameID)
	}

	if player.Username != "testplayer" {
		t.Errorf("Expected username 'testplayer', got '%s'", player.Username)
	}

	if player.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	if player.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}

	if player.LastSeen.IsZero() {
		t.Error("Expected LastSeen to be set")
	}
}

// TestGetPlayerByID tests retrieving a player by ID
func TestGetPlayerByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	created, _ := db.CreatePlayer(game.ID, "testplayer")

	retrieved, err := db.GetPlayerByID(created.ID)
	if err != nil {
		t.Fatalf("Failed to get player: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Expected to retrieve player")
	}

	if retrieved.ID != created.ID {
		t.Errorf("Expected ID %d, got %d", created.ID, retrieved.ID)
	}

	if retrieved.Username != created.Username {
		t.Errorf("Expected username '%s', got '%s'", created.Username, retrieved.Username)
	}
}

// TestGetPlayerByID_NotFound tests retrieving a non-existent player
func TestGetPlayerByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	player, err := db.GetPlayerByID(999)
	if err != nil {
		t.Fatalf("Failed to get player: %v", err)
	}

	if player != nil {
		t.Error("Expected nil for non-existent player")
	}
}

// TestGetPlayerByUsername tests retrieving a player by username
func TestGetPlayerByUsername(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	created, _ := db.CreatePlayer(game.ID, "testplayer")

	retrieved, err := db.GetPlayerByUsername(game.ID, "testplayer")
	if err != nil {
		t.Fatalf("Failed to get player: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Expected to retrieve player")
	}

	if retrieved.ID != created.ID {
		t.Errorf("Expected ID %d, got %d", created.ID, retrieved.ID)
	}
}

// TestGetPlayerByUsername_NotFound tests retrieving a player with non-existent username
func TestGetPlayerByUsername_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	player, err := db.GetPlayerByUsername(game.ID, "nonexistent")
	if err != nil {
		t.Fatalf("Failed to get player: %v", err)
	}

	if player != nil {
		t.Error("Expected nil for non-existent player")
	}
}

// TestGetPlayersByGameID tests retrieving all players for a game
func TestGetPlayersByGameID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	// Create multiple players
	db.CreatePlayer(game.ID, "player1")
	db.CreatePlayer(game.ID, "player2")
	db.CreatePlayer(game.ID, "player3")

	players, err := db.GetPlayersByGameID(game.ID)
	if err != nil {
		t.Fatalf("Failed to get players: %v", err)
	}

	if len(players) != 3 {
		t.Errorf("Expected 3 players, got %d", len(players))
	}
}

// TestGetPlayersByGameID_Empty tests retrieving players when none exist
func TestGetPlayersByGameID_Empty(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	players, err := db.GetPlayersByGameID(game.ID)
	if err != nil {
		t.Fatalf("Failed to get players: %v", err)
	}

	if len(players) != 0 {
		t.Errorf("Expected 0 players, got %d", len(players))
	}
}

// TestGetPlayersByGameID_OnlyOwnPlayers tests that only specified game's players are returned
func TestGetPlayersByGameID_OnlyOwnPlayers(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create two games
	apiKey1, _ := utils.GenerateAPIKey()
	apiSecret1, _ := utils.GenerateAPISecret()
	game1, _ := db.CreateGame("Game 1", apiKey1, apiSecret1)

	apiKey2, _ := utils.GenerateAPIKey()
	apiSecret2, _ := utils.GenerateAPISecret()
	game2, _ := db.CreateGame("Game 2", apiKey2, apiSecret2)

	// Create players in both games
	db.CreatePlayer(game1.ID, "game1player")
	db.CreatePlayer(game2.ID, "game2player1")
	db.CreatePlayer(game2.ID, "game2player2")

	// Get players for game2
	players, err := db.GetPlayersByGameID(game2.ID)
	if err != nil {
		t.Fatalf("Failed to get players: %v", err)
	}

	if len(players) != 2 {
		t.Errorf("Expected 2 players, got %d", len(players))
	}

	// Verify all returned players belong to game2
	for _, player := range players {
		if player.GameID != game2.ID {
			t.Errorf("Expected player game_id %d, got %d", game2.ID, player.GameID)
		}
	}
}

// TestUpdatePlayer tests updating a player
func TestUpdatePlayer(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	created, _ := db.CreatePlayer(game.ID, "oldname")

	updated, err := db.UpdatePlayer(created.ID, "newname")
	if err != nil {
		t.Fatalf("Failed to update player: %v", err)
	}

	if updated.Username != "newname" {
		t.Errorf("Expected username 'newname', got '%s'", updated.Username)
	}

	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Error("Expected UpdatedAt to be updated")
	}
}

// TestUpdatePlayer_NotFound tests updating a non-existent player
func TestUpdatePlayer_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, err := db.UpdatePlayer(999, "newname")
	if err == nil {
		t.Error("Expected error when updating non-existent player")
	}

	if err.Error() != "player not found" {
		t.Errorf("Expected error 'player not found', got '%s'", err.Error())
	}
}

// TestUpdatePlayerLastSeen tests updating player's last_seen timestamp
func TestUpdatePlayerLastSeen(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	created, _ := db.CreatePlayer(game.ID, "testplayer")
	originalLastSeen := created.LastSeen

	// Wait a bit to ensure time difference
	// (In real test this might be too fast, but the function should work)
	err := db.UpdatePlayerLastSeen(created.ID)
	if err != nil {
		t.Fatalf("Failed to update last_seen: %v", err)
	}

	// Verify last_seen was updated
	retrieved, _ := db.GetPlayerByID(created.ID)
	if retrieved.LastSeen.Equal(originalLastSeen) {
		t.Error("Expected LastSeen to be updated")
	}
}

// TestDuplicateUsernameSameGame tests that duplicate usernames are not allowed in the same game
func TestDuplicateUsernameSameGame(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	_, err := db.CreatePlayer(game.ID, "uniqueuser")
	if err != nil {
		t.Fatalf("Failed to create first player: %v", err)
	}

	// Try to create another player with same username in same game
	_, err = db.CreatePlayer(game.ID, "uniqueuser")
	if err == nil {
		t.Error("Expected error when creating player with duplicate username in same game")
	}
}

// TestSameUsernameDifferentGames tests that same username can exist in different games
func TestSameUsernameDifferentGames(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create two games
	apiKey1, _ := utils.GenerateAPIKey()
	apiSecret1, _ := utils.GenerateAPISecret()
	game1, _ := db.CreateGame("Game 1", apiKey1, apiSecret1)

	apiKey2, _ := utils.GenerateAPIKey()
	apiSecret2, _ := utils.GenerateAPISecret()
	game2, _ := db.CreateGame("Game 2", apiKey2, apiSecret2)

	// Create player with same username in both games
	player1, err := db.CreatePlayer(game1.ID, "sharedname")
	if err != nil {
		t.Fatalf("Failed to create player in game1: %v", err)
	}

	player2, err := db.CreatePlayer(game2.ID, "sharedname")
	if err != nil {
		t.Fatalf("Failed to create player in game2: %v", err)
	}

	if player1.GameID != game1.ID {
		t.Errorf("Expected player1 game_id %d, got %d", game1.ID, player1.GameID)
	}

	if player2.GameID != game2.ID {
		t.Errorf("Expected player2 game_id %d, got %d", game2.ID, player2.GameID)
	}
}

// TestPlayerIntegration_CRUD tests a full player CRUD workflow
func TestPlayerIntegration_CRUD(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create a game
	apiKey, _ := utils.GenerateAPIKey()
	apiSecret, _ := utils.GenerateAPISecret()
	game, _ := db.CreateGame("Test Game", apiKey, apiSecret)

	// Create
	player, err := db.CreatePlayer(game.ID, "crudplayer")
	if err != nil {
		t.Fatalf("Failed to create player: %v", err)
	}

	// Read by ID
	retrieved, err := db.GetPlayerByID(player.ID)
	if err != nil {
		t.Fatalf("Failed to get player: %v", err)
	}
	if retrieved.Username != "crudplayer" {
		t.Errorf("Expected username 'crudplayer', got '%s'", retrieved.Username)
	}

	// Read by username
	byUsername, err := db.GetPlayerByUsername(game.ID, "crudplayer")
	if err != nil {
		t.Fatalf("Failed to get player by username: %v", err)
	}
	if byUsername.ID != player.ID {
		t.Errorf("Expected ID %d, got %d", player.ID, byUsername.ID)
	}

	// Get all players
	players, err := db.GetPlayersByGameID(game.ID)
	if err != nil {
		t.Fatalf("Failed to get players: %v", err)
	}
	if len(players) != 1 {
		t.Errorf("Expected 1 player, got %d", len(players))
	}

	// Update
	updated, err := db.UpdatePlayer(player.ID, "updatedname")
	if err != nil {
		t.Fatalf("Failed to update player: %v", err)
	}
	if updated.Username != "updatedname" {
		t.Errorf("Expected username 'updatedname', got '%s'", updated.Username)
	}

	// Update last_seen
	err = db.UpdatePlayerLastSeen(player.ID)
	if err != nil {
		t.Fatalf("Failed to update last_seen: %v", err)
	}

	// Verify player still exists and has updated data
	final, _ := db.GetPlayerByID(player.ID)
	if final.Username != "updatedname" {
		t.Errorf("Expected final username 'updatedname', got '%s'", final.Username)
	}
}
