package database

import "database/sql"

func CreateUserTable(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			login TEXT NOT NULL UNIQUE,
			pass TEXT NOT NULL
		);	
	`

	_, err := db.Exec(query)
	if err != nil{
		return err
	}

	err = AddColumn(db)
	if err != nil{
		return err
	}

	return nil
}

func AddColumn(db *sql.DB) error{
	query := `
	ALTER TABLE users ADD COLUMN name TEXT;
	`

	_, err := db.Exec(query)
	if err != nil{
		return err
	}

	return nil
}