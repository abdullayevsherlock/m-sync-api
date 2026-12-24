package service

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"codelab/i-mix/apps/lrn/dto"
	"codelab/i-mix/apps/lrn/model"
)

func (s *Service) Notes(ctx context.Context, since int64) ([]model.Note, error) {
	var notes []model.Note
	err := s.db.WithContext(ctx).Where("rev > ?", since).Order("rev, id").Find(&notes).Error
	return notes, err
}

func (s *Service) AddNotes(ctx context.Context, in dto.AddNotes) error {
	if len(in.Notes) == 0 {
		return nil
	}
	return s.save(ctx, func(tx *gorm.DB, rev int64) *gorm.DB {
		var notes []model.Note
		for _, n := range in.Notes {
			notes = append(notes, model.Note{ID: n.ID, Rev: rev, Text: n.Text})
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&notes)
	})
}
