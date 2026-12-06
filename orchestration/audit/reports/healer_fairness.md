# Healer fairness pass 44 (2026-12-06, master d7ac19d25)

Result: quiet. No re-bench: the two watched files that changed (001cdfc3c..d7ac19d25) reach no healer request, so
pass 43's 63 cells (`ref/healer_fairness/bench_001cdfc.tsv`) stand. Still open: -20261124-1, -20261115-1, -20261104-4.

## What changed (001cdfc3c..d7ac19d25)

| File | Change | Reaches a healer? |
|---|---|---|
| `sim/druid/prowl.go` | `Stealthed()` no longer counts Shadowmeld (Blizzard hotfix 2026-11-10) | no |
| `sim/druid/ravage.go` | comment only | no |
| Healer requests, healer UI/APLs, healbench, boss files, standards, heal/mana/dot engine code | none | no |

`Stealthed()` is read only by Ravage's cast condition (`sim/druid/ravage.go:60`); neither druid healbench request
casts Ravage, Pounce or Shadowmeld and both are Skyborne Windshaper, not Night Elf. The Protection paladin seal and
bear template commits touch tank presets, not the Holy paladin or Restoration druid requests. Client build is now
1.60.1.71309 (was 70938 at pass 43); client data is the client_update pass's, which is quiet.

## Same terms

Unchanged since pass 43: level, gear sets, consumables, buffs, race rule, assignments, reaction time and cancelling.

## Comparison (pass 43's numbers, carried over)
 (mean carry of 7 boss files; mean EHPS)

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank | Disc 1.341 (572) | Holy priest 1.314 (538) | Druid 1.311 (598) | Shaman 1.300 (520) | Paladin 1.298 (607) |
| Raid | Holy priest 1.824 (296) | Druid 1.739 (287) | Shaman 1.708 (270) | Paladin 1.681 (244) | |

Tank paladin 1.282 -> 1.298 (EHPS 600 -> 607): now 0.002 behind the shaman, a tie inside noise (pass 42: 0.018).
Its EHPS is the highest of the tank healers but its carry is not, as before: more of its healing lands where the tank
would have lived anyway (Ragnaros 0.633, tank deaths 83%). Spread: tank 3.3% (1.298-1.341), raid 8.5%
(1.681-1.824); nobody near the 15% flag. Rankings unchanged.

The page (`ui/dps_report/data/heal_builds.json`, a1409d3ca) now carries the bench's numbers (paladin 1.2976 / 607.29
tank, 1.6811 / 243.71 raid), so pass 42's "page shows 1.236 / 1.677" is cleared.

## Roles

Unchanged: tank presets benched in the tank role, raid presets in the raid role, each boss at its own length.
