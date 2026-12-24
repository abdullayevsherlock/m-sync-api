package lrn

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/abdullayevsherlock/m-sync-api/api"
)

func start(t *testing.T) string {
	e := api.New()
	if err := Start(e.Group("/api/lrn"), "secret"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	return server.URL + "/api/lrn"
}

func TestAddresses(t *testing.T) {
	url := start(t)
	for _, c := range []struct {
		path, key string
		code      int
		body      string
	}{
		{"/ping", "Bearer secret", 200, `{"ok":true}`},
		{"/ping", "Bearer wrong", 401, `{"error":"wrong key"}`},
		{"/ping", "", 401, `{"error":"wrong key"}`},
		{"/live", "Bearer wrong", 401, `{"error":"wrong key"}`},
		{"/nothing", "Bearer secret", 404, `{"error":"Not Found"}`},
	} {
		req, _ := http.NewRequest("GET", url+c.path, nil)
		req.Header.Set("Authorization", c.key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if got := strings.TrimSpace(string(body)); res.StatusCode != c.code || got != c.body {
			t.Errorf("%s with key %q: %d %s", c.path, c.key, res.StatusCode, got)
		}
	}
}

func TestLiveSaysChangedOnConnect(t *testing.T) {
	conn, _, err := websocket.Dial(t.Context(), start(t)+"/live", &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer secret"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var got map[string]string
	if err := wsjson.Read(t.Context(), conn, &got); err != nil || got["event"] != "changed" {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestNoKeyNoStart(t *testing.T) {
	if Start(api.New().Group("/api/lrn"), "") == nil {
		t.Error("it started without a key, so anyone could get in")
	}
}
