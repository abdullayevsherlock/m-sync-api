package model

import (
	"time"

	"github.com/google/uuid"
)

// Sub is a subcategory: the place a card belongs to.
type Sub struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	Rev       int64     `json:"rev" gorm:"not null;index"`
	Name      string    `json:"name" gorm:"not null"`
	UpdatedAt time.Time `json:"updated_at" gorm:"not null"`
}

func (Sub) TableName() string { return "lrn.subs" }
