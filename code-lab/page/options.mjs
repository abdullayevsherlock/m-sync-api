// What the page says about each option; `you` is the owner's feedback, 2026-12-24. The code and the numbers are read from the folders.
export const options = [
  {
    dir: 'a-one-file', you: 'No', name: 'One file per app', open: 'lrn.go', libs: 'net/http, pgx',
    idea: 'Everything about Learner is in lrn.go: types, handlers and SQL. A handler talks to the database directly.',
    good: 'The least code. You read it from top to bottom and never jump.',
    bad: 'The file gets long once sync has seven lists. Saving a card would be written twice, in sync and in cards.',
    ws: ['Hard', 'The work is inside HTTP handlers, so it has to be pulled out first.'],
  },
  {
    dir: 'b-app-folder', you: 'Good, but not the name “web”, and no SQL', name: 'One folder per app', open: 'apps/lrn/handlers.go', libs: 'net/http, pgx',
    idea: 'Every app is a folder with the same four Go files: routes, handlers, store, types. Handlers know HTTP, the store knows SQL.',
    good: 'You always know which file to open, in every app. All SQL is in one place, so sync and cards can share it.',
    bad: 'One action is spread over two or three files. Handlers repeat a few lines, such as reading JSON.',
    ws: ['Easy', 'A WebSocket handler calls the same store and the same card check.'],
  },
  {
    dir: 'c-layers', you: 'Decent, you like its folders', name: 'Layers', open: 'apps/lrn/service/card.go', libs: 'Echo, GORM',
    idea: 'A request goes handler → service → model. Each layer has its own folder, and requests and tables have separate types.',
    good: 'The shape many company Go services have, so it feels familiar. GORM makes the table and writes the simple SQL.',
    bad: 'Much of the code copies one type into another. GORM hides the SQL, which matters more as sync gets harder.',
    ws: ['Easy', 'The service knows nothing about HTTP.'],
  },
  {
    dir: 'd-actions', you: 'Liked it', name: 'One file per action', open: 'apps/lrn/add_cards.go', libs: 'net/http, pgx',
    idea: 'An action is a plain function: input in, output or error out. The small api package turns it into an HTTP handler.',
    good: 'One file tells the whole story of one action. Errors are simply returned, so no writeError on every second line.',
    bad: 'You must understand api.go first: it is a clever shared layer. SQL that two actions need has no clear home.',
    ws: ['Easiest', 'The same functions run unchanged behind a WebSocket.'],
  },
  {
    dir: 'e-sql-first', you: 'No', name: 'SQL first', open: 'apps/lrn/queries.sql', libs: 'net/http, pgx, sqlc',
    idea: 'You write queries.sql, and sqlc writes the Go types and functions for it. The rest is like B, without the store.',
    good: 'A wrong column name is caught before the program runs. No structs or scanning by hand.',
    bad: 'You run a generator after every SQL change. Queries with optional parts are awkward.',
    ws: ['Medium', 'The SQL is ready to reuse. The card check sits in the handler and has to move.'],
  },
  {
    dir: 'f-contract-first', you: 'No, generated code', name: 'Contract first', open: 'apps/lrn/openapi.yaml', libs: 'net/http, pgx, sqlc, oapi-codegen',
    idea: 'openapi.yaml comes first. The routes and types are made from it, and the SQL code comes from sqlc.',
    good: 'If the backend does not do what the contract says, it does not compile. The phone app can get its Dart code from the same file.',
    bad: 'Two generators, a long YAML file, and more generated code than your own.',
    ws: ['Poor fit', 'OpenAPI describes HTTP only, so the main reason to choose this is gone.'],
  },
  {
    dir: 'g-clean', you: 'Not bad, not much', name: 'Clean architecture', open: 'apps/lrn/usecase/cards.go', libs: 'net/http, pgx',
    idea: 'The rules sit in the middle and know nothing about HTTP or Postgres. Both are plugged in from outside.',
    good: 'The rules are tested with no database. Any outer part can be replaced.',
    bad: 'A lot of moving data between types, and an interface with only one real user. Made for big teams.',
    ws: ['Easy', 'One more adapter next to httpapi.'],
  },
  {
    dir: 'h-live', you: 'Too general, hard to read', name: 'Actions + WebSocket', open: 'apps/lrn/add_cards.go', libs: 'net/http, pgx, coder/websocket',
    idea: 'D’s one file per action, plus a common folder with what every app needs. You write an action once, and it works over both HTTP and WebSocket.',
    good: 'An app folder has only its own actions. A new app gets its key, ping, WebSocket and pushes from one line, api.New.',
    bad: 'common/ is shared by every app, so a change there touches them all. It must stay small: api and live, nothing else yet.',
    ws: ['Built in', 'It runs here for real. Open common/live/live.go.'],
  },
  {
    dir: 'i-mix', you: 'Yes, this one', name: 'B and C together', open: 'apps/lrn/lrn.go', libs: 'Echo, GORM, validator, coder/websocket',
    idea: 'B’s folder per app, with C’s four folders inside: handler, service, model, dto. Every folder has one file per model, and lrn.go lists all the addresses. It is shown with four models, not one.',
    good: 'Nothing new to learn: plain Echo handlers and GORM. To work on cards you open card.go, in every folder. A fifth model looks just like the first.',
    bad: 'A new model means four small files, and they look alike. GORM adds new columns by itself, but renaming or removing one is still done by hand.',
    ws: ['Built in', 'One small file, api/live/live.go. It only tells the phone that something changed.'],
  },
]
export const pick = 'i-mix'
