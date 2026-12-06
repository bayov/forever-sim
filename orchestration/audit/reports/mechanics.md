# Mechanics pass 128 (2026-12-06, master ba4bd132d, client 1.60.1.71309)

Why due: gate, 22 watched files changed since bded7595d. Quiet: no new finding; one resolved.

## Get current

| Source | Newest | New? |
|---|---|---|
| Client (gate) | 1.60.1.71309 | no |
| Dev notes t/2360696 | 10 posts, last 2026-11-04 19:35Z, post 1 edited 2026-11-03 03:20Z | no |
| Hotfixes t/2403040 | post 19, 2026-12-05 02:13Z (December 4) | no; Dec 7 notes not posted |
| Blue post t/2438971 | staff post #1 (edited 2026-12-04 21:11Z) only; thread active to 2026-12-06 18:36Z (players) | no |
| Blue tracker | Kaivax 2026-12-05 02:13Z; later posts are Midnight | no |
| Daily update / ledger | 586f25227, 427c661b3, af582dd92: Dec 7 tuning is hotfix rows on 71309 (pushes 114597, 114623, 114696); no forever-update merge | read; see below |

## Commits triaged (`bded7595d..ba4bd132d`, sim Go and mksettings)

| Commit | Change | Verdict |
|---|---|---|
| 61e81e82d | sim/core: Trueshot Aura 18/32/45/68/90 -> 15/30/45/65/90, Hunter's Mark 16/37/62/90 -> 15/35/60/90 (push 114597 rows); hunter Arcane Shot, Strider Kick, hawk | Shared rows take the push's exact values instead of pass 124's rounding. Level 60 ranks (90 / 90) unchanged, so no preset moves. Checked against the rows by the dec7-verify session (mechanics-20261206-1 evidence); my own wago.tools search for push 114597 SpellEffect returned 0 rows, so I couldn't re-read them independently. Verdicts row added. |
| f6f5b6e26 | forever_dungeon_sets.go: foreverOnCast skips a label already registered | Fixes a double roll when two bonuses (or a forced and a worn one) share a label; no formula change. |
| d1c2861b9 | Shaman: item chance-on-hit strikes (SpellFlagSuppressEquipProcs) give no Maelstrom Weapon stack | Class change settled on the user's Brain Hacker logs (0 double stacks in 289); not a shared mechanic. |
| 8240672ce, c2e84a42a | Rogue Dec 7 values from push 114623; Dual Wield Specialization 50/100% | Resolves mechanics-20261206-1. |
| 158e24386, 8db33fb83, c32b85984 | Paladin, priest, shaman Dec 7 values from the hotfix rows | Class rows; covered by findings 20261206-2..4 (open, rulings or logs). |

## Findings

- Resolved: mechanics-20261206-1 (c2e84a42a; ledger ROG-HF-20).
- Open, unchanged: 20261206-2/3/4 (need a post-Dec-7 log or a ruling), 20261205-4, 20261205-2, 20261204-1 and older.

## Left open

- Independent re-read of push 114597's SpellEffect rows: the tool's `--search "114597 spelleffect"` returns 0 rows
  (the push search 114623 saved only 25 of 1521 rows). Next pass: look up how the dec7-verify session got the rows,
  or use `fetch 1.60.1.71309 --set mechanics` then `rows`.
