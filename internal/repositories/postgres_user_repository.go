package repositories

import (
	"github.com/baguesputra/enterprise-auth-service-go/internal/database"
	"github.com/baguesputra/enterprise-auth-service-go/internal/models"
)

type PostgresUserRepository struct{}

func NewUserRepository() *PostgresUserRepository {
	return &PostgresUserRepository{}
}

func (r *PostgresUserRepository) FindByEmail(
	email string,
) (*models.User, error) {

	user := &models.User{}

	err := database.DB.QueryRow(
		`SELECT id,name,email,password,role,is_verified
		 FROM users
		 WHERE email=$1
		 AND deleted_at IS NULL`,
		email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.IsVerified,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *PostgresUserRepository) Create(
	user *models.User,
) error {

	_, err := database.DB.Exec(
		`INSERT INTO users
		(name,email,password)
		VALUES($1,$2,$3)`,
		user.Name,
		user.Email,
		user.Password,
	)

	return err
}