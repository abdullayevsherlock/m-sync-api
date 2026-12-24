// Package web has the few HTTP lines every app needs.
package web

import (
	"encoding/json"
	"log"
	"net/http"
)

func JSON(w http.ResponseWriter, v any) {
	write(w, http.StatusOK, v)
}

func BadRequest(w http.ResponseWriter, text string) {
	write(w, http.StatusBadRequest, map[string]string{"error": text})
}

// Failed logs the real error and tells the phone only that something broke.
func Failed(w http.ResponseWriter, what string, err error) {
	log.Printf("%s: %v", what, err)
	write(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
}

func NeedKey(key string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			write(w, http.StatusUnauthorized, map[string]string{"error": "wrong key"})
			return
		}
		next(w, r)
	}
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
