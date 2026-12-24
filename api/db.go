package api

import (
	"errors"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func OpenDB(url string) (*gorm.DB, error) {
	if url == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}
	return gorm.Open(postgres.Open(url), &gorm.Config{
		CreateBatchSize: 1000,           // a first sync has more values than Postgres takes in one insert
		Logger:          logger.Discard, // it would print whole cards; sendError logs what went wrong
	})
}
