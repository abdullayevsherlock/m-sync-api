package live

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// A phone that stops answering, like one that left the Wi-Fi, is dropped.
func TestSilentPhoneIsDropped(t *testing.T) {
	pingEvery, pingWait = 20*time.Millisecond, 50*time.Millisecond

	var phones Phones
	gone := make(chan bool)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		phones.Serve(w, r, func(context.Context, []byte) any { return nil })
		close(gone)
	}))
	defer server.Close()

	// The phone never reads, so it never answers a ping.
	conn, _, err := websocket.Dial(t.Context(), server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()

	select {
	case <-gone:
	case <-time.After(5 * time.Second):
		t.Fatal("still connected")
	}
	if len(phones.conns) != 0 {
		t.Fatalf("%d phones left", len(phones.conns))
	}
}
