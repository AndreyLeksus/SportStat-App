package repository

import (
	"database/sql"
	"sportStatapp/model"
)

func AddResult(db *sql.DB, user_id int, match_date, opponent, score string, goals, assists, minutes int, grade float64) error {
	query := `
		INSERT INTO football_results (user_id, match_date, opponent, score, goals, assists, minutes, grade)
		VALUES(?,?,?,?,?,?,?,?)
	`

	_, err := db.Exec(query, user_id, match_date, opponent, score, goals, assists, minutes, grade)
	if err != nil {
		return err
	}

	return nil

}

func GetResult(db *sql.DB, user_id int) (results []model.Result, err error) {

	query := `
		SELECT match_date, opponent, score, goals, assists, grade
		FROM football_results
		WHERE user_id = ?
	`

	rows, err := db.Query(query, user_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var res model.Result

		err = rows.Scan(
			&res.Date,
			&res.Opponent,
			&res.Score,
			&res.Goals,
			&res.Assists,
			&res.Grade, 
		)
		if err != nil {
			return nil, err
		}

		results = append(results, res)
	}

	return results, rows.Err()
}

func CountMinutes(db *sql.DB, user_id int) (int, int, int, error) {
	var sumMinutes int
	var sumGoals int
	var sumAssits int

	query := `
		SELECT 
		
			COALESCE(SUM(minutes), 0),
			COALESCE(SUM(goals), 0),
			COALESCE(SUM(assists), 0)
	
        FROM football_results
        WHERE user_id = ?
	`

	err := db.QueryRow(query, user_id).Scan(
		&sumMinutes,
		&sumGoals,
		&sumAssits,
	)
	if err != nil {
		return 0, 0, 0, err
	}

	return sumMinutes, sumGoals, sumAssits, nil
}

func GetRecordGoals(db *sql.DB, user_id int) (int, error) {
	var RecordGoals int

	query := `
        SELECT COALESCE(MAX(goals), 0)
        FROM football_results
        WHERE user_id = ?
    `

	err := db.QueryRow(query, user_id).Scan(&RecordGoals)
	if err != nil {
		return 0, err
	}

	return RecordGoals, nil
}


func GetAverageGrade(db *sql.DB, user_id int)(grade float64, err error){
	query := `
		SELECT AVG(grade)
		FROM football_results
		WHERE user_id = ?
	`


 	err = db.QueryRow(query, user_id).Scan(&grade)
	if err != nil{
		return 0, err
	}

	return grade, nil
}
