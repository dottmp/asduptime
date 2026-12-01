package db

import (
	"fmt"
	"slices"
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
	Uptime24h      float64
	CheckedAt      string
	Checks         []string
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
func (s *Store) AddMonitor(name string, url string) (int, error) {
	res, err := s.conn.Exec(`INSERT INTO monitors (name, url) VALUES (?, ?)`, name, url)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// DeleteMonitor removes a monitor and all of its checks
func (s *Store) DeleteMonitor(id int) error {
	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM monitor_checks WHERE monitor_id = ?`, id); err != nil {
		return err
	}

	if _, err := tx.Exec(`DELETE FROM monitors WHERE id = ?`, id); err != nil {
		return err
	}

	return tx.Commit()
}

const monitorStatusSelect = `SELECT
		m.id, m.name, m.url,
		COALESCE(c.status, 'unknown'),
		COALESCE(c.response_time_ms, 0),
		COALESCE(c.checked_at, ''),
		COALESCE((
			SELECT ROUND(100.0 * SUM(CASE WHEN status = 'up' THEN 1 ELSE 0 END) / COUNT(*), 1)
			FROM monitor_checks
			WHERE monitor_id = m.id
			  AND checked_at >= datetime('now', '-1 day')
		), -1) AS uptime_24h
	FROM monitors m
	LEFT JOIN monitor_checks c
		ON c.id = (
			SELECT id FROM monitor_checks
			WHERE monitor_id = m.id
			ORDER BY id DESC
			LIMIT 1
		)`

type scanner interface {
	Scan(dest ...any) error
}

func scanMonitorStatus(row scanner) (MonitorStatus, error) {
	var ms MonitorStatus
	err := row.Scan(
		&ms.ID, &ms.Name, &ms.URL,
		&ms.Status, &ms.ResponseTimeMS,
		&ms.CheckedAt, &ms.Uptime24h,
	)
	return ms, err
}

// ListMonitorsWithStatus list monitors with statuses
func (s *Store) ListMonitorsWithStatus() ([]MonitorStatus, error) {
	var statuses []MonitorStatus

	rows, err := s.conn.Query(monitorStatusSelect + ` ORDER BY m.id`)
	if err != nil {
		return nil, err
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		ms, err := scanMonitorStatus(rows)
		if err != nil {
			return nil, err
		}
		statuses = append(statuses, ms)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	checks, err := s.RecentChecks(40, len(statuses))
	if err != nil {
		return nil, err
	}

	for i := range statuses {
		monitorChecks := checks[statuses[i].ID]
		// oldest check first
		slices.Reverse(monitorChecks)
		statuses[i].Checks = monitorChecks
	}

	return statuses, nil
}

// GetMonitorStatus returns a single monitor with its latest check and status.
func (s *Store) GetMonitorStatus(id int) (MonitorStatus, error) {
	ms, err := scanMonitorStatus(s.conn.QueryRow(monitorStatusSelect+` WHERE m.id = ?`, id))
	if err != nil {
		return MonitorStatus{}, err
	}

	checks, err := s.RecentChecks(40, 1)
	if err != nil {
		return MonitorStatus{}, err
	}

	monitorChecks := checks[id]
	slices.Reverse(monitorChecks)
	ms.Checks = monitorChecks

	return ms, nil
}

// ─── checks ────────────────────────────────────────

// RecordCheck records checks
func (s *Store) RecordCheck(check MonitorCheck) error {
	_, err := s.conn.Exec(
		`INSERT INTO monitor_checks (monitor_id, status, response_time_ms, error, checked_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		check.MonitorID, check.Status, check.ResponseTimeMS, check.Error,
	)

	return err
}

// PruneOldChecks deletes checks older than *days*
func (s *Store) PruneOldChecks(days int) (int64, error) {
	res, err := s.conn.Exec(
		`DELETE FROM monitor_checks WHERE checked_at < datetime('now', ?)`,
		fmt.Sprintf("-%d days", days),
	)
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// RecentChecks returns the most recent statuses per monitor, newest first.
func (s *Store) RecentChecks(perMonitor int, monitorCount int) (map[int][]string, error) {
	checks := make(map[int][]string)

	rows, err := s.conn.Query(
		`SELECT monitor_id, status FROM monitor_checks ORDER BY id DESC LIMIT ?`,
		perMonitor*monitorCount,
	)
	if err != nil {
		return nil, err
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var monitorID int
		var status string

		if err := rows.Scan(&monitorID, &status); err != nil {
			return nil, err
		}

		if len(checks[monitorID]) < perMonitor {
			checks[monitorID] = append(checks[monitorID], status)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return checks, nil
}
