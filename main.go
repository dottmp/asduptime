package main

import (
	"embed"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/dottmp/asd-uptime/components"
	"github.com/dottmp/asd-uptime/db"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed static/*
var static embed.FS

type Server struct {
	store  *db.Store
	client http.Client
}

func main() {
	log.Printf("starting server...")

	//─── configs ───────────────────────────────────────
	port := flag.String("port", envOr("APP_PORT", "8080"), "port to listen on")
	dbPath := flag.String("db", "data.db", "path to the sqlite db file")
	flag.Parse()

	addr := ":" + *port

	conn, err := db.Connect(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("db connected ✅")

	if err := db.Seed(conn); err != nil {
		log.Fatal(err)
	}
	log.Printf("db seeded 🌱")

	//─── server ────────────────────────────────────────
	footer, ok := components.FooterLinksFor(os.Getenv("SOURCE_REPO"))
	if !ok {
		log.Printf("SOURCE_REPO is not an http(s) url, using default footer")
	}

	srv := &Server{
		store:  db.NewStore(conn),
		client: http.Client{Timeout: 5 * time.Second},
	}

	go srv.StartChecker()

	//─── handlers ──────────────────────────────────────
	mux := http.NewServeMux()

	mux.Handle("/static/", http.FileServer(http.FS(static)))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		srv.handlePage(w, r, footer)
	})

	mux.HandleFunc("GET /monitors", srv.handleMonitorsFragment)
	mux.HandleFunc("POST /monitors", srv.handleAddMonitor)

	mux.HandleFunc("DELETE /monitors/{id}", srv.handleDeleteMonitor)

	mux.HandleFunc("PUT /monitors/{id}", srv.handleUpdateMonitor)

	mux.HandleFunc("GET /monitors/{id}/edit", srv.handleEditMonitorForm)
	mux.HandleFunc("GET /monitors/{id}/delete", srv.handleDeleteDialog)

	mux.HandleFunc("GET /monitors/{id}/row", srv.handleMonitorRow)

	//─── after ─────────────────────────────────────────
	log.Printf("server running on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
