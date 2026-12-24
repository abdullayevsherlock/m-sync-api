package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"

	"codelab/c-layers/apps/lrn/dto"
	"codelab/c-layers/apps/lrn/service"
)

type CardHandler struct {
	service *service.CardService
}

func NewCardHandler(service *service.CardService) *CardHandler {
	return &CardHandler{service: service}
}

func (h *CardHandler) List(c echo.Context) error {
	var req dto.ListCardsRequest
	if err := c.Bind(&req); err != nil || req.Since == nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "since must be a number"})
	}

	res, err := h.service.List(c.Request().Context(), *req.Since)
	if err != nil {
		log.Println("lrn: list cards:", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "something went wrong"})
	}
	return c.JSON(http.StatusOK, res)
}

func (h *CardHandler) Create(c echo.Context) error {
	var req dto.CreateCardsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "can't read the JSON"})
	}

	err := h.service.Create(c.Request().Context(), req)
	if errors.Is(err, service.ErrBadCard) {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
	}
	if err != nil {
		log.Println("lrn: create cards:", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "something went wrong"})
	}
	return c.JSON(http.StatusOK, dto.OkResponse{Ok: true})
}
