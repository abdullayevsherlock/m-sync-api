// Every option must pass the same checks, so the only difference between them is the code.
//
//	LAB_PG=postgres://postgres@localhost:55432 go test .
//
// LAB_PG is a Postgres you can throw away: each option gets its own new database in it.
package codelab

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	id1 = "11111111-1111-4111-8111-111111111111"
	id2 = "22222222-2222-4222-8222-222222222222"
	id3 = "33333333-3333-4333-8333-333333333333"
	sub = "99999999-9999-4999-8999-999999999999"
)

func TestOptions(t *testing.T) {
	pg := labPG(t)
	mains, _ := filepath.Glob("*/main.go")
	for i, main := range mains {
		option := filepath.Dir(main)
		t.Run(option, func(t *testing.T) {
			t.Parallel()
			url := start(t, pg, option, 18140+i)
			switch option {
			case "h-live":
				check(t, overHTTP(url))
				checkLive(t, url)
			case "i-mix":
				check(t, rest(url))
				checkMix(t, url)
			default:
				check(t, rest(url))
			}
		})
	}
	// H again, on a new database, with every call over the WebSocket.
	t.Run("h-live-websocket", func(t *testing.T) {
		t.Parallel()
		check(t, overWebSocket(start(t, pg, "h-live", 18140+len(mains))))
	})
}

func labPG(t *testing.T) string {
	pg := os.Getenv("LAB_PG")
	if pg == "" {
		t.Skip("LAB_PG is not set")
	}
	return pg
}

func start(t *testing.T, pg, option string, port int) string {
	return run(t, option, newDB(t, pg, option), port)
}

func newDB(t *testing.T, pg, option string) string {
	ctx := context.Background()
	name := fmt.Sprintf("lab_%c_%d", option[0], time.Now().UnixNano())
	conn, err := pgx.Connect(ctx, pg+"/postgres?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "create database "+name); err != nil {
		t.Fatal(err)
	}
	return pg + "/" + name + "?sslmode=disable"
}

