// Option D: one file per action. Open add_cards.go and the whole story is there, top to bottom.
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/d-actions/apps/lrn"
)

func main() {
	ctx := context.Background()

	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	if err := lrn.Start(ctx, mux, db, os.Getenv("LRN_KEY")); err != nil {
		log.Fatal(err)
	}
	// the next app: xyz.Start(ctx, mux, db, os.Getenv("XYZ_KEY"))

	log.Fatal(http.ListenAndServe(os.Getenv("ADDR"), mux))
}
