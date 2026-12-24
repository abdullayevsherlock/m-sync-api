package lrn

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"codelab/d-actions/api"
)

var kinds = []string{"word", "picture", "question", "say", "thought"}

type addCardsIn struct {
	Cards []struct {
		ID    uuid.UUID       `json:"id"`
		SubID *uuid.UUID      `json:"sub_id"`
		Kind  string          `json:"kind"`
		Body  json.RawMessage `json:"body"`
	} `json:"cards"`
}

type addCardsOut struct {
	OK bool `json:"ok"`
}

// addCards puts new cards in the inbox: all of them or none. A card that is already there
// stays as it is.
func (a app) addCards(ctx context.Context, in addCardsIn) (addCardsOut, error) {
	for i, c := range in.Cards {
		if c.ID == uuid.Nil || len(c.Body) == 0 || !slices.Contains(kinds, c.Kind) {
			return addCardsOut{}, api.Bad("card %d needs an id, a body and a known kind", i+1)
		}
	}

	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		for _, c := range in.Cards {
			_, err := tx.Exec(ctx, `
				insert into lrn.cards (id, sub_id, kind, body, state)
				values ($1, $2, $3, $4, 'inbox')
				on conflict (id) do nothing`, c.ID, c.SubID, c.Kind, c.Body)
			if err != nil {
				return err
			}
		}
		return nil
	})
	return addCardsOut{OK: err == nil}, err
}
