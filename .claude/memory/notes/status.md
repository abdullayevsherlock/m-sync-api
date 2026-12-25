# Status and what is next

- **2026-12-24: the backend for Learner is built, tested and running** on the monoblock,
  `http://10.42.0.1:8140/api/lrn`.
- **Next is in the Learner repo, its step 3**: the app starts to sync with this backend. Until then nothing
  real uses it.
- **No backups yet.** The phone has everything and can fill an empty database again, but cards Claude added
  that the phone has not seen yet would be lost.
- `LRN_KEY` is only in `.envrc` on the monoblock. To build Learner with it, the MacBook reads it over SSH at
  build time and never saves it in a repo.
