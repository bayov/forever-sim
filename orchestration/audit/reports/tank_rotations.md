# tank_rotations pass 40

master 30f899428e, 2026-12-04. Previous pass on 371d54dfb0.

## What changed

| path | change | effect on tank scoring |
|---|---|---|
| ui/tank_warrior/apls/leveling_plan_prot.json | levels 16 and 26 use new "Hotfix 16"/"Hotfix 26" leveling rotations | none: leveling mode only |
| ui/tank_warrior/presets.ts | comment on the leveling plan | none |

No change under sim/, tools/tankbench, tools/tankscore, tools/encounters, tools/rotopt, or the other tank specs' apls.
No tools/tankbench/req/*.json embeds the leveling plan (grep for levelingMobs / Searched / Hotfix: no hits).

## Baseline

Not re-run: no input to tankbench changed since pass 39, so ref/tank_bench/summary.tsv (pass 39) stands.

## Rotation lines

No scoring rotation changed; nothing new to test.

## Findings

None new. Open: tank_rotations-20261104-11, tank_rotations-20261104-3 (both await user rulings).

## Open items

- Windfury main-hand ability timing (pass doc, Open items): still not done.
