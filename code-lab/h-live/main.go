// Option H, from the owner's feedback: D's one file per action, a common folder for what every
// app needs, and a WebSocket. An action is written once and works over both HTTP and WebSocket.
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/h-live/apps/lrn"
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
