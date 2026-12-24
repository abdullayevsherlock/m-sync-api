package service

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"codelab/i-mix/apps/lrn/dto"
	"codelab/i-mix/apps/lrn/model"
)

func (s *Service) Reviews(ctx context.Context, since int64) ([]model.Review, error) {
	var reviews []model.Review
	err := s.db.WithContext(ctx).Where("rev > ?", since).Order("rev, id").Find(&reviews).Error
	return reviews, err
}

func (s *Service) AddReviews(ctx context.Context, in dto.AddReviews) error {
	if len(in.Reviews) == 0 {
		return nil
	}
	return s.save(ctx, func(tx *gorm.DB, rev int64) *gorm.DB {
		var reviews []model.Review
		for _, r := range in.Reviews {
			reviews = append(reviews, model.Review{
				ID:     r.ID,
				Rev:    rev,
				CardID: r.CardID,
				Grade:  r.Grade,
				TookMs: r.TookMs,
				At:     r.At,
			})
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&reviews)
	})
}
