package codelab

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/google/uuid"
)

// phone is a pretend phone on the WebSocket of option H or I.
type phone struct {
	conn   *websocket.Conn
	lastID float64
	pushed chan string
	answer chan map[string]any
}

func connect(t *testing.T, url, key string) (*phone, int) {
	t.Helper()
	conn, res, err := websocket.Dial(t.Context(), url, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + key}},
	})
	if err != nil {
		return nil, res.StatusCode
	}
	conn.SetReadLimit(-1)
	p := &phone{conn: conn, pushed: make(chan string, 1000), answer: make(chan map[string]any, 1)}
	go func() {
		defer close(p.answer)
		for {
			var m map[string]any
			if wsjson.Read(context.Background(), conn, &m) != nil {
				return
			}
			if event, ok := m["event"].(string); ok {
				p.pushed <- event
			} else {
				p.answer <- m
			}
		}
	}()
	return p, http.StatusOK
}

func (p *phone) call(t *testing.T, action, in string) (int, map[string]any) {
	t.Helper()
	p.lastID++
	msg := map[string]any{"id": p.lastID, "do": action}
	if in != "" {
		msg["in"] = json.RawMessage(in)
	}
	if err := wsjson.Write(t.Context(), p.conn, msg); err != nil {
		t.Fatal(err)
	}
	select {
	case m, open := <-p.answer:
		if !open {
			t.Fatalf("%s: the connection closed", action)
		}
		if m["id"] != p.lastID {
			t.Fatalf("%s: answer to %v, want %v", action, m["id"], p.lastID)
		}
		if code, bad := m["code"].(float64); bad {
			return int(code), m
		}
		out, _ := m["out"].(map[string]any)
		return http.StatusOK, out
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: no answer", action)
	}
	return 0, nil
}

func (p *phone) waitPush(t *testing.T) {
	t.Helper()
	select {
	case event := <-p.pushed:
		if event != "changed" {
			t.Fatalf("pushed %q", event)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("nothing was pushed")
	}
}

// checkLive is for what only a WebSocket can do. The database already has the three cards of check.
func checkLive(t *testing.T, url string) {
	mine, _ := connect(t, url+"/live", "secret")
	other, _ := connect(t, url+"/live", "secret")
	defer mine.conn.CloseNow()
	defer other.conn.CloseNow()
	mine.call(t, "ping", "")
	other.call(t, "ping", "")

	_, out := mine.call(t, "list_cards", `{"since":0}`)
	all := cardsIn(t, out, id1, id2, id3)
	last := rev(all[2])

	// Claude adds a card over plain HTTP. Both phones hear about it at once and fetch only that one.
	id := uuid.NewString()
	request(t, "secret", "POST", url+"/add_cards", cards(card(id, "word")))
	mine.waitPush(t)
	other.waitPush(t)
	_, out = mine.call(t, "list_cards", fmt.Sprintf(`{"since":%d}`, last))
	last = rev(cardsIn(t, out, id)[0])

	// Nothing new, nothing pushed.
	request(t, "secret", "POST", url+"/add_cards", cards(card(id, "word")))
	select {
	case event := <-other.pushed:
		t.Errorf("pushed %q for a card that was already there", event)
	case <-time.After(300 * time.Millisecond):
	}

	// Mistakes get an answer, and the connection stays open.
	if code, _ := mine.call(t, "nonsense", ""); code != 404 {
		t.Errorf("unknown action: %d", code)
	}
	if err := mine.conn.Write(t.Context(), websocket.MessageText, []byte("{not json")); err != nil {
		t.Fatal(err)
	}
	if m := <-mine.answer; m["code"] != 400.0 {
		t.Errorf("not JSON: %v", m)
	}

	// A first sync is much bigger than the library's own 32 KB limit.
	big := `{"id":"` + uuid.NewString() + `","kind":"thought","body":{"text":"` + strings.Repeat("x", 3<<20) + `"}}`
	if code, out := mine.call(t, "add_cards", cards(big)); code != 200 {
		t.Errorf("big card: %d %v", code, out)
	}
	_, out = mine.call(t, "list_cards", fmt.Sprintf(`{"since":%d}`, last))
	last = rev(out["cards"].([]any)[0].(map[string]any))

	manyWriters(t, last, overHTTP(url), func(t *testing.T, _, action, in string) (int, map[string]any) {
		return mine.call(t, action, in)
	})
}

// manyWriters adds cards from many places at once, while a phone keeps asking "what is new since the
// last one I have". It must not miss any card.
func manyWriters(t *testing.T, last int64, write, read caller) {
	t.Helper()
	const writers, each = 8, 40
	for range writers {
		go func() {
			for range each {
				write(t, "secret", "add_cards", cards(card(uuid.NewString(), "word"), card(uuid.NewString(), "say")))
			}
		}()
	}
	seen, deadline := 0, time.Now().Add(20*time.Second)
	for seen < writers*each*2 && time.Now().Before(deadline) {
		_, out := read(t, "secret", "list_cards", fmt.Sprintf(`{"since":%d}`, last))
		for _, c := range out["cards"].([]any) {
			last = max(last, rev(c.(map[string]any)))
			seen++
		}
	}
	if seen != writers*each*2 {
		t.Errorf("the phone saw %d of %d cards", seen, writers*each*2)
	}
}
