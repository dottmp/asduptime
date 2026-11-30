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

	defer func() { _ = rows.Close() }()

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

func (s *Store) AddMonitor(name string, url string) error {
	_, err := s.conn.Exec(`INSERT INTO monitors (name, url) VALUES (?, ?)`, name, url)

	return err
}

func (s *Store) DeleteMonitor(id int) error {
	_, err := s.conn.Exec(`DELETE FROM monitors WHERE id = ?`, id)

	return err
}

func (s *Store) PruneMonitorChecks(id int) error {
	_, err := s.conn.Exec("DELETE FROM monitor_checks WHERE monitor_id = ?", id)

	return err
}

func (s *Store) RecordCheck(check MonitorCheck) error {
	_, err := s.conn.Exec(
		`INSERT INTO monitor_checks (monitor_id, status, response_time_ms, error, checked_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		check.MonitorID, check.Status, check.ResponseTimeMS, check.Error,
	)

	return err
}
