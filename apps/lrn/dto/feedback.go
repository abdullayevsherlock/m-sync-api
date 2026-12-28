package dto

import (
	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

type Feedback struct {
	Feedback []model.Feedback `json:"feedback"`
}

type FeedbackDone struct {
	ID uuid.UUID `param:"id"`
}
