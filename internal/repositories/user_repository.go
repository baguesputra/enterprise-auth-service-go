package repositories

import (
	"github.com/baguesputra/enterprise-auth-service-go/internal/models"
)

type UserRepository interface {
	Create(user *models.User) error
	FindByEmail(email string) (*models.User, error)
}