# Ideas for later, nothing decided

**More apps** (the owner, 2026-12-25, only an idea):

- **Focus Timer**: its timers and history could be saved here. But its README promises "no internet permission",
  and syncing would break that promise.
- **Major System**: its code was not on the monoblock on 2026-12-25, probably it is on the MacBook.

**Learner: feedback on a card** (the owner, 2026-12-25). A few words on a card about what to change, to go through
later. Claude's suggestion: a new list `feedback` (`card_id`, `text`, done or not). It also needs "Claude changing
a card I already have", which the [contract](lrn-contract.md) leaves for later.

**Learner: should a dropped card really go away?** Now it stays, with the state `dropped`, so Claude does not make
the same card twice. Claude's suggestion: keep it so.

**For the app side**, when it starts to sync:

- Android blocks plain `http` by default, so each app needs an exception for `10.42.0.1`.
- The owner would like it to sync by itself when the Wi-Fi connects. Android decides when an app may work in the
  background, so that can be late. Syncing when the app opens is the one to rely on.
