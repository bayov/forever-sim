# tank_fairness pass 56

Master bdc5bc098 (last: 55c54a4ed). Due: 5 watched files: `orchestration/standards.md`, `sim/core/rage.go`,
`sim/core/target.go`, `sim/warrior/reckless_swings.go`, `sim/warrior/talents.go`.

## What changed (5d35304c4, "Sim: six rules settled by the user's Forever logs")

| change | reaches a tank? |
|---|---|
| Rage from hits taken counts every damage taken modifier of ours (was the stance only), before armor and block | yes: warrior and bear |
| Mana-using attackers give 0.57 of that Rage (`Target.uses_mana`) | no: no bench boss sets it (standards 23) |
| Reckless Swings: a Heroic Strike / Cleave that misses every target spends no charge | warrior, if it takes the talent |
| Unbridled Wrath only on white, totem, Heroic Strike, Cleave (comment; already the sim's rule) | no change seen |
| Warrior Flurry: one charge a swing (DPS rule); demon melee crit | no tank |

## Numbers (tankbench 3,000 iterations, six-boss mean, own weight; all 12 presets seed 1, warrior and bear seed 2)

| preset | pass 55 | seed 1 | seed 2 | delta (s1) | TPS delta | DTPS delta |
|---|---|---|---|---|---|---|
| warrior max threat | 4880.7 | 4822.8 | 4831.0 | -57.9 | -46.3 | -0.2 |
| warrior balanced | 3834.3 | 3749.5 | 3749.7 | -84.8 | -53.5 | +0.3 |
| warrior max survival | 2488.5 | 2456.2 | 2416.0 | -32.3 | -39.8 | 0.0 |
| bear max threat | 5268.5 | 5268.5 | 5276.0 | 0.0 | 0.0 | 0.0 |
| bear balanced | 4052.0 | 4034.7 | 4007.7 | -17.3 | -4.3 | +0.1 |
| bear max survival | 2640.5 | 2622.7 | 2598.5 | -17.8 | -5.4 | 0.0 |
| paladin, Warden (all) | | identical | | 0 | 0 | 0 |

Ranking unchanged (seed 1): Max threat paladin 5327 / bear 5269 / warrior 4823 / Warden 3309; Balanced 4406 / 4035 /
3750 / 2227; Max survival 3031 / 2623 / 2456 / -183. The warrior now trails the leader by 9.5% at Max threat and 15%
at Balanced (was 8.4% / 13%): its damage reductions (Defensive Stance plus talents) now also cut its Rage, which is the
logged rule, so an equal term, not a finding. Baseline `ref/tank_fairness/summary.tsv` refreshed (seed 1).

## Same terms (step 1), presets (step 3)

No tank request, encounter or boss file changed. Every preset on the same terms as pass 55. Each warrior and bear
preset still wins its own weight (warrior w 1/3 4823 vs 4406 / 3507; w 1 3750 vs 3507 / 3283; w 3 2456 vs 1779 / -441;
bear likewise). Paladin Balanced still loses w 1 to its Max threat seal (open -20261206-2).

Open question (in fairness_tanks.md): the 0.57 mana-attacker factor is off on all six bench bosses by standards 23;
no log check of whether any of them has a mana bar in Forever. If one does, only the rage tanks would lose there.

## Findings

No new finding. Open, inputs unchanged: -20261206-2 (paladin Balanced seal), -20261124-1 (Stoneform only on
warrior APLs), -20261105-1 (paladin potion action), -20261104-2 (paladin damage taken), -20261104-5 (legacy
warrior request).
