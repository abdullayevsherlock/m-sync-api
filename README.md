# m-sync-api

One small backend for all my phone apps. Each app works alone, with its data on the phone; this
keeps a copy and brings new things to it.

- Every app has its own part: `/api/<app>/…`, where `<app>` is always 3 letters.
- Simple first. Copy-paste between apps is fine; a clever shared layer is not.
- Go, Postgres, one Docker container.

```
main.go             starts the server, connects every app
api/                what every app's handlers use: the key check, reading a request, errors, the database
api/live/           tells the phones at once when something changed
apps/lrn/lrn.go     Learner, all its addresses
apps/lrn/handler/   reads the request, calls the service, answers
apps/lrn/service/   the rules and the database (GORM)
apps/lrn/model/     the tables
apps/lrn/dto/       requests and answers that are not just one model
```

The most important file is [service/sync.go](apps/lrn/service/sync.go): it saves what the phone sends and
gives back what is newer. [code-lab/](code-lab/README.md) has the nine code styles that were compared before
choosing this one.

## Run it

```bash
DATABASE_URL=postgres://… LRN_KEY=<any key> ADDR=:8140 go run .
curl -H 'Authorization: Bearer <the key>' localhost:8140/api/lrn/ping
```

It makes its own tables, in the schema `lrn`. In Docker, with `DATABASE_URL` and `LRN_KEY` in `.envrc`:

```bash
docker compose up -d --build
docker logs m-sync-api
```

## Test it

The tests need a Postgres they can throw away. Without `TEST_DATABASE_URL` most of them are skipped.

```bash
docker run --rm -d --name msync-test-pg -e POSTGRES_HOST_AUTH_METHOD=trust -p 127.0.0.1:55432:5432 postgres:16
TEST_DATABASE_URL=postgres://postgres@localhost:55432 go test ./...
docker stop msync-test-pg
```
