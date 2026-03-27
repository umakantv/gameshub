package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gameshub/internal/database"
	"gameshub/internal/middleware"
	"gameshub/internal/models"
	"gameshub/internal/utils"
)

type GameHandler struct {
	db *database.DB
}

func NewGameHandler(db *database.DB) *GameHandler {
	return &GameHandler{db: db}
}

// CreateGame handles POST /game - creates a new game with auto-generated API credentials
func (h *GameHandler) CreateGame(w http.ResponseWriter, r *http.Request) {
	var req models.CreateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "name is required")
		return
	}

	// Generate API credentials
	apiKey, err := utils.GenerateAPIKey()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to generate API key")
		return
	}

	apiSecret, err := utils.GenerateAPISecret()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to generate API secret")
		return
	}

	// Create game in database
	game, err := h.db.CreateGame(req.Name, apiKey, apiSecret)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to create game")
		return
	}

	respondWithJSON(w, http.StatusCreated, game)
}

// GetGame handles GET /game/{id} - returns a specific game (requires authentication)
func (h *GameHandler) GetGame(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid game id")
		return
	}

	game, err := h.db.GetGameByID(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get game")
		return
	}

	if game == nil {
		respondWithError(w, http.StatusNotFound, "game not found")
		return
	}

	respondWithJSON(w, http.StatusOK, game)
}

// GetAllGames handles GET /games - returns all games (requires authentication)
func (h *GameHandler) GetAllGames(w http.ResponseWriter, r *http.Request) {
	games, err := h.db.GetAllGames()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get games")
		return
	}

	respondWithJSON(w, http.StatusOK, games)
}

// DeleteGame handles DELETE /game/{id} - deletes a game (requires authentication)
func (h *GameHandler) DeleteGame(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid game id")
		return
	}

	if err := h.db.DeleteGame(id); err != nil {
		respondWithError(w, http.StatusNotFound, "game not found")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "game deleted successfully"})
}

// GetCurrentGame handles GET /game/me - returns the current authenticated game
func (h *GameHandler) GetCurrentGame(w http.ResponseWriter, r *http.Request) {
	game, ok := r.Context().Value(middleware.GameContextKey).(*models.Game)
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "failed to get game from context")
		return
	}

	respondWithJSON(w, http.StatusOK, game)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}
