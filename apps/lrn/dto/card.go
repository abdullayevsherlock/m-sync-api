package dto

import (
	"encoding/json"

	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

type Cards struct {
	Cards []model.Card `json:"cards"`
}

type AddCards struct {
	Cards []NewCard `json:"cards" validate:"required,dive"`
}

// ChangeCard is the whole new card. Without a sub_id it stays in its place.
type ChangeCard struct {
	ID    uuid.UUID       `param:"id" json:"-"`
	SubID *uuid.UUID      `json:"sub_id"`
	Kind  string          `json:"kind" validate:"required"`
	Body  json.RawMessage `json:"body" validate:"required"`
}

type NewCard struct {
	ID    uuid.UUID       `json:"id" validate:"required"`
	SubID *uuid.UUID      `json:"sub_id"`
	Kind  string          `json:"kind" validate:"required"`
	Body  json.RawMessage `json:"body" validate:"required"`
}
