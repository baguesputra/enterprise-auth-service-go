package services

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/baguesputra/enterprise-auth-service-go/internal/models"
	"github.com/baguesputra/enterprise-auth-service-go/internal/repositories"
)

type AuthService struct {
	userRepo *repositories.PostgresUserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: repositories.NewUserRepository(),
	}
}

func (s *AuthService) Register(
	name string,
	email string,
	password string,
) error {

	email = strings.ToLower(email)

	existingUser, _ :=
		s.userRepo.FindByEmail(email)

	if existingUser != nil {
		return errors.New("email already exists")
	}

	hashedPassword, err :=
		bcrypt.GenerateFromPassword(
			[]byte(password),
			bcrypt.DefaultCost,
		)

	if err != nil {
		return err
	}

	user := &models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}

	return s.userRepo.Create(user)
}