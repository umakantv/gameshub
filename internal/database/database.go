package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"gameshub/internal/models"
)

type DB struct {
	conn *sql.DB
}

func New(databasePath string, appEnv string) (*DB, error) {
	conn, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}

	// Initialize goose migrations
	if err := InitMigrations(); err != nil {
		return nil, fmt.Errorf("failed to initialize migrations: %w", err)
	}

	if appEnv == "development" {
		// Development: auto-migrate (current behavior)
		if err := db.AutoMigrate(); err != nil {
			return nil, fmt.Errorf("failed to auto-migrate database: %w", err)
		}
	} else {
		// Non-development: check that migrations are up to date
		// Migrations must be run manually via goose before starting the server
		db.EnsureMigrationsUpToDate()
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS games (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		api_key TEXT NOT NULL UNIQUE,
		api_secret TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_api_key ON games(api_key);

	CREATE TABLE IF NOT EXISTS players (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		game_id INTEGER NOT NULL,
		username TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_seen DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
		UNIQUE(game_id, username)
	);
	CREATE INDEX IF NOT EXISTS idx_players_game_id ON players(game_id);
	CREATE INDEX IF NOT EXISTS idx_players_username ON players(username);
	`
	_, err := db.conn.Exec(query)
	return err
}

func (db *DB) CreateGame(name, apiKey, apiSecret string) (*models.Game, error) {
	query := `
		INSERT INTO games (name, api_key, api_secret, created_at)
		VALUES (?, ?, ?, ?)
	`
	result, err := db.conn.Exec(query, name, apiKey, apiSecret, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to insert game: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetGameByID(id)
}

func (db *DB) GetGameByID(id int64) (*models.Game, error) {
	query := `
		SELECT id, name, api_key, api_secret, created_at
		FROM games
		WHERE id = ?
	`
	row := db.conn.QueryRow(query, id)

	game := &models.Game{}
	var createdAt string
	err := row.Scan(&game.ID, &game.Name, &game.APIKey, &game.APISecret, &createdAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan game: %w", err)
	}

	game.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return game, nil
}

func (db *DB) GetGameByAPIKey(apiKey string) (*models.Game, error) {
	query := `
		SELECT id, name, api_key, api_secret, created_at
		FROM games
		WHERE api_key = ?
	`
	row := db.conn.QueryRow(query, apiKey)

	game := &models.Game{}
	var createdAt string
	err := row.Scan(&game.ID, &game.Name, &game.APIKey, &game.APISecret, &createdAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan game: %w", err)
	}

	game.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return game, nil
}

func (db *DB) GetAllGames() ([]*models.Game, error) {
	query := `
		SELECT id, name, api_key, api_secret, created_at
		FROM games
		ORDER BY id DESC
	`
	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query games: %w", err)
	}
	defer rows.Close()

	var games []*models.Game
	for rows.Next() {
		game := &models.Game{}
		var createdAt string
		if err := rows.Scan(&game.ID, &game.Name, &game.APIKey, &game.APISecret, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to scan game: %w", err)
		}
		game.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		games = append(games, game)
	}

	return games, rows.Err()
}

func (db *DB) DeleteGame(id int64) error {
	query := `DELETE FROM games WHERE id = ?`
	result, err := db.conn.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete game: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("game not found")
	}

	return nil
}

// Player operations

func (db *DB) CreatePlayer(gameID int64, username string) (*models.Player, error) {
	now := time.Now()
	query := `
		INSERT INTO players (game_id, username, created_at, updated_at, last_seen)
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := db.conn.Exec(query, gameID, username, now, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to insert player: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetPlayerByID(id)
}

func (db *DB) GetPlayerByID(id int64) (*models.Player, error) {
	query := `
		SELECT id, game_id, username, created_at, updated_at, last_seen
		FROM players
		WHERE id = ?
	`
	row := db.conn.QueryRow(query, id)

	player := &models.Player{}
	var createdAt, updatedAt, lastSeen string
	err := row.Scan(&player.ID, &player.GameID, &player.Username, &createdAt, &updatedAt, &lastSeen)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan player: %w", err)
	}

	player.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	player.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	player.LastSeen, _ = time.Parse(time.RFC3339, lastSeen)
	return player, nil
}

func (db *DB) GetPlayerByUsername(gameID int64, username string) (*models.Player, error) {
	query := `
		SELECT id, game_id, username, created_at, updated_at, last_seen
		FROM players
		WHERE game_id = ? AND username = ?
	`
	row := db.conn.QueryRow(query, gameID, username)

	player := &models.Player{}
	var createdAt, updatedAt, lastSeen string
	err := row.Scan(&player.ID, &player.GameID, &player.Username, &createdAt, &updatedAt, &lastSeen)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan player: %w", err)
	}

	player.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	player.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	player.LastSeen, _ = time.Parse(time.RFC3339, lastSeen)
	return player, nil
}

