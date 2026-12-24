package service

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"codelab/c-layers/apps/lrn/dto"
	"codelab/c-layers/apps/lrn/model"
)

var ErrBadCard = errors.New("a card needs an id, a body and a known kind")

type CardService struct {
	db *gorm.DB
}

func NewCardService(db *gorm.DB) *CardService {
	return &CardService{db: db}
}

func (s *CardService) List(ctx context.Context, since int64) (*dto.ListCardsResponse, error) {
	var cards []model.Card
	err := s.db.WithContext(ctx).Where("rev > ?", since).Order("rev").Find(&cards).Error
	if err != nil {
		return nil, err
	}

	res := &dto.ListCardsResponse{Cards: make([]dto.CardResponse, 0, len(cards))}
	for _, c := range cards {
		res.Cards = append(res.Cards, dto.CardResponse{
			ID:        c.ID,
			Rev:       c.Rev,
			SubID:     c.SubID,
			Kind:      c.Kind,
			Body:      c.Body,
			State:     c.State,
			UpdatedAt: c.UpdatedAt,
		})
	}
	return res, nil
}

func (s *CardService) Create(ctx context.Context, req dto.CreateCardsRequest) error {
	if len(req.Cards) == 0 {
		return nil
	}

	cards := make([]model.Card, 0, len(req.Cards))
	for _, c := range req.Cards {
		if c.ID == uuid.Nil || len(c.Body) == 0 || !slices.Contains(model.Kinds, c.Kind) {
			return ErrBadCard
		}
		cards = append(cards, model.Card{
			ID:    c.ID,
			SubID: c.SubID,
			Kind:  c.Kind,
			Body:  c.Body,
			State: model.StateInbox,
		})
	}

	return s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&cards).Error
}
