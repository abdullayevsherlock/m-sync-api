// Package lrn is the backend part of Learner. Each action has its own file.
package lrn

import (
	"context"
	_ "embed"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/h-live/common/api"
)

//go:embed schema.sql
var schema string

type app struct {
	db  *pgxpool.Pool
	api *api.App
}

func Start(ctx context.Context, mux *http.ServeMux, db *pgxpool.Pool, key string) error {
	if _, err := db.Exec(ctx, schema); err != nil {
		return err
	}

	a := app{db, api.New(mux, "lrn", key)}
	a.api.Add("add_cards", a.addCards)
	a.api.Add("list_cards", a.listCards)
	return nil
}
