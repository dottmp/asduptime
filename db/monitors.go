package db

import "time"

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
