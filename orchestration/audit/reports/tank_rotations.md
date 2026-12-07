# tank_rotations pass 49

Master aae89c250 (since d20ea619b), 2026-12-07. Client not checked by this pass.

## What changed (gate: 20 watched files)

| Files | Commits | Change |
|---|---|---|
| tools/tankbench/req/paladin_protection_*.json | 1f8c78af5 .. ab65fd29f (Paladin Phase 0 gear re-rank, merged in c92afe98c) | equipment only (jq diff of `rotation` is empty); rotations unchanged |
| ui/protection_paladin/bis, gear_sets | same | the re-ranked lists and gear sets |
| sim/shaman/talents.go | ceca6a3de | comment only (Maelstrom Weapon note on wowsims/forever) |

No tank APL, rotopt tank template, `sim/**` tank code, encounter, tankbench or tankscore change. Warrior, bear and
Warden requests untouched, so only the 21 paladin rows were re-run.

## Baseline (21 paladin runs, 1,000 iterations, default seed) vs pass 48

Scoring means (score at the preset's weight); every other row of `ref/tank_bench/summary.tsv` is kept.

| Request | score old | new | SafeDPS | DTPS | healing needed | Cause |
|---|---|---|---|---|---|---|
| paladin_protection_balanced | 4409.8 | 4415.7 | 2649.7 -> 2629.8 | 407.3 -> 399.0 | 322.0 -> 305.0 | gear (flat: every boss within about 1.5 errors) |
| paladin_protection_max_survival | 2716.2 | 3044.7 | 2105.0 -> 2219.0 | 364.5 -> 382.5 | 183.5 -> 171.2 | gear (re-ranked on the Protection hotfix) |
| paladin_protection_max_threat | 5207.3 | 5307.7 | 2787.0 -> 2900.2 | 454.8 -> 518.2 | 387.3 -> 514.2 | gear (more threat, less armor) |

Ragnaros: Balanced 95 -> -155 (± 99), Max survival -7183 -> -7063, Max threat 3145 -> 3204. All moves come with the
equipment-only change; no finding for the baseline.

## Rotation lines tried on the new gear (paired, default seed, 1,000 iterations, B minus preset, scoring mean at the preset's weight)

`tools/audit/tank_rotations/mk_paladin.py A B <variant>`, `abtest -iters 1000 A B`.

| Variant | Max threat | Balanced | Max survival |
|---|---|---|---|
| autocast_top (trinkets/cooldowns before the GCD lines) | -15.7 ± 9.4 | -56.3 ± 13.8 | -43.1 ± 28.2 |
| hstrike_before_hshield | -20.7 ± 4.8 | -27.8 ± 9.0 | -56.6 ± 19.7 |
| cons_before_hstrike | -109.5 ± 9.5 | -153.1 ± 13.4 | -111.3 ± 30.4 |
| seal_refresh (reseal under 1.5 s; SoR presets only) | n/a (variant targets 20423) | -8.0 ± 10.1 | -10.2 ± 23.6 |
| consmana 0 / 0.3 | n/a (no mana condition) | n/a | 0.0 (never binds) |

Every one loses or ties: the paladin lines hold on the re-ranked gear. Bulwark at 13 s (20261104-3) not re-tested
(user ruling pending).

## Open items not done

- The Windfury main-hand timing item in `passes/tank_rotations.md` is still open; not attempted this pass.

## Findings

None new. 20261104-3 noted (still open, user ruling).
