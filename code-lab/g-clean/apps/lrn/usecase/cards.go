// Package usecase says what can be done with cards.
package usecase

import (
	"context"

	"github.com/google/uuid"

	"codelab/g-clean/apps/lrn/domain"
)

// CardRepo is what the use cases need from a database. Postgres fits it; so does a fake in a test.
type CardRepo interface {
	Since(ctx context.Context, rev int64) ([]domain.Card, error)
	// AddNew saves all the cards or none, and skips those already there.
	AddNew(ctx context.Context, cards []domain.Card) error
}

type Cards struct{ repo CardRepo }

func NewCards(repo CardRepo) *Cards { return &Cards{repo} }

type AddCard struct {
	ID    uuid.UUID
	SubID *uuid.UUID
	Kind  string
	Body  []byte
}

func (u *Cards) Add(ctx context.Context, in []AddCard) error {
	cards := make([]domain.Card, 0, len(in))
	for _, c := range in {
		card, err := domain.NewCard(c.ID, c.SubID, domain.Kind(c.Kind), c.Body)
		if err != nil {
			return err
		}
		cards = append(cards, card)
	}
	return u.repo.AddNew(ctx, cards)
}

func (u *Cards) List(ctx context.Context, since int64) ([]domain.Card, error) {
	return u.repo.Since(ctx, since)
}
