package services

import (
	"errors"
	"library-restful-api/internal/models"
	"library-restful-api/internal/repositories"
	"library-restful-api/internal/utils"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Repo *repositories.UserRepository
	validate *validator.Validate
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	v := validator.New()
	v.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		username := fl.Field().String()
		return models.ValidateUsername(username)
	})

	return &UserService{
		Repo: repo,
		validate: v,
	}
}

func (s *UserService) Register(user *models.User) error {
	if !utils.ValidateUsername(user.Username) {
		return errors.New("invalid username format")
	}

	if err := s.validate.Struct(user); err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hash)
	
	if err := s.Repo.Create(user); err != nil {
		return err
	}
	
	return nil
}

func (s *UserService) Login(username, password string) (*models.User, error) {
	user, err := s.Repo.FindByUsername(username)
	if err != nil {
		return nil, errors.New("incorrect username or password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("incorrect username or password")
	}
	return user, nil
} 