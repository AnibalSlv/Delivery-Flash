package database

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}

	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to SQLite database: %w", err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable SQLite foreign keys: %w", err)
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS "User" (
			"id" INTEGER PRIMARY KEY AUTOINCREMENT,
			"name" TEXT,
			"email" TEXT,
			"telephone" INTEGER,
			"direction" TEXT
		)
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("ensure User table exists: %w", err)
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS "Product" (
			"id" INTEGER PRIMARY KEY AUTOINCREMENT,
			"name" TEXT NOT NULL,
			"amount" INTEGER NOT NULL,
			"total" NUMERIC NOT NULL,
			"fk_user" INTEGER
		)
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("ensure Product table exists: %w", err)
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS "Buy" (
			"fk_product" INTEGER NOT NULL,
			"fk_user" INTEGER NOT NULL,
			"state" TEXT NOT NULL DEFAULT 'Pendiente',
			PRIMARY KEY ("fk_product", "fk_user"),
			FOREIGN KEY ("fk_product") REFERENCES "Product"("id"),
			FOREIGN KEY ("fk_user") REFERENCES "User"("id")
		)
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("ensure Buy table exists: %w", err)
	}

	return db, nil
}
