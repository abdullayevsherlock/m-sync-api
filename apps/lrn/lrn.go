// Package lrn is the backend part of Learner. This file has all its addresses.
package lrn

import (
	"errors"

	"github.com/labstack/echo/v4"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/api/live"
)

func Start(g *echo.Group, key string) error {
	if key == "" {
		return errors.New("LRN_KEY is not set")
	}

	phones := live.New()

	g.Use(api.NeedKey(key))
	g.GET("/ping", api.Ping)
	g.GET("/live", phones.Connect)
	return nil
}
