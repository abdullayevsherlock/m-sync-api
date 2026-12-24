// Package service does the work: the rules and the database, one file for each model.
// It knows nothing about HTTP.
package service

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"codelab/i-mix/api/live"
	"codelab/i-mix/apps/lrn/model"
)

type Service struct {
	db     *gorm.DB
	phones *live.Phones
}

func New(db *gorm.DB, phones *live.Phones) *Service {
	return &Service{db: db, phones: phones}
}

// save runs one change, all of it or nothing, and then tells the phones. Every change goes through
// here, because it needs the next rev.
func (s *Service) save(ctx context.Context, change func(tx *gorm.DB, rev int64) *gorm.DB) error {
	var changed int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The locked counter lets in one change at a time. Otherwise rev 6 could be saved before
		// rev 5, and a phone that already has 6 would never ask for 5.
		var counter model.Counter
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&counter).Error; err != nil {
			return err
		}
		counter.Rev++
		if err := tx.Save(&counter).Error; err != nil {
			return err
		}

		done := change(tx, counter.Rev)
		changed = done.RowsAffected
		return done.Error
	})
	if err == nil && changed > 0 {
		s.phones.Changed()
	}
	return err
}
