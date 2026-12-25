# m-sync-api

One backend for all of the owner's own phone apps. The first app is Learner (`../learner`).
Everything in Learner's contract is built and tested. It runs in Docker as `m-sync-api`,
port `8140`; after a change: `docker compose up -d --build`.

**Read when you need it.** The first two are in this repo, the others in the owner's private brief next to
it (same place on both machines):

| You need | Read |
|---|---|
| What the owner wants from this backend, and why the code looks like this | `.claude/memory/notes/how-the-owner-wants-it.md` |
| What Learner and this backend send each other: the contract to build from | `.claude/memory/notes/lrn-contract.md` |
| The machine it runs on, and the ports in use | `../_abdullayevsh_claude/devices/mb-i3/README.md` |
| The shared Postgres, `direnv`, `gc2` | `../_abdullayevsh_claude/me/tools.md` |

If a contract changes while building, change its file too, so the app and the backend stay the same.

- **Simple, clean, easy for a developer.** Copy-paste between apps is fine; nothing too general.
- **Echo and GORM, no SQL, no generated code.** An app is `apps/<app>/{handler,service,model,dto}`, one
  file per model in each. All its addresses are in `apps/<app>/<app>.go`, not in `handler/`. **A new app
  follows `apps/lrn`.** Why this style: `how-the-owner-wants-it.md` above.
- **It runs only on the monoblock** (`mb-i3`, Linux), in Docker, with the shared Postgres there. On the
  MacBook only edit code: no Docker or database. Not sure which one you are on? `uname`.
- Phones reach it at `10.42.0.1`, the monoblock's Wi-Fi hotspot. It must listen on that address, not
  only on `127.0.0.1`.
- This repo is **public**: no keys, no real cards, no personal details. Values live in `.envrc`,
  which is not committed.
- "push" means commit and push `main`. No `alw…` branches, no `p2r` steps.

## Memory

Memory and notes for this project are kept in `.claude/memory/`, one file per note in `notes/`, not in
Claude's local memory folder. They are public like the rest of the repo; "push" sends them with the code.

@.claude/memory/MEMORY.md
