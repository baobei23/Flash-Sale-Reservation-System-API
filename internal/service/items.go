package service

import (
	"context"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
)

type ItemService struct {
	repo repository.Repository
}

func NewItemService(repo repository.Repository) *ItemService {
	return &ItemService{repo: repo}
}

func (s *ItemService) Create(ctx context.Context, item *repository.Item) error {
	return s.repo.Item.Create(ctx, item)
}

func (s *ItemService) GetByID(ctx context.Context, id int64) (*repository.Item, error) {
	return s.repo.Item.GetByID(ctx, id)
}

func (s *ItemService) List(ctx context.Context) ([]repository.Item, error) {
	return s.repo.Item.List(ctx)
}
