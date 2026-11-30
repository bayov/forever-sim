# tank_mechanics pass 38 (2026-11-30, master 6903d1056)

Why due: periodic outside-source check (78 h since pass 37). No watched files changed since pass 37
(7f1465372): the one commit, 6903d1056, touches only `orchestration/audit/state/client_update.json`.

## Get current

| Source | Result |
|---|---|
| Client build (`wago.py latest --probe 300`) | 1.60.1.71139, unchanged since pass 37; no verdict reopens |
| `orchestration/update_ledger.md`, TASKS.md since 7f1465372 | no changes; no merged forever-update PRs |
| Blizzard forums (2360696 dev notes, 2403040 hotfixes, 2404092 class tuning) | blocked: every `.json?print=true` fetch returned "performed this action too many times" (3 tries, 45 s apart); news.blizzard.com renders client side. `dev_notes_seen` left at hotfixes post 16 (2026-11-25T23:25) |
| client_update pass 18 (2026-11-26) | Nov 25 hotfixes are Balance, pet and hawk crit, server side: no tank mechanic |

## Result

Quiet: no new findings, no code to re-read. Open findings unchanged: 20261124-4 (Stoneform autocast),
20261124-3 (racial tests), 20261117-1 (Unbridled Wrath and Sunder, user ruling), 20261108-1, 20261107-1.

Open item for pass 39: read the three Blizzard threads for blue posts created or edited after
2026-11-25T23:25 before anything else.
