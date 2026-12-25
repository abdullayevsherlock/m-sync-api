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
		if saved.Error != nil {
			return 0, saved.Error
		}
		return saved.RowsAffected, keepHistory(tx, next)
	})
}

// keepHistory copies the cards this request made or changed into the history. They are the ones that
// have its rev, so a card that was sent but not saved is not there.
func keepHistory(tx *gorm.DB, rev int64) error {
	var cards []model.Card
	if err := tx.Where("rev = ?", rev).Find(&cards).Error; err != nil {
		return err
	}
	var history []model.CardHistory
	for _, c := range cards {
		history = append(history, model.CardHistory{
			CardID:    c.ID,
			Rev:       c.Rev,
			SubID:     c.SubID,
			Kind:      c.Kind,
			State:     c.State,
			Body:      c.Body,
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
			DeletedAt: c.DeletedAt,
		})
	}
	return tx.Create(&history).Error
}
