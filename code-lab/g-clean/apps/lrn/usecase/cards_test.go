package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"codelab/g-clean/apps/lrn/domain"
)

type fakeRepo struct{ saved []domain.Card }

func (f *fakeRepo) Since(context.Context, int64) ([]domain.Card, error) { return f.saved, nil }

func (f *fakeRepo) AddNew(_ context.Context, cards []domain.Card) error {
	f.saved = append(f.saved, cards...)
	return nil
}

// The rules are tested with no database and no server.
func TestOneBadCardStopsThemAll(t *testing.T) {
	repo := &fakeRepo{}
	good := AddCard{ID: uuid.New(), Kind: "word", Body: []byte(`{}`)}
	bad := AddCard{ID: uuid.New(), Kind: "nonsense", Body: []byte(`{}`)}

	err := NewCards(repo).Add(t.Context(), []AddCard{good, bad})

	if !errors.Is(err, domain.ErrBadCard) || len(repo.saved) != 0 {
		t.Fatalf("err %v, saved %d", err, len(repo.saved))
	}
}
