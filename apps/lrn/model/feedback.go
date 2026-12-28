package model

import (
	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/api"
)

// Feedback is what I want changed on a card, in a few words, for Claude to go through later.
type Feedback struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey" validate:"required"`
	Rev       int64     `json:"-" gorm:"not null;index"`
	CardID    uuid.UUID `json:"card_id" gorm:"type:uuid;not null" validate:"required"`
	Text      string    `json:"text" gorm:"not null"`
	Done      bool      `json:"done" gorm:"not null"`
	CreatedAt api.Time  `json:"created_at" gorm:"not null" validate:"required"`
	UpdatedAt api.Time  `json:"updated_at" gorm:"not null" validate:"required"`
	DeletedAt *api.Time `json:"deleted_at"`
}

func (Feedback) TableName() string { return "lrn_feedback" }
