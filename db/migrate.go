package db

import (
	"database/sql"
	"errors"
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

	`CREATE INDEX IF NOT EXISTS idx_monitor_checks_checked_at
		ON monitor_checks (monitor_id, checked_at)`,
}

func Migrate(db *sql.DB) error {
	// loop exec migrations
	for _, migration := range migrations {
		_, err := db.Exec(migration)
		if err != nil {
			return err
		}
	}

	// columns added after the first schema
	columns := []struct {
		name string
		ddl  string
	}{
		{"interval_seconds", `ALTER TABLE monitors ADD COLUMN interval_seconds INTEGER NOT NULL DEFAULT 30`},
		{"timeout_seconds", `ALTER TABLE monitors ADD COLUMN timeout_seconds INTEGER NOT NULL DEFAULT 5`},
		{"retries", `ALTER TABLE monitors ADD COLUMN retries INTEGER NOT NULL DEFAULT 2`},
	}

	for _, c := range columns {
		if err := addColumn(db, "monitors", c.name, c.ddl); err != nil {
			return err
		}
	}

	return nil
}

// addColumn runs  only when the column is missing.
func addColumn(db *sql.DB, table, column, ddl string) error {
	var name string

	err := db.QueryRow(
		`SELECT name FROM pragma_table_info(?) WHERE name = ?`,
		table, column,
	).Scan(&name)
	if err == nil {
		return nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	_, err = db.Exec(ddl)

	return err
}
