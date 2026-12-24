package model

import (
	"encoding/json"

	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/api"
)

// StateInbox is a card that waits for me to keep it or drop it. The app knows the other states.
const StateInbox = "inbox"

type Card struct {
	ID        uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey" validate:"required"`
	Rev       int64           `json:"-" gorm:"not null;index"`
	SubID     *uuid.UUID      `json:"sub_id" gorm:"type:uuid"`
	Kind      string          `json:"kind" gorm:"not null"`
	State     string          `json:"state" gorm:"not null"`
	Body      json.RawMessage `json:"body" gorm:"type:json"` // json, not jsonb: kept exactly as the app sent it
	CreatedAt api.Time        `json:"created_at" gorm:"not null" validate:"required"`
	UpdatedAt api.Time        `json:"updated_at" gorm:"not null" validate:"required"`
	DeletedAt *api.Time       `json:"deleted_at"`
}

func (Card) TableName() string { return "lrn.cards" }
