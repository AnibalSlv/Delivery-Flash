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
			"category" TEXT NOT NULL DEFAULT '',
			"fk_user" INTEGER
		)
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("ensure Product table exists: %w", err)
	}
	if err := ensureProductCategory(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := ensureProductNamesUnique(db); err != nil {
		db.Close()
		return nil, err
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

func ensureProductCategory(db *sql.DB) error {
	var hasCategory bool
	if err := db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM pragma_table_info('Product') WHERE name = 'category'
		)
	`).Scan(&hasCategory); err != nil {
		return fmt.Errorf("check Product category column: %w", err)
	}
	if hasCategory {
		return nil
	}
	if _, err := db.Exec(`ALTER TABLE "Product" ADD COLUMN "category" TEXT NOT NULL DEFAULT ''`); err != nil {
		return fmt.Errorf("add Product category column: %w", err)
	}
	return nil
}

func ensureProductNamesUnique(db *sql.DB) error {
	var hasLegacyDuplicates bool
	if err := db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM Product
			GROUP BY trim(name) COLLATE NOCASE
			HAVING COUNT(*) > 1
		)
	`).Scan(&hasLegacyDuplicates); err != nil {
		return fmt.Errorf("check for duplicate product names: %w", err)
	}

	if !hasLegacyDuplicates {
		if _, err := db.Exec(`
			CREATE UNIQUE INDEX IF NOT EXISTS "Product_name_unique"
			ON "Product" (trim("name") COLLATE NOCASE)
		`); err != nil {
			return fmt.Errorf("ensure product names are unique: %w", err)
		}
		return nil
	}

	if _, err := db.Exec(`
		CREATE TRIGGER IF NOT EXISTS "Product_unique_name_insert"
		BEFORE INSERT ON "Product"
		WHEN EXISTS (
			SELECT 1 FROM Product
			WHERE trim(name) = trim(NEW.name) COLLATE NOCASE
		)
		BEGIN
			SELECT RAISE(ABORT, 'product name already exists');
		END
	`); err != nil {
		return fmt.Errorf("ensure new product names are unique: %w", err)
	}
	if _, err := db.Exec(`
		CREATE TRIGGER IF NOT EXISTS "Product_unique_name_update"
		BEFORE UPDATE OF name ON "Product"
		WHEN trim(NEW.name) COLLATE NOCASE != trim(OLD.name) COLLATE NOCASE
			AND EXISTS (
				SELECT 1 FROM Product
				WHERE id != NEW.id AND trim(name) = trim(NEW.name) COLLATE NOCASE
			)
		BEGIN
			SELECT RAISE(ABORT, 'product name already exists');
		END
	`); err != nil {
		return fmt.Errorf("ensure updated product names are unique: %w", err)
	}
	return nil
}
