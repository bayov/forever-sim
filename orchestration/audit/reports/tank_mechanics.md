# tank_mechanics pass 41 (2026-12-03, master 39c0f8df0)

Why due: 3 watched files changed since pass 40 (3154d8c4e): sim/druid/healing.go, sim/druid/talents.go,
sim/shaman/talents.go. No sims run (read-only check; nothing reaches a tank request).

## Get current

| Source | Result |
|---|---|
| Client build (`wago.py latest`) | 1.60.1.71139, unchanged |
| Blizzard hotfixes thread | checked 2026-12-03T12:44Z, last post 17 (Dec 1), already read in pass 40 |
| `orchestration/update_ledger.md` | 5f088bfe2 Dec 1 rulings: +20% outdoor mob damage (leveling only), Fingers of Frost (mage) |

## What changed

| Commit | Change | Tank reach | Verdict |
|---|---|---|---|
| 23e7db886 (push 114405) | Genesis 1223081 adds 2%/pt to Tranquility healing and to Hurricane damage | Feral tank requests take no Balance points (`-50221...-055`), so no Genesis; Tranquility's threat (Improved Tranquility) unchanged | no tank effect |
| 3ad9ef6b0 (Nov 25 hotfix, tier 1) | Chain Lightning always spends Clearcasting; five-stack Lightning Bolt still keeps it (EV-0180) | Warden APLs cast no Chain Lightning or Lightning Bolt (spells 10408, 10414, 10432, 10438, 10463/10497, 17364, 408345) | no tank effect |
| TestWardenShaman.results | Health 5150 -> 6475 | from 08ddfa19d (15 health a Stamina point), already checked in pass 40 | matches |

## Open findings

All six stay open; none fixed on master (13 tank requests still carry Elixir of Greater Fortitude, 20261202-1).

## New findings

None.
