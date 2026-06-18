package services

import (
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/baguesputra/enterprise-auth-service-go/internal/database"
)

func Register(name, email, password string) error {

	var count int

	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM users WHERE email = $1",
		email,
	).Scan(&count)

	if err != nil {
		return err
	}

	if count > 0 {
		return errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	_, err = database.DB.Exec(
		`INSERT INTO users(name,email,password)
		 VALUES($1,$2,$3)`,
		name,
		email,
		string(hashedPassword),
	)

	return err
}