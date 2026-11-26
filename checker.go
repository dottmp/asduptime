package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/dottmp/asd-uptime/db"
)

func (s *Server) StartChecker() {
	const duration time.Duration = 30

	// 30s timer
	ticker := time.NewTicker(duration * time.Second)

	defer ticker.Stop()

	// loop once per tick
	for range ticker.C {
		log.Printf("checking monitors...")
	}
}

func checkMonitor(conn *sql.DB, m db.Monitor) error {
	start := time.Now()

	client := http.Client{Timeout: 5 * time.Second}

	res, err := client.Get(m.URL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	end := time.Now()

	elapsed := end.Sub(start)

	log.Printf("elapsed: %s", elapsed)

	return nil
}
