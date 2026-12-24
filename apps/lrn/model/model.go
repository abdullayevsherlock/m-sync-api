// Package model has Learner's tables, one file for each. A model is also what the phone sends and gets.
package model

import "gorm.io/gorm"

// Migrate makes the tables, and adds the columns that are new.
func Migrate(db *gorm.DB) error {
	// The only SQL here: GORM can make tables, but not the schema they are in.
	if err := db.Exec("create schema if not exists lrn").Error; err != nil {
		return err
	}
	if err := db.AutoMigrate(&Counter{}, &Cat{}, &Sub{}, &Card{}, &Note{}, &Review{}); err != nil {
		return err
	}
	return db.FirstOrCreate(&Counter{ID: 1}).Error
}

// Counter is one row with the rev of the last change. All tables share it, so a phone remembers one
// number and asks for everything newer.
type Counter struct {
	ID  int
	Rev int64 `gorm:"not null"`
}

func (Counter) TableName() string { return "lrn.counter" }
