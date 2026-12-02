package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/dottmp/asduptime/db"
)

const retryDelay = time.Second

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
			s.startCheck(m)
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

// startCheck runs a monitor check in the background.
func (s *Server) startCheck(m db.Monitor) {
	if _, busy := s.inFlight.LoadOrStore(m.ID, struct{}{}); busy {
		return
	}

	go func() {
		defer s.inFlight.Delete(m.ID)
		s.checkMonitor(m)
	}()
}

func (s *Server) checkMonitor(m db.Monitor) {
	timeout := time.Duration(m.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = db.DefaultTimeout * time.Second
	}

	attempts := m.Retries + 1
	if attempts < 1 {
		attempts = 1
	}

	status, checkErr, responseTime := "down", "", int64(0)

	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			time.Sleep(retryDelay)
		}

		var retry bool
		status, checkErr, responseTime, retry = s.checkOnce(m.URL, timeout)
		if status == "up" || !retry {
			break
		}
	}

	err := s.store.RecordCheck(db.MonitorCheck{
		MonitorID:      m.ID,
		Status:         status,
		ResponseTimeMS: responseTime,
		Error:          checkErr,
	})
	if err != nil {
		log.Printf("record check %d: %v", m.ID, err)
	}
}

// checkOnce performs a single request and reports whether a failure is worth retrying.
func (s *Server) checkOnce(rawURL string, timeout time.Duration) (status, errMsg string, ms int64, retry bool) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "down", err.Error(), 0, false
	}

	start := time.Now()
	res, err := s.client.Do(req)
	ms = time.Since(start).Milliseconds()

	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// drop the `Get "https://…":` prefix; the row already shows the URL
			errMsg = urlErr.Err.Error()
		} else {
			errMsg = err.Error()
		}

		return "down", errMsg, ms, true
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode >= 400 {
		retry = res.StatusCode == http.StatusRequestTimeout ||
			res.StatusCode == http.StatusTooManyRequests ||
			res.StatusCode >= 500

		return "down", res.Status, ms, retry
	}

	return "up", "", ms, false
}
