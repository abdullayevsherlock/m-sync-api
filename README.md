# m-sync-api

One small backend for all my phone apps. Each app works alone, with its data on the phone; this
keeps a copy and brings new things to it.

- Every app has its own part: `/api/<app>/…`, where `<app>` is always 3 letters.
- Simple first. Copy-paste between apps is fine; a clever shared layer is not.
- Go, Postgres, one Docker container.

```
main.go         starts the server, connects every app
api/            what every app's handlers use: the key check, reading a request, errors
api/live/       tells the phones at once when something changed
apps/lrn/       Learner. lrn.go lists all its addresses
```

Learner has `ping` and `live` so far. Its tables and the sync come next, in `handler/`, `service/`,
`model/` and `dto/`, like in [code-lab/i-mix](code-lab/i-mix/apps/lrn). [code-lab/](code-lab/README.md)
has the nine styles that were compared before choosing this one.

## Run it

```bash
LRN_KEY=<any key> ADDR=:8140 go run .
curl -H 'Authorization: Bearer <the key>' localhost:8140/api/lrn/ping
go test ./...
```
