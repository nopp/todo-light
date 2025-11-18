package main

import (
	"database/sql"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"

	"todo-light/internal/server"
	"todo-light/internal/storage"
)

//go:embed web
var embeddedFiles embed.FS

func main() {
	db, err := sql.Open("sqlite3", "./todos.db?_busy_timeout=5000&_foreign_keys=on")
	if err != nil {
		log.Fatalf("opening database: %v", err)
	}
	defer db.Close()

	if err := storage.Migrate(db); err != nil {
		log.Fatalf("migrating database: %v", err)
	}

	staticFS, err := fs.Sub(embeddedFiles, "web")
	if err != nil {
		log.Fatalf("loading static files: %v", err)
	}

	srv := server.New(db, staticFS)

	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := host + ":" + port

	log.Printf("Server running on http://%s", addr)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
