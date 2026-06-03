package service

import (
	"context"
	"strings"

	"github.com/microservices-platform/shared/errors"
	"github.com/microservices-platform/user-service/internal/entity"
	"github.com/microservices-platform/user-service/internal/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Create(ctx context.Context, name, email string) (*entity.User, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.NewInvalidInput("name is required")
	}
	if strings.TrimSpace(email) == "" || !strings.Contains(email, "@") {
		return nil, errors.NewInvalidInput("valid email is required")
	}
	user := &entity.User{Name: name, Email: email}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id string) (*entity.User, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.NewInvalidInput("id is required")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	if strings.TrimSpace(email) == "" {
		return nil, errors.NewInvalidInput("email is required")
	}
	return s.repo.GetByEmail(ctx, email)
}

func (s *UserService) Update(ctx context.Context, id, name, email string) (*entity.User, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.NewInvalidInput("id is required")
	}
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) != "" {
		user.Name = name
	}
	if strings.TrimSpace(email) != "" {
		if !strings.Contains(email, "@") {
			return nil, errors.NewInvalidInput("valid email is required")
		}
		user.Email = email
	}
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.NewInvalidInput("id is required")
	}
	return s.repo.Delete(ctx, id)
}

func (s *UserService) List(ctx context.Context) ([]*entity.User, error) {
	return s.repo.List(ctx)
}
