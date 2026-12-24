// Package domain says what a card is. It imports no database and no HTTP.
package domain

import (
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

type Kind string

type State string

const StateInbox State = "inbox"

var kinds = []Kind{"word", "picture", "question", "say", "thought"}

var ErrBadCard = errors.New("a card needs an id, a body and a known kind")

type Card struct {
	ID        uuid.UUID
	Rev       int64
	SubID     *uuid.UUID
	Kind      Kind
	Body      []byte
	State     State
	UpdatedAt time.Time
}

// NewCard is the only way to make a card, so a card that exists is a good one.
func NewCard(id uuid.UUID, subID *uuid.UUID, kind Kind, body []byte) (Card, error) {
	if id == uuid.Nil || len(body) == 0 || !slices.Contains(kinds, kind) {
		return Card{}, ErrBadCard
	}
	return Card{ID: id, SubID: subID, Kind: kind, Body: body, State: StateInbox}, nil
}
