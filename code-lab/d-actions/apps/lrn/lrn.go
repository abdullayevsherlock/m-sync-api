// Package lrn is the backend part of Learner. Each action has its own file.
package lrn

import (
	"context"
	_ "embed"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/d-actions/api"
)

//go:embed schema.sql
var schema string

type app struct{ db *pgxpool.Pool }

func Start(ctx context.Context, mux *http.ServeMux, db *pgxpool.Pool, key string) error {
	if _, err := db.Exec(ctx, schema); err != nil {
		return err
	}

	a := app{db}
	routes := http.NewServeMux()
	routes.HandleFunc("GET /api/lrn/ping", api.Handle(noInput, a.ping))
	routes.HandleFunc("GET /api/lrn/cards", api.Handle(readListCards, a.listCards))
	routes.HandleFunc("POST /api/lrn/cards", api.Handle(api.Body[addCardsIn], a.addCards))

	mux.Handle("/api/lrn/", api.NeedKey(key, routes))
	return nil
}
