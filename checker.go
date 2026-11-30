package main

import (
	"fmt"
	"log"
	"time"

	"github.com/dottmp/asd-uptime/db"
)

func (s *Server) StartChecker() {
	// 30s timer
	ticker := time.NewTicker(30 * time.Second)

	defer ticker.Stop()

	// loop once per tick
	for range ticker.C {
		monitors, err := s.store.ListMonitors()
		if err != nil {
			log.Printf("tick: %v", err)
			continue
		}

		for _, m := range monitors {
			s.checkMonitor(m)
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
