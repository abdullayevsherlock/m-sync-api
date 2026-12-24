package lrn

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type addCardsIn struct {
	Cards []Card `json:"cards"`
}

type addCardsOut struct {
	Added int64 `json:"added"`
}

// addCards puts new cards in the inbox: all of them or none. A card that is already there
// stays as it is.
func (a app) addCards(ctx context.Context, in addCardsIn) (addCardsOut, error) {
	var out addCardsOut
	for _, c := range in.Cards {
		if err := c.check(); err != nil {
			return out, err
		}
	}

	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		// One writer at a time. Otherwise rev 6 could be saved before rev 5, and a phone that
		// already has 6 would never ask for 5.
		if _, err := tx.Exec(ctx, `lock table lrn.cards in exclusive mode`); err != nil {
			return err
		}
		for _, c := range in.Cards {
			done, err := tx.Exec(ctx, `
				insert into lrn.cards (id, sub_id, kind, body, state)
				values ($1, $2, $3, $4, 'inbox')
				on conflict (id) do nothing`, c.ID, c.SubID, c.Kind, c.Body)
			if err != nil {
				return err
			}
			out.Added += done.RowsAffected()
		}
		return nil
	})
	if err != nil {
		return addCardsOut{}, err
	}

	if out.Added > 0 {
		a.api.Push("changed")
	}
	return out, nil
}
