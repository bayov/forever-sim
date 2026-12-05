# Healer fairness pass 43 (2026-12-05, master 001cdfc3c)

Result: quiet. Forced after the Holy paladin re-tune for the December 4/7 class tuning. All 63 cells re-benched
(healbench at 001cdfc3c, `-tags=with_db`, seed 101, 1,000 iterations, each boss at its own length, the healer_rotations
pass's run): `ref/healer_fairness/bench_001cdfc.tsv`. Only the 7 tank paladin cells moved; the other 56 are identical to
`bench_dcd34ff.tsv`. Still open: -20261124-1, -20261115-1, -20261104-4.

## What changed (dcd34ff4c..001cdfc3c)

| File | Change | Reaches a healer? |
|---|---|---|
| `ui/holy_paladin/apls/tank_healer.apl.json`, `tools/healbench/req/paladin_holy.json` | Holy Shock under 35% (was 50%), main-heal gates 0.8x (was 0.7x) | yes, tank paladin only |
| `paladin_holy_raid.json` | none | raid paladin unchanged |
| Other requests, filler mage, bench tank, boss files, `sim/` heal and engine code | none | no |

## Same terms

No request changed except the tank paladin's rotation: level, gear sets, consumables, buffs, race rule, assignments,
reaction time and cancelling as in pass 42. The Priest's Shadow Weaving and Improved Mind Flay tuning reach no healer
(no Shadow points in either priest request; Shadow Weaving acts only in the damage path; see the healer_mechanics
report).

## Comparison (mean carry of 7 boss files; mean EHPS)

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
