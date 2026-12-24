package lrn

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"codelab/d-actions/api"
)

type listCardsIn struct {
	Since int64
}

type listCardsOut struct {
	Cards []listedCard `json:"cards"`
}

type listedCard struct {
	ID        uuid.UUID       `json:"id"`
	Rev       int64           `json:"rev"`
	SubID     *uuid.UUID      `json:"sub_id"`
	Kind      string          `json:"kind"`
	Body      json.RawMessage `json:"body"`
	State     string          `json:"state"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func readListCards(r *http.Request) (listCardsIn, error) {
	since, err := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	if err != nil {
		return listCardsIn{}, api.Bad("since must be a number")
	}
	return listCardsIn{Since: since}, nil
}

func (a app) listCards(ctx context.Context, in listCardsIn) (listCardsOut, error) {
	rows, _ := a.db.Query(ctx, `
		select id, rev, sub_id, kind, body, state, updated_at
		from lrn.cards
		where rev > $1
		order by rev`, in.Since)
	cards, err := pgx.CollectRows(rows, pgx.RowToStructByPos[listedCard])
	return listCardsOut{Cards: cards}, err
}
