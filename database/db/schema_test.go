package db_test

import (
	"database/sql"
	"os"
	"testing"

	_ "modernc.org/sqlite"
)

// The schema before this change, used to build a database with existing rows.
const schemaV1 = `CREATE TABLE articles (
    link        TEXT PRIMARY KEY,
    outlet      TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT,
    published   INTEGER,
    fetched_at  INTEGER NOT NULL
);`

const insertFull = `INSERT INTO articles
    (link, outlet, title, description, published, fetched_at, text, text_method)
    VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	// Each new connection to :memory: is a separate empty database.
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	return db
}

func applyFile(t *testing.T, db *sql.DB, path string) {
	t.Helper()
	ddl, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(ddl)); err != nil {
		t.Fatalf("applying %s: %v", path, err)
	}
}

func TestSchemaAcceptsKnownMethods(t *testing.T) {
	db := openTestDB(t)
	applyFile(t, db, "../schema.sql")

	for _, method := range []string{"feed", "html", "snippet"} {
		_, err := db.Exec(insertFull, "https://x/"+method, "g1", "Título", "resumo", nil, 1700000000, "texto", method)
		if err != nil {
			t.Errorf("method %q rejected: %v", method, err)
		}
	}
}

func TestSchemaRejectsInvalidRows(t *testing.T) {
	tests := []struct {
		name   string
		text   any
		method any
	}{
		{"unknown method", "texto", "magic"},
		{"empty method", "texto", ""},
		{"null method", "texto", nil},
		{"empty text", "", "feed"},
		{"null text", nil, "feed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openTestDB(t)
			applyFile(t, db, "../schema.sql")

			_, err := db.Exec(insertFull, "https://x/1", "g1", "Título", nil, nil, 1700000000, tt.text, tt.method)
			if err == nil {
				t.Fatal("row accepted, want constraint error")
			}
		})
	}
}

func TestMigrationLeavesNoRowWithoutTextOrMethod(t *testing.T) {
	db := openTestDB(t)
	if _, err := db.Exec(schemaV1); err != nil {
		t.Fatal(err)
	}
	// A row from before the migration has no text and no method.
	if _, err := db.Exec(`INSERT INTO articles (link, outlet, title, fetched_at)
		VALUES ('https://x/old', 'g1', 'Antigo', 1700000000)`); err != nil {
		t.Fatal(err)
	}

	applyFile(t, db, "../migrations/002_text_and_method.sql")

	// The migration must leave the stored-article invariant true.
	var invalid int
	err := db.QueryRow(`SELECT COUNT(*) FROM articles
		WHERE text IS NULL OR text = '' OR text_method IS NULL OR text_method = ''`).Scan(&invalid)
	if err != nil {
		t.Fatal(err)
	}
	if invalid != 0 {
		t.Fatalf("%d stored rows lack text or method after migration", invalid)
	}
}
