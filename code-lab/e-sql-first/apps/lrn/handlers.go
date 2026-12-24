package lrn

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/e-sql-first/apps/lrn/db"
	"codelab/e-sql-first/web"
)

var kinds = []string{"word", "picture", "question", "say", "thought"}

type handlers struct{ pool *pgxpool.Pool }

func (h handlers) ping(w http.ResponseWriter, r *http.Request) {
	web.JSON(w, map[string]bool{"ok": true})
}

func (h handlers) listCards(w http.ResponseWriter, r *http.Request) {
	since, err := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	if err != nil {
		web.BadRequest(w, "since must be a number")
		return
	}

	cards, err := db.New(h.pool).CardsSince(r.Context(), since)
	if err != nil {
		web.Failed(w, "lrn: list cards", err)
		return
	}
	web.JSON(w, map[string]any{"cards": cards})
}

func (h handlers) addCards(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Cards []db.AddCardParams `json:"cards"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		web.BadRequest(w, "can't read the JSON")
		return
	}
	for _, c := range in.Cards {
		if c.ID == uuid.Nil || len(c.Body) == 0 || !slices.Contains(kinds, c.Kind) {
			web.BadRequest(w, "a card needs an id, a body and a known kind")
			return
		}
	}

	// All or nothing.
	err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		for _, c := range in.Cards {
			if err := q.AddCard(r.Context(), c); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		web.Failed(w, "lrn: add cards", err)
		return
	}
	web.JSON(w, map[string]bool{"ok": true})
}
