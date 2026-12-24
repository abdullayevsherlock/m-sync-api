package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/service"
)

type Note struct{ Service *service.Service }

func (h Note) List(c echo.Context) error {
	notes, err := h.Service.Notes(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Notes{Notes: notes})
}

func (h Note) Delete(c echo.Context) error {
	var in dto.DeleteNote
	if err := api.Read(c, &in); err != nil {
		return err
	}
	err := h.Service.DeleteNote(c.Request().Context(), in.ID)
	if errors.Is(err, service.ErrNoNote) {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Ok{Ok: true})
}
