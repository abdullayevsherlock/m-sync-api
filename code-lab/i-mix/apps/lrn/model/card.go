package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// A new card waits in the inbox until I keep it.
const StateInbox = "inbox"

type Card struct {
	ID        uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey"`
	Rev       int64           `json:"rev" gorm:"not null;index"`
	SubID     *uuid.UUID      `json:"sub_id" gorm:"type:uuid"`
	Kind      string          `json:"kind" gorm:"not null"`
	Body      json.RawMessage `json:"body" gorm:"type:jsonb;not null"`
	State     string          `json:"state" gorm:"not null"`
	UpdatedAt time.Time       `json:"updated_at" gorm:"not null"`
}

func (Card) TableName() string { return "lrn.cards" }
