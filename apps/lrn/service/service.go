// Package service does the work: the rules of the contract and the database. It knows nothing about HTTP.
package service

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/api/live"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

type Service struct {
	db     *gorm.DB
	phones *live.Phones
}

func New(db *gorm.DB, phones *live.Phones) *Service {
	return &Service{db: db, phones: phones}
}

// later is the time of a change: now, but always after the change before it, also when the phone's
// clock is ahead of ours. Otherwise the phone would keep its own copy.
func later(before api.Time) api.Time {
	now := api.Now()
	if !now.After(before.Time) {
		now.Time = before.Add(time.Millisecond)
	}
	return now
}

// change runs a request that may change something: all of it is saved, or nothing. work gives the
// next rev to what it saves, and returns how many things really changed. If none did, the rev stays
// as it was and no phone is told.
func (s *Service) change(ctx context.Context, work func(tx *gorm.DB, next int64) (int64, error)) error {
	var changed int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The locked counter lets in one request at a time. Otherwise rev 6 could be saved before
		// rev 5, and a phone that already has 6 would never ask for 5.
		var counter model.Counter
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&counter).Error
		if err != nil {
			return err
		}

		next := counter.Rev + 1
		changed, err = work(tx, next)
		if err != nil || changed == 0 {
			return err
		}
		return tx.Model(&counter).Update("rev", next).Error
	})
	if err == nil && changed > 0 {
		s.phones.Changed()
	}
	return err
}
