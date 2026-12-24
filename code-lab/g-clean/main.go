// Option G: clean architecture. The rules in the middle know nothing about HTTP or Postgres; both
// are plugged in from outside.
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/g-clean/apps/lrn/adapter/httpapi"
	"codelab/g-clean/apps/lrn/adapter/postgres"
	"codelab/g-clean/apps/lrn/usecase"
)

func main() {
	ctx := context.Background()

	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	lrnRepo, err := postgres.NewCardRepo(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	lrnCards := usecase.NewCards(lrnRepo)

	mux := http.NewServeMux()
	mux.Handle("/api/lrn/", httpapi.New(lrnCards, os.Getenv("LRN_KEY")))
	// the next app: its own repo, use cases and handler, joined here

	log.Fatal(http.ListenAndServe(os.Getenv("ADDR"), mux))
}
