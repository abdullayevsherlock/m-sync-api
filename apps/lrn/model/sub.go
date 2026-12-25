package model

import (
	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/api"
)

// Sub is a subcategory: the place a card belongs to.
type Sub struct {
	ID        uuid.UUID   `json:"id" gorm:"type:uuid;primaryKey" validate:"required"`
	Rev       int64       `json:"-" gorm:"not null;index"`
	Name      string      `json:"name" gorm:"not null"`
	CatIDs    []uuid.UUID `json:"cat_ids" gorm:"type:json;serializer:json"` // the first one is its home
	Pos       float64     `json:"pos" gorm:"not null"`
	CreatedAt api.Time    `json:"created_at" gorm:"not null" validate:"required"`
	UpdatedAt api.Time    `json:"updated_at" gorm:"not null" validate:"required"`
	DeletedAt *api.Time   `json:"deleted_at"`
}

func (Sub) TableName() string { return "lrn_subs" }
