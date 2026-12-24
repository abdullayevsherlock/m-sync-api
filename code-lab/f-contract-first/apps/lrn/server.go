package lrn

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"codelab/f-contract-first/apps/lrn/api"
	"codelab/f-contract-first/apps/lrn/db"
)

// server does what openapi.yaml promises. If a method is missing or has the wrong types, the
// code does not compile.
type server struct{ pool *pgxpool.Pool }

var _ api.StrictServerInterface = server{}

func (s server) Ping(context.Context, api.PingRequestObject) (api.PingResponseObject, error) {
	return api.Ping200JSONResponse{OkJSONResponse: api.OkJSONResponse{Ok: true}}, nil
}

func (s server) ListCards(ctx context.Context, req api.ListCardsRequestObject) (api.ListCardsResponseObject, error) {
	rows, err := db.New(s.pool).CardsSince(ctx, req.Params.Since)
	if err != nil {
		return nil, err
	}

	cards := make([]api.Card, 0, len(rows))
	for _, c := range rows {
		cards = append(cards, api.Card{
			Id:        c.ID,
			Rev:       c.Rev,
			SubId:     c.SubID,
			Kind:      api.Kind(c.Kind),
			Body:      c.Body,
			State:     c.State,
			UpdatedAt: c.UpdatedAt,
		})
	}
	return api.ListCards200JSONResponse{Cards: cards}, nil
}

func (s server) AddCards(ctx context.Context, req api.AddCardsRequestObject) (api.AddCardsResponseObject, error) {
	for _, c := range req.Body.Cards {
		if c.Id == uuid.Nil || len(c.Body) == 0 || !c.Kind.Valid() {
			return api.AddCards400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{
				Error: "a card needs an id, a body and a known kind",
			}}, nil
		}
	}

	// All or nothing.
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		for _, c := range req.Body.Cards {
			err := q.AddCard(ctx, db.AddCardParams{ID: c.Id, SubID: c.SubId, Kind: string(c.Kind), Body: c.Body})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return api.AddCards200JSONResponse{OkJSONResponse: api.OkJSONResponse{Ok: true}}, nil
}
