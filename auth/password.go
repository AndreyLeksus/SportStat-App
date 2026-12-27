package auth

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {

	b := []byte(password)

	hashPass, err := bcrypt.GenerateFromPassword(b, bcrypt.DefaultCost)
	if err != nil {
		fmt.Println(err)
		return "", err
	}

	return string(hashPass), nil
}

func CheckPassword(hash, password string) bool {
	hashb := []byte(hash)
	passb := []byte(password)

	err := bcrypt.CompareHashAndPassword(hashb, passb)
	if err != nil{
		return false
	}

	return true
}
