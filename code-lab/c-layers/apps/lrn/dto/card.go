package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type CreateCardsRequest struct {
	Cards []CreateCard `json:"cards"`
}

type CreateCard struct {
	ID    uuid.UUID       `json:"id"`
	SubID *uuid.UUID      `json:"sub_id"`
	Kind  string          `json:"kind"`
	Body  json.RawMessage `json:"body"`
}

type ListCardsRequest struct {
	Since *int64 `query:"since"`
}

type ListCardsResponse struct {
	Cards []CardResponse `json:"cards"`
}

type CardResponse struct {
	ID        uuid.UUID       `json:"id"`
	Rev       int64           `json:"rev"`
	SubID     *uuid.UUID      `json:"sub_id"`
	Kind      string          `json:"kind"`
	Body      json.RawMessage `json:"body"`
	State     string          `json:"state"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type OkResponse struct {
	Ok bool `json:"ok"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
