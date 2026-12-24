// Option C: layers. A request goes handler → service → model, each in its own folder (Echo + GORM).
package main

import (
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"codelab/c-layers/apps/lrn"
)

func main() {
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	e := echo.New()
	e.HideBanner = true
	if err := lrn.Setup(e.Group("/api/lrn"), db, os.Getenv("LRN_KEY")); err != nil {
		log.Fatal(err)
	}
	// the next app: xyz.Setup(e.Group("/api/xyz"), db, os.Getenv("XYZ_KEY"))

	log.Fatal(e.Start(os.Getenv("ADDR")))
}
