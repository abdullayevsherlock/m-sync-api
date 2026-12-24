package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codelab/i-mix/api"
	"codelab/i-mix/apps/lrn/dto"
	"codelab/i-mix/apps/lrn/service"
)

type Note struct{ Service *service.Service }

func (h Note) List(c echo.Context) error {
	var in dto.Since
	if err := api.Read(c, &in); err != nil {
		return err
	}
	notes, err := h.Service.Notes(c.Request().Context(), in.Since)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Notes{Notes: notes})
}

func (h Note) Add(c echo.Context) error {
	var in dto.AddNotes
	if err := api.Read(c, &in); err != nil {
		return err
	}
	if err := h.Service.AddNotes(c.Request().Context(), in); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Ok{Ok: true})
}
