package main

import (
	"log"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"

	"github.com/dottmp/asd-uptime/components"
	"github.com/dottmp/asd-uptime/db"
)

// ─── handlePage ────────────────────────────────────
func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")

	monitors, err := s.store.ListMonitorsWithStatus()
	if err != nil {
		log.Printf("list monitors: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.Layout(components.MonitorPage(monitors)).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

func (s *Server) handleMonitorRow(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("bad id %v", err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	ms, err := s.store.GetMonitorStatus(id)
	if err != nil {
		log.Printf("get monitor status %v %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.MonitorRow(ms).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

// ─── monitors ──────────────────────────────────────

func (s *Server) renderFormError(w http.ResponseWriter, r *http.Request, msg string) {
	w.WriteHeader(http.StatusUnprocessableEntity)

	if err := components.FormError(msg).Render(r.Context(), w); err != nil {
		log.Printf("render form error: %v", err)
	}
}

// Add
func (s *Server) handleAddMonitor(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		log.Printf("parse form %v", err)
		http.Error(w, "error parsing form", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	url := strings.TrimSpace(r.FormValue("url"))

	if name == "" {
		s.renderFormError(w, r, "name is required")
		return
	}

	if url == "" {
		s.renderFormError(w, r, "url is required")
		return
	}

	parsed, err := neturl.Parse(url)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		log.Printf("validate form invalid url %q", url)
		s.renderFormError(w, r, "url must start with http:// or https://")
		return
	}

	id, err := s.store.AddMonitor(name, url)
	if err != nil {
		log.Printf("add monitor %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	m := db.Monitor{ID: id, Name: name, URL: url}

	go s.checkMonitor(m)

	ms := db.MonitorStatus{
		Monitor:   m,
		Status:    "unknown",
		Uptime24h: -1,
	}

	// clear any previous error, then append the new row
	if err := components.FormError("").Render(r.Context(), w); err != nil {
		log.Printf("render form error: %v", err)
	}
	if err := components.MonitorRow(ms).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

// Delete
func (s *Server) handleDeleteMonitor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("bad id %v", err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return

	}

	if err := s.store.DeleteMonitor(id); err != nil {
		log.Printf("delete monitor %v %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleMonitorsFragment(w http.ResponseWriter, r *http.Request) {
	statuses, err := s.store.ListMonitorsWithStatus()
	if err != nil {
		log.Printf("list monitors with statuses %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.Monitors(statuses).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}
