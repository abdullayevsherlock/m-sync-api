// Package lrn is the backend part of Learner.
package lrn

import (
	"context"
	_ "embed"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/b-app-folder/web"
)

//go:embed schema.sql
var schema string

func Start(ctx context.Context, mux *http.ServeMux, db *pgxpool.Pool, key string) error {
	if _, err := db.Exec(ctx, schema); err != nil {
		return err
	}

	h := handlers{store{db}}
	mux.HandleFunc("GET /api/lrn/ping", web.NeedKey(key, h.ping))
	mux.HandleFunc("GET /api/lrn/cards", web.NeedKey(key, h.listCards))
	mux.HandleFunc("POST /api/lrn/cards", web.NeedKey(key, h.addCards))
	return nil
}
