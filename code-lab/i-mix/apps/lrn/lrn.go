// Package lrn is the backend part of Learner. This file has all its addresses.
package lrn

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"codelab/i-mix/api"
	"codelab/i-mix/api/live"
	"codelab/i-mix/apps/lrn/handler"
	"codelab/i-mix/apps/lrn/model"
	"codelab/i-mix/apps/lrn/service"
)

func Start(g *echo.Group, db *gorm.DB, key string) error {
	if err := model.Migrate(db); err != nil {
		return err
	}

	phones := live.New()
	s := service.New(db, phones)
	card := handler.Card{Service: s}
	sub := handler.Sub{Service: s}
	review := handler.Review{Service: s}
	note := handler.Note{Service: s}

	g.Use(api.NeedKey(key))
	g.GET("/ping", api.Ping)
	g.GET("/live", phones.Connect)

	g.GET("/cards", card.List)
	g.POST("/cards", card.Add)

	g.GET("/subs", sub.List)
	g.POST("/subs", sub.Save)

	g.GET("/reviews", review.List)
	g.POST("/reviews", review.Add)

	g.GET("/notes", note.List)
	g.POST("/notes", note.Add)
	return nil
}
