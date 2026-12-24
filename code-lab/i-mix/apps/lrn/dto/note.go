package dto

import (
	"github.com/google/uuid"

	"codelab/i-mix/apps/lrn/model"
)

type AddNotes struct {
	Notes []NewNote `json:"notes" validate:"dive"`
}

type NewNote struct {
	ID   uuid.UUID `json:"id" validate:"required"`
	Text string    `json:"text" validate:"required"`
}

type Notes struct {
	Notes []model.Note `json:"notes"`
}
