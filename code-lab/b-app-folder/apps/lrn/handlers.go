package lrn

import (
	"encoding/json"
	"net/http"
	"strconv"

	"codelab/b-app-folder/web"
)

// A handler reads the request, calls the store and writes the answer. No SQL here.
type handlers struct{ store store }

func (h handlers) ping(w http.ResponseWriter, r *http.Request) {
	web.JSON(w, map[string]bool{"ok": true})
}

func (h handlers) listCards(w http.ResponseWriter, r *http.Request) {
	since, err := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	if err != nil {
		web.BadRequest(w, "since must be a number")
		return
	}

	cards, err := h.store.cardsSince(r.Context(), since)
	if err != nil {
		web.Failed(w, "lrn: list cards", err)
		return
	}
	web.JSON(w, map[string]any{"cards": cards})
}

func (h handlers) addCards(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Cards []Card `json:"cards"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		web.BadRequest(w, "can't read the JSON")
		return
	}
	for _, c := range in.Cards {
		if err := c.check(); err != nil {
			web.BadRequest(w, err.Error())
			return
		}
	}

	if err := h.store.addCards(r.Context(), in.Cards); err != nil {
		web.Failed(w, "lrn: add cards", err)
		return
	}
	web.JSON(w, map[string]bool{"ok": true})
}
