# m-sync-api

One backend for all of the owner's own phone apps. The first app is Learner (`../learner`).
No code yet as of 2026-12-23: it starts on the monoblock.

**Read first**, in the owner's private brief next to this repo (same place on both machines):

| You need | Read |
|---|---|
| What this backend is, the owner's rules for it, and what is only suggested | `../_abdullayevsh_claude/3y-project-ideas/m-sync-api.md` |
| What Learner and this backend send each other. **A draft: agree on it with the owner before building** | `../_abdullayevsh_claude/3y-project-ideas/m-sync-api/lrn.md` |
| The machine it runs on, and the ports in use | `../_abdullayevsh_claude/devices/mb-i3/README.md` |
| The shared Postgres, `direnv`, `gc2` | `../_abdullayevsh_claude/me/tools.md` |

If a contract changes while building, change its file too, so the app and the backend stay the same.

- **Simple, clean, easy for a developer.** Copy-paste between apps is fine.
- **It runs only on the monoblock** (`mb-i3`, Linux), in Docker, with the shared Postgres there. On the
  MacBook only edit code: no Docker or database. Not sure which one you are on? `uname`.
- Phones reach it at `10.42.0.1`, the monoblock's Wi-Fi hotspot. It must listen on that address, not
  only on `127.0.0.1`.
- This repo is **public**: no keys, no real cards, no personal details. Values live in `.envrc`,
  which is not committed.
- "push" means commit and push `main`. No `alw…` branches, no `p2r` steps.
