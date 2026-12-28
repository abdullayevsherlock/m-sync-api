package service

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
)

// ErrRevTooBig means the phone knows more than this database: it is new, or an old copy of it was put back.
var ErrRevTooBig = errors.New("your rev is bigger than mine, send everything again")

// newestWins saves a thing that is already there only if this version was changed later.
var newestWins = clause.OnConflict{
	UpdateAll: true,
	Where: clause.Where{Exprs: []clause.Expression{clause.Lt{
		Column: clause.Column{Table: clause.CurrentTable, Name: "updated_at"},
		Value:  clause.Column{Table: "excluded", Name: "updated_at"},
	}}},
}

// Sync saves what changed on the phone, and gives back everything newer than the rev it had.
func (s *Service) Sync(ctx context.Context, in dto.Sync) (dto.Sync, error) {
	var out dto.Sync
	err := s.change(ctx, func(tx *gorm.DB, next int64) (int64, error) {
		if in.Rev >= next {
			return 0, ErrRevTooBig
		}

		for i := range in.Cats {
			in.Cats[i].Rev = next
		}
		for i := range in.Subs {
			in.Subs[i].Rev = next
		}
		for i := range in.Cards {
			in.Cards[i].Rev = next
		}
		for i := range in.Notes {
			in.Notes[i].Rev = next
		}
		for i := range in.Feedback {
			in.Feedback[i].Rev = next
		}
		for i := range in.Reviews {
			in.Reviews[i].Rev = next
		}

		var changed int64
		for _, saved := range []*gorm.DB{
			tx.Clauses(newestWins).Create(&in.Cats),
			tx.Clauses(newestWins).Create(&in.Subs),
			tx.Clauses(newestWins).Create(&in.Cards),
			tx.Clauses(newestWins).Create(&in.Notes),
			tx.Clauses(newestWins).Create(&in.Feedback),
			tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&in.Reviews),
		} {
			if saved.Error != nil {
				return 0, saved.Error
			}
			changed += saved.RowsAffected
		}
		if err := keepHistory(tx, next); err != nil {
			return 0, err
		}

		// Still in the same transaction, so the lists and the rev belong together.
		out.Rev = next
		if changed == 0 {
			out.Rev = next - 1
		}
		newer := tx.Where("rev > ?", in.Rev).Order("rev, id").Session(&gorm.Session{})
		return changed, errors.Join(
			newer.Find(&out.Cats).Error,
			newer.Find(&out.Subs).Error,
			newer.Find(&out.Cards).Error,
			newer.Find(&out.Notes).Error,
			newer.Find(&out.Feedback).Error,
			newer.Find(&out.Reviews).Error,
		)
	})
	return out, err
}
