package main

import (
	"log"
	"net/http"

	"github.com/dottmp/asd-uptime/components"
)

// ─── handlePage ────────────────────────────────────
func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")

	monitors, err := s.store.ListMonitors()
	if err != nil {
		log.Printf("list monitors: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.Layout(components.Page(monitors)).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}
