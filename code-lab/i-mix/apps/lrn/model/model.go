// Package model has Learner's tables, one file for each.
package model

import "gorm.io/gorm"

// Migrate makes the tables, and adds the columns that are new.
func Migrate(db *gorm.DB) error {
	// The only SQL here: GORM can make tables, but not the schema they are in.
	if err := db.Exec("create schema if not exists lrn").Error; err != nil {
		return err
	}
	if err := db.AutoMigrate(&Counter{}, &Sub{}, &Card{}, &Review{}, &Note{}); err != nil {
		return err
	}
	return db.FirstOrCreate(&Counter{ID: 1}).Error
}

// Counter is one row with the number of the last change. All tables share it, so a phone remembers
// one number and asks every table for what is newer.
type Counter struct {
	ID  int
	Rev int64 `gorm:"not null"`
}

func (Counter) TableName() string { return "lrn.counter" }
