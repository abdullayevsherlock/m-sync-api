package codelab

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// checkMix is for what only option I has: four tables and a WebSocket that says "changed". The
// database already has the three cards of check.
func checkMix(t *testing.T, url string) {
	get := func(list string, since int64) []map[string]any {
		t.Helper()
		code, out := request(t, "secret", "GET", fmt.Sprintf("%s/%s?since=%d", url, list, since), "")
		raw, ok := out[list].([]any)
		if code != 200 || !ok {
			t.Fatalf("get %s: %d %v", list, code, out)
		}
		var items []map[string]any
		for _, r := range raw {
			items = append(items, r.(map[string]any))
		}
		return items
	}
	post := func(list, items string, want int) {
		t.Helper()
		if code, out := request(t, "secret", "POST", url+"/"+list, `{"`+list+`":[`+items+`]}`); code != want {
			t.Fatalf("post %s %s: got %d, want %d: %v", list, items, code, want, out)
		}
	}
	quiet := func(p *phone, why string) {
		t.Helper()
		select {
		case <-p.pushed:
			t.Errorf("pushed, but %s", why)
		case <-time.After(300 * time.Millisecond):
		}
	}

	if p, code := connect(t, url+"/live", "wrong"); p != nil || code != 401 {
		t.Errorf("wrong key on the WebSocket: %d", code)
	}
	if code, out := request(t, "secret", "GET", url+"/nonsense", ""); code != 404 || out["error"] == nil {
		t.Errorf("unknown address: %d %v", code, out)
	}

	// A phone that connects is told to ask for what is new.
	mine, _ := connect(t, url+"/live", "secret")
	other, _ := connect(t, url+"/live", "secret")
	defer mine.conn.CloseNow()
	defer other.conn.CloseNow()
	mine.waitPush(t)
	other.waitPush(t)
	last := rev(get("cards", 0)[2])

	// Every table tells both phones, and all of them share one count.
	subID, noteID, reviewID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	review := `{"id":"` + reviewID + `","card_id":"` + id1 + `","grade":"good","took_ms":5200,"at":"2026-12-22T14:05:00Z"}`
	for _, step := range []struct{ list, item string }{
		{"subs", `{"id":"` + subID + `","name":"Go"}`},
		{"subs", `{"id":"` + subID + `","name":"Golang"}`}, // a new name
		{"notes", `{"id":"` + noteID + `","text":"look up mutex"}`},
		{"reviews", review},
		{"cards", card(uuid.NewString(), "word")},
	} {
		post(step.list, step.item, 200)
		mine.waitPush(t)
		other.waitPush(t)
		items := get(step.list, last)
		if len(items) != 1 || rev(items[0]) != last+1 {
			t.Fatalf("%s after rev %d: %v", step.list, last, items)
		}
		last++
	}
	if s := get("subs", 0); len(s) != 1 || s[0]["name"] != "Golang" {
		t.Errorf("subs: %v", s)
	}
	if n := get("notes", 0); n[0]["text"] != "look up mutex" || n[0]["created_at"] == nil {
		t.Errorf("notes: %v", n)
	}
	if r := get("reviews", 0); r[0]["grade"] != "good" || r[0]["took_ms"] != 5200.0 || r[0]["card_id"] != id1 {
		t.Errorf("reviews: %v", r)
	}

	// Nothing new, nothing pushed. Wrong input is refused.
	post("reviews", review, 200)
	quiet(other, "the review was already there")
	post("notes", "", 200)
	quiet(other, "nothing was sent")
	post("reviews", strings.Replace(review, "good", "easy", 1), 400)
	post("subs", `{"id":"`+subID+`"}`, 400)
	post("notes", `{"id":"`+noteID+`"}`, 400)
	quiet(other, "the input was wrong")

	// One big card, like in a first sync.
	post("cards", `{"id":"`+uuid.NewString()+`","kind":"thought","body":{"text":"`+strings.Repeat("x", 3<<20)+`"}}`, 200)
	big := get("cards", last)

	// Thousands of cards in one request: more values than Postgres takes in one insert.
	var many []string
	for range 10000 {
		many = append(many, card(uuid.NewString(), "word"))
	}
	post("cards", strings.Join(many, ","), 200)
	all := get("cards", rev(big[0]))
	if len(all) != len(many) {
		t.Fatalf("%d of %d cards came back", len(all), len(many))
	}
	manyWriters(t, rev(all[0]), rest(url), rest(url))
}

// Starting again on a database that already has data must keep it, and go on counting.
func TestMixRestart(t *testing.T) {
	pg := labPG(t)
	db := newDB(t, pg, "i-mix")
	first := run(t, "i-mix", db, 18160)
	request(t, "secret", "POST", first+"/cards", cards(card(id1, "word")))
	again := run(t, "i-mix", db, 18161)
	request(t, "secret", "POST", again+"/cards", cards(card(id2, "say")))
	_, out := request(t, "secret", "GET", again+"/cards?since=0", "")
	list := cardsIn(t, out, id1, id2)
	if rev(list[0]) != 1 || rev(list[1]) != 2 {
		t.Errorf("revs: %v", list)
	}
}
