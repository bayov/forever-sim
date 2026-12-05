# tank_rotations pass 42

master fb177b9cb, 2026-12-05. Previous pass on bebbff3ab8; baseline last written on 39c0f8df0f (pass 39).

## What changed (gate: 18 files)

| path | change | effect on tank scoring |
|---|---|---|
| sim/paladin/holy_talents.go | Oath of Light 60 min under Forever (Nov 25 hotfix) | none: fights end well inside 5 min, tank requests cast no Holy heals |
| sim/paladin/items.go, soc.go | Libram of Law +4% on Judgement of Command | none: no tank request wears Libram of Law or uses Seal of Command |
| sim/shaman/healing.go | Riptide mana from client 70790 | none: Warden requests cast no Riptide |
| ui/*/bis/level60_phase0_*tank*.bis.json (14) | Phase 0 BiS lists regenerated | none: tankbench reads tools/tankbench/req, not the BiS lists |

Outside the gate but executed by tank requests: sim/core consumes.go (Healthstone / Demonic Rune share category 30's
60 s), camp_buffs.go (Mana Well energize), item_swaps.go (ranged speed on swaps). No tank request uses a
Healthstone, Mana Well or an item swap. No tank APL, request, rotopt tank template, encounter, tankbench or
tankscore change.

## Baseline (91 runs, 1,000 iterations, default seed)

Rewritten `ref/tank_bench/summary.tsv`. Warrior (4 requests), bear (3) and Warden (3) rows are bit-identical to the
39c0f8df0f baseline. Paladin rows moved, all within error:

| request | scoring mean before | after | diff |
|---|---|---|---|
| paladin_protection_max_threat (w 1/3) | 4053.3 | 4053.5 | +0.2 |
| paladin_protection_balanced (w 1) | 3289.3 | 3296.2 | +6.9 |
| paladin_protection_max_survival (w 3) | 1660.0 | 1660.3 | +0.3 |

Per boss the moves are mixed in sign and inside about 1.5x the per-row error (largest: Balanced Golemagg -40 with
errors 17 / 14; Max survival Onyxia -92 with 92 / 75). Cause: a2fd6e654 (Touch of the Grave rolls nothing on area
casts; the paladin requests are Undead, so Consecration's procs went), which landed before bebbff3 but after the last
baseline. TPS and SafeDPS barely moved (Balanced SafeDPS 2096.2 -> 2097.8), so Consecration's Touch of the Grave was
worth almost nothing and Undead's pick isn't in question from this.

## Rotation lines

Not re-tested; no tank rotation or request changed.

## Findings

No new findings. Open user-call findings 20261104-11 (warrior Max survival trinket hold) and 20261104-3 (paladin
Bulwark 13 s) unchanged. Open item (Windfury main-hand ability timing) still not done.

Note: an earlier shell in this pass ran with `$AUDIT_WORK` unset and left an empty `/tank_rotations` directory at
the filesystem root (the files were moved to `/tmp/audit-work/tank_rotations/`). Harmless; can be removed.
