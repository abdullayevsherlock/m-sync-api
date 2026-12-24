package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"codelab/g-clean/apps/lrn/domain"
	"codelab/g-clean/apps/lrn/usecase"
)

type cardJSON struct {
	ID        uuid.UUID       `json:"id"`
	Rev       int64           `json:"rev"`
	SubID     *uuid.UUID      `json:"sub_id"`
	Kind      string          `json:"kind"`
	Body      json.RawMessage `json:"body"`
	State     string          `json:"state"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func toJSON(c domain.Card) cardJSON {
	return cardJSON{
		ID:        c.ID,
		Rev:       c.Rev,
		SubID:     c.SubID,
		Kind:      string(c.Kind),
		Body:      c.Body,
		State:     string(c.State),
		UpdatedAt: c.UpdatedAt,
	}
}

func (h *handler) listCards(w http.ResponseWriter, r *http.Request) {
	since, err := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "since must be a number")
		return
	}

	cards, err := h.cards.List(r.Context(), since)
	if err != nil {
		failed(w, "list cards", err)
		return
	}
	out := make([]cardJSON, 0, len(cards))
	for _, c := range cards {
		out = append(out, toJSON(c))
	}
	writeJSON(w, http.StatusOK, map[string]any{"cards": out})
}

func (h *handler) addCards(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Cards []struct {
			ID    uuid.UUID       `json:"id"`
			SubID *uuid.UUID      `json:"sub_id"`
			Kind  string          `json:"kind"`
			Body  json.RawMessage `json:"body"`
		} `json:"cards"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "can't read the JSON")
		return
	}

	cards := make([]usecase.AddCard, 0, len(in.Cards))
	for _, c := range in.Cards {
		cards = append(cards, usecase.AddCard{ID: c.ID, SubID: c.SubID, Kind: c.Kind, Body: c.Body})
	}

	err := h.cards.Add(r.Context(), cards)
	if errors.Is(err, domain.ErrBadCard) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		failed(w, "add cards", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
