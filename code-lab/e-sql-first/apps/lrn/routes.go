// Package lrn is the backend part of Learner.
package lrn

import (
	"context"
	_ "embed"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/e-sql-first/web"
)

//go:embed schema.sql
var schema string

func Start(ctx context.Context, mux *http.ServeMux, pool *pgxpool.Pool, key string) error {
	if _, err := pool.Exec(ctx, schema); err != nil {
		return err
	}

	h := handlers{pool}
	mux.HandleFunc("GET /api/lrn/ping", web.NeedKey(key, h.ping))
	mux.HandleFunc("GET /api/lrn/cards", web.NeedKey(key, h.listCards))
	mux.HandleFunc("POST /api/lrn/cards", web.NeedKey(key, h.addCards))
	return nil
}
