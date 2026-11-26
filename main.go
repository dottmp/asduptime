package main

import (
	"database/sql"
	"embed"
	"log"
	"net/http"

	"github.com/dottmp/asd-uptime/db"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed static/*
var static embed.FS

type Server struct {
	database *sql.DB
}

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
	srv := &Server{database: conn}

	go srv.StartChecker()

	mux.HandleFunc("/", srv.handlePage)

	mux.Handle("/static/", http.FileServer(http.FS(static)))

	log.Printf("server running on http://localhost%s", addr)

	log.Fatal(http.ListenAndServe(addr, mux))
}
