# tank_rotations pass 50

Master 86100bc47 (since aae89c250), 2026-12-07. Client not checked by this pass.

## What changed (gate: 1 watched file)

| File | Change |
|---|---|
| sim/shaman/talents.go | Flurry: under Forever, an item's chance-on-hit strike (SpellFlagSuppressEquipProcs) that crits no longer gives Flurry. Maelstrom Weapon's damage is now its own multiplier (1.75 x Concussion, not 1.80), Lightning Bolt only. |

Also on master since aae89c250 but outside tank scope: tools/rotopt phase0 item pool and shortlist (healer
starts), the priest phase0 start lists. No tank APL, tank request, rotopt tank template, encounter, tankbench or
tankscore change. Only the Warden tank takes shaman talents, so only its 21 rows were re-run.

## Baseline (21 Warden runs, 1,000 iterations, default seed) vs pass 49

Scoring means (score at the preset's weight); every other row of `ref/tank_bench/summary.tsv` is kept.

| Request | score old | new | SafeDPS | healing needed |
|---|---|---|---|---|
| shaman_warden_max_threat (w 1/3) | 3400.3 | 3409.0 | 2030.3 -> 2035.7 | 725.5 -> 724.0 |
| shaman_warden_balanced (w 1) | 2300.0 | 2312.2 | 1823.0 -> 1828.0 | 501.7 -> 503.2 |
| shaman_warden_max_survival (w 3) | -157.8 | -112.3 | 1602.8 -> 1604.7 | 421.0 -> 417.5 |

Every per-boss row moved within about two of its errors (largest: Max survival Onyxia 142 -> 261 ± 79,
Broodlord -615 -> -427 ± 111; Max threat Magmadar 3467 -> 3492 ± 10); SafeDPS moves 0 to +12. The rows move
at all because the Flurry change shifts the random stream (the Warden has Flurry; its item procs are few), not
by a measurable effect. Not a finding.

## Rotation lines

No rotation changed and the code change is a small Flurry edge case, so no one-line A/B was run this pass.
The Windfury timing open item (pass doc) is still not done.

## Findings

No new findings. Open findings unchanged (none touch the Warden).
