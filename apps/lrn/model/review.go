package model

import (
	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/api"
)

// Review is one answer I gave to a card. Reviews are only added, never changed.
type Review struct {
	ID     uuid.UUID `json:"id" gorm:"type:uuid;primaryKey" validate:"required"`
	Rev    int64     `json:"-" gorm:"not null;index"`
	CardID uuid.UUID `json:"card_id" gorm:"type:uuid;not null" validate:"required"`
	Grade  string    `json:"grade" gorm:"not null"`
	TookMs int       `json:"took_ms" gorm:"not null"`
	At     api.Time  `json:"at" gorm:"not null" validate:"required"`
}

func (Review) TableName() string { return "lrn.reviews" }
