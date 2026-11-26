package main

import (
	"fmt"
	"log"
	"net/http"
)

// ─── handlePage ────────────────────────────────────
func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")

	html := `<!DOCTYPE html>
		<html>
  		<head>
    		<link rel="stylesheet" href="/static/css/index.css">
  		</head>
  		<body>
				<h1>asd uptime</h1>
				<ul>
					%s
				</ul>
			</body>
		</html>`

	var listHtml string

	monitors, err := s.store.ListMonitors()
	if err != nil {
		log.Printf("list monitors: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	for _, m := range monitors {
		listHtml += fmt.Sprintf("<li>%s - <a href='%s'>%s</a></li>", m.Name, m.URL, m.URL)
	}

	fmt.Fprintf(w, html, listHtml)
}
