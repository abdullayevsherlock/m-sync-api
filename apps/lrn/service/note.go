package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

var ErrNoNote = errors.New("no such note")

func (s *Service) Notes(ctx context.Context) ([]model.Note, error) {
	var notes []model.Note
	err := s.db.WithContext(ctx).Where("deleted_at is null").Order("created_at, id").Find(&notes).Error
	return notes, err
}

// DeleteNote marks a note as deleted, so the phone hears about it. Deleting it again changes nothing.
func (s *Service) DeleteNote(ctx context.Context, id uuid.UUID) error {
	return s.change(ctx, func(tx *gorm.DB, next int64) (int64, error) {
		var note model.Note
		err := tx.First(&note, "id = ?", id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrNoNote
		}
		if err != nil || note.DeletedAt != nil {
			return 0, err
		}

		// A change must be later than the one before, also when the phone's clock is ahead of ours.
		now := api.Now()
		if !now.After(note.UpdatedAt.Time) {
			now.Time = note.UpdatedAt.Add(time.Millisecond)
		}
		note.Rev, note.UpdatedAt, note.DeletedAt = next, now, &now
		saved := tx.Save(&note)
		return saved.RowsAffected, saved.Error
	})
}
