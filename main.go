package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/dottmp/asduptime/components"
	"github.com/dottmp/asduptime/db"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed static/*
var static embed.FS

var version = "dev"

type Server struct {
	store  *db.Store
	client http.Client
}

func main() {
	//─── configs ───────────────────────────────────────
	port := flag.String("port", envOr("APP_PORT", "8080"), "port to listen on")
	dbPath := flag.String("db", "data.db", "path to the sqlite db file")
	seed := flag.Bool("seed", false, "add example monitors and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(versionString())
		return
	}

	log.Printf("starting server... %s", versionString())

	addr := ":" + *port

	conn, err := db.Connect(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("db connected ✅")

	// seeding is opt-in so a fresh install starts empty
	if *seed {
		added, err := db.Seed(conn)
		if err != nil {
			log.Fatal(err)
		}

		if added == 0 {
			log.Printf("monitors already exist, nothing to seed")
		} else {
			log.Printf("added %d example monitors 🌱", added)
		}

		return
	}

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
	mux.HandleFunc("POST /monitors/{id}/clone", srv.handleCloneMonitor)

	mux.HandleFunc("GET /monitors/{id}/row", srv.handleMonitorRow)

	//─── after ─────────────────────────────────────────
	log.Printf("server running on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

//─── utils ─────────────────────────────────────────

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}

func versionString() string {
	return fmt.Sprintf("asduptime %s (%s %s/%s)", version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}
