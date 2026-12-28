package service

import (
	"bytes"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

var ErrNoCard = errors.New("no such card")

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

// ChangeCard gives a card I already have a new kind and body, and maybe another place. It stays the
// same card, so its state and its reviews stay too. The same again changes nothing.
func (s *Service) ChangeCard(ctx context.Context, in dto.ChangeCard) error {
	return s.change(ctx, func(tx *gorm.DB, next int64) (int64, error) {
		var card model.Card
		err := tx.First(&card, "id = ? and deleted_at is null", in.ID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrNoCard
		}
		if err != nil {
			return 0, err
		}

		before := card
		card.Kind, card.Body = in.Kind, in.Body
		if in.SubID != nil {
			card.SubID = in.SubID
		}
		if card.Kind == before.Kind && bytes.Equal(card.Body, before.Body) && samePlace(card.SubID, before.SubID) {
			return 0, nil
		}
		card.Rev, card.UpdatedAt = next, later(card.UpdatedAt)
		saved := tx.Save(&card)
		if saved.Error != nil {
			return 0, saved.Error
		}
		return saved.RowsAffected, keepHistory(tx, next)
	})
}

func samePlace(a, b *uuid.UUID) bool {
	return a == b || a != nil && b != nil && *a == *b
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
