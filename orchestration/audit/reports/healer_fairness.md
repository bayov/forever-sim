# Healer fairness pass 48 (2026-12-07, master aae89c250)

Result: findings. The Holy paladin now wears its re-ranked Phase 0 list and moves from last to fourth among tank healers. Both
priests are still on their 12-05 lists (-20261207-1, updated). One new finding: all three re-ranked healer lists (druid, shaman,
paladin) were ranked before the 12-07 availability rulings, with the user's skipped items held out. Both priests wear one of those
items, Belt of the Archmage (healer_fairness-20261207-2, medium). Still open: -20261206-1 (the page is stale), -20261124-1,
-20261115-1 and -20261104-4.

## What changed (d20ea619b..aae89c250, 8 watched files)

| File | Change | Reaches a healer? |
|---|---|---|
| `tools/healbench/req/paladin_holy{,_raid}.json` | the re-ranked Holy list (072a86888, 2e9158975); both equal `level60_phase0_paladin_holy.gear.json` | yes, both paladins |
| `ui/holy_paladin/bis`, `gear_sets` | the re-ranked list, a new shortlist | via the requests above |
| `orchestration/standards.md` | 7, 11, 42, 43: unlimited access to Phase 0 gear, enchants and consumables; a skip binds only the user's character list; the full Arcanums are open | rule; see -20261207-2 |
| `sim/shaman/talents.go` | comment only (Maelstrom Weapon, wowsims/forever note) | no |

## Same terms

These are unchanged and equal for all nine requests: level 60, Engineering/Alchemy, the consumable tier (Supreme Power,
Greater Cleric's, Greater Intellect, Sages, Mageblood, Cerebral Cortex, Major Mana Potion, Demonic Rune), the buffs, the race
rule, the heal assignments, the reaction time and cancelling. The food and the oil differ by spec choice, as in earlier passes.

The gear method is uneven in two ways:
1. Druid, shaman and paladin are on re-ranked lists. Both priests are still on their 12-05 lists (-20261207-1).
2. None of the healer lists follows the 12-07 rulings. The three re-ranked lists held the skipped items out, but the priests wear
   18405 (-20261207-2). The druid alone wears Arcanum of Focus. As a screen, Focus went in place of the head and leg Lesser
   Arcanums on the seven other requests (seed 101, 1,000 it, 49 cells, `ref/healer_fairness/arcanum_focus_aae89c2.tsv`):

| Request | carry | with Focus |
|---|---|---|
| paladin tank / raid | 1.318 / 1.583 | 1.319 / 1.581 |
| Disc priest tank | 1.341 | 1.338 |
| Holy priest tank / raid | 1.314 / 1.703 | 1.318 / 1.706 |
| shaman tank / raid | 1.322 / 1.587 | 1.324 / 1.589 |

All of these moves are within noise (per-cell moves -0.026..+0.025), so the enchant does not decide any place.

## Comparison (seed 101, 1,000 it, all 63 cells, `ref/healer_fairness/bench_aae89c2.tsv`)

Built with `go build --tags=with_db` in the `tools/audit/build_cli.sh` tree, which has the protos generated. The 49 cells
from requests that did not change re-ran identical to pass 47. Only the paladin's 14 cells moved.

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank | Disc 1.341 | Druid 1.326 | Shaman 1.322 | Paladin 1.318 | Holy priest 1.314 |
| Raid | Holy priest 1.703 | Druid 1.591 | Shaman 1.587 | Paladin 1.583 | |

| Request | pass 47 | pass 48 | cells |
|---|---|---|---|
| paladin tank | 1.299 | 1.318 | all 7 up, +0.010 (Brood) .. +0.030 (Chromaggus, Magmadar) |
| paladin raid | 1.570 | 1.583 | Ragnaros +0.036, Brood +0.029, Magmadar +0.028; Onyxia -0.011, Chromaggus -0.005 |

Spread: tank 2.1% (1.314-1.341), with places 2-5 inside 0.012. Raid 7.6% (1.583-1.703), with places 2-4 inside 0.008, a three-way
tie. No healer is 15% ahead or behind. The raid Holy priest's lead (0.11) is the one wide gap. Its inputs have not changed, and it
matches the logs' priest share.

## Against the logs

No change. The boss files have no healing by class (-20261104-4). The composition (priest 5.1, shaman 3.0, paladin 1.7, druid 1.2
of 11) puts priests first, as the sim does in the raid role.

## Roles

No change. Tank presets run in the tank role and raid presets in the raid role, each file at its own length.

## Findings

- New: healer_fairness-20261207-2 (medium). All healer lists predate the 12-07 skip/availability rulings, and the priests wear the
  skipped 18405 that the re-ranked three could not pick.
- -20261207-1: the paladin part is done (tank 1.318, raid 1.583); the priests are still open.
- -20261206-1: still open. `heal_builds.json` still shows paladin 1.2976 / 1.6811.
