package api

import (
	"context"
	"encoding/json"
	"net/http"
)

// message is what a phone sends. It picks the id, and the answer comes back with the same one.
type message struct {
	ID int64           `json:"id"`
	Do string          `json:"do"`
	In json.RawMessage `json:"in"`
}

type answer struct {
	ID  int64 `json:"id"`
	Out any   `json:"out,omitempty"`
	*problem
}

func (a *App) overWebSocket(w http.ResponseWriter, r *http.Request) {
	a.phones.Serve(w, r, func(ctx context.Context, text []byte) any {
		var m message
		if err := json.Unmarshal(text, &m); err != nil {
			return answer{problem: &problem{http.StatusBadRequest, "can't read the JSON"}}
		}
		out, p := a.run(ctx, m.Do, m.In)
		return answer{m.ID, out, p}
	})
}
