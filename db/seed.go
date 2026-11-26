package db

import (
	"database/sql"
)

var seedMonitors = []Monitor{
	{Name: "Example", URL: "https://example.com"},
	{Name: "localhost", URL: "http://localhost:8080"},
}

func Seed(db *sql.DB) error {
	var count int

	if err := db.QueryRow(`SELECT COUNT(*) FROM monitors`).Scan(&count); err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	for _, seed := range seedMonitors {
		_, err := db.Exec(`INSERT OR IGNORE INTO monitors (name, url) VALUES (?, ?)`, seed.Name, seed.URL)
		if err != nil {
			return err
		}
	}

	return nil
}
