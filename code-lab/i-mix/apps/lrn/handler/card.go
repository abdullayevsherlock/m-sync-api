// Package handler reads a request, calls the service and answers, one file for each model.
package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codelab/i-mix/api"
	"codelab/i-mix/apps/lrn/dto"
	"codelab/i-mix/apps/lrn/service"
)

type Card struct{ Service *service.Service }

func (h Card) List(c echo.Context) error {
	var in dto.Since
	if err := api.Read(c, &in); err != nil {
		return err
	}
	cards, err := h.Service.Cards(c.Request().Context(), in.Since)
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
