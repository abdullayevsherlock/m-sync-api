package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Everything about Learner is in this file.

var lrnKinds = []string{"word", "picture", "question", "say", "thought"}

type lrnCard struct {
	ID        uuid.UUID       `json:"id"`
	Rev       int64           `json:"rev"`
	SubID     *uuid.UUID      `json:"sub_id"`
	Kind      string          `json:"kind"`
	Body      json.RawMessage `json:"body"`
	State     string          `json:"state"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type lrn struct{ db *pgxpool.Pool }

func lrnRoutes(mux *http.ServeMux, db *pgxpool.Pool, key string) {
	a := lrn{db}
	mux.HandleFunc("GET /api/lrn/ping", needKey(key, a.ping))
	mux.HandleFunc("GET /api/lrn/cards", needKey(key, a.listCards))
	mux.HandleFunc("POST /api/lrn/cards", needKey(key, a.addCards))
}

func (a lrn) ping(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a lrn) listCards(w http.ResponseWriter, r *http.Request) {
	since, err := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "since must be a number")
		return
	}

	rows, _ := a.db.Query(r.Context(), `
		select id, rev, sub_id, kind, body, state, updated_at
		from lrn.cards where rev > $1 order by rev`, since)
	cards, err := pgx.CollectRows(rows, pgx.RowToStructByPos[lrnCard])
	if err != nil {
		log.Println("lrn: list cards:", err)
		writeError(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"cards": cards})
}

func (a lrn) addCards(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Cards []lrnCard `json:"cards"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "can't read the JSON")
		return
	}
	for i, c := range in.Cards {
		if c.ID == uuid.Nil || len(c.Body) == 0 || !slices.Contains(lrnKinds, c.Kind) {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("card %d needs an id, a body and a known kind", i+1))
			return
		}
	}

	// All or nothing. The same card sent twice changes nothing.
	err := pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
		for _, c := range in.Cards {
			_, err := tx.Exec(r.Context(), `
				insert into lrn.cards (id, sub_id, kind, body, state)
				values ($1, $2, $3, $4, 'inbox')
				on conflict (id) do nothing`, c.ID, c.SubID, c.Kind, c.Body)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Println("lrn: add cards:", err)
		writeError(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
