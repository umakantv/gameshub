-- +goose Up
-- +goose StatementBegin

-- Scoreboards table
CREATE TABLE IF NOT EXISTS scoreboards (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (game_id) REFERENCES games(id) ON DELETE CASCADE,
    UNIQUE(game_id, name)
);
CREATE INDEX IF NOT EXISTS idx_scoreboards_game_id ON scoreboards(game_id);

-- Scores table
CREATE TABLE IF NOT EXISTS scores (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    scoreboard_id INTEGER NOT NULL,
    player_id INTEGER NOT NULL,
    score INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (scoreboard_id) REFERENCES scoreboards(id) ON DELETE CASCADE,
    FOREIGN KEY (player_id) REFERENCES players(id) ON DELETE CASCADE,
    UNIQUE(scoreboard_id, player_id)
);
CREATE INDEX IF NOT EXISTS idx_scores_scoreboard_id ON scores(scoreboard_id);
CREATE INDEX IF NOT EXISTS idx_scores_player_id ON scores(player_id);
CREATE INDEX IF NOT EXISTS idx_scores_score ON scores(score);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_scores_score;
DROP INDEX IF EXISTS idx_scores_player_id;
DROP INDEX IF EXISTS idx_scores_scoreboard_id;
DROP TABLE IF EXISTS scores;
DROP INDEX IF EXISTS idx_scoreboards_game_id;
DROP TABLE IF EXISTS scoreboards;

-- +goose StatementEnd
