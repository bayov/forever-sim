# tank_rotations pass 47

Master ba4bd132d (since 6069ef8be), 2026-12-06. Client not checked by this pass.

## What changed (gate: 43 watched files)

| Files | Commits | Change |
|---|---|---|
| tools/tankbench/req/warrior_protection_*.json, ui/tank_warrior gear sets and BiS | 7bf01f007, c6a0b68d0, 0c0965d7a, ec4d8b783, 55630d5c9 | Phase 0 gear re-rank, equipment only; rotations unchanged |
| tools/tankbench/req/shaman_warden_*.json, ui/warden_shaman gear sets and BiS | fddbd4ac0, cd6e2ab2e, a14cfea59 | Phase 0 gear re-rank, equipment only |
| sim/paladin/seal_of_fury.go, holy_shield.go | 158e24386 | Dec 7 hotfix rows (push 114696) in place of the x0.82 multiplier: Seal of Fury 29 + 8.2%, Judgement of Fury 125 + 3.03/lvl + 35.2%, Holy Shield 181 + 6.5% |
| sim/paladin/holy_talents.go, holy_shock.go | 158e24386 | Oath of Light and Holy Shock heal rows; healer only |
| sim/core/debuffs.go | 61e81e82d | Hunter's Mark lower ranks 15/35/60 (rank 4 unchanged) |
| sim/shaman/talents.go | d1c2861b9 | item procs give no Maelstrom stack; A/B on all three Warden requests: bit-identical |

No tank APL, rotopt tank template, encounter, tankbench or tankscore change.

## Baseline (91 runs, 1,000 iterations, default seed) vs pass 46

32 of 104 rows identical (bear rows, legacy paladin rows). Scoring means (score at the preset's weight):

| Request | old | new | Cause |
|---|---|---|---|
| warrior_protection_balanced | 3668.0 | 3822.5 | gear (round notes: 3822.6) |
| warrior_protection_max_survival | 1889.8 | 2475.3 | gear (2475.3) |
| warrior_protection_max_threat | 4820.3 | 4873.5 | gear (4873.4) |
| shaman_warden_balanced | 2167.3 | 2300.0 | gear (2300.1) |
| shaman_warden_max_survival | -277.8 | -157.8 | gear (-157.75) |
| shaman_warden_max_threat | 3403.0 | 3400.3 | gear (3400.3) |
| paladin_protection_balanced | 4475.0 | 4409.8 | Dec 7 Fury rows |
| paladin_protection_max_survival | 2786.5 | 2716.2 | Dec 7 Fury rows |
| paladin_protection_max_threat | 5223.8 | 5207.3 | Dec 7 Fury rows |

Paladin, explained: the old x0.82 sat in DamageMultiplier, but the target's flat Holy damage taken
(`GetSchoolBonusDamageTaken x BonusCoefficient`, sim/core/spell_result.go:833) is added after the attacker
multiplier, so it still scaled at the old 10% / 42.9% / 8%. The new rows' coefficients cut it too: Onyxia Balanced
Seal of Fury 111.6 -> 108.9 DPS, Judgement 100.0 -> 97.2 (-actions), SafeDPS 2780 -> 2749. Bisected: seal_of_fury.go
-51, holy_shield.go -18 of the -69 Balanced score. The new behaviour matches the client rows; not a finding.

Every move is a gear or mechanic change, none a rotation regression. Written to `ref/tank_bench/summary.tsv`.

## Rotation lines tried (warrior Balanced, new gear)

Paired, default seed, Balanced score, scoring mean delta vs base:

| Change | iters | mean | note |
|---|---|---|---|
| Heroic Strike Rage 40 -> 30 | 3000 | +18.5 | all six bosses gain; Ragnaros +45 -> finding 20261206-1 |
| Heroic Strike 40 -> 20 | 3000 | +10.2 | Golemagg loses |
| Heroic Strike 40 -> 50 / 60 | 1000 | -27.5 / -44.0 | |
| Shield Wall last 17 s -> 13 s | 1000 | -17.2 | |

Not re-tried this pass: Warrior Max threat / Max survival and Warden thresholds on their new gear (worth a rotopt
knob search on each; see the finding).

## Conclusion

Findings: tank_rotations-20261206-1 (low). Open findings 20261104-11 and 20261104-3 still wait on user rulings.
