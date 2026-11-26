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

	rows, err := s.database.Query("SELECT id, name, url FROM monitors")
	if err != nil {
		log.Printf("query monitors: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	for rows.Next() {
		var id int
		var name, url string

		if err := rows.Scan(&id, &name, &url); err != nil {
			log.Printf("scan monitors: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		listHtml += fmt.Sprintf("<li>%s - <a href='%s'>%s</a></li>", name, url, url)
	}

	fmt.Fprintf(w, html, listHtml)
}
