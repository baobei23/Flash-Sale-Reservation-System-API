package service

import (
	"context"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
)

type UserService struct {
	repo repository.Repository
}

func NewUserService(repo repository.Repository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*repository.User, error) {
	return s.repo.User.GetByID(ctx, id)
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*repository.User, error) {
	return s.repo.User.GetByEmail(ctx, email)
}
