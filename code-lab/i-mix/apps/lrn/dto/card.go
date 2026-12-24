package dto

import (
	"encoding/json"

	"github.com/google/uuid"

	"codelab/i-mix/apps/lrn/model"
)

type AddCards struct {
	Cards []NewCard `json:"cards" validate:"dive"`
}

type NewCard struct {
	ID    uuid.UUID       `json:"id" validate:"required"`
	SubID *uuid.UUID      `json:"sub_id"`
	Kind  string          `json:"kind" validate:"oneof=word picture question say thought"`
	Body  json.RawMessage `json:"body" validate:"required"`
}

type Cards struct {
	Cards []model.Card `json:"cards"`
}
