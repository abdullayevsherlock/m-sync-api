package live

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/labstack/echo/v4"
)

// A phone that stops answering, like one that left the Wi-Fi, is dropped.
func TestSilentPhoneIsDropped(t *testing.T) {
	pingEvery, wait = 20*time.Millisecond, 50*time.Millisecond

	phones, gone := New(), make(chan bool)
	e := echo.New()
	e.GET("/live", func(c echo.Context) error {
		defer close(gone)
		return phones.Connect(c)
	})
	server := httptest.NewServer(e)
	defer server.Close()

	// The phone never reads, so it never answers a ping.
	conn, _, err := websocket.Dial(t.Context(), server.URL+"/live", nil)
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
