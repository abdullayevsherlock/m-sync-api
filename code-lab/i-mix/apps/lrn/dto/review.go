package dto

import (
	"time"

	"github.com/google/uuid"

	"codelab/i-mix/apps/lrn/model"
)

type AddReviews struct {
	Reviews []NewReview `json:"reviews" validate:"dive"`
}

type NewReview struct {
	ID     uuid.UUID `json:"id" validate:"required"`
	CardID uuid.UUID `json:"card_id" validate:"required"`
	Grade  string    `json:"grade" validate:"oneof=forgot good"`
	TookMs int       `json:"took_ms" validate:"min=0"`
	At     time.Time `json:"at" validate:"required"`
}

type Reviews struct {
	Reviews []model.Review `json:"reviews"`
}
