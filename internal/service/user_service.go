package service

import (
	"errors"

	"github.com/lucasdemetrius/user-api/internal/entity"
	"github.com/lucasdemetrius/user-api/internal/rabbit"
	"github.com/lucasdemetrius/user-api/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo      *repository.UserRepository
	publisher *rabbit.Publisher
}

func NewUserService(r *repository.UserRepository, p *rabbit.Publisher) *UserService {
	return &UserService{r, p}
}

func (s *UserService) Create(name, email, phone, password, confirm string) (*entity.User, error) {

	if password != confirm {
		return nil, errors.New("passwords do not match")
	}

	if len(password) < 8 {
		return nil, errors.New("weak password (min 8 chars)")
	}

	existing, _ := s.repo.FindByEmail(email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := &entity.User{
		Name:     name,
		Email:    email,
		Phone:    phone,
		Password: string(hash),
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	// Evento
	s.publisher.PublishUserCreated(user)

	return user, nil
}
