// Package live keeps the WebSockets of one app open. It knows nothing about actions or cards.
package live

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// MaxMessage is the biggest message a phone may send. The library's own limit is 32 KB, too small
// for a first sync.
const MaxMessage = 16 << 20

// How often to check that a phone is still there, and how long to wait for its answer.
var pingEvery, pingWait = 30 * time.Second, 10 * time.Second

// Phones are the phones connected right now. The zero value is ready to use.
type Phones struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]bool
}

// Serve turns the request into a WebSocket and answers its messages, one at a time, until the
// phone goes away.
func (p *Phones) Serve(w http.ResponseWriter, r *http.Request, answer func(context.Context, []byte) any) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept has already told the phone
	}
	defer conn.CloseNow()
	conn.SetReadLimit(MaxMessage)

	p.add(conn)
	defer p.remove(conn)

	ctx, stop := context.WithCancel(context.WithoutCancel(r.Context()))
	defer stop()
	go keepAlive(ctx, conn)

	for {
		_, text, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if send(ctx, conn, answer(ctx, text)) != nil {
			return
		}
	}
}

// Push sends v to every connected phone, and does not wait for a slow one.
func (p *Phones) Push(v any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for conn := range p.conns {
		go send(context.Background(), conn, v)
	}
}

func (p *Phones) add(conn *websocket.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.conns == nil {
		p.conns = map[*websocket.Conn]bool{}
	}
	p.conns[conn] = true
}

func (p *Phones) remove(conn *websocket.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.conns, conn)
}

func send(ctx context.Context, conn *websocket.Conn, v any) error {
	ctx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	return wsjson.Write(ctx, conn, v)
}

// keepAlive notices a phone that left the Wi-Fi without saying so. Ping closes the connection when
// no answer comes, and that ends Serve.
func keepAlive(ctx context.Context, conn *websocket.Conn) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(pingEvery):
		}
		wait, stop := context.WithTimeout(ctx, pingWait)
		err := conn.Ping(wait)
		stop()
		if err != nil {
			conn.CloseNow()
			return
		}
	}
}
