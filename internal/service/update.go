package service

import (
	"context"

	"github.com/akhmed9505/warehouse-control/internal/dto"
)

func (s *Service) UpdateItem(ctx context.Context, updateItem *dto.UpdateItem) error {
	return s.storage.UpdateItem(ctx, updateItem)
}
