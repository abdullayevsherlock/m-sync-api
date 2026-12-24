package model

import (
	"time"

	"github.com/google/uuid"
)

// Review is one answer I gave to a card. Reviews are only added, never changed.
type Review struct {
	ID     uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	Rev    int64     `json:"rev" gorm:"not null;index"`
	CardID uuid.UUID `json:"card_id" gorm:"type:uuid;not null;index"`
	Grade  string    `json:"grade" gorm:"not null"`
	TookMs int       `json:"took_ms" gorm:"not null"`
	At     time.Time `json:"at" gorm:"not null"`
}

func (Review) TableName() string { return "lrn.reviews" }
