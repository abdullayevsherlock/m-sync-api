# Contract: Learner (`lrn`)

What the Learner app and this backend send each other. **Agreed for now, 2026-12-24** (the owner asked
Claude to decide). The backend side is built and tested. It will grow: "How it grows" says how to do that
without breaking anything. "I" and "my" here are the owner. If the contract changes, change this file in
the same commit as the code.

## Addresses

All under `/api/lrn`. Every request carries the app's key: `Authorization: Bearer <key>`.

| Address | Who | What |
|---|---|---|
| `GET /ping` | the app | Is the monoblock there? `{"ok": true}`. The app waits one second at most, then goes on without it |
| `GET /live` | the app | Tells the app at once when something changed |
| `POST /sync` | the app | Everything, both ways |
| `GET /subs` | Claude | `{"cats": […], "subs": […]}`, to choose where a card goes |
| `GET /cards` | Claude | `{"cards": […]}`, also the dropped ones, so Claude does not make the same card twice |
| `POST /cards` | Claude | New cards, always into the inbox, so nothing gets into my cards before I keep it |
| `GET /notes` | Claude | `{"notes": […]}`, my rough notes, to turn into cards |
| `DELETE /notes/<id>` | Claude | The note has become cards |

The lists Claude gets are without deleted things. `POST` and `DELETE` for Claude answer `{"ok": true}`,
also the second time. Deleting a note that was never there is `404`.

## The lists

