package lrn

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

// The tests need a Postgres they can throw away; each test makes its own database in it. README.md
// says how to run one.
func newDB(t *testing.T) string {
	t.Helper()
	server := os.Getenv("TEST_DATABASE_URL")
	if server == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db := open(t, server+"/postgres")
	name := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if err := db.Exec("create database " + name).Error; err != nil {
		t.Fatal(err)
	}
	return server + "/" + name
}

func open(t *testing.T, url string) *gorm.DB {
	t.Helper()
	db, err := api.OpenDB(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if conn, err := db.DB(); err == nil {
			conn.Close()
		}
	})
	return db
}

func start(t *testing.T, dbURL string) string {
	t.Helper()
	e := api.New()
	if err := Start(e.Group("/api/lrn"), open(t, dbURL), "secret"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(e)
	t.Cleanup(server.Close)
	return server.URL + "/api/lrn"
}

type object = map[string]any

func send(t *testing.T, method, url, key, body string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Authorization", key)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, strings.TrimSpace(string(out))
}

func call(t *testing.T, method, url string, body any, want int) object {
	t.Helper()
	text, ok := body.(string)
	if !ok && body != nil {
		b, _ := json.Marshal(body)
		text = string(b)
	}
	code, out := send(t, method, url, "Bearer secret", text)
	if code != want {
		t.Fatalf("%s %s: got %d, want %d: %.300s", method, url, code, want, out)
	}
	var o object
	if err := json.Unmarshal([]byte(out), &o); err != nil {
		t.Fatalf("not JSON: %.300s", out)
	}
	if want >= 400 && o["error"] == nil {
		t.Errorf("no error text: %s", out)
	}
	return o
}

func sync(t *testing.T, url string, body object) object {
	t.Helper()
	return call(t, "POST", url+"/sync", body, 200)
}

// list takes one list out of an answer, and checks how long it is.
func list(t *testing.T, o object, name string, want int) []object {
	t.Helper()
	raw, ok := o[name].([]any)
	if !ok || len(raw) != want {
		t.Fatalf("%s: want %d, got %.300s", name, want, fmt.Sprint(o[name]))
	}
	out := make([]object, len(raw))
	for i, r := range raw {
		out[i] = r.(object)
	}
	return out
}

func card(id, title, updated string) object {
	return object{
		"id": id, "sub_id": nil, "kind": "word", "state": "active", "body": object{"title": title},
		"created_at": "2026-12-01T00:00:00.000Z", "updated_at": updated, "deleted_at": nil,
	}
}

func title(card object) any { return card["body"].(object)["title"] }

func TestKeyAndAddresses(t *testing.T) {
	t.Parallel()
	url := start(t, newDB(t))
	for _, c := range []struct {
		method, path, key string
		code              int
		body              string
	}{
		{"GET", "/ping", "Bearer secret", 200, `{"ok":true}`},
		{"GET", "/ping", "Bearer wrong", 401, `{"error":"wrong key"}`},
		{"GET", "/ping", "", 401, `{"error":"wrong key"}`},
		{"GET", "/live", "Bearer wrong", 401, `{"error":"wrong key"}`},
		{"POST", "/sync", "Bearer wrong", 401, `{"error":"wrong key"}`},
		{"GET", "/nothing", "Bearer secret", 404, `{"error":"Not Found"}`},
		// an empty database: every list is there, and is a list
		{"POST", "/sync", "Bearer secret", 200, `{"rev":0,"cats":[],"subs":[],"cards":[],"notes":[],"feedback":[],"reviews":[]}`},
		{"GET", "/subs", "Bearer secret", 200, `{"cats":[],"subs":[]}`},
		{"GET", "/cards", "Bearer secret", 200, `{"cards":[]}`},
		{"GET", "/notes", "Bearer secret", 200, `{"notes":[]}`},
		{"GET", "/feedback", "Bearer secret", 200, `{"feedback":[]}`},
		{"GET", "/feedback", "Bearer wrong", 401, `{"error":"wrong key"}`},
	} {
		if code, body := send(t, c.method, url+c.path, c.key, ""); code != c.code || body != c.body {
			t.Errorf("%s %s with key %q: %d %s", c.method, c.path, c.key, code, body)
		}
	}
}

func TestNoKeyNoStart(t *testing.T) {
	t.Parallel()
	if Start(api.New().Group("/api/lrn"), nil, "") == nil {
		t.Error("it started without a key, so anyone could get in")
	}
}

// Everything the phone sends comes back exactly the same, to another phone too. Also half an emoji,
// which a phone makes when it cuts a text, and which Postgres does not take in jsonb.
func TestSyncKeepsEverything(t *testing.T) {
	t.Parallel()
	url := start(t, newDB(t))
	cat, sub, id, note, feedback, review := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	sent := fmt.Sprintf(`{"rev":0,
"cats":[{"id":%q,"name":"English","emoji":"💬","colour":3,"pos":1.5,"created_at":"2026-12-01T00:00:00.000Z","updated_at":"2026-12-01T00:00:00.120Z","deleted_at":null}],
"subs":[{"id":%q,"name":"New words","cat_ids":[%q],"pos":2,"created_at":"2026-12-01T00:00:00.000Z","updated_at":"2026-12-01T00:00:00.123Z","deleted_at":null}],
"cards":[{"id":%q,"sub_id":%q,"kind":"brand-new kind","state":"some state","body":{"title":"rostgo‘y","points":["z","a"],"cut":"\ud83d","zero":"\u0000","n":1.50},"created_at":"2026-12-01T00:00:00.000Z","updated_at":"2026-12-02T00:00:00.001Z","deleted_at":"2026-12-02T00:00:00.001Z"}],
"notes":[{"id":%q,"text":"look up mutex","created_at":"2026-12-01T00:00:00.000Z","updated_at":"2026-12-01T00:00:00.000Z","deleted_at":null}],
"feedback":[{"id":%q,"card_id":%q,"text":"too long 🙈","done":true,"created_at":"2026-12-01T00:00:00.000Z","updated_at":"2026-12-01T00:00:00.000Z","deleted_at":null}],
"reviews":[{"id":%q,"card_id":%q,"grade":"good","took_ms":5200,"at":"2026-12-22T14:05:00.100Z"}]}`,
		cat, sub, cat, id, sub, note, feedback, uuid.NewString(), review, uuid.NewString()) // of a card nobody has: also fine
	want := strings.Replace(strings.ReplaceAll(sent, "\n", ""), `"rev":0`, `"rev":1`, 1)

	if _, got := send(t, "POST", url+"/sync", "Bearer secret", sent); got != want {
		t.Errorf("the phone that sent it got\n%s\nwant\n%s", got, want)
	}
	if _, got := send(t, "POST", url+"/sync", "Bearer secret", `{"rev":0}`); got != want {
		t.Errorf("a new phone got\n%s\nwant\n%s", got, want)
	}
}

func TestNewestWins(t *testing.T) {
	t.Parallel()
	url, id := start(t, newDB(t)), uuid.NewString()
	for _, step := range []struct {
		title, updated string
		rev            float64
		kept           string
	}{
		{"first", "2026-12-24T10:00:00.500Z", 1, "first"},
		{"older", "2026-12-24T10:00:00.499Z", 1, "first"},
		{"equal", "2026-12-24T10:00:00.500Z", 1, "first"}, // the backend's copy wins
		{"newer", "2026-12-24T10:00:00.501Z", 2, "newer"},
		{"same moment, other zone", "2026-12-24T15:00:00.501+05:00", 2, "newer"},
	} {
		out := sync(t, url, object{"rev": 0, "cards": []object{card(id, step.title, step.updated)}})
		if got := list(t, out, "cards", 1)[0]; out["rev"] != step.rev || title(got) != step.kept {
			t.Errorf("after %q: rev %v, kept %v", step.title, out["rev"], title(got))
		}
	}

	// Reviews are only added: the same id again changes nothing, whatever it says.
	review := object{"id": uuid.NewString(), "card_id": id, "grade": "good", "took_ms": 1, "at": "2026-12-24T10:00:00.000Z"}
	sync(t, url, object{"rev": 2, "reviews": []object{review}})
	review["grade"], review["at"] = "forgot", "2026-12-25T10:00:00.000Z"
	out := sync(t, url, object{"rev": 2, "reviews": []object{review}})
	if got := list(t, out, "reviews", 1)[0]; got["grade"] != "good" || out["rev"] != 3.0 {
		t.Errorf("rev %v, review %v", out["rev"], got)
	}
}

// Every version of a card that was saved is in the history, and nothing else.
func TestCardHistory(t *testing.T) {
	t.Parallel()
	dbURL := newDB(t)
	url, db := start(t, dbURL), open(t, dbURL)

	// Claude makes a card; adding it again is not a new version.
	id := uuid.NewString()
	for range 2 {
		call(t, "POST", url+"/cards", object{"cards": []object{{"id": id, "kind": "word", "body": object{"title": "original"}}}}, 200)
	}
	// The phone changes it, sends that twice, sends an old one, and then deletes it.
	changed, old, deleted := card(id, "changed", "2099-01-01T00:00:00.000Z"), card(id, "old", "2020-01-01T00:00:00.000Z"), card(id, "changed", "2099-01-02T00:00:00.000Z")
	deleted["deleted_at"] = deleted["updated_at"]
	for _, c := range []object{changed, changed, old, deleted} {
		sync(t, url, object{"rev": 0, "cards": []object{c}})
	}
	// A card made on the phone is there too.
	other := uuid.NewString()
	sync(t, url, object{"rev": 0, "cards": []object{card(other, "from the phone", "2026-12-24T10:00:00.000Z")}})

	var history []model.CardHistory
	if err := db.Order("rev").Find(&history).Error; err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, h := range history {
		got = append(got, fmt.Sprintln(h.CardID, h.Rev, h.State, string(h.Body), h.DeletedAt != nil))
	}
	want := []string{
		fmt.Sprintln(id, 1, "inbox", `{"title":"original"}`, false),
		fmt.Sprintln(id, 2, "active", `{"title":"changed"}`, false),
		fmt.Sprintln(id, 3, "active", `{"title":"changed"}`, true),
		fmt.Sprintln(other, 4, "active", `{"title":"from the phone"}`, false),
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestOnlyWhatIsNewer(t *testing.T) {
	t.Parallel()
	url, a, b := start(t, newDB(t)), uuid.NewString(), uuid.NewString()
	sync(t, url, object{"rev": 0, "cards": []object{card(a, "a", "2026-12-24T10:00:00.000Z")}})
	out := sync(t, url, object{"rev": 1, "cards": []object{card(b, "b", "2026-12-24T09:00:00.000Z")}})
	if got := list(t, out, "cards", 1); got[0]["id"] != b || out["rev"] != 2.0 {
		t.Errorf("rev %v, got %v", out["rev"], got)
	}
	list(t, sync(t, url, object{"rev": 2}), "cards", 0)

	// The phone knows more than this database: it is new, or was restored.
	call(t, "POST", url+"/sync", object{"rev": 3, "cards": []object{card(uuid.NewString(), "c", "2026-12-24T10:00:00.000Z")}}, 409)
	list(t, sync(t, url, object{"rev": 0}), "cards", 2) // and nothing was saved
}

func TestBadData(t *testing.T) {
	t.Parallel()
	url := start(t, newDB(t))
	good := card(uuid.NewString(), "good", "2026-12-24T10:00:00.000Z")
	for name, change := range map[string]func(c object){
		"no id":              func(c object) { delete(c, "id") },
		"id is not a uuid":   func(c object) { c["id"] = "7" },
		"sub_id not a uuid":  func(c object) { c["sub_id"] = "7" },
		"no updated_at":      func(c object) { delete(c, "updated_at") },
		"no created_at":      func(c object) { c["created_at"] = nil },
		"a time in words":    func(c object) { c["updated_at"] = "today" },
		"the same one twice": func(c object) { c["id"] = good["id"] },
	} {
		bad := card(uuid.NewString(), "bad", "2026-12-24T10:00:00.000Z")
		change(bad)
		t.Run(name, func(t *testing.T) {
			call(t, "POST", url+"/sync", object{"rev": 0, "cards": []object{good, bad}}, 400)
		})
	}
	call(t, "POST", url+"/sync", "{", 400)
	call(t, "POST", url+"/sync", object{"rev": -1}, 400)
	if out := sync(t, url, object{"rev": 0}); out["rev"] != 0.0 || len(out["cards"].([]any)) != 0 {
		t.Errorf("something was saved: %v", out)
	}

	// A card the backend finds strange is still saved, or it would stop every sync after it.
	sync(t, url, object{"rev": 0, "cards": []object{{
		"id": uuid.NewString(), "sub_id": uuid.NewString(), "new_field": 1,
		"created_at": "2026-12-24T10:00:00.000Z", "updated_at": "2026-12-24T10:00:00.000Z",
	}}})
}

func TestClaude(t *testing.T) {
	t.Parallel()
	url := start(t, newDB(t))
	at := "2026-12-24T10:00:00.000Z"
	thing := func(name string, pos int, deleted any) object {
		return object{"id": uuid.NewString(), "name": name, "pos": pos, "cat_ids": []string{}, "created_at": at, "updated_at": at, "deleted_at": deleted}
	}
	dropped, gone := card(uuid.NewString(), "dropped", at), card(uuid.NewString(), "gone", at)
	dropped["state"], gone["deleted_at"] = "dropped", at
	// This note was written on a phone whose clock is far ahead.
	note := object{"id": uuid.NewString(), "text": "look up mutex", "created_at": at, "updated_at": "2099-01-01T00:00:00.000Z"}
	sync(t, url, object{
		"rev": 0, "cards": []object{dropped, gone}, "notes": []object{note},
		"cats": []object{thing("second", 2, nil), thing("first", 1, nil), thing("gone", 0, at)},
		"subs": []object{thing("b", 2, nil), thing("a", 1, nil), thing("gone", 0, at)},
	})

	subs := call(t, "GET", url+"/subs", nil, 200)
	if c, s := list(t, subs, "cats", 2), list(t, subs, "subs", 2); c[0]["name"] != "first" || s[0]["name"] != "a" {
		t.Errorf("wrong order: %v", subs)
	}
	list(t, call(t, "GET", url+"/cards", nil, 200), "cards", 1)

	// New cards go to the inbox, whatever Claude says. Adding them again changes nothing.
	id := uuid.NewString()
	add := object{"cards": []object{{"id": id, "kind": "word", "state": "active", "body": object{"title": "candid"}}}}
	for range 2 {
		if out := call(t, "POST", url+"/cards", add, 200); out["ok"] != true {
			t.Errorf("add: %v", out)
		}
	}
	out := sync(t, url, object{"rev": 1})
	c := list(t, out, "cards", 1)[0]
	if out["rev"] != 2.0 || c["id"] != id || c["state"] != "inbox" || title(c) != "candid" || c["sub_id"] != nil {
		t.Errorf("rev %v, card %v", out["rev"], c)
	}
	if made, err := time.Parse("2006-01-02T15:04:05.000Z", c["created_at"].(string)); err != nil || time.Since(made) > time.Minute {
		t.Errorf("created_at %v", c["created_at"])
	}
	call(t, "POST", url+"/cards", object{"cards": []object{{"id": uuid.NewString(), "kind": "word"}}}, 400)
	call(t, "POST", url+"/cards", object{"cards": []object{}}, 200)

	// "ok" must mean saved: not a wrong name, and not a forgotten JSON header.
	call(t, "POST", url+"/cards", object{"card": []object{}}, 400)
	req, _ := http.NewRequest("POST", url+"/cards", strings.NewReader(`{"cards":[{"id":"7"}]}`))
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded") // what curl -d says
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Errorf("a bad card without the JSON header: %d", res.StatusCode)
	}

	// A note that became cards is deleted, and the phone hears about it.
	list(t, call(t, "GET", url+"/notes", nil, 200), "notes", 1)
	for range 2 {
		call(t, "DELETE", url+"/notes/"+note["id"].(string), nil, 200)
	}
	list(t, call(t, "GET", url+"/notes", nil, 200), "notes", 0)
	out = sync(t, url, object{"rev": 2})
	n := list(t, out, "notes", 1)[0]
	if out["rev"] != 3.0 || n["deleted_at"] == nil || n["text"] != "look up mutex" || n["updated_at"] != "2099-01-01T00:00:00.001Z" {
		t.Errorf("rev %v, note %v", out["rev"], n)
	}
	call(t, "DELETE", url+"/notes/"+uuid.NewString(), nil, 404)
	call(t, "DELETE", url+"/notes/7", nil, 400)
}

// I write feedback on a card, Claude changes the card and marks the feedback as done.
func TestClaudeChangesACard(t *testing.T) {
	t.Parallel()
	dbURL := newDB(t)
	url, db := start(t, dbURL), open(t, dbURL)
	at := "2026-12-24T10:00:00.000Z"
	// Both were written on a phone whose clock is far ahead.
	c := card(uuid.NewString(), "candid", "2099-01-01T00:00:00.000Z")
	c["sub_id"] = uuid.NewString()
	says := func(text string, done bool, deleted any) object {
		return object{"id": uuid.NewString(), "card_id": c["id"], "text": text, "done": done, "created_at": at, "updated_at": "2099-01-01T00:00:00.000Z", "deleted_at": deleted}
	}
	long, old, gone := says("the answer is too long", false, nil), says("done before", true, nil), says("deleted", false, at)
	review := object{"id": uuid.NewString(), "card_id": c["id"], "grade": "good", "took_ms": 1, "at": at}
	sync(t, url, object{"rev": 0, "cards": []object{c}, "reviews": []object{review}, "feedback": []object{long, old, gone}})

	if f := list(t, call(t, "GET", url+"/feedback", nil, 200), "feedback", 1)[0]; f["text"] != "the answer is too long" || f["card_id"] != c["id"] {
		t.Errorf("feedback %v", f)
	}

	// Twice the same is one change. The card stays the same card, in the same place.
	change := `{"id":"ignored","state":"inbox","kind":"question","body":{"title":"candid",  "answer":"Honest.","n":1.50}}`
	for range 2 {
		call(t, "PUT", url+"/cards/"+c["id"].(string), change, 200)
	}
	out := sync(t, url, object{"rev": 1})
	got := list(t, out, "cards", 1)[0]
	if out["rev"] != 2.0 || got["id"] != c["id"] || got["state"] != "active" || got["sub_id"] != c["sub_id"] || got["created_at"] != c["created_at"] {
		t.Errorf("rev %v, card %v", out["rev"], got)
	}
	if got["kind"] != "question" || got["body"].(object)["answer"] != "Honest." || got["updated_at"] != "2099-01-01T00:00:00.001Z" {
		t.Errorf("it is not changed: %v", got)
	}
	var versions int64
	if err := db.Model(&model.CardHistory{}).Where("card_id = ?", c["id"]).Count(&versions).Error; err != nil || versions != 2 {
		t.Errorf("%d versions in the history, %v", versions, err)
	}

	// Another place, and nothing else.
	place := uuid.NewString()
	call(t, "PUT", url+"/cards/"+c["id"].(string), strings.Replace(change, "{", fmt.Sprintf(`{"sub_id":%q,`, place), 1), 200)
	if got := list(t, sync(t, url, object{"rev": 2}), "cards", 1)[0]; got["sub_id"] != place {
		t.Errorf("sub_id %v", got["sub_id"])
	}

	for range 2 {
		call(t, "POST", url+"/feedback/"+long["id"].(string)+"/done", nil, 200)
	}
	list(t, call(t, "GET", url+"/feedback", nil, 200), "feedback", 0)
	out = sync(t, url, object{"rev": 3})
	f := list(t, out, "feedback", 1)[0]
	if out["rev"] != 4.0 || f["done"] != true || f["deleted_at"] != nil || f["updated_at"] != "2099-01-01T00:00:00.001Z" {
		t.Errorf("rev %v, feedback %v", out["rev"], f)
	}

	deleted := card(uuid.NewString(), "gone", at)
	deleted["deleted_at"] = at
	sync(t, url, object{"rev": 4, "cards": []object{deleted}})
	for path, want := range map[string]int{
		"/cards/" + uuid.NewString():       404,
		"/cards/" + deleted["id"].(string): 404,
		"/cards/7":                         400,
	} {
		call(t, "PUT", url+path, change, want)
	}
	call(t, "PUT", url+"/cards/"+c["id"].(string), `{"kind":"word"}`, 400)
	for id, want := range map[string]int{uuid.NewString(): 404, gone["id"].(string): 404, "7": 400} {
		call(t, "POST", url+"/feedback/"+id+"/done", nil, want)
	}
	if out := sync(t, url, object{"rev": 0}); out["rev"] != 5.0 {
		t.Errorf("a refused change raised the rev to %v", out["rev"])
	}
}

func TestLive(t *testing.T) {
	t.Parallel()
	url := start(t, newDB(t))
	conn, _, err := websocket.Dial(t.Context(), url+"/live", &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer secret"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	events := make(chan string, 10)
	go func() {
		var m map[string]string
		for wsjson.Read(t.Context(), conn, &m) == nil {
			events <- m["event"]
		}
	}()
	hears := func(want bool, when string) {
		t.Helper()
		select {
		case e := <-events:
			if !want || e != "changed" {
				t.Errorf("%s: got %q", when, e)
			}
		case <-time.After(300 * time.Millisecond):
			if want {
				t.Errorf("%s: heard nothing", when)
			}
		}
	}

	c := object{"rev": 0, "cards": []object{card(uuid.NewString(), "a", "2026-12-24T10:00:00.000Z")}}
	hears(true, "on connecting")
	sync(t, url, c)
	hears(true, "after a change")
	sync(t, url, c)
	hears(false, "after sending the same again")
	sync(t, url, object{"rev": 1})
	hears(false, "after only asking")
	call(t, "POST", url+"/cards", object{"cards": []object{{"id": uuid.NewString(), "kind": "word", "body": object{}}}}, 200)
	hears(true, "after Claude added a card")
}

// A first sync is big, and starting again on the same database keeps it.
func TestBigFirstSyncAndRestart(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	url := start(t, db)
	var cards, reviews []object
	for i := range 10000 {
		id := uuid.NewString()
		cards = append(cards, card(id, strings.Repeat("a long answer ", 30), "2026-12-24T10:00:00.000Z"))
		for range 5 {
			reviews = append(reviews, object{"id": uuid.NewString(), "card_id": id, "grade": "good", "took_ms": i, "at": "2026-12-24T10:00:00.000Z"})
		}
	}
	all := object{"rev": 0, "cards": cards, "reviews": reviews}
	began := time.Now()
	out := sync(t, url, all)
	list(t, out, "cards", 10000)
	list(t, out, "reviews", 50000)
	b, _ := json.Marshal(all)
	t.Logf("first sync: %d MB in %v", len(b)>>20, time.Since(began).Round(time.Millisecond))

	// All of them changed: more than one insert, and each one replaces.
	for _, c := range cards {
		c["updated_at"] = "2026-12-24T11:00:00.000Z"
	}
	if out := sync(t, url, object{"rev": 1, "cards": cards}); out["rev"] != 2.0 {
		t.Errorf("rev %v", out["rev"])
	}

	again := start(t, db)
	out = sync(t, again, object{"rev": 1})
	list(t, out, "cards", 10000)
	if out["rev"] != 2.0 {
		t.Errorf("after a restart: rev %v", out["rev"])
	}
}
