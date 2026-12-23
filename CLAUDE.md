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
- This repo is **public**: no keys, no real cards, no personal details. Values live in `.envrc`,
  which is not committed.
- "push" means commit and push `main`. No `alw…` branches, no `p2r` steps.
