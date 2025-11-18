package storage

import (
	"database/sql"
	"strings"
)

// Migrate ensures the todos table exists and contains the latest columns.
func Migrate(db *sql.DB) error {
	schema := `CREATE TABLE IF NOT EXISTS todos (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT NOT NULL,
        details TEXT DEFAULT '',
        completed INTEGER NOT NULL DEFAULT 0,
        labels TEXT NOT NULL DEFAULT '',
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );`
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	if _, err := db.Exec(`ALTER TABLE todos ADD COLUMN labels TEXT NOT NULL DEFAULT ''`); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "duplicate column name") {
			return err
		}
	}

	return nil
}
