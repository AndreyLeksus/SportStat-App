package database

import "database/sql"

func CreateUserTable(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			login TEXT NOT NULL UNIQUE,
			pass TEXT NOT NULL,
			name TEXT,
			sport TEXT NOT NULL DEFAULT 'football'
		);	
	`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}




	return nil
}

func CreateResultTable(db *sql.DB) error {
    query := `
        CREATE TABLE IF NOT EXISTS football_results (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            user_id INTEGER NOT NULL,
            match_date TEXT NOT NULL,
            opponent TEXT NOT NULL,
            score TEXT NOT NULL,
            goals INTEGER NOT NULL CHECK (goals >= 0),
            assists INTEGER NOT NULL CHECK (assists >= 0),
            minutes INTEGER CHECK (minutes >= 0),
            grade REAL,
            FOREIGN KEY (user_id) REFERENCES users(id)
        );
    `

    _, err := db.Exec(query)
    return err
}

func AddColumn(db *sql.DB) error {
	query := `
	ALTER TABLE users ADD COLUMN name TEXT;
	`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func CreateSessionTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS sessions (
			session_id TEXT PRIMARY KEY NOT NULL,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			created_at INTEGER NOT NULL DEFAULT (unixepoch()),
			expires_at INTEGER NOT NULL DEFAULT (unixepoch() + 3600)
		);
		CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
		CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);
	`)
	return err
}
