// Package httpapi lets the phone reach the use cases over HTTP.
package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"codelab/g-clean/apps/lrn/usecase"
)

type handler struct{ cards *usecase.Cards }

func New(cards *usecase.Cards, key string) http.Handler {
	h := &handler{cards}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/lrn/ping", h.ping)
	mux.HandleFunc("GET /api/lrn/cards", h.listCards)
	mux.HandleFunc("POST /api/lrn/cards", h.addCards)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			writeError(w, http.StatusUnauthorized, "wrong key")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (h *handler) ping(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func failed(w http.ResponseWriter, what string, err error) {
	log.Printf("lrn: %s: %v", what, err)
	writeError(w, http.StatusInternalServerError, "something went wrong")
}

func writeError(w http.ResponseWriter, status int, text string) {
	writeJSON(w, status, map[string]string{"error": text})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
