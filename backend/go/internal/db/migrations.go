package db

import (
	"database/sql"
	"fmt"
)

// Migration represents a database migration
type Migration struct {
	Version int
	Name    string
	SQL     string
}

// migrations is the ordered list of database migrations
var migrations = []Migration{
	{
		Version: 1,
		Name:    "initial_schema",
		SQL: `
-- K-line candlestick data
CREATE TABLE IF NOT EXISTS klines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    symbol TEXT NOT NULL,
    interval TEXT NOT NULL,
    open_time INTEGER NOT NULL,
    open REAL NOT NULL,
    high REAL NOT NULL,
    low REAL NOT NULL,
    close REAL NOT NULL,
    volume REAL NOT NULL,
    close_time INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(symbol, interval, open_time)
);

CREATE INDEX IF NOT EXISTS idx_klines_si ON klines(symbol, interval, open_time);

-- Quadrant point cache
CREATE TABLE IF NOT EXISTS quadrant_points (
    id TEXT PRIMARY KEY,
    symbol TEXT NOT NULL,
    interval TEXT NOT NULL,
    rsi REAL NOT NULL,
    score INTEGER NOT NULL,
    zone TEXT NOT NULL,
    price REAL NOT NULL,
    change24h REAL,
    volume24h REAL,
    divergence_strength INTEGER DEFAULT 0,
    detected_at INTEGER NOT NULL,
    last_update INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_qp_zone ON quadrant_points(zone);
CREATE INDEX IF NOT EXISTS idx_qp_score ON quadrant_points(score);
CREATE INDEX IF NOT EXISTS idx_qp_symbol_interval ON quadrant_points(symbol, interval);

-- Divergence signal records
CREATE TABLE IF NOT EXISTS signals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    symbol TEXT NOT NULL,
    interval TEXT NOT NULL,
    signal_type TEXT NOT NULL,
    rsi REAL NOT NULL,
    score INTEGER NOT NULL,
    price REAL NOT NULL,
    strength REAL NOT NULL,
    wave INTEGER NOT NULL,
    detected_at INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_signals_si ON signals(symbol, interval, detected_at);
CREATE INDEX IF NOT EXISTS idx_signals_type ON signals(signal_type);

-- Schema version tracking
CREATE TABLE IF NOT EXISTS schema_version (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`,
	},
}

// RunMigrations executes all pending database migrations
func (db *Database) RunMigrations() error {
	// Get current version
	var currentVersion int
	err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_version").Scan(&currentVersion)
	if err != nil {
		// Table might not exist yet, start from 0
		currentVersion = 0
	}

	// Run pending migrations
	for _, m := range migrations {
		if m.Version <= currentVersion {
			continue
		}

		if err := db.runMigration(m); err != nil {
			return fmt.Errorf("migration %d (%s) failed: %w", m.Version, m.Name, err)
		}
	}

	return nil
}

// runMigration executes a single migration within a transaction
func (db *Database) runMigration(m Migration) error {
	return db.Transaction(func(tx *sql.Tx) error {
		// Execute migration SQL
		if _, err := tx.Exec(m.SQL); err != nil {
			return fmt.Errorf("failed to execute migration SQL: %w", err)
		}

		// Record migration
		if _, err := tx.Exec(
			"INSERT INTO schema_version (version, name) VALUES (?, ?)",
			m.Version, m.Name,
		); err != nil {
			return fmt.Errorf("failed to record migration: %w", err)
		}

		return nil
	})
}

// GetSchemaVersion returns the current schema version
func (db *Database) GetSchemaVersion() (int, error) {
	var version int
	err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_version").Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("failed to get schema version: %w", err)
	}
	return version, nil
}
