// Package db handles all db logic
package db

import (
	"database/sql"
)

func Connect() (*sql.DB, error) {
	// init database
	db, err := sql.Open("sqlite3", "data.db")
	if err != nil {
		return nil, err
	}

	// verify connetion
	if err := db.Ping(); err != nil {
		return nil, err
	}

	if err := Migrate(db); err != nil {
		return nil, err
	}

	return db, nil
}
