package main

import (
	"fmt"
	"log"
	"time"

	"github.com/dottmp/asd-uptime/db"
)

func (s *Server) StartChecker() {
	const (
		checkInterval = 30 * time.Second
		pruneEvery    = 120 // ticks; about once an hour
		retentionDays = 7
	)

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	// loop once per tick
	ticks := 0
	for range ticker.C {
		monitors, err := s.store.ListMonitors()
		if err != nil {
			log.Printf("tick: %v", err)
			continue
		}

		for _, m := range monitors {
			s.checkMonitor(m)
		}

		if ticks%pruneEvery == 0 {
			if n, err := s.store.PruneOldChecks(retentionDays); err != nil {
				log.Printf("prune: %v", err)
			} else if n > 0 {
				log.Printf("pruned %d old checks", n)
			}
		}
		ticks++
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
