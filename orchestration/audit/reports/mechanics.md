# mechanics: pass 118, master 1a6cd9c6e (2026-12-02)

## Moved since 3523065f4
27 sim commits, mostly the 2026-12-01 wowsims/forever sweep (user rulings of 2026-12-01) and class work.
Shared ones triaged:

| Commit | Change | Verdict |
|---|---|---|
| b35c343b5 | Suppress Caster Procs (A3 0x10000) and ability (A0 0x10) read from client rows, Forever only | OK: bits right; 71139 SpellMisc spot check (1298499, 29638, 1130, 16362, 20424) matches the lists |
| 4ded70d27 | NoProcs spell reaches no caster OnSpellHitDealt / OnPeriodicDamageDealt listener | OK; target listeners still fire. Commit says no report hash moved after b35c343b5 widened the flag |
| 01cf2cc92 | Auto Shot no longer counts gear haste twice; Iron Counterweight melee only | OK (tier 1 aura 319 only); swap path missed: mechanics-20261202-1 |
| 179fa0c93 | Casts no longer count gear spell haste twice; bonus melee haste reaches swings | OK; no dynamic Haste stat users left (git grep) |
| 98574786e | Elixirs of one stat: stronger only | User ruling, settled |
| be5ece4a3 | Blood Fury x1.1 on school spell damage | Log-backed (EV-0238); verdict row updated |
| c52117249 | Windfury Weapon attacks don't roll Windfury Totem | Log-backed (0 of 1,174 since Nov 17); overrides the Nov 10 wording; verdict updated |
| e59cadba3 | Seal of Command rolls WF Totem; JoC rolls weapon procs once | Log-backed (EV-0008, EV-0155) |
| e90ebb4b8, 0df86fdb9, 77f695752, c3500b402, 8d1ed0568 | Item proc rates / no-roll rules | Log-backed, item-specific |
| 8d1932fb5 + 780bf73c3 | Balance rework of push 114344 | Resolves mechanics-20261125-1 |

Class-only commits (hunter pet, mage, rogue, warlock, shaman Revelation) left to their workers.

## Blizzard and daily update
- New: "WoW: Forever Hotfixes - December 1, 2026" (t/2403040 post 17, 2026-12-01 21:58Z, edited 22:27Z). Sim-relevant:
  15 health per Stamina, +25% healing potions / food / bandages / drink, Fingers of Frost once per Blizzard wave,
  +20% outdoor and +10% 50+ dungeon enemy damage, Blizzard Clearcasting at lower ranks, succubus crit.
- PR #142 (forever-update/2026-12-02) applies Stamina, potions/food/drink and Fingers of Frost; it is open, not on
  master, so master still has 10 health per Stamina (moves Undead presets slightly through Touch of the Grave, e.g.
  Combat rogue +2.3 DPS per the PR). Not filed: tracked by the open PR. Check it landed next pass.
- TASKS.md 1a6cd9c6e holds the leveling +20% and the mage/warlock ambiguities.
- Dev notes thread 2360696 unchanged (8 posts, last 2026-11-04). Blue tracker: no other Forever post after Dec 1.
- No new client build (gate: 71139).

## Findings
- New: mechanics-20261202-1 (low): item swap hastes ranged by Iron Counterweight.
- Resolved: mechanics-20261125-1 (Balance Nov 25 changes) by 8d1932fb5.
