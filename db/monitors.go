package db

import (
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
		return 0, nil
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, nil
	}

	return int(id), nil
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
		var uptime24h float64

		if err := rows.Scan(&id, &name, &url, &status, &responseTimeMS, &checkedAt, &uptime24h); err != nil {
			return nil, err
		}

		statuses = append(statuses, MonitorStatus{
			ID:             id,
			Name:           name,
			URL:            url,
			Status:         status,
			ResponseTimeMS: responseTimeMS,
			CheckedAt:      checkedAt,
			Uptime24h:      uptime24h,
		})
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

func (s *Store) GetMonitorStatus(id int) (MonitorStatus, error) {
	var ms MonitorStatus

	err := s.conn.QueryRow(`SELECT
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
		)
	WHERE m.id = ?`, id).Scan(
		&ms.ID,
		&ms.Name, &ms.URL,
		&ms.Status, &ms.ResponseTimeMS,
		&ms.CheckedAt, &ms.Uptime24h,
	)
	if err != nil {
		return MonitorStatus{}, err
	}

	return ms, nil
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
