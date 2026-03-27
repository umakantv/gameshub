package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gameshub/internal/database"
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

// TestAuthMiddleware_Success tests successful authentication
func TestAuthMiddleware_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	game := createTestGame(t, db, "Test Game")

	middleware := AuthMiddleware(db)
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check that game is in context
		ctxGame, ok := r.Context().Value(GameContextKey).(*models.Game)
		if !ok {
			t.Error("Expected game to be in context")
		}
		if ctxGame.ID != game.ID {
			t.Errorf("Expected game ID %d, got %d", game.ID, ctxGame.ID)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+game.APIKey+":"+game.APISecret)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

// TestAuthMiddleware_MissingHeader tests authentication with missing header
func TestAuthMiddleware_MissingHeader(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	middleware := AuthMiddleware(db)
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}

	body := rr.Body.String()
	if !contains(body, "missing authorization header") {
		t.Errorf("Expected error message 'missing authorization header', got '%s'", body)
	}
}

// TestAuthMiddleware_InvalidFormat tests authentication with invalid format
func TestAuthMiddleware_InvalidFormat(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	middleware := AuthMiddleware(db)
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Basic somecredentials")
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}

	body := rr.Body.String()
	if !contains(body, "invalid authorization format") {
		t.Errorf("Expected error message 'invalid authorization format', got '%s'", body)
	}
}

// TestAuthMiddleware_InvalidCredentialsFormat tests authentication with invalid credentials format
func TestAuthMiddleware_InvalidCredentialsFormat(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	middleware := AuthMiddleware(db)
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer onlykeynosecret")
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}

	body := rr.Body.String()
	if !contains(body, "invalid credentials format") {
		t.Errorf("Expected error message 'invalid credentials format', got '%s'", body)
	}
}

// TestAuthMiddleware_InvalidAPIKey tests authentication with invalid API key
func TestAuthMiddleware_InvalidAPIKey(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	middleware := AuthMiddleware(db)
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalidkey:invalidsecret")
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}

	body := rr.Body.String()
	if !contains(body, "invalid credentials") {
		t.Errorf("Expected error message 'invalid credentials', got '%s'", body)
	}
}

// TestAuthMiddleware_InvalidAPISecret tests authentication with invalid API secret
func TestAuthMiddleware_InvalidAPISecret(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	game := createTestGame(t, db, "Test Game")

	middleware := AuthMiddleware(db)
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+game.APIKey+":wrongsecret")
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}

	body := rr.Body.String()
	if !contains(body, "invalid credentials") {
		t.Errorf("Expected error message 'invalid credentials', got '%s'", body)
	}
}

// TestWithGame tests the WithGame helper function
func TestWithGame(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	game := createTestGame(t, db, "Test Game")

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	ctx := WithGame(req.Context(), game)
	req = req.WithContext(ctx)

	ctxGame, ok := req.Context().Value(GameContextKey).(*models.Game)
	if !ok {
		t.Error("Expected game to be in context")
	}

	if ctxGame.ID != game.ID {
		t.Errorf("Expected game ID %d, got %d", game.ID, ctxGame.ID)
	}

	if ctxGame.Name != game.Name {
		t.Errorf("Expected game name '%s', got '%s'", game.Name, ctxGame.Name)
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
