# tank_fairness pass 45

Master dcd34ff4c (last: b15ab7057, pass 44). Due: 12 watched files changed in the Dec 4 / Dec 7 class tuning round
(25a697d0e..dcd34ff4c). Tank-relevant: Protection paladin tuning (5f986aae7) and bear tuning (6fe526031). Re-benched
all 13 tank requests, six scoring bosses, 3,000 iterations, seed 1; paladin and bear also seed 2.

Not quiet: one new finding, one resolved, two widened.

## What I checked

| change | reaches a tank preset? |
|---|---|
| 5f986aae7 paladin: Righteous Fury 80% threat (was 33%), Imp. RF 4/8/12%, Seal of Fury absorb 100%, SoF / JoF / Holy Shield damage x0.82 | yes: paladin +25% / +33% / +66% at Max threat / Balanced / Max survival, TPS +22%, DTPS -9% |
| 6fe526031 bear: Natural Reaction 2% dodge, Thick Hide 1 Defense a point, Lacerate 20% weapon a stack, threat Maul 1.2, Lacerate 1.5 / 2.3, Primal Bite 2.1 | yes: bear -7% / -6% / -0.5%, TPS -7 to -9%, DTPS -5% |
| shaman talents / item sets (Maelstrom Weapon hit and bolt damage, Elemental T1) | no: Warden rows identical to pass 44 |
| warrior T1 5P redesign (0b5449ddb) | no: warrior rows identical |
| Hunter's Mark 143 -> 90 (core/debuffs.go) | no tank request carries Hunter's Mark |
| holy_shock / holy_talents (Holy Shock heal, Oath of Light) | Holy; no tank preset effect |

Same terms (step 1): no request, gear set, consumable or race changed in the range (`tools/tankbench/req` untouched).
The legacy `warrior_protection.json` healing-needed moved (788 -> 655) with TPS/DTPS identical; not a preset.

## Ranking (six-boss mean, own weight; seeds 1 and 2 mean for paladin and bear, seed 1 otherwise)

| weight | order | scores |
|---|---|---|
| Max threat (w 1/3) | Bear, Paladin, Warrior, Warden | 5267 / 5065 / 4823 / 3409 |
| Balanced (w 1) | Paladin, Bear, Warrior, Warden | 4356 / 3841 / 3658 / 2156 |
| Max survival (w 3) | Paladin, Bear, Warrior, Warden | 2745 / 2067 / 1893 / -283 |

Pass 44: Bear, Warrior, Paladin, Warden at every weight (5663 / 4823 / 4060 / 3409, 4082 / 3658 / 3290 / 2156,
2086 / 1893 / 1659 / -283).

Balanced TPS: bear 2601, paladin 2267, warrior 2193, Warden 1673. Healing needed: paladin 276, warrior 389, bear 589, Warden 598.

## Spread and explanations (step 2)

- Paladin leads Balanced by 13% over the bear, 19% over the warrior; Max survival by 33% over the bear, 45% over the
  warrior. Cause: Blizzard's Dec 7 paladin tuning (sourced, t/2438971), mostly Righteous Fury's threat (TPS 1862 -> 2267)
  and the extra mitigation (DTPS 420 -> 384). Taken as real. The 0.82 "approximately 18%" is a Need to Verify item
  (tank_mechanics). The Anniversary logs show no paladin main tank on any boss; they predate this tuning, so they
  neither confirm nor contradict it. Finding -20261104-2 (paladin takes far less damage) widened.
- Bear: lost its Lacerate threat edge (TPS -7%), still first at Max threat; the bear's survival talents nearly offset at w 3.
- Warden: unchanged, last everywhere (standards 40, real class gap).

## Each preset at its own weight (step 3)

| spec | w 1/3: MT / Bal / MS build | w 1 | w 3 |
|---|---|---|---|
| bear (seed 1) | **5263** / 4952 / 3365 | 3816 / **3836** / 3042 | -525 / 489 / **2075** |
| paladin (seed 1) | **5072** / 4868 / 3979 | **4481** / 4364 / 3673 | 2705 / **2852** / 2755 |
| warrior | **4823** / 4422 / 3313 | 3599 / **3658** / 2958 | -72 / 1365 / **1893** |
| Warden | **3409** / 3257 / 2822 | 2069 / **2156** / 2046 | -1953 / -1146 / **-283** |

- Bear: Balanced now wins w 1 on both seeds (+20 / +22): -20261125-1 resolved by 6fe526031.
- Paladin: Max threat build beats Balanced at w 1 (+116 / +114; -20261126-3 widened), and the Balanced build now beats
  Max survival at w 3 (+97 / +87, both seeds): new -20261205-1. The paladin presets need a re-search under the Dec 7 rules.

## Findings

- New: tank_fairness-20261205-1 (medium) paladin Balanced build beats its Max survival build at w 3.
- Resolved: -20261125-1 (bear Balanced vs Max threat at w 1).
- Updated: -20261126-3 (wider), -20261104-2 (wider), -20261105-1 (not fixed; decides no place).
- Still open, unchanged: -20261126-2 (price coverage), -20261124-1 (Stoneform), -20261104-5 (legacy request).

Baseline `ref/tank_fairness/summary.tsv` replaced with this pass's seed 1 rows.
