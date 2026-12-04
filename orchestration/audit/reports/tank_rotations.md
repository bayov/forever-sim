# tank_rotations pass 41

master bebbff3ab8, 2026-12-04. Previous pass on c71804655c.

## What changed

| path | change | effect on tank scoring |
|---|---|---|
| sim/shaman/windfury_weapon.go | 6-line comment (log evidence for the 20% proc and the totem strike rolling it) | none: no code change |

No other watched tank path moved (tank apls, tools/tankbench/req, rotopt tank templates, tank sim code, engine,
tools/encounters, tankbench, tankscore). `sim/core/racials_forever.go` changed (Touch of the Grave on area casts),
but it is outside this pass's gate and only affects Undead area spells; no tank request is Undead-dependent on it.

## Baseline

Not re-run: no code a tank request executes changed, so `ref/tank_bench/summary.tsv` stands as written.

## Rotation lines

Not re-tested; no tank rotation or request changed.

## Findings

No new findings. Open user-call findings unchanged. Open item (Windfury main-hand ability timing) still not done.
