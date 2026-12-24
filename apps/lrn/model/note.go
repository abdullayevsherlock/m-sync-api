package model

import (
	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/api"
)

// Note is a rough note from the phone, for Claude to turn into cards.
type Note struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey" validate:"required"`
	Rev       int64     `json:"-" gorm:"not null;index"`
	Text      string    `json:"text" gorm:"not null"`
	CreatedAt api.Time  `json:"created_at" gorm:"not null" validate:"required"`
	UpdatedAt api.Time  `json:"updated_at" gorm:"not null" validate:"required"`
	DeletedAt *api.Time `json:"deleted_at"`
}

func (Note) TableName() string { return "lrn.notes" }
