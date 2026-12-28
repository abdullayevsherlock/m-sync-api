# Ideas for later

**More apps** (the owner, 2026-12-25, only an idea):

- **Focus Timer**: its timers and history could be saved here. But its README promises "no internet permission",
  and syncing would break that promise.
- **Major System**: its code was not on the monoblock on 2026-12-25, probably it is on the MacBook.

**Learner: a dropped card stays**, with the state `dropped`, so Claude does not make the same card twice. Decided by the
owner, 2026-12-25.

**For the app side:**

- Android's block on plain `http` does not touch Flutter's own network code: Learner needs no exception for it.
- The owner would like it to sync by itself when the Wi-Fi connects. Android decides when an app may work in the
  background, so that can be late. Syncing when the app opens is the one to rely on.
