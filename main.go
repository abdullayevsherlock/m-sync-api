// One small backend for all my phone apps. Each app has its own folder in apps/ and its own
// addresses under /api/<app>.
package main

import (
	"log"
	"os"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn"
)

func main() {
	db, err := api.OpenDB(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	e := api.New()
	if err := lrn.Start(e.Group("/api/lrn"), db, os.Getenv("LRN_KEY")); err != nil {
		log.Fatal(err)
	}
	log.Fatal(e.Start(os.Getenv("ADDR")))
}