func run(t *testing.T, option, dbURL string, port int) string {
	bin := filepath.Join(t.TempDir(), option)
	if out, err := exec.Command("go", "build", "-o", bin, "./"+option).CombinedOutput(); err != nil {
		t.Fatalf("build: %s", out)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "ADDR="+addr, "LRN_KEY=secret", "DATABASE_URL="+dbURL)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })

	url := "http://" + addr + "/api/lrn"
	for range 100 {
		if res, err := http.Get(url + "/ping"); err == nil {
			res.Body.Close()
			return url
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("did not start")
	return ""
}

// caller runs one action and gives back the status code and the JSON.
type caller func(t *testing.T, key, action, in string) (int, map[string]any)

// check is the same for every option and every way to call it.
func check(t *testing.T, call caller) {
	do := func(key, action, in string, want int) map[string]any {
		t.Helper()
		code, out := call(t, key, action, in)
		if code != want {
			t.Fatalf("%s %s: got %d, want %d: %v", action, in, code, want, out)
		}
		if want >= 400 && out["error"] == nil {
			t.Errorf("%s %s: no error text: %v", action, in, out)
		}
		return out
	}
	list := func(since int64, ids ...string) []map[string]any {
		t.Helper()
		return cardsIn(t, do("secret", "list_cards", fmt.Sprintf(`{"since":%d}`, since), 200), ids...)
	}

	do("wrong", "ping", "", 401)
	do("wrong", "add_cards", cards(card(id1, "word")), 401)
	if out := do("secret", "ping", "", 200); out["ok"] != true {
		t.Errorf("ping: %v", out)
	}
	list(0)

	// Bad input, and one bad card stops them all.
	do("secret", "list_cards", `{"since":"x"}`, 400)
	do("secret", "add_cards", `{"cards":7}`, 400)
	do("secret", "add_cards", cards(`{"id":"not-a-uuid","kind":"word","body":{}}`), 400)
	do("secret", "add_cards", cards(`{"kind":"word","body":{}}`), 400)
	do("secret", "add_cards", cards(`{"id":"`+id1+`","kind":"word"}`), 400)
	do("secret", "add_cards", cards(card(id1, "word"), card(id2, "nonsense")), 400)
	list(0)

	// New cards land in the inbox; sending them again changes nothing.
	do("secret", "add_cards", `{"cards":[]}`, 200)
	do("secret", "add_cards", cards(card(id1, "word"), card(id2, "say")), 200)
	first := list(0, id1, id2)
	do("secret", "add_cards", cards(card(id1, "thought")), 200)
	again := list(0, id1, id2)
	if fmt.Sprint(first) != fmt.Sprint(again) {
		t.Errorf("sending twice changed something:\n%v\n%v", first, again)
	}
	c := first[0]
	if c["state"] != "inbox" || c["kind"] != "word" || c["sub_id"] != sub || fmt.Sprint(c["body"]) != "map[front:hi]" {
		t.Errorf("card came back wrong: %v", c)
	}
	if _, err := time.Parse(time.RFC3339, fmt.Sprint(c["updated_at"])); err != nil {
		t.Errorf("updated_at: %v", err)
	}

	// Only what is newer than since. A card without sub_id comes back with null.
	do("secret", "add_cards", cards(`{"id":"`+id3+`","kind":"question","body":{}}`), 200)
	newer := list(rev(first[1]), id3)
	if v, there := newer[0]["sub_id"]; !there || v != nil {
		t.Errorf("sub_id should be null: %v", newer[0])
	}
}

func card(id, kind string) string {
	return fmt.Sprintf(`{"id":"%s","sub_id":"%s","kind":"%s","body":{"front":"hi"}}`, id, sub, kind)
}

func cards(list ...string) string { return `{"cards":[` + strings.Join(list, ",") + `]}` }

func rev(card map[string]any) int64 { return int64(card["rev"].(float64)) }

func cardsIn(t *testing.T, out map[string]any, ids ...string) []map[string]any {
	t.Helper()
	raw, ok := out["cards"].([]any)
	if !ok {
		t.Fatalf("cards is not a list: %v", out)
	}
	var cards []map[string]any
	var got []string
	for _, r := range raw {
		c := r.(map[string]any)
		cards = append(cards, c)
		got = append(got, fmt.Sprint(c["id"]))
	}
	if strings.Join(got, " ") != strings.Join(ids, " ") {
		t.Fatalf("got %v, want %v", got, ids)
	}
	return cards
}

// rest calls options A to G, and I: GET /ping, GET /cards?since=, POST /cards.
func rest(url string) caller {
	return func(t *testing.T, key, action, in string) (int, map[string]any) {
		switch action {
		case "add_cards":
			return request(t, key, "POST", url+"/cards", in)
		case "list_cards":
			var q struct{ Since any }
			json.Unmarshal([]byte(in), &q)
			return request(t, key, "GET", fmt.Sprintf("%s/cards?since=%v", url, q.Since), "")
		}
		return request(t, key, "GET", url+"/"+action, "")
	}
}

// overHTTP calls option H: POST /<action>.
func overHTTP(url string) caller {
	return func(t *testing.T, key, action, in string) (int, map[string]any) {
		return request(t, key, "POST", url+"/"+action, in)
	}
}

// overWebSocket calls option H with a message.
func overWebSocket(url string) caller {
	return func(t *testing.T, key, action, in string) (int, map[string]any) {
		p, code := connect(t, url+"/live", key)
		if p == nil {
			return code, map[string]any{"error": "refused"}
		}
		defer p.conn.CloseNow()
		return p.call(t, action, in)
	}
}

func request(t *testing.T, key, method, url, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	text, _ := io.ReadAll(res.Body)
	var out map[string]any
	if err := json.Unmarshal(text, &out); err != nil {
		t.Fatalf("%s %s: not JSON: %s", method, url, text)
	}
	return res.StatusCode, out
}
