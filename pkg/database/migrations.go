package database

import (
	"database/sql"
	"os"
)

func RunMigrations(db *sql.DB) error {
	files := []string{
		"migrations/001_create_users_table.sql",
		"migrations/002_create_notes_table.sql",
	}

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		_, err = db.Exec(string(content))
		if err != nil {
			return err
		}
	}

	return nil
}
