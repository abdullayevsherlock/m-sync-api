// Package api is how a phone talks to an app. An action is a plain Go function: input in, output
// or error out. Add it once, and it can be called in two ways:
//
//	HTTP:       POST /api/lrn/add_cards   {"cards": […]}
//	WebSocket:  on /api/lrn/live          {"id": 1, "do": "add_cards", "in": {"cards": […]}}
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"codelab/h-live/common/live"
)

type App struct {
	name    string
	key     string
	actions map[string]action
	phones  live.Phones
}

type action func(ctx context.Context, in []byte) (any, error)

// New gives an app its addresses. Every app has the action ping from the start.
func New(mux *http.ServeMux, name, key string) *App {
	a := &App{name: name, key: key, actions: map[string]action{}}
	a.Add("ping", func(context.Context, struct{}) (map[string]bool, error) {
		return map[string]bool{"ok": true}, nil
	})
	mux.HandleFunc("/api/"+name+"/live", a.needKey(a.overWebSocket))
	mux.HandleFunc("/api/"+name+"/{action}", a.needKey(a.overHTTP))
	return a
}

// Add makes a function an action of the app.
func (a *App) Add[In, Out any](name string, do func(context.Context, In) (Out, error)) {
	a.actions[name] = func(ctx context.Context, body []byte) (any, error) {
		var in In
		if len(body) > 0 {
			if err := json.Unmarshal(body, &in); err != nil {
				return nil, Bad("can't read the JSON")
			}
		}
		return do(ctx, in)
	}
}

// Push tells every connected phone that something happened. It carries no data: the phone then asks
// for what is new, so a phone that missed a push has lost nothing.
func (a *App) Push(event string) {
	a.phones.Push(map[string]string{"event": event})
}

// problem is an error the phone may read. The code is the same over HTTP and WebSocket.
type problem struct {
	Code int    `json:"code"`
	Text string `json:"error"`
}

func (p *problem) Error() string { return p.Text }

// Bad is for wrong input: sending it again will not help. Any other error is logged and the phone
// sees only "something went wrong", with code 500: it can try again later.
func Bad(format string, args ...any) error {
	return &problem{http.StatusBadRequest, fmt.Sprintf(format, args...)}
}

func (a *App) run(ctx context.Context, name string, in []byte) (any, *problem) {
	do, ok := a.actions[name]
	if !ok {
		return nil, &problem{http.StatusNotFound, "no action " + name}
	}
	out, err := do(ctx, in)
	if err == nil {
		return out, nil
	}
	if p, ok := errors.AsType[*problem](err); ok {
		return nil, p
	}
	log.Printf("%s: %s: %v", a.name, name, err)
	return nil, &problem{http.StatusInternalServerError, "something went wrong"}
}
