package service

import (
	"context"
	"errors"

	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
)

// Subs gives the categories and subcategories, in the order the app shows them.
func (s *Service) Subs(ctx context.Context) (dto.Subs, error) {
	var out dto.Subs
	db := s.db.WithContext(ctx)
	err := errors.Join(
		db.Where("deleted_at is null").Order("pos, name").Find(&out.Cats).Error,
		db.Where("deleted_at is null").Order("pos, name").Find(&out.Subs).Error,
	)
	return out, err
}
