// Package database opens the SQLite database used by the app.
package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// Open connects to the SQLite file named by NEWSFEED_DB.
func Open() (*sql.DB, error) {
	path := os.Getenv("NEWSFEED_DB")
	if path == "" {
		return nil, fmt.Errorf("NEWSFEED_DB is not set")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := "file:" + abs +
		"?_pragma=foreign_keys(1)" + // schema uses REFERENCES; SQLite ignores FKs unless on
		"&_pragma=busy_timeout(5000)" + // wait instead of failing on a locked DB
		"&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
