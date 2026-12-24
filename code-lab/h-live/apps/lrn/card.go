package lrn

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"

	"codelab/h-live/common/api"
)

// What more than one action needs lives here: the card, its check, and later any shared SQL.

var kinds = []string{"word", "picture", "question", "say", "thought"}

type Card struct {
	ID        uuid.UUID       `json:"id"`
	Rev       int64           `json:"rev"`
	SubID     *uuid.UUID      `json:"sub_id"`
	Kind      string          `json:"kind"`
	Body      json.RawMessage `json:"body"`
	State     string          `json:"state"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (c Card) check() error {
	if c.ID == uuid.Nil || len(c.Body) == 0 || !slices.Contains(kinds, c.Kind) {
		return api.Bad("card %s needs an id, a body and a known kind", c.ID)
	}
	return nil
}
