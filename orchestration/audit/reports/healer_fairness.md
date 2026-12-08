# Healer fairness pass 50 (2026-12-08, master a557c7f2e)

Result: quiet (no new finding). The Horde Restoration shaman's new chest (Tunic of The Five Thunders) moves only the shaman,
by enough to edge past the druid into second place in both roles, but within noise. The published `heal_builds.json` now equals
the bench, so healer_fairness-20261206-1 is resolved. Still open: -20261207-2 (now only the druid and paladin lists rest on
the old skip rules, and the shaman was re-picked on its chest alone), -20261124-1, -20261115-1 and -20261104-4.

## What changed (27934e88d..a557c7f2e, 13 watched files)

| File | Change | Reaches a healer? |
|---|---|---|
| `tools/healbench/req/shaman_restoration{,_raid}.json`, `ui/restoration_shaman` bis/shortlists/gear sets | chest 227024 -> 227016 (b91b0ccb7, 69abf5b5e) | yes, both shaman requests |
| `ui/dps_report/data/heal_builds.json` | publish 20261207-15b2f29 (f2b608d0e), shaman re-sim (de5ff48e7) | the page; resolves -20261206-1 |
| `sim/core/spell_result.go` | no 1% spell miss floor under Forever (6b12ca689) | no: healer and filler cells identical |
| `sim/core/debuffs.go`, `consumes.go`, `flags.go` | item proc hits roll no JoW or Chili; Juju Flurry; rage potions need a rage bar | no |
| `sim/druid/thistle_tea.go`, shaman Enhancement tests, Horde Holy paladin gear set | DPS-only, or a gear set no healbench request reads | no |

## Same terms

Level, professions, consumable tier, buffs, race rule, heal assignments, reaction time and cancelling are unchanged and equal for
all nine requests (as pass 49). Each shaman request equals its gear set at the new chest. Gear method: the priests are ranked on
the full 12-07 pool; the druid and paladin lists predate it; the shaman lists predate it except for the chest (-20261207-2).

## Comparison (seed 101, 1,000 it, all 63 cells, `ref/healer_fairness/bench_a557c7f.tsv`)

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank | Disc 1.341 | Shaman 1.328 | Druid 1.326 | Paladin 1.318 | Holy priest 1.316 |
| Raid | Holy priest 1.701 | Shaman 1.592 | Druid 1.591 | Paladin 1.583 | |

| Request | pass 49 | pass 50 | cells |
|---|---|---|---|
| Shaman tank | 1.322 | 1.328 | 7 of 7 moved, -0.001 .. +0.017 |
| Shaman raid | 1.587 | 1.592 | 6 of 7 moved, -0.014 .. +0.027 |
| the other seven requests | | identical | 49 cells |

Page (`heal_builds.json`): tank Disc 1.3406, shaman 1.3283, druid 1.3256, paladin 1.3176, Holy 1.3159; raid Holy 1.7011,
shaman 1.5921, druid 1.5906, paladin 1.5831. That is the bench row in every build.

Spread: tank 1.9% (1.316-1.341), places 2-5 within 0.012. Raid 7.5% (1.583-1.701), places 2-4 within 0.009. No healer is 15%
ahead or behind. The raid Holy priest's 0.11 lead is still the one wide gap, and it fits the logs' priest share (5 of 11 healers).
The shaman passing the druid is a tie inside noise and isn't a real reordering.

## Roles

Unchanged: tank presets are benched only in the tank role and raid presets only in the raid role, each file at its own length.
