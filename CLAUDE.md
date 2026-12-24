# m-sync-api

One backend for all of the owner's own phone apps. The first app is Learner (`../learner`).
The code style is chosen (2026-12-24): follow [code-lab/i-mix](code-lab/i-mix/apps/lrn), the real code starts
from it. So far there is only the key check, `ping` and `live`. **Next: the tables and the sync, from the
contract** (`lrn.md` below), agreed for now on 2026-12-24. The lab's endpoints are only examples.

**Read first**, in the owner's private brief next to this repo (same place on both machines):

| You need | Read |
|---|---|
| What this backend is, the owner's rules for it, and what is only suggested | `../_abdullayevsh_claude/3y-project-ideas/m-sync-api.md` |
| What Learner and this backend send each other: the contract to build from | `../_abdullayevsh_claude/3y-project-ideas/m-sync-api/lrn.md` |
| The machine it runs on, and the ports in use | `../_abdullayevsh_claude/devices/mb-i3/README.md` |
| The shared Postgres, `direnv`, `gc2` | `../_abdullayevsh_claude/me/tools.md` |

If a contract changes while building, change its file too, so the app and the backend stay the same.

- **Simple, clean, easy for a developer.** Copy-paste between apps is fine; nothing too general.
- **Echo and GORM, no SQL, no generated code.** An app is `apps/<app>/{handler,service,model,dto}`, one
  file per model in each. All its addresses are in `apps/<app>/<app>.go`, not in `handler/`.
- **It runs only on the monoblock** (`mb-i3`, Linux), in Docker, with the shared Postgres there. On the
  MacBook only edit code: no Docker or database. Not sure which one you are on? `uname`.
- Phones reach it at `10.42.0.1`, the monoblock's Wi-Fi hotspot. It must listen on that address, not
  only on `127.0.0.1`.
- This repo is **public**: no keys, no real cards, no personal details. Values live in `.envrc`,
  which is not committed.
- "push" means commit and push `main`. No `alw…` branches, no `p2r` steps.
