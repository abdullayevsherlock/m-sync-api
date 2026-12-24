package lrn

import (
	"context"
	"net/http"
)

type pingOut struct {
	OK bool `json:"ok"`
}

func noInput(*http.Request) (struct{}, error) { return struct{}{}, nil }

func (a app) ping(context.Context, struct{}) (pingOut, error) {
	return pingOut{OK: true}, nil
}
