package lrn

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type listCardsIn struct {
	Since int64 `json:"since"`
}

type listCardsOut struct {
	Cards []Card `json:"cards"`
}

// listCards gives the cards that changed after rev `since`; 0 gives them all.
func (a app) listCards(ctx context.Context, in listCardsIn) (listCardsOut, error) {
	rows, _ := a.db.Query(ctx, `
		select id, rev, sub_id, kind, body, state, updated_at
		from lrn.cards
		where rev > $1
		order by rev`, in.Since)
	cards, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Card])
	return listCardsOut{Cards: cards}, err
}
