package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"gameshub/internal/database"
	"gameshub/internal/models"
	"gameshub/internal/services"
)

type AchievementHandler struct {
	db     *database.DB
	ruleService *services.RuleEngineService
}

func NewAchievementHandler(db *database.DB) *AchievementHandler {
	return &AchievementHandler{
		db:     db,
		ruleService: services.NewRuleEngineService(db),
	}
}

// CreateAchievement handles POST /achievement - creates a new achievement
func (h *AchievementHandler) CreateAchievement(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateAchievementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" || req.Rule == "" {
		respondWithError(w, http.StatusBadRequest, "name and rule are required")
		return
	}

	// Validate the rule syntax
	if err := h.ruleService.ValidateRule(req.Rule); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid rule syntax: "+err.Error())
		return
	}

	achievement, err := h.db.CreateAchievement(game.ID, req.Name, req.Description, req.Icon, req.Rule, req.Points)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to create achievement")
		return
	}

	respondWithJSON(w, http.StatusCreated, achievement)
}

// GetAchievements handles GET /achievements - returns all achievements for the game
func (h *AchievementHandler) GetAchievements(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	achievements, err := h.db.GetAchievementsByGameID(game.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get achievements")
		return
	}

	respondWithJSON(w, http.StatusOK, achievements)
}

// GetAchievement handles GET /achievement/{id} - returns a specific achievement
func (h *AchievementHandler) GetAchievement(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid achievement id")
		return
	}

	achievement, err := h.db.GetAchievementByID(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get achievement")
		return
	}

	if achievement == nil || achievement.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "achievement not found")
		return
	}

	respondWithJSON(w, http.StatusOK, achievement)
}

// CheckAchievements handles POST /player/{id}/check-achievements - checks and awards achievements
func (h *AchievementHandler) CheckAchievements(w http.ResponseWriter, r *http.Request) {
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
	if player == nil || player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	result, err := h.ruleService.CheckAchievements(playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to check achievements")
		return
	}

	respondWithJSON(w, http.StatusOK, result)
}

// GetPlayerAchievements handles GET /player/{id}/achievements - returns player's achievements
func (h *AchievementHandler) GetPlayerAchievements(w http.ResponseWriter, r *http.Request) {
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
	if player == nil || player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	achievements, err := h.db.GetPlayerAchievements(playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player achievements")
		return
	}

	respondWithJSON(w, http.StatusOK, achievements)
}

// CreateLevelUnlock handles POST /level-unlock - creates a new level unlock condition
func (h *AchievementHandler) CreateLevelUnlock(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateLevelUnlockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.LevelNumber <= 0 || req.Rule == "" || req.LevelName == "" {
		respondWithError(w, http.StatusBadRequest, "level_number, level_name, and rule are required")
		return
	}

	// Validate the rule syntax
	if err := h.ruleService.ValidateRule(req.Rule); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid rule syntax: "+err.Error())
		return
	}

	levelUnlock, err := h.db.CreateLevelUnlock(game.ID, req.LevelNumber, req.LevelName, req.Rule, req.Description)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to create level unlock")
		return
	}

	respondWithJSON(w, http.StatusCreated, levelUnlock)
}

// GetLevelUnlocks handles GET /level-unlocks - returns all level unlocks for the game
func (h *AchievementHandler) GetLevelUnlocks(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	levelUnlocks, err := h.db.GetLevelUnlocksByGameID(game.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get level unlocks")
		return
	}

	respondWithJSON(w, http.StatusOK, levelUnlocks)
}

// CheckLevelUnlocks handles POST /player/{id}/check-levels - checks and unlocks levels
func (h *AchievementHandler) CheckLevelUnlocks(w http.ResponseWriter, r *http.Request) {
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
	if player == nil || player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	result, err := h.ruleService.CheckLevelUnlocks(playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to check level unlocks")
		return
	}

	respondWithJSON(w, http.StatusOK, result)
}

// GetPlayerLevelUnlocks handles GET /player/{id}/levels - returns player's unlocked levels
func (h *AchievementHandler) GetPlayerLevelUnlocks(w http.ResponseWriter, r *http.Request) {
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
	if player == nil || player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	unlocks, err := h.db.GetPlayerLevelUnlocks(playerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player level unlocks")
		return
	}

	respondWithJSON(w, http.StatusOK, unlocks)
}

// ValidateRule handles POST /rule/validate - validates a rule syntax
func (h *AchievementHandler) ValidateRule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rule string `json:"rule"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Rule == "" {
		respondWithError(w, http.StatusBadRequest, "rule is required")
		return
	}

	if err := h.ruleService.ValidateRule(req.Rule); err != nil {
		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"valid":   false,
			"error":   err.Error(),
		})
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"valid": true,
	})
}

// TestRule handles POST /rule/test - tests a rule against a player's stats
func (h *AchievementHandler) TestRule(w http.ResponseWriter, r *http.Request) {
	game := getGameFromContext(r)
	if game == nil {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req struct {
		PlayerID int64  `json:"player_id"`
		Rule     string `json:"rule"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.PlayerID == 0 || req.Rule == "" {
		respondWithError(w, http.StatusBadRequest, "player_id and rule are required")
		return
	}

	// Verify player exists and belongs to the game
	player, err := h.db.GetPlayerByID(req.PlayerID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to get player")
		return
	}
	if player == nil || player.GameID != game.ID {
		respondWithError(w, http.StatusNotFound, "player not found")
		return
	}

	passed, failedCondition, failurePos, err := h.ruleService.EvaluateCustomRule(req.PlayerID, req.Rule)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "rule evaluation failed: "+err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"passed":           passed,
		"failed_condition": failedCondition,
		"failure_position": failurePos,
	})
}

// GetExampleAchievements handles GET /examples/achievements - returns example achievement definitions
func (h *AchievementHandler) GetExampleAchievements(w http.ResponseWriter, r *http.Request) {
	examples := services.GetExampleAchievements()
	respondWithJSON(w, http.StatusOK, examples)
}

// GetExampleLevelUnlocks handles GET /examples/level-unlocks - returns example level unlock definitions
func (h *AchievementHandler) GetExampleLevelUnlocks(w http.ResponseWriter, r *http.Request) {
	examples := services.GetExampleLevelUnlocks()
	respondWithJSON(w, http.StatusOK, examples)
}
