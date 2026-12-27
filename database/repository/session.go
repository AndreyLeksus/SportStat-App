package repository

import (
	"database/sql"
)

func AddSession(db *sql.DB, session_id string, user_id int) error {
	query := `
        INSERT INTO sessions(session_id, user_id)
        VALUES(?, ?)
    `

	_, err := db.Exec(query, session_id, user_id)
	return err
}

func GetSession(db *sql.DB, session_id string) (user_id int, b bool) {
	var findUserId int

	query := `
		SELECT user_id
		FROM sessions
		WHERE session_id = ? AND expires_at > unixepoch()
	`

	err := db.QueryRow(query, session_id).Scan(&findUserId)
	if err != nil {
		return 0, false
	}

	return findUserId, true
}

func DeleteSession(db *sql.DB, session_id string) error {
	query := `
		DELETE FROM sessions
		WHERE session_id = ?
	`

	_, err := db.Exec(query, session_id)
	if err != nil {
		return err
	}

	return nil
}
