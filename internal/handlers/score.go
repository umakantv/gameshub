package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gameshub/internal/database"
	"gameshub/internal/models"
)

type ScoreHandler struct {
	db *database.DB
}

func NewScoreHandler(db *database.DB) *ScoreHandler {
	return &ScoreHandler{db: db}
}

// CreateScore handles POST /scoreboard/{id}/score - creates a score for a player
func (h *ScoreHandler) CreateScore(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	scoreboardIDStr := vars["id"]

	scoreboardID, err := strconv.ParseInt(scoreboardIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid scoreboard id")
		return
	}

	// Verify scoreboard exists and belongs to the game
	scoreboard, err := h.db.GetScoreboardByID(scoreboardID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scoreboard")
		return
	}
	if scoreboard == nil {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}
	if scoreboard.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}

	var req models.CreateScoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.PlayerID == 0 {
		respondWithError(w, http.StatusBadRequest, "player_id is required")
		return
	}

	// Verify player exists and belongs to the game
	player, err := h.db.GetPlayerByID(req.PlayerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player")
		return
	}
	if player == nil {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}
	if player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	// Check if score already exists for this player on this scoreboard
	existing, err := h.db.GetScore(scoreboardID, req.PlayerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to check existing score")
		return
	}
	if existing != nil {
		respondWithError(w, http.StatusConflict, "score already exists for this player on this scoreboard. Use PUT to update")
		return
	}

	score, err := h.db.CreateScore(scoreboardID, req.PlayerID, req.Score)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to create score")
		return
	}

	respondWithJSON(w, http.StatusCreated, score)
}

// GetScore handles GET /score/{id} - returns a specific score
func (h *ScoreHandler) GetScore(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid score id")
		return
	}

	score, err := h.db.GetScoreByID(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get score")
		return
	}
	if score == nil {
		respondWithError(w, http.StatusNotFound, "score not found")
		return
	}

	// Verify the score belongs to a scoreboard in this game
	scoreboard, err := h.db.GetScoreboardByID(score.ScoreboardID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scoreboard")
		return
	}
	if scoreboard == nil || scoreboard.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "score not found")
		return
	}

	respondWithJSON(w, http.StatusOK, score)
}

// GetScoresByScoreboard handles GET /scoreboard/{id}/scores - returns leaderboard for a scoreboard
func (h *ScoreHandler) GetScoresByScoreboard(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	scoreboardIDStr := vars["id"]

	scoreboardID, err := strconv.ParseInt(scoreboardIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid scoreboard id")
		return
	}

	// Verify scoreboard exists and belongs to the game
	scoreboard, err := h.db.GetScoreboardByID(scoreboardID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scoreboard")
		return
	}
	if scoreboard == nil {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}
	if scoreboard.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}

	scores, err := h.db.GetScoresByScoreboard(scoreboardID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scores")
		return
	}

	respondWithJSON(w, http.StatusOK, scores)
}

// GetScoresByPlayer handles GET /player/{id}/scores - returns all scores for a player
func (h *ScoreHandler) GetScoresByPlayer(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	playerIDStr := vars["id"]

	playerID, err := strconv.ParseInt(playerIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid player id")
		return
	}

	// Verify player exists and belongs to the game
	player, err := h.db.GetPlayerByID(playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player")
		return
	}
	if player == nil {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}
	if player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	scores, err := h.db.GetScoresByPlayer(playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scores")
		return
	}

	respondWithJSON(w, http.StatusOK, scores)
}

// UpdateScore handles PUT /scoreboard/{id}/score - updates a player's score
func (h *ScoreHandler) UpdateScore(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	scoreboardIDStr := vars["id"]

	scoreboardID, err := strconv.ParseInt(scoreboardIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid scoreboard id")
		return
	}

	// Verify scoreboard exists and belongs to the game
	scoreboard, err := h.db.GetScoreboardByID(scoreboardID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scoreboard")
		return
	}
	if scoreboard == nil {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}
	if scoreboard.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}

	var req models.UpdateScoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Get player_id from query parameter
	playerIDStr := r.URL.Query().Get("player_id")
	if playerIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "player_id query parameter is required")
		return
	}

	playerID, err := strconv.ParseInt(playerIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid player_id")
		return
	}

	// Verify player exists and belongs to the game
	player, err := h.db.GetPlayerByID(playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player")
		return
	}
	if player == nil {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}
	if player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	// Check if score exists
	existing, err := h.db.GetScore(scoreboardID, playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to check existing score")
		return
	}
	if existing == nil {
		respondWithError(w, http.StatusNotFound, "score not found for this player on this scoreboard")
		return
	}

	score, err := h.db.UpdateScore(scoreboardID, playerID, req.Score)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to update score")
		return
	}

	respondWithJSON(w, http.StatusOK, score)
}

// DeleteScore handles DELETE /scoreboard/{id}/score - deletes a player's score
func (h *ScoreHandler) DeleteScore(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	scoreboardIDStr := vars["id"]

	scoreboardID, err := strconv.ParseInt(scoreboardIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid scoreboard id")
		return
	}

	// Verify scoreboard exists and belongs to the game
	scoreboard, err := h.db.GetScoreboardByID(scoreboardID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get scoreboard")
		return
	}
	if scoreboard == nil {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}
	if scoreboard.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "scoreboard not found")
		return
	}

	// Get player_id from query parameter
	playerIDStr := r.URL.Query().Get("player_id")
	if playerIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "player_id query parameter is required")
		return
	}

	playerID, err := strconv.ParseInt(playerIDStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid player_id")
		return
	}

	// Verify player belongs to the game
	player, err := h.db.GetPlayerByID(playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player")
		return
	}
	if player == nil || player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	if err := h.db.DeleteScore(scoreboardID, playerID); err != nil {
		respondWithError(w, http.StatusNotFound, "score not found")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "score deleted successfully"})
}
