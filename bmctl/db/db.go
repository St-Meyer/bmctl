package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB(path string) error {
	var err error
	DB, err = sql.Open("sqlite3", path)
	if err != nil {
		return fmt.Errorf("Fehler beim Öffnen der Datenbank: %w", err)
	}

	if err := DB.Ping(); err != nil {
		return fmt.Errorf("Keine Verbindung zur Datenbank möglich: %w", err)
	}

	schema, err := os.ReadFile("db/schema.sql")
	if err != nil {
		return fmt.Errorf("Fehler beim Lesen von schema.sql: %w", err)
	}

	_, err = DB.Exec(string(schema))
	if err != nil {
		return fmt.Errorf("Fehler beim Ausführen des Schemas: %w", err)
	}
	return nil
}
