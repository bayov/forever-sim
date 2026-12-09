# tank_fairness pass 55

Master 53e763eba (last: cf33db416, pass 54 audited 636fe9e6d). Due: 1 watched file, `orchestration/standards.md`.

## What changed (`git diff cf33db416..53e763eba`)

| change | reaches a tank? |
|---|---|
| standards 23: `warr_rage_k` (flat) and `warr_rage_oh` (0.5) recorded as settled by the user's logs, no longer report rows | no; same values the sim already uses (bear shares the Rage rule, unchanged) |
| standards 27: haste spell GCD settled by logs; 1s floor still untested | no; text only, rule unchanged since 2026-11-18 |
| standards 28: `dot_live_ticks` settled (Bane of Agony keeps cast SP); `druid_bite_miss` now worded as the 80% refund the sim has had since 2026-11-15 | no; text only, no tank casts Ferocious Bite or a spell DoT that changed |
| comments in sim/warrior/dps_warrior tests, ui/warrior and ui/hunter presets; DPS Report data; notes, wiki, logcheck findings | no |

No change to `sim/` code, `tools/tankbench/`, any tank request, encounter or boss file. No sims run: the inputs
are byte-identical to pass 54, so the baseline `ref/tank_fairness/summary.tsv` and the ranking stand
(seed 1: MT 5327 / 5269 / 4881 / 3309, Bal 4406 / 4052 / 3834 / 2227, MS 3031 / 2641 / 2489 / -183).

## Same terms (step 1), presets (step 3)

Unchanged from pass 54: every preset on the same level, synthetic set rule, consumable tier, buffs, Salvation
off and reaction time; races by objective or ruling. Each preset wins its own weight except paladin Balanced
(open -20261206-2).

## Findings

No new finding. Open, inputs unchanged: -20261206-2 (paladin Balanced seal), -20261124-1 (Stoneform only on
warrior APLs), -20261105-1 (paladin potion action), -20261104-2 (paladin damage taken), -20261104-5 (legacy
warrior request).
