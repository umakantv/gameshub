package database

import (
	"database/sql"
	"embed"
	"fmt"
	"log"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const (
	migrationsDir = "migrations"
)

// InitMigrations initializes goose with embedded migrations
func InitMigrations() error {
	goose.SetBaseFS(migrationsFS)
	goose.SetDialect("sqlite3")
	return nil
}

// AutoMigrate runs goose migrations up (for development)
func (db *DB) AutoMigrate() error {
	return goose.Up(db.conn, migrationsDir)
}

// RunGooseUp runs goose migrations up (for manual use)
func (db *DB) RunGooseUp() error {
	return goose.Up(db.conn, migrationsDir)
}

// RunGooseDown runs goose migrations down (for manual use)
func (db *DB) RunGooseDown() error {
	return goose.Down(db.conn, migrationsDir)
}

// CheckMigrations verifies that all migrations are applied.
// Returns an error if migrations are pending (not up to date).
func (db *DB) CheckMigrations() error {
	// Get current database version
	currentVersion, err := goose.GetDBVersion(db.conn)
	if err != nil {
		// If table doesn't exist, migrations haven't been run
		if err == sql.ErrNoRows {
			return fmt.Errorf("no migrations have been applied (goose_db_version table not found or empty)")
		}
		return fmt.Errorf("failed to get current migration version: %w", err)
	}

	// Get the latest version from embedded migrations
	migrations, err := goose.CollectMigrations(migrationsDir, 0, goose.MaxVersion)
	if err != nil {
		return fmt.Errorf("failed to collect migrations: %w", err)
	}

	if len(migrations) == 0 {
		return fmt.Errorf("no migration files found in %s", migrationsDir)
	}

	latestVersion := migrations[len(migrations)-1].Version

	if currentVersion < latestVersion {
		return fmt.Errorf("database schema is out of date: current version %d, latest version %d. Please run: goose -dir internal/database/migrations sqlite3 '<your-db-path>' up",
			currentVersion, latestVersion)
	}

	log.Printf("Database migrations up to date (version %d)", currentVersion)
	return nil
}

// EnsureMigrationsUpToDate checks migrations and panics if not up to date.
// Use this for non-development environments.
func (db *DB) EnsureMigrationsUpToDate() {
	if err := db.CheckMigrations(); err != nil {
		log.Fatalf("Migration check failed: %v", err)
	}
}
