// Option F: contract first. openapi.yaml is written first; the Go types and routes come from it, and
// the SQL code comes from sqlc. The phone app can get its Dart code from the same openapi.yaml.
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/f-contract-first/apps/lrn"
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
