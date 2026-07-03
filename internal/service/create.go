package service

import (
	"context"

	"github.com/akhmed9505/warehouse-control/internal/dto"
	"github.com/akhmed9505/warehouse-control/internal/model"
)

func (s *Service) CreateItem(ctx context.Context, createItem dto.CreateItem) (*model.Item, error) {
	return s.storage.CreateItem(ctx, createItem)
}

func (s *Service) CreateUser(ctx context.Context, createUser dto.CreateUser) (*model.User, error) {
	return s.storage.CreateUser(ctx, createUser)
}
