package database

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestOpenMigratesLegacyProductTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacyDB, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacyDB.Exec(`
		CREATE TABLE Product (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			amount INTEGER NOT NULL,
			total NUMERIC NOT NULL,
			fk_user INTEGER
		);
		INSERT INTO Product (name, amount, total) VALUES
			('Arroz', 5, 2.5),
			('arroz', 3, 2);
	`)
	if err != nil {
		legacyDB.Close()
		t.Fatal(err)
	}
	if err := legacyDB.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var category string
	if err := db.QueryRow(`SELECT category FROM Product WHERE name = 'Arroz'`).Scan(&category); err != nil {
		t.Fatal(err)
	}
	if category != "" {
		t.Fatalf("migrated category = %q, want empty value", category)
	}
	if _, err := db.Exec(`INSERT INTO Product (name, amount, total) VALUES (' ARROZ ', 1, 1)`); err == nil {
		t.Fatal("expected migrated database to reject new duplicate product names")
	}
}

func TestOpenEnforcesProductNameUniqueness(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec(`INSERT INTO Product (name, amount, total) VALUES ('Arroz', 5, 2.5)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO Product (name, amount, total) VALUES (' ARROZ ', 1, 1)`); err == nil {
		t.Fatal("expected database to reject duplicate product names")
	}
}
