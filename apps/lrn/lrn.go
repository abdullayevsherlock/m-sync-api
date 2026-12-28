// Package lrn is the backend part of Learner. This file has all its addresses.
package lrn

import (
	"errors"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/api/live"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/handler"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/service"
)

func Start(g *echo.Group, db *gorm.DB, key string) error {
	if key == "" {
		return errors.New("LRN_KEY is not set")
	}
	if err := model.Migrate(db); err != nil {
		return err
	}

	phones := live.New()
	s := service.New(db, phones)
	sync := handler.Sync{Service: s}
	sub := handler.Sub{Service: s}
	card := handler.Card{Service: s}
	note := handler.Note{Service: s}
	feedback := handler.Feedback{Service: s}

	g.Use(api.NeedKey(key))

	// for the app
	g.GET("/ping", api.Ping)
	g.GET("/live", phones.Connect)
	g.POST("/sync", sync.Sync)

	// for Claude
	g.GET("/subs", sub.List)
	g.GET("/cards", card.List)
	g.POST("/cards", card.Add)
	g.PUT("/cards/:id", card.Change)
	g.GET("/notes", note.List)
	g.DELETE("/notes/:id", note.Delete)
	g.GET("/feedback", feedback.List)
	g.POST("/feedback/:id/done", feedback.Done)
	return nil
}
