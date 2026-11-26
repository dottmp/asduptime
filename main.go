package main

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"net/http"

	"github.com/dottmp/asd-uptime/db"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed static/*
var static embed.FS

func main() {
	log.Printf("starting server...")
	//─── configs ───────────────────────────────────────

	port := "8080"
	addr := ":" + port
	mux := http.NewServeMux()

	conn, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("db connected ✅")

	if err := db.Seed(conn); err != nil {
		log.Fatal(err)
	}
	log.Printf("db seeded 🌱")

	//─── server ────────────────────────────────────────

	handler := pageHandler(conn)

	mux.HandleFunc("/", handler)

	mux.Handle("/static/", http.FileServer(http.FS(static)))

	log.Printf("server running on http://localhost%s", addr)

	log.Fatal(http.ListenAndServe(addr, mux))
}

// ─── handlers ──────────────────────────────────────

func pageHandler(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, request *http.Request) {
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

		rows, err := conn.Query("SELECT id, name, url FROM monitors")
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
}
