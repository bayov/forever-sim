# Report: tank_mechanics, pass 52

- master a557c7f2e (from 27934e88d), 2026-12-08. Result: quiet.
- Client: wago latest 1.60.1.71309, unchanged. Blizzard: hotfixes thread t/2403040 still 17 posts, last 2026-12-05;
  Dec 4 class tuning post 1 last edited 2026-12-04T21:11:10Z, unchanged. update_ledger.md untouched.

## What changed on the watched paths

| Commit | Change | Tank effect | Verdict |
|---|---|---|---|
| 6b12ca689 | Forever: no 1% spell miss floor (sim/core/spell_result.go:309-315) | Only binds at 16%+ spell hit against a level 63 boss; no tank preset gets near it | none (log-backed, not tank scope) |
| 65cedfe2c | Item chance-on-hit strikes return no Judgement of Wisdom mana (sim/core/debuffs.go:606-612) and roll no Dragonbreath Chili | No tank relies on JoW mana from an item strike | none |
| 808b16247 | Holy Strength lands 10 ms after the hit | Strength timing only; no threat row | none |
| e77f3b718 | Rage potions register nothing without a rage bar; Thistle Tea nothing without an energy bar | Bear enables its rage bar in its constructor (sim/druid/tank/tank.go:42): tankbench druid_bear_balanced, 300 iters, item 13442 cast 2.0 a fight, as before. No bear request uses Thistle Tea | right |
| 91bf59051 | Juju Flurry registered for every melee character | Not on any tank request | none |
| 432aad6d2 | Warden Balanced request: item 21532 -> 20154 | TestForeverWardenTank still red (20261206-1 updated) | open |
| goldens | Enhancement, Elemental, DPS warrior, Balance results | not tank | - |

## Tests

`go test -tags=with_db` on sim/shaman/warden, sim/warrior/tank_warrior, sim/druid/tank, sim/paladin/protection, sim/core:
all pass except TestForeverWardenTank (forever_test.go:467, block 0.048, parry 0.048, block value 55): already open as
tank_mechanics-20261206-1.

## Findings

No new findings. Open: 20261207-1, 20261206-1 (updated), 20261205-2 (user ruling), 20261202-1, 20261124-4,
20261124-3, 20261117-1 (user ruling), 20261108-1, 20261107-1.
