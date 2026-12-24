package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/service"
)

type Sub struct{ Service *service.Service }

func (h Sub) List(c echo.Context) error {
	out, err := h.Service.Subs(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, out)
}
