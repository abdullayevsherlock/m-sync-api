// Option I: B's folder per app with C's folders inside, Echo and GORM, and a WebSocket that
// tells the phones at once when something changed.
package main

import (
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"codelab/i-mix/api"
	"codelab/i-mix/apps/lrn"
)

func main() {
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{
		CreateBatchSize: 1000, // a big sync has more values than Postgres takes in one insert
	})
	if err != nil {
		log.Fatal(err)
	}

	e := api.New()
	if err := lrn.Start(e.Group("/api/lrn"), db, os.Getenv("LRN_KEY")); err != nil {
		log.Fatal(err)
	}
	// the next app: xyz.Start(e.Group("/api/xyz"), db, os.Getenv("XYZ_KEY"))

	log.Fatal(e.Start(os.Getenv("ADDR")))
}
