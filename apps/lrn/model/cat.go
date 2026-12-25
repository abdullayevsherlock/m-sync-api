package model

import (
	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/api"
)

// Cat is a category, like English or Books.
type Cat struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey" validate:"required"`
	Rev       int64     `json:"-" gorm:"not null;index"`
	Name      string    `json:"name" gorm:"not null"`
	Emoji     string    `json:"emoji" gorm:"not null"`
	Colour    int       `json:"colour" gorm:"not null"`
	Pos       float64   `json:"pos" gorm:"not null"`
	CreatedAt api.Time  `json:"created_at" gorm:"not null" validate:"required"`
	UpdatedAt api.Time  `json:"updated_at" gorm:"not null" validate:"required"`
	DeletedAt *api.Time `json:"deleted_at"` // not gorm.DeletedAt: that hides the row, and phones must hear about it
}

func (Cat) TableName() string { return "lrn_cats" }
