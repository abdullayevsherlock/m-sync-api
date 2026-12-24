package lrn

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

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
	switch {
	case c.ID == uuid.Nil:
		return errors.New("a card has no id")
	case len(c.Body) == 0:
		return errors.New("a card has no body")
	case !slices.Contains(kinds, c.Kind):
		return errors.New("unknown kind: " + c.Kind)
	}
	return nil
}
