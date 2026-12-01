package db

import (
	"database/sql"
)

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS monitors (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		url TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,

	`CREATE TABLE IF NOT EXISTS monitor_checks (
		id INTEGER PRIMARY KEY,
		monitor_id INTEGER NOT NULL,
		status TEXT NOT NULL,
		response_time_ms INTEGER NOT NULL,
		error TEXT,
		checked_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,

	`CREATE INDEX IF NOT EXISTS idx_monitor_checks_monitor_id
		ON monitor_checks (monitor_id, id)`,
}

func Migrate(db *sql.DB) error {
	// loop exec migrations
	for _, migration := range migrations {
		_, err := db.Exec(migration)
		if err != nil {
			return err
		}
	}

	return nil
}
