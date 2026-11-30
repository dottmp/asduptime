package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/dottmp/asd-uptime/components"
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

// ─── monitors ──────────────────────────────────────

// Add
func (s *Server) handleAddMonitor(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		log.Printf("parse form %v", err)
		http.Error(w, "error parsing form", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	url := r.FormValue("url")

	if name == "" || url == "" {
		log.Printf("validate form missing name or url")
		http.Error(w, "name and url is required", http.StatusBadRequest)
		return
	}

	if err := s.store.AddMonitor(name, url); err != nil {
		log.Printf("add monitor %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	monitors, err := s.store.ListMonitorsWithStatus()
	if err != nil {
		log.Printf("list monitors: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.Monitors(monitors).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

// Delete
func (s *Server) handleDeleteMonitor(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")

	ID, err := strconv.Atoi(rawID)
	if err != nil {
		log.Printf("bad id %v %v", rawID, err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return

	}

	if err := s.store.DeleteMonitor(ID); err != nil {
		log.Printf("delete monitor %v %v", ID, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := s.store.DeleteChecksByMonitorID(ID); err != nil {
		log.Printf("prune monitor checks for %v %v", ID, err)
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
