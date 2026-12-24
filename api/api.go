// Package api has the few things every app's handlers use.
package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

func New() *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = sendError
	return e
}

// Ping answers "is the monoblock there?". Every app has it.
func Ping(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]bool{"ok": true})
}

// NeedKey stops a request that does not have the app's key.
func NeedKey(key string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Request().Header.Get("Authorization") != "Bearer "+key {
				return echo.NewHTTPError(http.StatusUnauthorized, "wrong key")
			}
			return next(c)
		}
	}
}

var validate = validator.New(validator.WithRequiredStructEnabled())

// Read fills a dto from the request and checks its `validate` tags.
func Read(c echo.Context, dto any) error {
	// A body is always JSON, also when the sender forgot to say so. Otherwise Echo reads nothing
	// from it, and the answer is still "ok".
	c.Request().Header.Set("Content-Type", "application/json")
	if err := c.Bind(dto); err != nil {
		return err
	}
	if err := validate.Struct(dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}

// sendError answers for every handler that returned an error. Only Echo's own errors are shown to
// the phone; any other error is logged, and the phone sees "something went wrong".
func sendError(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}
	if e, ok := errors.AsType[*echo.HTTPError](err); ok {
		c.JSON(e.Code, map[string]any{"error": e.Message})
		return
	}
	log.Printf("%s %s: %v", c.Request().Method, c.Path(), err)
	c.JSON(http.StatusInternalServerError, map[string]any{"error": "something went wrong"})
}
