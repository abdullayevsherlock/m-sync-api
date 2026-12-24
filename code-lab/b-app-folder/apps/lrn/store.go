package lrn

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// store has all of Learner's SQL. It knows nothing about HTTP.
type store struct{ db *pgxpool.Pool }

func (s store) cardsSince(ctx context.Context, rev int64) ([]Card, error) {
	rows, _ := s.db.Query(ctx, `
		select id, rev, sub_id, kind, body, state, updated_at
		from lrn.cards
		where rev > $1
		order by rev`, rev)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Card])
}

// addCards puts new cards in the inbox: all of them or none. A card that is already there
// stays as it is.
func (s store) addCards(ctx context.Context, cards []Card) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		for _, c := range cards {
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
}
