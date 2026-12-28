package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/service"
)

type Feedback struct{ Service *service.Service }

func (h Feedback) List(c echo.Context) error {
	feedback, err := h.Service.Feedback(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Feedback{Feedback: feedback})
}

func (h Feedback) Done(c echo.Context) error {
	var in dto.FeedbackDone
	if err := api.Read(c, &in); err != nil {
		return err
	}
	err := h.Service.FeedbackDone(c.Request().Context(), in.ID)
	if errors.Is(err, service.ErrNoFeedback) {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, dto.Ok{Ok: true})
}
