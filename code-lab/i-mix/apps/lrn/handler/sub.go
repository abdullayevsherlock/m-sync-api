package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codelab/i-mix/api"
	"codelab/i-mix/apps/lrn/dto"
	"codelab/i-mix/apps/lrn/service"
)

type Sub struct{ Service *service.Service }

func (h Sub) List(c echo.Context) error {
	var in dto.Since
	if err := api.Read(c, &in); err != nil {
		return err
	}
	subs, err := h.Service.Subs(c.Request().Context(), in.Since)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Subs{Subs: subs})
}

func (h Sub) Save(c echo.Context) error {
	var in dto.SaveSubs
	if err := api.Read(c, &in); err != nil {
		return err
	}
	if err := h.Service.SaveSubs(c.Request().Context(), in); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Ok{Ok: true})
}
