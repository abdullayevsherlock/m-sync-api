package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/service"
)

type Card struct{ Service *service.Service }

func (h Card) List(c echo.Context) error {
	cards, err := h.Service.Cards(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Cards{Cards: cards})
}

func (h Card) Add(c echo.Context) error {
	var in dto.AddCards
	if err := api.Read(c, &in); err != nil {
		return err
	}
	if err := h.Service.AddCards(c.Request().Context(), in); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Ok{Ok: true})
}
