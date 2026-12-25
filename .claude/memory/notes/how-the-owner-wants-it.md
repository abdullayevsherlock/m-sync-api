# How the owner wants it, and why

Decided by the owner. The short rules are in `CLAUDE.md`; this is what is behind them.

- **The app works alone, with its data on the phone.** The backend is for sync, not for running the app.
  On the monoblock's Wi-Fi, what was done on the phone goes up, and new things and suggestions come down.
- **It has to be easy to read and write, not fast.** Another developer must understand it at once. So GORM and
  no SQL, no `repo` folder (GORM already does that job), no generated code.
- **Copy-paste between two apps is better than one clever shared layer.**
- **No folder called `common`, `web` or `utils`.** 4 to 6 models in an app is normal.
- **Real time, with WebSocket for now**, because the owner knows it. It may change, so the folder is `live`, not
  `ws`, and `live` only says "something changed". Everything else is a normal HTTP request.
- **Addresses are `/api/<app>/…`**, `<app>` always exactly 3 letters. No version, unless one is ever needed: then
  after the app, `/api/lrn/v2/…`.
- **A key for each app**, because anyone on the network can reach the port.
- **A new app starts with its contract.** Claude writes the draft, it counts only after the owner agrees, and
  the backend is built from it. One note per app here: `<app>-contract.md`.

## The style was chosen from nine

Tried in `code-lab/` and chosen on 2026-12-24; the code is still in git: `git show f3cdefc:code-lab/README.md`.
The choice joins two of them: a folder per app, and layers (`handler`, `service`, `model`, `dto`) with Echo and GORM.

Do not suggest these again, they were tried and refused:

- everything about an app in one file, or all files in one folder;
- generated code (`sqlc`, or Go from `openapi.yaml`, which also can't describe a WebSocket);
- clean architecture: many layers, much copying between types;
- one action that works over both HTTP and WebSocket: too general, hard to read.
