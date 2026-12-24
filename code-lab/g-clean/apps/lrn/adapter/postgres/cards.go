// Package postgres keeps cards in Postgres.
package postgres

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/g-clean/apps/lrn/domain"
)

//go:embed schema.sql
var schema string

type CardRepo struct{ db *pgxpool.Pool }

func NewCardRepo(ctx context.Context, db *pgxpool.Pool) (*CardRepo, error) {
	_, err := db.Exec(ctx, schema)
	return &CardRepo{db}, err
}

func (r *CardRepo) Since(ctx context.Context, rev int64) ([]domain.Card, error) {
	rows, _ := r.db.Query(ctx, `
		select id, rev, sub_id, kind, body, state, updated_at
		from lrn.cards
		where rev > $1
		order by rev`, rev)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Card])
}

func (r *CardRepo) AddNew(ctx context.Context, cards []domain.Card) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		for _, c := range cards {
			_, err := tx.Exec(ctx, `
				insert into lrn.cards (id, sub_id, kind, body, state)
				values ($1, $2, $3, $4, $5)
				on conflict (id) do nothing`, c.ID, c.SubID, c.Kind, c.Body, c.State)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
