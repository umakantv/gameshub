-- +goose Up
-- +goose StatementBegin

-- Achievements table
CREATE TABLE IF NOT EXISTS achievements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    icon TEXT,
    rule TEXT NOT NULL,
    points INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE(game_id, name)
);
CREATE INDEX IF NOT EXISTS idx_achievements_game_id ON achievements(game_id);

-- Level unlocks table
CREATE TABLE IF NOT EXISTS level_unlocks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id INTEGER NOT NULL,
    level_number INTEGER NOT NULL,
    level_name TEXT NOT NULL,
    rule TEXT NOT NULL,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE(game_id, level_number)
);
CREATE INDEX IF NOT EXISTS idx_level_unlocks_game_id ON level_unlocks(game_id);

-- Player achievements table (tracks earned achievements)
CREATE TABLE IF NOT EXISTS player_achievements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    player_id INTEGER NOT NULL,
    achievement_id INTEGER NOT NULL,
    earned_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
    FOREIGN KEY (achievement_id) REFERENCES achievements(id) ON DELETE CASCADE,
    UNIQUE(player_id, achievement_id)
);
CREATE INDEX IF NOT EXISTS idx_player_achievements_player_id ON player_achievements(player_id);
CREATE INDEX IF NOT EXISTS idx_player_achievements_achievement_id ON player_achievements(achievement_id);

-- Player level unlocks table (tracks unlocked levels)
CREATE TABLE IF NOT EXISTS player_level_unlocks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    player_id INTEGER NOT NULL,
    level_number INTEGER NOT NULL,
    unlocked_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
    UNIQUE(player_id, level_number)
);
CREATE INDEX IF NOT EXISTS idx_player_level_unlocks_player_id ON player_level_unlocks(player_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_player_level_unlocks_player_id;
DROP TABLE IF EXISTS player_level_unlocks;
DROP INDEX IF EXISTS idx_player_achievements_achievement_id;
DROP INDEX IF EXISTS idx_player_achievements_player_id;
DROP TABLE IF EXISTS player_achievements;
DROP INDEX IF EXISTS idx_level_unlocks_game_id;
DROP TABLE IF EXISTS level_unlocks;
DROP INDEX IF EXISTS idx_achievements_game_id;
DROP TABLE IF EXISTS achievements;

-- +goose StatementEnd
