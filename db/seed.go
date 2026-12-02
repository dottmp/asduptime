package db

import (
	"database/sql"
)

var seedMonitors = []Monitor{
	{Name: "Example", URL: "https://example.com"},
	{Name: "localhost", URL: "http://localhost:8080"},
}

// Seed inserts the example monitors when the table is empty.
// It returns how many monitors it added.
func Seed(db *sql.DB) (int, error) {
	var count int

	if err := db.QueryRow(`SELECT COUNT(*) FROM monitors`).Scan(&count); err != nil {
		return 0, err
	}

	if count > 0 {
		return 0, nil
	}

	added := 0

	for _, seed := range seedMonitors {
		res, err := db.Exec(`INSERT OR IGNORE INTO monitors (name, url) VALUES (?, ?)`, seed.Name, seed.URL)
		if err != nil {
			return added, err
		}

		if n, err := res.RowsAffected(); err == nil {
			added += int(n)
		}
	}

	return added, nil
}
