package dto

import "github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"

type Subs struct {
	Cats []model.Cat `json:"cats"`
	Subs []model.Sub `json:"subs"`
}
