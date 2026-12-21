package database

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Connect() (db *sql.DB, err error) {

	db, err = sql.Open("sqlite", "./sportStat.db")
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
