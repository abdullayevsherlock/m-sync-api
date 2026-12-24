package service

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"codelab/i-mix/apps/lrn/dto"
	"codelab/i-mix/apps/lrn/model"
)

func (s *Service) Subs(ctx context.Context, since int64) ([]model.Sub, error) {
	var subs []model.Sub
	err := s.db.WithContext(ctx).Where("rev > ?", since).Order("rev, id").Find(&subs).Error
	return subs, err
}

// SaveSubs adds subcategories, or renames the ones that are already there.
func (s *Service) SaveSubs(ctx context.Context, in dto.SaveSubs) error {
	if len(in.Subs) == 0 {
		return nil
	}
	return s.save(ctx, func(tx *gorm.DB, rev int64) *gorm.DB {
		var subs []model.Sub
		for _, sub := range in.Subs {
			subs = append(subs, model.Sub{ID: sub.ID, Rev: rev, Name: sub.Name})
		}
		return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&subs)
	})
}
