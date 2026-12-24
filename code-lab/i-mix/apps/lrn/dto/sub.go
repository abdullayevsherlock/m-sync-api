package dto

import (
	"github.com/google/uuid"

	"codelab/i-mix/apps/lrn/model"
)

type SaveSubs struct {
	Subs []SaveSub `json:"subs" validate:"dive"`
}

type SaveSub struct {
	ID   uuid.UUID `json:"id" validate:"required"`
	Name string    `json:"name" validate:"required"`
}

type Subs struct {
	Subs []model.Sub `json:"subs"`
}
