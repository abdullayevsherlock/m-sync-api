package lrn

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	stdsync "sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/abdullayevsherlock/m-sync-api/api"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/dto"
	"github.com/abdullayevsherlock/m-sync-api/apps/lrn/model"
)

// phone is a pretend phone that follows the contract's "Rules for the app".
type phone struct {
	url    string
	clock  time.Duration // how wrong its clock is
	rev    int64
	cards  map[uuid.UUID]model.Card
	unsent map[uuid.UUID]bool
}

// change saves a card on the phone only. Its updated_at is always later than before.
func (p *phone) change(c model.Card) model.Card {
	now := api.Time{Time: api.Now().Add(p.clock)}
	if old := p.cards[c.ID]; !now.After(old.UpdatedAt.Time) {
		now.Time = old.UpdatedAt.Add(time.Millisecond)
	}
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	p.cards[c.ID], p.unsent[c.ID] = c, true
	return c
}

// sync sends what is unsent and takes what is new. If the answer gets lost on the way, the phone
// knows nothing and will send the same again.
func (p *phone) sync(answerLost bool) error {
	in := dto.Sync{Rev: p.rev}
	for id := range p.unsent {
		in.Cards = append(in.Cards, p.cards[id])
	}
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, _ := http.NewRequest("POST", p.url+"/sync", strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusConflict {
		p.rev = 0
		for id := range p.cards {
			p.unsent[id] = true
		}
		return p.sync(false)
	}
	var out dto.Sync
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || res.StatusCode != http.StatusOK {
		return fmt.Errorf("sync: %d %v", res.StatusCode, err)
	}
	if answerLost {
		return nil
	}

	clear(p.unsent)
	for _, c := range out.Cards {
		if mine, ok := p.cards[c.ID]; !ok || !mine.UpdatedAt.After(c.UpdatedAt.Time) {
			p.cards[c.ID] = c
		}
	}
	p.rev = out.Rev
	return nil
}

// Phones that are often offline, with wrong clocks and lost answers, change the same cards while
// Claude adds new ones. In the end all have the same cards, and the last change of each one won.
func TestPhonesEndUpTheSame(t *testing.T) {
	t.Parallel()
	url := start(t, newDB(t))
	phones := []*phone{
		{url: url},
		{url: url, clock: -5 * time.Minute},
		{url: url, clock: 3 * time.Second},
	}

	var mu stdsync.Mutex
	newest := map[uuid.UUID]time.Time{} // the last change of every card, on any phone
	added := map[uuid.UUID]bool{}       // by Claude

	var wg stdsync.WaitGroup
	for _, p := range phones {
		p.cards, p.unsent = map[uuid.UUID]model.Card{}, map[uuid.UUID]bool{}
		wg.Go(func() {
			for range 400 {
				var c model.Card
				for _, c = range p.cards {
					break // any card
				}
				switch n := rand.IntN(10); {
				case n < 4:
					if err := p.sync(rand.IntN(4) == 0); err != nil {
						t.Error(err)
						return
					}
					continue
				case n < 6 || c.ID == uuid.Nil:
					c = model.Card{ID: uuid.New(), Kind: "word", State: "active"}
				case n == 6:
					now := api.Now()
					c.DeletedAt = &now
				default:
					c.State = "active"
				}
				c.Body = json.RawMessage(fmt.Sprintf(`{"title":"%d"}`, rand.Int()))
				c = p.change(c)
				mu.Lock()
				if c.UpdatedAt.After(newest[c.ID]) {
					newest[c.ID] = c.UpdatedAt.Time
				}
				mu.Unlock()
			}
		})
	}
	wg.Go(func() {
		for i := range 100 {
			id := uuid.New()
			body := fmt.Sprintf(`{"cards":[{"id":%q,"kind":"word","body":{"title":"from Claude"}}]}`, id)
			if code, out := send(t, "POST", url+"/cards", "Bearer secret", body); code != 200 {
				t.Errorf("add: %d %s", code, out)
			}
			added[id] = true
			// and changes one now and then, that a phone may have changed or deleted meanwhile
			if i%3 == 0 {
				if code, out := send(t, "PUT", url+"/cards/"+id.String(), "Bearer secret", `{"kind":"word","body":{"title":"better"}}`); code != 200 && code != 404 {
					t.Errorf("change: %d %s", code, out)
				}
			}
		}
	})
	wg.Wait()

	// Everyone comes home: once to send, once more to hear what the others sent.
	for range 2 {
		for _, p := range phones {
			if err := p.sync(false); err != nil {
				t.Fatal(err)
			}
		}
	}

	first := phones[0]
	for i, p := range phones {
		if len(p.cards) != len(first.cards) || p.rev != first.rev {
			t.Errorf("phone %d has %d cards at rev %d, phone 0 has %d at %d", i, len(p.cards), p.rev, len(first.cards), first.rev)
		}
		for id, c := range p.cards {
			a, _ := json.Marshal(first.cards[id])
			b, _ := json.Marshal(c)
			if string(a) != string(b) {
				t.Fatalf("phone %d has another card:\n%s\n%s", i, a, b)
			}
		}
	}
	for id, at := range newest {
		if got := first.cards[id].UpdatedAt; !got.Equal(at) {
			t.Errorf("card %s: the change of %v is lost, it has %v", id, at, got)
		}
	}
	for id := range added {
		if _, ok := first.cards[id]; !ok {
			t.Errorf("Claude's card %s never came", id)
		}
	}
	t.Logf("%d cards, rev %d", len(first.cards), first.rev)
}

// The database is gone and a new, empty one is in its place. The phone fills it by itself.
func TestPhoneFillsAnEmptyDatabase(t *testing.T) {
	t.Parallel()
	p := &phone{url: start(t, newDB(t)), cards: map[uuid.UUID]model.Card{}, unsent: map[uuid.UUID]bool{}}
	for range 3 {
		p.change(model.Card{ID: uuid.New(), Kind: "word", State: "active", Body: json.RawMessage(`{}`)})
		if err := p.sync(false); err != nil {
			t.Fatal(err)
		}
	}
	p.url = start(t, newDB(t))
	if err := p.sync(false); err != nil {
		t.Fatal(err)
	}
	list(t, sync(t, p.url, object{"rev": 0}), "cards", 3)
	if p.rev != 1 {
		t.Errorf("rev %d", p.rev)
	}
}
