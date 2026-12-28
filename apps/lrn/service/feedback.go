package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

var ErrNoFeedback = errors.New("no such feedback")

// Feedback gives what still has to be done, the oldest first.
func (s *Service) Feedback(ctx context.Context) ([]model.Feedback, error) {
	var feedback []model.Feedback
	err := s.db.WithContext(ctx).Where("deleted_at is null and not done").Order("created_at, id").Find(&feedback).Error
	return feedback, err
}

// FeedbackDone marks it, so the app stops showing it. Doing it again changes nothing.
func (s *Service) FeedbackDone(ctx context.Context, id uuid.UUID) error {
	return s.change(ctx, func(tx *gorm.DB, next int64) (int64, error) {
		var feedback model.Feedback
		err := tx.First(&feedback, "id = ? and deleted_at is null", id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrNoFeedback
		}
		if err != nil || feedback.Done {
			return 0, err
		}

		feedback.Rev, feedback.UpdatedAt, feedback.Done = next, later(feedback.UpdatedAt), true
		saved := tx.Save(&feedback)
		return saved.RowsAffected, saved.Error
	})
}
