package api

import (
	"encoding/json"
	"io"
	"net/http"

	"codelab/h-live/common/live"
)

func (a *App) overHTTP(w http.ResponseWriter, r *http.Request) {
	in, err := io.ReadAll(http.MaxBytesReader(w, r.Body, live.MaxMessage))
	if err != nil {
		write(w, http.StatusBadRequest, Bad("can't read the request"))
		return
	}
	out, p := a.run(r.Context(), r.PathValue("action"), in)
	if p != nil {
		write(w, p.Code, p)
		return
	}
	write(w, http.StatusOK, out)
}

func (a *App) needKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+a.key {
			write(w, http.StatusUnauthorized, &problem{http.StatusUnauthorized, "wrong key"})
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
