package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gameshub/internal/database"
	"gameshub/internal/models"
)

type ScoreboardHandler struct {
	db *database.DB
}

func NewScoreboardHandler(db *database.DB) *ScoreboardHandler {
	return &ScoreboardHandler{db: db}
}

// CreateScoreboard handles POST /scoreboard - creates a new scoreboard
func (h *ScoreboardHandler) CreateScoreboard(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateScoreboardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "name is required")
		return
	}

	// Check if scoreboard with same name already exists for this game
	existing, err := h.db.GetScoreboardByName(game.ID, req.Name)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to check existing scoreboard")
		return
	}
	if existing != nil {
		respondWithError(w, http.StatusConflict, "scoreboard with this name already exists")
		return
	}

	scoreboard, err := h.db.CreateScoreboard(game.ID, req.Name, req.Description)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to create scoreboard")
		return
	}

	respondWithJSON(w, http.StatusCreated, scoreboard)
}

// GetScoreboard handles GET /scoreboard/{id} - returns a specific scoreboard
func (h *ScoreboardHandler) GetScoreboard(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid scoreboard id")
		return
	}

	scoreboard, err := h.db.GetScoreboardByID(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scoreboard")
		return
	}

	if scoreboard == nil {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}

	// Verify scoreboard belongs to the authenticated game
	if scoreboard.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}

	respondWithJSON(w, http.StatusOK, scoreboard)
}

// GetScoreboards handles GET /scoreboards - returns all scoreboards for the game
func (h *ScoreboardHandler) GetScoreboards(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	scoreboards, err := h.db.GetScoreboardsByGameID(game.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scoreboards")
		return
	}

	respondWithJSON(w, http.StatusOK, scoreboards)
}

// UpdateScoreboard handles PUT /scoreboard/{id} - updates a scoreboard
func (h *ScoreboardHandler) UpdateScoreboard(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid scoreboard id")
		return
	}

	// Check if scoreboard exists and belongs to the game
	existing, err := h.db.GetScoreboardByID(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scoreboard")
		return
	}

	if existing == nil {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}

	if existing.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}

	var req models.UpdateScoreboardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Use existing values if not provided
	name := existing.Name
	if req.Name != "" {
		name = req.Name
	}

	description := existing.Description
	if req.Description != "" {
		description = req.Description
	}

	// Check for name conflict if changing name
	if req.Name != "" && req.Name != existing.Name {
		conflict, err := h.db.GetScoreboardByName(game.ID, req.Name)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "failed to check name availability")
			return
		}
		if conflict != nil {
			respondWithError(w, http.StatusConflict, "scoreboard with this name already exists")
			return
		}
	}

	scoreboard, err := h.db.UpdateScoreboard(id, name, description)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to update scoreboard")
		return
	}

	respondWithJSON(w, http.StatusOK, scoreboard)
}
