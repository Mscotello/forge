package feature

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB wraps the SQLite database connection.
type DB struct {
	conn *sql.DB
}

// DefaultDBPath returns the default path for the features database.
func DefaultDBPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("getting config dir: %w", err)
	}
	return filepath.Join(configDir, "forge", "features.db"), nil
}

// Open opens the features database, creating it if necessary.
func Open(dbPath string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating db directory: %w", err)
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("running migrations: %w", err)
	}

	return db, nil
}

// OpenDefault opens the database at the default path.
func OpenDefault() (*DB, error) {
	path, err := DefaultDBPath()
	if err != nil {
		return nil, err
	}
	return Open(path)
}

// Close closes the database connection.
func (db *DB) Close() error {
	return db.conn.Close()
}

// Conn returns the underlying database connection for advanced queries.
func (db *DB) Conn() *sql.DB {
	return db.conn
}

// migrate runs database migrations.
func (db *DB) migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS features (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			worktree_path TEXT NOT NULL,
			git_root TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			current_phase INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			closed_at DATETIME
		)`,
		`CREATE INDEX IF NOT EXISTS idx_features_worktree ON features(worktree_path)`,
		`CREATE INDEX IF NOT EXISTS idx_features_git_root ON features(git_root)`,
		`CREATE INDEX IF NOT EXISTS idx_features_status ON features(status)`,
		`CREATE TABLE IF NOT EXISTS phases (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			feature_id INTEGER NOT NULL,
			phase_number INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (feature_id) REFERENCES features(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_phases_feature ON phases(feature_id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_phases_feature_number ON phases(feature_id, phase_number)`,
		`CREATE TABLE IF NOT EXISTS prs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			phase_id INTEGER NOT NULL,
			url TEXT NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'open',
			pr_number INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (phase_id) REFERENCES phases(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_prs_phase ON prs(phase_id)`,
	}

	for _, migration := range migrations {
		if _, err := db.conn.Exec(migration); err != nil {
			return fmt.Errorf("executing migration: %w", err)
		}
	}

	// Add branch column if it doesn't exist (migration for existing databases)
	db.conn.Exec(`ALTER TABLE features ADD COLUMN branch TEXT NOT NULL DEFAULT ''`)

	// Add Linear integration columns (migration for existing databases)
	db.conn.Exec(`ALTER TABLE features ADD COLUMN linear_project_id TEXT NOT NULL DEFAULT ''`)
	db.conn.Exec(`ALTER TABLE features ADD COLUMN linear_synced INTEGER NOT NULL DEFAULT 0`)
	db.conn.Exec(`ALTER TABLE features ADD COLUMN linear_synced_at DATETIME`)
	db.conn.Exec(`ALTER TABLE phases ADD COLUMN linear_issue_id TEXT NOT NULL DEFAULT ''`)
	db.conn.Exec(`ALTER TABLE phases ADD COLUMN linear_synced INTEGER NOT NULL DEFAULT 0`)

	// Create notes table
	db.conn.Exec(`CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		feature_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'context',
		linear_comment_id TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (feature_id) REFERENCES features(id) ON DELETE CASCADE
	)`)
	db.conn.Exec(`CREATE INDEX IF NOT EXISTS idx_notes_feature ON notes(feature_id)`)

	return nil
}