| List | Its own fields |
|---|---|
| `cats` | `name`, `emoji`, `colour` (0 to 5, one of the app's colours), `pos` |
| `subs` | `name`, `cat_ids` (the first one is its home; a second one is rare), `pos` |
| `cards` | `sub_id` (null = no place yet), `kind`, `state`, `body` |
| `notes` | `text` |
| `reviews` | `card_id`, `grade`, `took_ms`, `at` |

- All have `id`. All but `reviews` also have `created_at` (never changes), `updated_at` and `deleted_at`
  (null while it is there).
- `pos` is a number: the smaller one is shown first.
- `state`: `inbox` (waits for me), `active` (I review it), `dropped` (I did not want it).
- `grade`: `forgot`, `good`, or `seen` for a thought that was only read.
- When a card comes back, and which days were done, is **not** sent: the app works it out from the reviews.

### `body`: what is on a card

It is the app's own business. The backend keeps it as it is and never looks inside.

| `kind` | Must have | Can have |
|---|---|---|
| `word` | `title`, `answer` (the meaning) | `uzbek`, `sound` (`/ˈkændɪd/`), `part` (verb, noun…), `example` |
| `picture` | `title`, `ask`, `answer` | `demo` (`snackbar`, `skeleton`), `code`, `example`, `example_label` |
| `question` | `title`, `ask`, `answer` | `code`, `example`, `example_label` |
| `say` | `title`, `ask`, `answer` | `points` (a list: what a good answer says) |
| `thought` | `title` (the quote or idea) | `ask` |

Every kind can have `from`: where the card came from, or who said it. All are text, except `points`.
In `example`, `*stars*` make a word strong.

## Sync

The app sends the last `rev` it has (0 the first time) and what changed on the phone. Things are sent
whole, and an empty list can be left out.

```json
{
  "rev": 120,
  "cards":   [{"id": "…", "sub_id": "…", "kind": "word", "state": "active", "body": {"title": "candid", "answer": "…"},
               "created_at": "…", "updated_at": "…", "deleted_at": null}],
  "reviews": [{"id": "…", "card_id": "…", "grade": "good", "took_ms": 5200, "at": "…"}]
}
```

The answer has everything newer than that `rev`, and the new `rev` to remember:

```json
{"rev": 131, "cats": [], "subs": [], "cards": [], "notes": [], "reviews": []}
```

A first sync is one answer, no pages: 10,000 cards were 4.8 MB, 50,000 reviews 8.4 MB, both well under
a second.

### Rules for both sides

- **The sender makes the id** (a UUID), so a card made offline has its final id at once.
- **Sending the same thing twice changes nothing.** The Wi-Fi can drop in the middle, and the app just
  sends again.
- **The newest `updated_at` wins.** If they are equal, the backend's copy wins. Reviews are only added.
- **Every change gets a later `updated_at` than the thing had before**: the time now, or the old
  `updated_at` plus a millisecond if the clock is behind. Without this, a phone with a slow clock loses
  my changes.
- **Deleting is a change too**: set `deleted_at` and `updated_at`. Nothing is really removed.
- Times are UTC with milliseconds: `2026-12-22T14:05:00.123Z`.

### Rules for the backend

- **`rev` is one number for all the lists.** A request that really changes something raises it, and
  changes are saved one at a time. The answer and its `rev` are read in that same moment. Otherwise a
  phone can miss things for good.
- **A sync that changes nothing raises nothing and tells nobody.** Otherwise a phone and `live` would
  wake each other forever.
- **It is not strict.** It checks ids and times. It does not check that `kind`, `state` or `grade` is one it
  knows, or that a `sub_id` or `card_id` exists. One "bad" card must not stop every sync after it.
- **Every version of a card is kept**, from the first one, in the table `lrn_card_history`. Nothing sends it
  to the app yet. Changes made between two syncs arrive as one version.
- If the phone's `rev` is bigger than its own, it answers `409`: the database is new or was restored.

### Rules for the app

- It remembers what is not sent yet. A thing counts as sent only after the answer came, and only if I
  did not change it again meanwhile.
- One sync at a time. While connected, it syncs a few seconds after a change, and when it opens.
- On `409`: set `rev` to 0, mark everything as not sent, sync again. So the phone fills an empty
  database by itself. (After restoring a backup, sync the phone before Claude adds cards.)
- **The categories it starts with have fixed ids and one fixed old `updated_at`** in its code. So
  installing again makes no doubles, and does not undo my changes to them.

## Live

It is about being real time. WebSocket is only today's way to do it, so nothing else depends on it.

- The app connects when it opens and stays connected while it is open. If the connection drops, it tries
  again, waiting a little longer each time. It sends nothing there.
- It gets `{"event": "changed"}` right after connecting, and again after every change. Each time it does
  one sync, so a phone that was away has lost nothing. If one is already running, it does one more after.
- When the app is closed there is no connection: it syncs the next time I open it.

## Claude adds cards

```json
{"cards": [{"id": "…", "sub_id": "…", "kind": "word", "body": {"title": "candid", "answer": "…", "uzbek": "…"}}]}
```

The backend sets `state` to `inbox`, and the times. A card whose id is already there stays as it is.

## Errors

`{"error": "a short sentence"}`. If a request fails, nothing from it is saved, and the phone still has it all.

| Code | What the app does |
|---|---|
| `400` bad data | shows it: sending again won't help, it is a bug |
| `401` wrong key | shows it |
| `409` the phone's `rev` is too big | sends everything again (above) |
| `500`, or no answer | tries again later |

## How it grows

- **Only add.** A field, list, `kind` or event never changes its meaning and is never renamed. If that is
  ever needed, it gets a new address: `/api/lrn/v2/…`.
- **What the app does not know, it ignores, but keeps.** It saves `body` whole and changes only the fields
  I changed. A card of an unknown `kind`, or with a field missing, is shown simply and never crashes.
- **A new field inside `body` or a new `kind` needs no change in the backend.** For a new list, or a new
  field outside `body`, the backend is updated first, then the app.
- **When an app update learns a new list or field, it sets `rev` to 0 once**, to get what it ignored before.

## Not in the first version

Each of these can be added later without breaking what is above.

- **Suggestions** ("too much on one card, split it"): a new list. The app has no place for them yet.
- **Claude changing a card I already have.**
- **Bringing back an old version of a card.** The history is there. It must be saved as a new change, with a
  later `updated_at`, or the phone's copy wins.
- **Taking back an answer.** Reviews can get a `deleted_at` when the app has an undo.
- **Pictures, sounds and HTML as files**: they get their own address and never go inside `body`.
- **More kinds of live events**, and syncing while the app is closed.

The key is never in Learner's repo, because it is public: it is given when the app is built.
