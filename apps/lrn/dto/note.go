package dto

import (
	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

type Notes struct {
	Notes []model.Note `json:"notes"`
}

type DeleteNote struct {
	ID uuid.UUID `param:"id"`
}
