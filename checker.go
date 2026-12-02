package main

import (
	"fmt"
	"log"
	"time"

	"github.com/dottmp/asd-uptime/db"
)

func (s *Server) StartChecker() {
	const (
		// base tick: how often we look for monitors that are due
		tick          = 5 * time.Second
		pruneEvery    = time.Hour
		retentionDays = 7
	)

	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	lastPrune := time.Now()

	// loop once per tick
	for range ticker.C {
		monitors, err := s.store.ListMonitors()
		if err != nil {
			log.Printf("tick: %v", err)
			continue
		}

		now := time.Now()
		for _, m := range monitors {
			if !m.Due(now) {
				continue
			}
			s.checkMonitor(m)
		}

		if time.Since(lastPrune) >= pruneEvery {
			lastPrune = time.Now()

			if n, err := s.store.PruneOldChecks(retentionDays); err != nil {
				log.Printf("prune: %v", err)
			} else if n > 0 {
				log.Printf("pruned %d old checks", n)
			}
		}
	}
}

func (s *Server) checkMonitor(m db.Monitor) {
	start := time.Now()

	status := "up"
	var checkErr string

	res, err := s.client.Get(m.URL)

	if err != nil {
		status = "down"
		checkErr = err.Error()
	} else {
		defer func() { _ = res.Body.Close() }()

		if res.StatusCode >= 400 {
			status = "down"
			checkErr = fmt.Sprintf("status %d", res.StatusCode)
		}

	}

	elapsed := time.Since(start)

	err = s.store.RecordCheck(db.MonitorCheck{
		MonitorID:      m.ID,
		Status:         status,
		ResponseTimeMS: elapsed.Milliseconds(),
		Error:          checkErr,
	})
	if err != nil {
		log.Printf("record check %d: %v", m.ID, err)
	}
}
