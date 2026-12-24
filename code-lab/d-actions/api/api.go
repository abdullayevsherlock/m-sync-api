// Package api turns a plain Go function into an HTTP handler, so an action never touches HTTP.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

type badRequest struct{ error }

// Bad is an error the phone may read. Any other error is logged and hidden.
func Bad(format string, args ...any) error {
	return badRequest{fmt.Errorf(format, args...)}
}

// Handle reads the input, runs the action and writes what it returns.
func Handle[In, Out any](read func(*http.Request) (In, error), action func(context.Context, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, err := read(r)
		if err != nil {
			writeError(w, r, err)
			return
		}
		out, err := action(r.Context(), in)
		if err != nil {
			writeError(w, r, err)
			return
		}
		write(w, http.StatusOK, out)
	}
}

// Body reads the input from the JSON body.
func Body[In any](r *http.Request) (In, error) {
	var in In
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return in, Bad("can't read the JSON")
	}
	return in, nil
}

func NeedKey(key string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			write(w, http.StatusUnauthorized, map[string]string{"error": "wrong key"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	if bad, ok := errors.AsType[badRequest](err); ok {
		write(w, http.StatusBadRequest, map[string]string{"error": bad.Error()})
		return
	}
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	write(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
