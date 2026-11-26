package main

import (
	"log"
	"time"
)

const timer time.Duration = 30

func (s *Server) StartChecker() {
	// 30s timer
	ticker := time.NewTicker(timer * time.Second)

	defer ticker.Stop()

	// loop once per tick
	for range ticker.C {
		log.Printf("checking monitors...")
	}
}
