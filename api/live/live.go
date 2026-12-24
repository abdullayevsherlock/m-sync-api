// Package live tells the phones at once when something changed. It keeps a WebSocket open to each.
package live

import (
	"context"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/labstack/echo/v4"
)

// How often to check that a phone is still there, and how long to wait for it.
var pingEvery, wait = 30 * time.Second, 10 * time.Second

// Phones are the phones of one app that are connected right now.
type Phones struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]bool
}

func New() *Phones {
	return &Phones{conns: map[*websocket.Conn]bool{}}
}

// Connect is a handler. It runs for as long as the phone stays connected.
func (p *Phones) Connect(c echo.Context) error {
	conn, err := websocket.Accept(c.Response(), c.Request(), nil)
	if err != nil {
		return nil // Accept has already answered
	}
	defer conn.CloseNow()

	p.add(conn)
	defer p.remove(conn)
	send(conn) // the phone was away, so it has to ask for what is new

	// The phone only listens here. This context ends when it leaves.
	ctx := conn.CloseRead(context.Background())
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(pingEvery):
		}
		// A phone that left the Wi-Fi without saying so does not answer.
		pingCtx, stop := context.WithTimeout(ctx, wait)
		err := conn.Ping(pingCtx)
		stop()
		if err != nil {
			return nil
		}
	}
}

// Changed tells every connected phone that there is something new.
func (p *Phones) Changed() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for conn := range p.conns {
		go send(conn) // a slow phone must not hold up the others
	}
}

func send(conn *websocket.Conn) {
	ctx, stop := context.WithTimeout(context.Background(), wait)
	defer stop()
	wsjson.Write(ctx, conn, map[string]string{"event": "changed"})
}

func (p *Phones) add(conn *websocket.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.conns[conn] = true
}

func (p *Phones) remove(conn *websocket.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.conns, conn)
}
