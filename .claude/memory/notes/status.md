# Status and what is next

- **2026-12-24: the backend for Learner is built, tested and running** on the monoblock,
  `http://10.42.0.1:8140/api/lrn`.
- **2026-12-25: Learner syncs with it**, from its version 0.4.0.
- **Next is Learner's step 4**: "add this to Learner", so Claude makes cards with `POST /cards`. After it, feedback on a card.
- **No backups yet.** The phone has everything and can fill an empty database again, but cards Claude added
  that the phone has not seen yet would be lost.
- `LRN_KEY` is only in `.envrc` on the monoblock. To build Learner with it, the MacBook reads it over SSH at
  build time and never saves it in a repo.
