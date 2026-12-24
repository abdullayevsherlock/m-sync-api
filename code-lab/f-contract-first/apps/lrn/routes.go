// Package lrn is the backend part of Learner.
package lrn

import (
	"context"
	_ "embed"
	"encoding/json"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/f-contract-first/apps/lrn/api"
)

//go:embed schema.sql
var schema string

func Start(ctx context.Context, mux *http.ServeMux, pool *pgxpool.Pool, key string) error {
	if _, err := pool.Exec(ctx, schema); err != nil {
		return err
	}

	badRequest := func(w http.ResponseWriter, r *http.Request, err error) {
		writeError(w, http.StatusBadRequest, "can't read the request")
	}
	strict := api.NewStrictHandlerWithOptions(server{pool}, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: badRequest,
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			writeError(w, http.StatusInternalServerError, "something went wrong")
		},
	})
	api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseRouter:       mux,
		Middlewares:      []api.MiddlewareFunc{needKey(key)},
		ErrorHandlerFunc: badRequest,
	})
	return nil
}

func needKey(key string) api.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+key {
				writeError(w, http.StatusUnauthorized, "wrong key")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func writeError(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": text})
}
