package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"gameshub/internal/config"
	"gameshub/internal/database"
	"gameshub/internal/handlers"
	"gameshub/internal/middleware"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.New(cfg.DatabasePath, cfg.AppEnv)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize handlers
	gameHandler := handlers.NewGameHandler(db)
	playerHandler := handlers.NewPlayerHandler(db)

	// Initialize middleware
	authMiddleware := middleware.AuthMiddleware(db)

	// Setup router
	r := mux.NewRouter()

	// Public routes
	r.HandleFunc("/game", gameHandler.CreateGame).Methods("POST")

	// Protected routes (require authentication)
	protected := r.PathPrefix("").Subrouter()
	protected.Use(authMiddleware)

	// Game routes
	protected.HandleFunc("/games", gameHandler.GetAllGames).Methods("GET")
	protected.HandleFunc("/game/me", gameHandler.GetCurrentGame).Methods("GET")
	protected.HandleFunc("/game/{id}", gameHandler.GetGame).Methods("GET")
	protected.HandleFunc("/game/{id}", gameHandler.DeleteGame).Methods("DELETE")

	// Player routes (all require authentication - game_id comes from auth)
	protected.HandleFunc("/player", playerHandler.CreatePlayer).Methods("POST")
	protected.HandleFunc("/players", playerHandler.GetPlayers).Methods("GET")
	protected.HandleFunc("/player/{id}", playerHandler.GetPlayer).Methods("GET")
	protected.HandleFunc("/player/{id}", playerHandler.UpdatePlayer).Methods("PUT")

	// Initialize scoreboard and score handlers
	scoreboardHandler := handlers.NewScoreboardHandler(db)
	scoreHandler := handlers.NewScoreHandler(db)

	// Scoreboard routes
	protected.HandleFunc("/scoreboard", scoreboardHandler.CreateScoreboard).Methods("POST")
	protected.HandleFunc("/scoreboards", scoreboardHandler.GetScoreboards).Methods("GET")
	protected.HandleFunc("/scoreboard/{id}", scoreboardHandler.GetScoreboard).Methods("GET")
	protected.HandleFunc("/scoreboard/{id}", scoreboardHandler.UpdateScoreboard).Methods("PUT")

	// Score routes
	protected.HandleFunc("/scoreboard/{id}/score", scoreHandler.CreateScore).Methods("POST")
	protected.HandleFunc("/scoreboard/{id}/scores", scoreHandler.GetScoresByScoreboard).Methods("GET")
	protected.HandleFunc("/scoreboard/{id}/score", scoreHandler.UpdateScore).Methods("PUT")
	protected.HandleFunc("/scoreboard/{id}/score", scoreHandler.DeleteScore).Methods("DELETE")
	protected.HandleFunc("/score/{id}", scoreHandler.GetScore).Methods("GET")
	protected.HandleFunc("/player/{id}/scores", scoreHandler.GetScoresByPlayer).Methods("GET")

	// Initialize achievement handler
	achievementHandler := handlers.NewAchievementHandler(db)

	// Achievement routes
	protected.HandleFunc("/achievement", achievementHandler.CreateAchievement).Methods("POST")
	protected.HandleFunc("/achievements", achievementHandler.GetAchievements).Methods("GET")
	protected.HandleFunc("/achievement/{id}", achievementHandler.GetAchievement).Methods("GET")
	protected.HandleFunc("/player/{id}/achievements", achievementHandler.GetPlayerAchievements).Methods("GET")
	protected.HandleFunc("/player/{id}/check-achievements", achievementHandler.CheckAchievements).Methods("POST")

	// Level unlock routes
	protected.HandleFunc("/level-unlock", achievementHandler.CreateLevelUnlock).Methods("POST")
	protected.HandleFunc("/level-unlocks", achievementHandler.GetLevelUnlocks).Methods("GET")
	protected.HandleFunc("/player/{id}/levels", achievementHandler.GetPlayerLevelUnlocks).Methods("GET")
	protected.HandleFunc("/player/{id}/check-levels", achievementHandler.CheckLevelUnlocks).Methods("POST")

	// Rule validation/testing routes
	protected.HandleFunc("/rule/validate", achievementHandler.ValidateRule).Methods("POST")
	protected.HandleFunc("/rule/test", achievementHandler.TestRule).Methods("POST")

	// Example routes (for reference)
	protected.HandleFunc("/examples/achievements", achievementHandler.GetExampleAchievements).Methods("GET")
	protected.HandleFunc("/examples/level-unlocks", achievementHandler.GetExampleLevelUnlocks).Methods("GET")

	// Start server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server starting on %s", addr)
	log.Printf("Database: %s", cfg.DatabasePath)
	log.Fatal(http.ListenAndServe(addr, r))
}
