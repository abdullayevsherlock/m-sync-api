# Status and what is next

- **2026-12-24: the backend for Learner is built, tested and running** on the monoblock,
  `http://10.42.0.1:8140/api/lrn`.
- **2026-12-25: Learner syncs with it**, from its version 0.4.0.
- **2026-12-25: Claude adds cards** from any session ("add this to Learner"): `skills/a2l/` in the owner's brief. It uses
  every address that is for Claude, so change it together with the contract.
- **Next is Learner's step 6**: feedback on a card, see [later](later.md).
- **No backups yet.** The phone has everything and can fill an empty database again, but cards Claude added
  that the phone has not seen yet would be lost.
- `LRN_KEY` is only in `.envrc` on the monoblock. To build Learner with it, the MacBook reads it over SSH at
  build time and never saves it in a repo.
