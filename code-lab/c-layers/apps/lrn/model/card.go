package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const StateInbox = "inbox"

var Kinds = []string{"word", "picture", "question", "say", "thought"}

type Card struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey"`
	Rev       int64           `gorm:"type:bigserial;not null;autoIncrement"`
	SubID     *uuid.UUID      `gorm:"type:uuid"`
	Kind      string          `gorm:"not null"`
	Body      json.RawMessage `gorm:"type:jsonb;not null"`
	State     string          `gorm:"not null"`
	UpdatedAt time.Time       `gorm:"not null"`
}

func (Card) TableName() string { return "lrn.cards" }
