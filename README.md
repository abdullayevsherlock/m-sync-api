# m-sync-api

One small backend for all my phone apps. Each app works alone, with its data on the phone; this
keeps a copy and brings new things to it.

- Every app has its own part: `/api/<app>/…`, where `<app>` is always 3 letters.
- Simple first. Copy-paste between apps is fine; a clever shared layer is not.
- Go, Postgres, one Docker container.

No code yet (2026-12-23).
