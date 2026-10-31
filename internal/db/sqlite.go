package db

import (
	"database/sql"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB opens the SQLite database connection and runs the schema initialization script.
func InitDB(dataSourceName string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		// Fallback embedded schema statement execution if file is missing locally
		schemaBytes := []string{
			`CREATE TABLE IF NOT EXISTS comics (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL, author TEXT, artist TEXT, publisher TEXT, year INTEGER, score_plot REAL NOT NULL, score_worldbuilding REAL NOT NULL, score_character REAL NOT NULL, score_drawing REAL NOT NULL, score_direction REAL NOT NULL, score_inking_color REAL NOT NULL, score_paneling REAL NOT NULL, score_pacing REAL NOT NULL, score_lettering REAL NOT NULL, final_score REAL NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`,
			`CREATE TABLE IF NOT EXISTS anime (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL, studio TEXT, director TEXT, episodes INTEGER, year INTEGER, score_plot REAL NOT NULL, score_worldbuilding REAL NOT NULL, score_character REAL NOT NULL, score_char_design REAL NOT NULL, score_animations REAL NOT NULL, score_direction REAL NOT NULL, score_backdrops REAL NOT NULL, score_op REAL NOT NULL, score_ost REAL NOT NULL, score_ed REAL NOT NULL, score_sync REAL NOT NULL, final_score REAL NOT NULL, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`,
		}
		for _, stmt := range schemaBytes {
			if _, execErr := db.Exec(stmt); execErr != nil {
				return nil, execErr
			}
		}
		return db, nil
	}

	statements := strings.Split(string(schema), ";")
	for _, stmt := range statements {
		trimmed := strings.TrimSpace(stmt)
		if trimmed == "" {
			continue
		}
		if _, err := db.Exec(trimmed); err != nil {
			return nil, err
		}
	}

	return db, nil
}
