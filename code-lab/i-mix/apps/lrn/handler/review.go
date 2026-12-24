package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codelab/i-mix/api"
	"codelab/i-mix/apps/lrn/dto"
	"codelab/i-mix/apps/lrn/service"
)

type Review struct{ Service *service.Service }

func (h Review) List(c echo.Context) error {
	var in dto.Since
	if err := api.Read(c, &in); err != nil {
		return err
	}
	reviews, err := h.Service.Reviews(c.Request().Context(), in.Since)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Reviews{Reviews: reviews})
}

func (h Review) Add(c echo.Context) error {
	var in dto.AddReviews
	if err := api.Read(c, &in); err != nil {
		return err
	}
	if err := h.Service.AddReviews(c.Request().Context(), in); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Ok{Ok: true})
}
