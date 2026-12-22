package repository

import "database/sql"

func AddUser(db *sql.DB, name, login, pass string) error {
	query := `
	INSERT INTO users(name ,login, pass)
	VALUES(?,?,?)
	`

	_, err := db.Exec(query, name, login, pass)
	if err != nil {
		return err
	}

	return nil
}

func UserExist(db *sql.DB, login string) (bool, error) {
	var findLogin string
	query := `
		SELECT login
		FROM users
		WHERE login = ?
	`

	err := db.QueryRow(query, login).Scan(&findLogin)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}

		return false, err
	}

	return true, nil
}
