package db

import (
	"time"
)

type Monitor struct {
	ID   int
	Name string
	URL  string
}

type MonitorStatus struct {
	Monitor
	Status         string
	ResponseTimeMS int64
	CheckedAt      string
}

type MonitorCheck struct {
	ID             int
	MonitorID      int
	Status         string
	ResponseTimeMS int64
	Error          string
	CheckedAt      time.Time
}

//─── monitor ───────────────────────────────────────

// ListMonitors gets all monitors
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

// AddMonitor adds a new monitor
func (s *Store) AddMonitor(name string, url string) error {
	_, err := s.conn.Exec(`INSERT INTO monitors (name, url) VALUES (?, ?)`, name, url)

	return err
}

// DeleteMonitor with {id}
func (s *Store) DeleteMonitor(id int) error {
	_, err := s.conn.Exec(`DELETE FROM monitors WHERE id = ?`, id)

	return err
}

// ListMonitorsWithStatus list monitors with statuses
func (s *Store) ListMonitorsWithStatus() ([]MonitorStatus, error) {
	var statuses []MonitorStatus

	rows, err := s.conn.Query(`SELECT
		m.id, m.name, m.url,
		COALESCE(c.status, 'unknown'),
		COALESCE(c.response_time_ms, 0),
		COALESCE(c.checked_at, '')
	FROM monitors m
	LEFT JOIN monitor_checks c
		ON c.id = (
			SELECT id FROM monitor_checks
			WHERE monitor_id = m.id
			ORDER BY id DESC
			LIMIT 1
		)
	ORDER BY m.id`)
	if err != nil {
		return nil, err
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {

		var id int
		var name, url, status, checkedAt string
		var responseTimeMS int64

		if err := rows.Scan(&id, &name, &url, &status, &responseTimeMS, &checkedAt); err != nil {
			return nil, err
		}

		statuses = append(statuses, MonitorStatus{
			ID:             id,
			Name:           name,
			URL:            url,
			Status:         status,
			CheckedAt:      checkedAt,
			ResponseTimeMS: responseTimeMS,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return statuses, nil
}

//─── checks ────────────────────────────────────────

// RecordCheck records checks
func (s *Store) RecordCheck(check MonitorCheck) error {
	_, err := s.conn.Exec(
		`INSERT INTO monitor_checks (monitor_id, status, response_time_ms, error, checked_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		check.MonitorID, check.Status, check.ResponseTimeMS, check.Error,
	)

	return err
}

// DeleteChecksByMonitorID prunes all checks for a certain monitor
func (s *Store) DeleteChecksByMonitorID(id int) error {
	_, err := s.conn.Exec("DELETE FROM monitor_checks WHERE monitor_id = ?", id)

	return err
}