func (db *DB) GetPlayersByGameID(gameID int64) ([]*models.Player, error) {
	query := `
		SELECT id, game_id, username, created_at, updated_at, last_seen
		FROM players
		WHERE game_id = ?
		ORDER BY id DESC
	`
	rows, err := db.conn.Query(query, gameID)
	if err != nil {
		return nil, fmt.Errorf("failed to query players: %w", err)
	}
	defer rows.Close()

	var players []*models.Player
	for rows.Next() {
		player := &models.Player{}
		var createdAt, updatedAt, lastSeen string
		if err := rows.Scan(&player.ID, &player.GameID, &player.Username, &createdAt, &updatedAt, &lastSeen); err != nil {
			return nil, fmt.Errorf("failed to scan player: %w", err)
		}
		player.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		player.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		player.LastSeen, _ = time.Parse(time.RFC3339, lastSeen)
		players = append(players, player)
	}

	return players, rows.Err()
}

func (db *DB) UpdatePlayer(id int64, username string) (*models.Player, error) {
	now := time.Now()
	query := `
		UPDATE players
		SET username = ?, updated_at = ?
		WHERE id = ?
	`
	result, err := db.conn.Exec(query, username, now, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update player: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("player not found")
	}

	return db.GetPlayerByID(id)
}

func (db *DB) UpdatePlayerLastSeen(id int64) error {
	now := time.Now()
	query := `UPDATE players SET last_seen = ? WHERE id = ?`
	_, err := db.conn.Exec(query, now, id)
	if err != nil {
		return fmt.Errorf("failed to update player last_seen: %w", err)
	}
	return nil
}

// Scoreboard operations

