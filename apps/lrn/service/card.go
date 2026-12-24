package service

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

// Cards gives all cards, also the dropped ones, so Claude does not make the same card twice.
func (s *Service) Cards(ctx context.Context) ([]model.Card, error) {
	var cards []model.Card
	err := s.db.WithContext(ctx).Where("deleted_at is null").Order("created_at, id").Find(&cards).Error
	return cards, err
}

// AddCards puts new cards in the inbox. A card that is already there stays as it is.
func (s *Service) AddCards(ctx context.Context, in dto.AddCards) error {
	return s.change(ctx, func(tx *gorm.DB, next int64) (int64, error) {
		now := api.Now()
		var cards []model.Card
		for _, c := range in.Cards {
			cards = append(cards, model.Card{
				ID:        c.ID,
				Rev:       next,
				SubID:     c.SubID,
				Kind:      c.Kind,
				State:     model.StateInbox,
				Body:      c.Body,
				CreatedAt: now,
				UpdatedAt: now,
			})
		}
		saved := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&cards)
		return saved.RowsAffected, saved.Error
	})
}
