// Package handler reads a request, calls the service and answers.
package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/service"
)

type Sync struct{ Service *service.Service }

func (h Sync) Sync(c echo.Context) error {
	var in dto.Sync
	if err := api.Read(c, &in); err != nil {
		return err
	}
	out, err := h.Service.Sync(c.Request().Context(), in)
	if errors.Is(err, service.ErrRevTooBig) {
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, out)
}
