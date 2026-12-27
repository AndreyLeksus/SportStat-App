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

func GetUserID(db *sql.DB, login string) (int, error) {
	var FindId int
	query := `
		SELECT id
		FROM users
		WHERE login = ?
	`

	err := db.QueryRow(query, login).Scan(&FindId)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}

		return 0, err
	}

	return FindId, nil

}

func GetUserHashPass(db *sql.DB, login string)(string, error){
	findPass := ""
	query := `
		SELECT pass
		FROM users
		WHERE login = ?
	`


	err := db.QueryRow(query, login).Scan(&findPass)
	if err != nil{
		if err == sql.ErrNoRows{
			return "", nil
		}

		return "", err
	}

	return findPass, nil
}

func UserExistsByID(db *sql.DB, id int) (bool, error) {

	var findLogin string
	
	query := `
		SELECT login
		FROM users
		WHERE id = ?
	`

	err := db.QueryRow(query, id).Scan(&findLogin)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}

		return false, err
	}

	return true, nil

}

func GetUserLoginByID(db *sql.DB, id int)(string, error){
	var findLogin string
	query := `
		SELECT login
		FROM users
		WHERE id = ?
	`

	err := db.QueryRow(query, id).Scan(&findLogin)
	if err != nil{
		if err == sql.ErrNoRows{
			return "", nil
		}

		return "", err
	}


	return findLogin, nil
}


func UpdateSport(db *sql.DB, user_id int, sport string)error{
	query := `
		UPDATE users
		SET sport = ?
		WHERE id = ?
	`

	_, err := db.Exec(query, sport, user_id)
	if err != nil{
		return err
	}

	return nil
}


func GetSport(db *sql.DB, user_id int)(sport string, err error){
	query := `
		SELECT sport
		FROM users 
		WHERE id = ?
	`


	err = db.QueryRow(query, user_id).Scan(&sport)
	if err != nil{
		return "", err
	}

	return sport, err

}