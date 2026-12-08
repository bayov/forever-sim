# Report: tank_mechanics, pass 53

- master 636fe9e6d (from a557c7f2e), 2026-12-08. Result: quiet.
- Client: wago latest 1.60.1.71309, unchanged. Blizzard posts last read at 01:09Z today (pass 52), not re-read.

## What changed on the watched paths

| Commit | Change | Tank effect | Verdict |
|---|---|---|---|
| fed0a3a8c | Bear Max survival request: Tauren -> Night Elf (user ruling 2026-12-08), Alliance set (waist 272105 -> 20059, legs 22740 +1508 -> 226799 +1505) | Race and gear only; no ability, talent or engine code | right |
| 299a5e389 / 636fe9e6d | DPS Report re-sim, docs/tank_druid.md and tank_fairness findings | none | - |

## Checks on the race switch

- Forever racials go through `applyForeverRaceEffects` only (sim/core/racials.go:17-19), so Quickness's 1% dodge is
  added once (racials_forever.go:64-74). Pass 30 verified Quickness 20582 +1% dodge and Elune's Light 1259799 +10% crit,
  15 s, 3 min against client 71037 (tier 1); 71309 leaves them unchanged.
- Elune's Light is a DPS cooldown; the bear APL autocasts other cooldowns and it fires in a scoring run: 1.5 casts a fight.
- Sheet, tankbench 500 iters, request vs the same request as Tauren: dodge 39.2% vs 37.6% (Quickness + Night Elf's
  higher base Agility), health 14528 vs 15317 (Endurance +5% and Tauren Stamina), armor 9192 vs 9170. As expected.
- No test reads druid_bear_max_survival.json, so the switch can't turn one red.

| Bear, Night Elf | Client | Sim | Verdict | Tier |
|---|---|---|---|---|
| Quickness 20582 | +1% dodge | +1 Dodge stat | right | 1 |
| Elune's Light 1259799 | +10% crit, 15 s, 3 min | same, autocast 1.5/fight | right | 1 |
| Tauren Endurance | gone with the race | 0 | right | 1 |

## Open findings

Unchanged on this master: 20261207-1, 20261206-1, 20261205-2, 20261202-1, 20261124-4, 20261124-3, 20261117-1,
20261108-1, 20261107-1 (no watched code touched them).

## New findings

None.
