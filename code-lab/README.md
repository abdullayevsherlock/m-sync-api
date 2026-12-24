# Code lab

The same small backend written nine ways, to choose the architecture and code style before any real
code. Each one checks a key and has `ping`, "add cards" and "list cards" for Learner.
**Option I was chosen on 2026-12-24.** The real code in the repo's root starts from it.

**Open `index.html` to compare them.** "Copy my choice" gives one line to paste in the chat.

| | Option | Idea |
|---|---|---|
| A | [a-one-file](a-one-file/lrn.go) | everything about an app in one file |
| B | [b-app-folder](b-app-folder/apps/lrn) | a folder per app, the same file names in each |
| C | [c-layers](c-layers/apps/lrn) | handler → service → model, with Echo and GORM |
| D | [d-actions](d-actions/apps/lrn) | one file per action, each a plain function |
| E | [e-sql-first](e-sql-first/apps/lrn) | write SQL, sqlc writes the Go |
| F | [f-contract-first](f-contract-first/apps/lrn) | write `openapi.yaml`, the Go comes from it |
| G | [g-clean](g-clean/apps/lrn) | rules in the middle, HTTP and Postgres plugged in |
| H | [h-live](h-live/apps/lrn) | D plus `common/api` and `common/live`. An action works over both HTTP and WebSocket |
| **I** | [i-mix](i-mix/apps/lrn) | **chosen.** B's folder per app with C's folders inside (`handler`, `service`, `model`, `dto`), Echo and GORM, four models, and `api/live` |

- The endpoints are only an example; the real ones are in the contract with Learner.
- `LAB_PG=postgres://… go test ./...` starts all nine and runs the same checks on each,
  H both over HTTP and over its WebSocket. `mix_test.go` checks what only I has. Give it a
  Postgres you can throw away: it makes a new database for every option.
- After changing code or `page/`, run `node page/build.mjs`: it writes `index.html` again from the real files.
- **Why not the others:** I is B and C put together. A gets too long, D keeps an app's files in one folder,
  E and F need generated code, G has too many layers, and H was too general to read.
