package lrn

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"codelab/c-layers/apps/lrn/dto"
	"codelab/c-layers/apps/lrn/handler"
	"codelab/c-layers/apps/lrn/model"
	"codelab/c-layers/apps/lrn/service"
)

func Setup(g *echo.Group, db *gorm.DB, key string) error {
	if err := db.Exec("create schema if not exists lrn").Error; err != nil {
		return err
	}
	if err := db.AutoMigrate(&model.Card{}); err != nil {
		return err
	}

	cardService := service.NewCardService(db)
	cardHandler := handler.NewCardHandler(cardService)

	g.Use(needKey(key))
	g.GET("/ping", func(c echo.Context) error {
		return c.JSON(http.StatusOK, dto.OkResponse{Ok: true})
	})
	g.GET("/cards", cardHandler.List)
	g.POST("/cards", cardHandler.Create)
	return nil
}

func needKey(key string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Request().Header.Get("Authorization") != "Bearer "+key {
				return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "wrong key"})
			}
			return next(c)
		}
	}
}
