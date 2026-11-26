package db

import (
	"database/sql"
	"time"
)

type Monitor struct {
	ID   int
	Name string
	URL  string
}

type MonitorCheck struct {
	ID             int
	MonitorID      int
	Status         string
	ResponseTimeMS int64
	Error          string
	CheckedAt      time.Time
}

type Store struct {
	conn *sql.DB
}

func NewStore(conn *sql.DB) *Store {
	return &Store{conn}
}

func (s *Store) ListMonitors() ([]Monitor, error) {
	var monitors []Monitor

	rows, err := s.conn.Query("SELECT id, name, url FROM monitors")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var id int
		var name, url string

		if err := rows.Scan(&id, &name, &url); err != nil {
			return nil, err
		}

		monitors = append(monitors, Monitor{ID: id, Name: name, URL: url})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return monitors, nil
}

// func (s *Store) RecordMonitorCheck(monitorID int) (MonitorCheck, error) {
// 	result, err := s.conn.Exec(`INSERT  INTO monitor_checks (name, url) VALUES (?, ?)`)
// 	if err != nil {
// 		return nil, err
// 	}
// }
