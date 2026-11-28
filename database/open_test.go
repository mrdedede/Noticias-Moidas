package database

import (
	"path/filepath"
	"testing"
)

// Checks that the file opened is the one named by NEWSFEED_DB and that FKs are on.
func TestOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	t.Setenv("NEWSFEED_DB", path)
	want, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	want = filepath.Join(want, "test.db")
	db, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var fk int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil || fk != 1 {
		t.Fatalf("foreign_keys = %d, err = %v; want 1", fk, err)
	}
	var file string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name = 'main'").Scan(&file); err != nil || file != want {
		t.Fatalf("db file = %q, err = %v; want %q", file, err, want)
	}
}
