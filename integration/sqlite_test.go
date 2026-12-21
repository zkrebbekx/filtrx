//go:build integration

package integration

import (
	"testing"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"

	"github.com/zkrebbekx/filtrx"
)

func TestSQLite(t *testing.T) {
	db, err := sqlx.Connect("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = db.Close() }()
	// An in-memory SQLite database is private to a single connection; pin the
	// pool to one so the schema persists across the suite's queries.
	db.SetMaxOpenConns(1)

	runSuite(t, db, filtrx.SQLite)
	runMutations(t, db, filtrx.SQLite)
	runSoftDelete(t, db, filtrx.SQLite)
}
