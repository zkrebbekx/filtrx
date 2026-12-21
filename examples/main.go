// Command examples is a small HTTP server that demonstrates every filtrx feature
// against a real PostgreSQL database: struct filters from the wire, offset and
// keyset pagination, Relay connections, joins, EXISTS, grouping, full-text search
// with relevance, array operators, soft deletes and filter-driven CRUD.
//
// Run it with docker compose (see README), or point DATABASE_URL at any Postgres
// and `go run .`. On start it applies schema.sql (drops and recreates the demo
// tables) and serves on :8080.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

//go:embed schema.sql
var schema string

// localDSN is the database of the docker compose demo (see compose.yaml).
const localDSN = "postgres://filtrx:filtrx@localhost:5432/filtrx?sslmode=disable" //nolint:gosec // G101: the demo database's public password.

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = localDSN
	}

	db, err := connect(dsn)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}
	log.Println("schema applied and seeded")

	s := &Server{store: &Store{db: db}}
	srv := &http.Server{Addr: ":8080", Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("filtrx examples listening on %s", srv.Addr)
	return srv.ListenAndServe()
}

// connect retries briefly so the server can start alongside Postgres under
// docker compose, where the database may not be ready on the first try.
func connect(dsn string) (*sqlx.DB, error) {
	var lastErr error
	for i := range 30 {
		db, err := sqlx.Connect("postgres", dsn)
		if err == nil {
			return db, nil
		}
		lastErr = err
		log.Printf("waiting for database (%d/30): %v", i+1, err)
		time.Sleep(time.Second)
	}
	return nil, fmt.Errorf("connect: %w", lastErr)
}
