package dto

import "github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"

// Sync is what the phone sends: the last rev it has, and what changed on it. The answer looks the
// same: the new rev, and everything newer than the one the phone sent.
type Sync struct {
	Rev      int64            `json:"rev" validate:"min=0"`
	Cats     []model.Cat      `json:"cats" validate:"unique=ID,dive"`
	Subs     []model.Sub      `json:"subs" validate:"unique=ID,dive"`
	Cards    []model.Card     `json:"cards" validate:"unique=ID,dive"`
	Notes    []model.Note     `json:"notes" validate:"unique=ID,dive"`
	Feedback []model.Feedback `json:"feedback" validate:"unique=ID,dive"`
	Reviews  []model.Review   `json:"reviews" validate:"unique=ID,dive"`
}
