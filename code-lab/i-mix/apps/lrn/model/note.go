package model

import (
	"time"

	"github.com/google/uuid"
)

// Note is a rough note from the phone, for Claude to turn into cards.
type Note struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	Rev       int64     `json:"rev" gorm:"not null;index"`
	Text      string    `json:"text" gorm:"not null"`
	CreatedAt time.Time `json:"created_at" gorm:"not null"`
}

func (Note) TableName() string { return "lrn.notes" }
