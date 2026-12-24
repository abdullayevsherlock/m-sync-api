package service

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"codelab/i-mix/apps/lrn/dto"
	"codelab/i-mix/apps/lrn/model"
)

func (s *Service) Cards(ctx context.Context, since int64) ([]model.Card, error) {
	var cards []model.Card
	err := s.db.WithContext(ctx).Where("rev > ?", since).Order("rev, id").Find(&cards).Error
	return cards, err
}

// AddCards puts new cards in the inbox. A card that is already there stays as it is.
func (s *Service) AddCards(ctx context.Context, in dto.AddCards) error {
	if len(in.Cards) == 0 {
		return nil
	}
	return s.save(ctx, func(tx *gorm.DB, rev int64) *gorm.DB {
		var cards []model.Card
		for _, c := range in.Cards {
			cards = append(cards, model.Card{
				ID:    c.ID,
				Rev:   rev,
				SubID: c.SubID,
				Kind:  c.Kind,
				Body:  c.Body,
				State: model.StateInbox,
			})
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&cards)
	})
}