func (db *DB) CreateScoreboard(gameID int64, name, description string) (*models.Scoreboard, error) {
	query := `
		INSERT INTO scoreboards (game_id, name, description, created_at)
		VALUES (?, ?, ?, ?)
	`
	result, err := db.conn.Exec(query, gameID, name, description, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to insert scoreboard: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetScoreboardByID(id)
}

func (db *DB) GetScoreboardByID(id int64) (*models.Scoreboard, error) {
	query := `
		SELECT id, game_id, name, description, created_at
		FROM scoreboards
		WHERE id = ?
	`
	row := db.conn.QueryRow(query, id)

	scoreboard := &models.Scoreboard{}
	var createdAt string
	err := row.Scan(&scoreboard.ID, &scoreboard.GameID, &scoreboard.Name, &scoreboard.Description, &createdAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan scoreboard: %w", err)
	}

	scoreboard.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return scoreboard, nil
}

func (db *DB) GetScoreboardByName(gameID int64, name string) (*models.Scoreboard, error) {
	query := `
		SELECT id, game_id, name, description, created_at
		FROM scoreboards
		WHERE game_id = ? AND name = ?
	`
	row := db.conn.QueryRow(query, gameID, name)

	scoreboard := &models.Scoreboard{}
	var createdAt string
	err := row.Scan(&scoreboard.ID, &scoreboard.GameID, &scoreboard.Name, &scoreboard.Description, &createdAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan scoreboard: %w", err)
	}

	scoreboard.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return scoreboard, nil
}

func (db *DB) GetScoreboardsByGameID(gameID int64) ([]*models.Scoreboard, error) {
	query := `
		SELECT id, game_id, name, description, created_at
		FROM scoreboards
		WHERE game_id = ?
		ORDER BY id DESC
	`
	rows, err := db.conn.Query(query, gameID)
	if err != nil {
		return nil, fmt.Errorf("failed to query scoreboards: %w", err)
	}
	defer rows.Close()

	var scoreboards []*models.Scoreboard
	for rows.Next() {
		scoreboard := &models.Scoreboard{}
		var createdAt string
		if err := rows.Scan(&scoreboard.ID, &scoreboard.GameID, &scoreboard.Name, &scoreboard.Description, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to scan scoreboard: %w", err)
		}
		scoreboard.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		scoreboards = append(scoreboards, scoreboard)
	}

	return scoreboards, rows.Err()
}

func (db *DB) UpdateScoreboard(id int64, name, description string) (*models.Scoreboard, error) {
	query := `
		UPDATE scoreboards
		SET name = ?, description = ?
		WHERE id = ?
	`
	result, err := db.conn.Exec(query, name, description, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update scoreboard: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("scoreboard not found")
	}

	return db.GetScoreboardByID(id)
}

// Score operations

func (db *DB) CreateScore(scoreboardID, playerID, score int64) (*models.Score, error) {
	now := time.Now()
	query := `
		INSERT INTO scores (scoreboard_id, player_id, score, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := db.conn.Exec(query, scoreboardID, playerID, score, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to insert score: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetScoreByID(id)
}

func (db *DB) GetScoreByID(id int64) (*models.Score, error) {
	query := `
		SELECT s.id, s.scoreboard_id, s.player_id, s.score, s.created_at, s.updated_at, p.username
		FROM scores s
		JOIN players p ON s.player_id = p.id
		WHERE s.id = ?
	`
	row := db.conn.QueryRow(query, id)

	score := &models.Score{}
	var createdAt, updatedAt string
	err := row.Scan(&score.ID, &score.ScoreboardID, &score.PlayerID, &score.Score, &createdAt, &updatedAt, &score.PlayerName)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan score: %w", err)
	}

	score.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	score.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	return score, nil
}

func (db *DB) GetScore(scoreboardID, playerID int64) (*models.Score, error) {
	query := `
		SELECT s.id, s.scoreboard_id, s.player_id, s.score, s.created_at, s.updated_at, p.username
		FROM scores s
		JOIN players p ON s.player_id = p.id
		WHERE s.scoreboard_id = ? AND s.player_id = ?
	`
	row := db.conn.QueryRow(query, scoreboardID, playerID)

	score := &models.Score{}
	var createdAt, updatedAt string
	err := row.Scan(&score.ID, &score.ScoreboardID, &score.PlayerID, &score.Score, &createdAt, &updatedAt, &score.PlayerName)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan score: %w", err)
	}

	score.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	score.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	return score, nil
}

func (db *DB) GetScoresByScoreboard(scoreboardID int64) ([]*models.Score, error) {
	query := `
		SELECT s.id, s.scoreboard_id, s.player_id, s.score, s.created_at, s.updated_at, p.username
		FROM scores s
		JOIN players p ON s.player_id = p.id
		WHERE s.scoreboard_id = ?
		ORDER BY s.score DESC, s.updated_at ASC
	`
	rows, err := db.conn.Query(query, scoreboardID)
	if err != nil {
		return nil, fmt.Errorf("failed to query scores: %w", err)
	}
	defer rows.Close()

	var scores []*models.Score
	for rows.Next() {
		score := &models.Score{}
		var createdAt, updatedAt string
		if err := rows.Scan(&score.ID, &score.ScoreboardID, &score.PlayerID, &score.Score, &createdAt, &updatedAt, &score.PlayerName); err != nil {
			return nil, fmt.Errorf("failed to scan score: %w", err)
		}
		score.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		score.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		scores = append(scores, score)
	}

	return scores, rows.Err()
}

func (db *DB) GetScoresByPlayer(playerID int64) ([]*models.Score, error) {
	query := `
		SELECT s.id, s.scoreboard_id, s.player_id, s.score, s.created_at, s.updated_at, p.username
		FROM scores s
		JOIN players p ON s.player_id = p.id
		WHERE s.player_id = ?
		ORDER BY s.updated_at DESC
	`
	rows, err := db.conn.Query(query, playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to query scores: %w", err)
	}
	defer rows.Close()

	var scores []*models.Score
	for rows.Next() {
		score := &models.Score{}
		var createdAt, updatedAt string
		if err := rows.Scan(&score.ID, &score.ScoreboardID, &score.PlayerID, &score.Score, &createdAt, &updatedAt, &score.PlayerName); err != nil {
			return nil, fmt.Errorf("failed to scan score: %w", err)
		}
		score.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		score.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		scores = append(scores, score)
	}

	return scores, rows.Err()
}

func (db *DB) UpdateScore(scoreboardID, playerID, newScore int64) (*models.Score, error) {
	now := time.Now()
	query := `
		UPDATE scores
		SET score = ?, updated_at = ?
		WHERE scoreboard_id = ? AND player_id = ?
	`
	result, err := db.conn.Exec(query, newScore, now, scoreboardID, playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to update score: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("score not found")
	}

	return db.GetScore(scoreboardID, playerID)
}

func (db *DB) DeleteScore(scoreboardID, playerID int64) error {
	query := `DELETE FROM scores WHERE scoreboard_id = ? AND player_id = ?`
	result, err := db.conn.Exec(query, scoreboardID, playerID)
	if err != nil {
		return fmt.Errorf("failed to delete score: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("score not found")
	}

	return nil
}

// Achievement operations

func (db *DB) CreateAchievement(gameID int64, name, description, icon, rule string, points int) (*models.Achievement, error) {
	query := `
		INSERT INTO achievements (game_id, name, description, icon, rule, points, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	result, err := db.conn.Exec(query, gameID, name, description, icon, rule, points, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to insert achievement: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetAchievementByID(id)
}

func (db *DB) GetAchievementByID(id int64) (*models.Achievement, error) {
	query := `
		SELECT id, game_id, name, description, icon, rule, points, created_at
		FROM achievements
		WHERE id = ?
	`
	row := db.conn.QueryRow(query, id)

	achievement := &models.Achievement{}
	var createdAt string
	err := row.Scan(&achievement.ID, &achievement.GameID, &achievement.Name, &achievement.Description, &achievement.Icon, &achievement.Rule, &achievement.Points, &createdAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan achievement: %w", err)
	}

	achievement.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return achievement, nil
}

func (db *DB) GetAchievementsByGameID(gameID int64) ([]*models.Achievement, error) {
	query := `
		SELECT id, game_id, name, description, icon, rule, points, created_at
		FROM achievements
		WHERE game_id = ?
		ORDER BY id ASC
	`
	rows, err := db.conn.Query(query, gameID)
	if err != nil {
		return nil, fmt.Errorf("failed to query achievements: %w", err)
	}
	defer rows.Close()

	var achievements []*models.Achievement
	for rows.Next() {
		achievement := &models.Achievement{}
		var createdAt string
		if err := rows.Scan(&achievement.ID, &achievement.GameID, &achievement.Name, &achievement.Description, &achievement.Icon, &achievement.Rule, &achievement.Points, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to scan achievement: %w", err)
		}
		achievement.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		achievements = append(achievements, achievement)
	}

	return achievements, rows.Err()
}

func (db *DB) GetAchievementsNotEarnedByPlayer(playerID int64) ([]*models.Achievement, error) {
	query := `
		SELECT a.id, a.game_id, a.name, a.description, a.icon, a.rule, a.points, a.created_at
		FROM achievements a
		JOIN players p ON a.game_id = p.game_id
		WHERE p.id = ? AND a.id NOT IN (
			SELECT achievement_id FROM player_achievements WHERE player_id = ?
		)
		ORDER BY a.id ASC
	`
	rows, err := db.conn.Query(query, playerID, playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to query unearned achievements: %w", err)
	}
	defer rows.Close()

	var achievements []*models.Achievement
	for rows.Next() {
		achievement := &models.Achievement{}
		var createdAt string
		if err := rows.Scan(&achievement.ID, &achievement.GameID, &achievement.Name, &achievement.Description, &achievement.Icon, &achievement.Rule, &achievement.Points, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to scan achievement: %w", err)
		}
		achievement.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		achievements = append(achievements, achievement)
	}

	return achievements, rows.Err()
}

func (db *DB) AwardAchievement(playerID, achievementID int64) (*models.PlayerAchievement, error) {
	query := `
		INSERT INTO player_achievements (player_id, achievement_id, earned_at)
		VALUES (?, ?, ?)
	`
	now := time.Now()
	result, err := db.conn.Exec(query, playerID, achievementID, now)
	if err != nil {
		return nil, fmt.Errorf("failed to award achievement: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetPlayerAchievementByID(id)
}

func (db *DB) GetPlayerAchievementByID(id int64) (*models.PlayerAchievement, error) {
	query := `
		SELECT pa.id, pa.player_id, pa.achievement_id, pa.earned_at,
		       a.name, a.points
		FROM player_achievements pa
		JOIN achievements a ON pa.achievement_id = a.id
		WHERE pa.id = ?
	`
	row := db.conn.QueryRow(query, id)

	pa := &models.PlayerAchievement{}
	var earnedAt string
	err := row.Scan(&pa.ID, &pa.PlayerID, &pa.AchievementID, &earnedAt, &pa.AchievementName, &pa.Points)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan player achievement: %w", err)
	}

	pa.EarnedAt, _ = time.Parse(time.RFC3339, earnedAt)
	return pa, nil
}

func (db *DB) GetPlayerAchievements(playerID int64) ([]*models.PlayerAchievement, error) {
	query := `
		SELECT pa.id, pa.player_id, pa.achievement_id, pa.earned_at,
		       a.name, a.points
		FROM player_achievements pa
		JOIN achievements a ON pa.achievement_id = a.id
		WHERE pa.player_id = ?
		ORDER BY pa.earned_at DESC
	`
	rows, err := db.conn.Query(query, playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to query player achievements: %w", err)
	}
	defer rows.Close()

	var achievements []*models.PlayerAchievement
	for rows.Next() {
		pa := &models.PlayerAchievement{}
		var earnedAt string
		if err := rows.Scan(&pa.ID, &pa.PlayerID, &pa.AchievementID, &earnedAt, &pa.AchievementName, &pa.Points); err != nil {
			return nil, fmt.Errorf("failed to scan player achievement: %w", err)
		}
		pa.EarnedAt, _ = time.Parse(time.RFC3339, earnedAt)
		achievements = append(achievements, pa)
	}

	return achievements, rows.Err()
}

// LevelUnlock operations

func (db *DB) CreateLevelUnlock(gameID int64, levelNumber int, levelName, rule, description string) (*models.LevelUnlock, error) {
	query := `
		INSERT INTO level_unlocks (game_id, level_number, level_name, rule, description, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	result, err := db.conn.Exec(query, gameID, levelNumber, levelName, rule, description, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to insert level unlock: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetLevelUnlockByID(id)
}

func (db *DB) GetLevelUnlockByID(id int64) (*models.LevelUnlock, error) {
	query := `
		SELECT id, game_id, level_number, level_name, rule, description, created_at
		FROM level_unlocks
		WHERE id = ?
	`
	row := db.conn.QueryRow(query, id)

	lu := &models.LevelUnlock{}
	var createdAt string
	err := row.Scan(&lu.ID, &lu.GameID, &lu.LevelNumber, &lu.LevelName, &lu.Rule, &lu.Description, &createdAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan level unlock: %w", err)
	}

	lu.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return lu, nil
}

func (db *DB) GetLevelUnlocksByGameID(gameID int64) ([]*models.LevelUnlock, error) {
	query := `
		SELECT id, game_id, level_number, level_name, rule, description, created_at
		FROM level_unlocks
		WHERE game_id = ?
		ORDER BY level_number ASC
	`
	rows, err := db.conn.Query(query, gameID)
	if err != nil {
		return nil, fmt.Errorf("failed to query level unlocks: %w", err)
	}
	defer rows.Close()

	var unlocks []*models.LevelUnlock
	for rows.Next() {
		lu := &models.LevelUnlock{}
		var createdAt string
		if err := rows.Scan(&lu.ID, &lu.GameID, &lu.LevelNumber, &lu.LevelName, &lu.Rule, &lu.Description, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to scan level unlock: %w", err)
		}
		lu.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		unlocks = append(unlocks, lu)
	}

	return unlocks, rows.Err()
}

func (db *DB) GetLevelUnlocksNotUnlockedByPlayer(playerID int64) ([]*models.LevelUnlock, error) {
	query := `
		SELECT lu.id, lu.game_id, lu.level_number, lu.level_name, lu.rule, lu.description, lu.created_at
		FROM level_unlocks lu
		JOIN players p ON lu.game_id = p.game_id
		WHERE p.id = ? AND lu.level_number NOT IN (
			SELECT level_number FROM player_level_unlocks WHERE player_id = ?
		)
		ORDER BY lu.level_number ASC
	`
	rows, err := db.conn.Query(query, playerID, playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to query locked levels: %w", err)
	}
	defer rows.Close()

	var unlocks []*models.LevelUnlock
	for rows.Next() {
		lu := &models.LevelUnlock{}
		var createdAt string
		if err := rows.Scan(&lu.ID, &lu.GameID, &lu.LevelNumber, &lu.LevelName, &lu.Rule, &lu.Description, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to scan level unlock: %w", err)
		}
		lu.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		unlocks = append(unlocks, lu)
	}

	return unlocks, rows.Err()
}

func (db *DB) UnlockLevel(playerID int64, levelNumber int) (*models.PlayerLevelUnlock, error) {
	query := `
		INSERT INTO player_level_unlocks (player_id, level_number, unlocked_at)
		VALUES (?, ?, ?)
	`
	now := time.Now()
	result, err := db.conn.Exec(query, playerID, levelNumber, now)
	if err != nil {
		return nil, fmt.Errorf("failed to unlock level: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return db.GetPlayerLevelUnlockByID(id)
}

func (db *DB) GetPlayerLevelUnlockByID(id int64) (*models.PlayerLevelUnlock, error) {
	query := `
		SELECT plu.id, plu.player_id, plu.level_number, plu.unlocked_at,
		       lu.level_name
		FROM player_level_unlocks plu
		JOIN level_unlocks lu ON plu.level_number = lu.level_number
		JOIN players p ON plu.player_id = p.id AND lu.game_id = p.game_id
		WHERE plu.id = ?
	`
	row := db.conn.QueryRow(query, id)

	plu := &models.PlayerLevelUnlock{}
	var unlockedAt string
	err := row.Scan(&plu.ID, &plu.PlayerID, &plu.LevelNumber, &unlockedAt, &plu.LevelName)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan player level unlock: %w", err)
	}

	plu.UnlockedAt, _ = time.Parse(time.RFC3339, unlockedAt)
	return plu, nil
}

func (db *DB) GetPlayerLevelUnlocks(playerID int64) ([]*models.PlayerLevelUnlock, error) {
	query := `
		SELECT plu.id, plu.player_id, plu.level_number, plu.unlocked_at,
		       lu.level_name
		FROM player_level_unlocks plu
		JOIN level_unlocks lu ON plu.level_number = lu.level_number
		JOIN players p ON plu.player_id = p.id AND lu.game_id = p.game_id
		WHERE plu.player_id = ?
		ORDER BY plu.level_number ASC
	`
	rows, err := db.conn.Query(query, playerID)
	if err != nil {
		return nil, fmt.Errorf("failed to query player level unlocks: %w", err)
	}
	defer rows.Close()

	var unlocks []*models.PlayerLevelUnlock
	for rows.Next() {
		plu := &models.PlayerLevelUnlock{}
		var unlockedAt string
		if err := rows.Scan(&plu.ID, &plu.PlayerID, &plu.LevelNumber, &unlockedAt, &plu.LevelName); err != nil {
			return nil, fmt.Errorf("failed to scan player level unlock: %w", err)
		}
		plu.UnlockedAt, _ = time.Parse(time.RFC3339, unlockedAt)
		unlocks = append(unlocks, plu)
	}

	return unlocks, rows.Err()
}

// GetPlayerStats aggregates all stats for rule evaluation
func (db *DB) GetPlayerStats(playerID int64) (*models.PlayerStats, error) {
	// Get basic player info
	player, err := db.GetPlayerByID(playerID)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, fmt.Errorf("player not found")
	}

	stats := &models.PlayerStats{
		PlayerID: playerID,
		Username: player.Username,
	}

	// Get scores from scoreboards by name
	scoreboards, err := db.GetScoreboardsByGameID(player.GameID)
	if err != nil {
		return nil, err
	}

	for _, sb := range scoreboards {
		score, err := db.GetScore(sb.ID, playerID)
		if err != nil || score == nil {
			continue
		}
		switch sb.Name {
		case "coins_collected":
			stats.CoinsCollected = score.Score
		case "time_to_solve":
			stats.TimeToSolve = score.Score
		case "moves_made":
			stats.MovesMade = score.Score
		case "hints_used":
			stats.HintsUsed = score.Score
		case "total_score":
			stats.TotalScore = score.Score
		case "levels_completed":
			stats.LevelsCompleted = int(score.Score)
		case "perfect_solves":
			stats.PerfectSolves = int(score.Score)
		case "fast_solves":
			stats.FastSolves = int(score.Score)
		case "consecutive_wins":
			stats.ConsecutiveWins = int(score.Score)
		case "total_play_time":
			stats.TotalPlayTime = score.Score
		}
	}

	// Count achievements earned
	achievements, err := db.GetPlayerAchievements(playerID)
	if err == nil {
		stats.AchievementsEarned = len(achievements)
	}

	return stats, nil
}
