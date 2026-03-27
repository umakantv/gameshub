package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gameshub/internal/database"
	"gameshub/internal/middleware"
	"gameshub/internal/models"
)

type PlayerHandler struct {
	db *database.DB
}

func NewPlayerHandler(db *database.DB) *PlayerHandler {
	return &PlayerHandler{db: db}
}

// getGameFromContext extracts the authenticated game from the request context
func getGameFromContext(r *http.Request) *models.Game {
	game, ok := r.Context().Value(middleware.GameContextKey).(*models.Game)
	if !ok {
		return nil
	}
	return game
}

// CreatePlayer handles POST /player - creates a new player for the authenticated game
func (h *PlayerHandler) CreatePlayer(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreatePlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Username == "" {
		respondWithError(w, http.StatusBadRequest, "username is required")
		return
	}

	// Check if player with same username already exists in this game
	existingPlayer, err := h.db.GetPlayerByUsername(game.ID, req.Username)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to check existing player")
		return
	}
	if existingPlayer != nil {
		respondWithError(w, http.StatusConflict, "player with this username already exists")
		return
	}

	// Create player
	player, err := h.db.CreatePlayer(game.ID, req.Username)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to create player")
		return
	}

	respondWithJSON(w, http.StatusCreated, player)
}

// GetPlayer handles GET /player/{id} - returns a specific player
func (h *PlayerHandler) GetPlayer(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid player id")
		return
	}

	player, err := h.db.GetPlayerByID(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player")
		return
	}

	if player == nil {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	// Verify player belongs to the authenticated game
	if player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	// Update last_seen
	_ = h.db.UpdatePlayerLastSeen(player.ID)

	respondWithJSON(w, http.StatusOK, player)
}

// GetPlayers handles GET /players - returns all players for the authenticated game
func (h *PlayerHandler) GetPlayers(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	players, err := h.db.GetPlayersByGameID(game.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get players")
		return
	}

	respondWithJSON(w, http.StatusOK, players)
}

// UpdatePlayer handles PUT /player/{id} - updates a player
func (h *PlayerHandler) UpdatePlayer(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid player id")
		return
	}

	// Check if player exists and belongs to the authenticated game
	existingPlayer, err := h.db.GetPlayerByID(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player")
		return
	}

	if existingPlayer == nil {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	if existingPlayer.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	var req models.UpdatePlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Username == "" {
		respondWithError(w, http.StatusBadRequest, "username is required")
		return
	}

	// Check if new username conflicts with another player in this game
	if req.Username != existingPlayer.Username {
		playerWithSameName, err := h.db.GetPlayerByUsername(game.ID, req.Username)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "failed to check username availability")
			return
		}
		if playerWithSameName != nil && playerWithSameName.ID != id {
			respondWithError(w, http.StatusConflict, "player with this username already exists")
			return
		}
	}

	// Update player
	player, err := h.db.UpdatePlayer(id, req.Username)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to update player")
		return
	}

	respondWithJSON(w, http.StatusOK, player)
}
