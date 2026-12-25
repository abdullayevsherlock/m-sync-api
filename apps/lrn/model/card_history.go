package model

import (
	"encoding/json"

	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/api"
)

// CardHistory is one version of a card: a new row each time a card is made or changed. Rows are only
// added, never changed, so an old version can be brought back. Phones do not get it.
type CardHistory struct {
	CardID    uuid.UUID       `gorm:"type:uuid;primaryKey"`
	Rev       int64           `gorm:"primaryKey;autoIncrement:false"` // the card's rev in this version: a bigger one is newer
	SubID     *uuid.UUID      `gorm:"type:uuid"`
	Kind      string          `gorm:"not null"`
	State     string          `gorm:"not null"`
	Body      json.RawMessage `gorm:"type:json"`
	CreatedAt api.Time        `gorm:"not null"` // when the card was made, not this row
	UpdatedAt api.Time        `gorm:"not null"`
	DeletedAt *api.Time
}

func (CardHistory) TableName() string { return "lrn_card_history" }
