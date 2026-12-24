// Option A: one file per app. The handlers and their SQL sit together, with nothing between.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed lrn.sql
var lrnSchema string

func main() {
	ctx := context.Background()

	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(ctx, lrnSchema); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	lrnRoutes(mux, db, os.Getenv("LRN_KEY"))
	// the next app: xyzRoutes(mux, db, os.Getenv("XYZ_KEY"))

	log.Fatal(http.ListenAndServe(os.Getenv("ADDR"), mux))
}

func needKey(key string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			writeError(w, http.StatusUnauthorized, "wrong key")
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, text string) {
	writeJSON(w, status, map[string]string{"error": text})
}
