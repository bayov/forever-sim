# tank_fairness pass 53

Master a557c7f2e (last: 27934e88d, pass 52). Due: 13 watched files. The ones that reach a tank preset:
no 1% spell miss floor under Forever (6b12ca689), an item's chance on hit strike pays no Judgement of Wisdom
mana and rolls no Dragonbreath Chili (65cedfe2c), Holy Strength 10 ms after the hit (808b16247), Juju Flurry
for every melee character and Rage potions only with a rage bar (91bf59051, e77f3b718), Thistle Tea only with an
energy bar, and the Warden Balanced boots (Drudge Boots 21532 -> Defiler's Chain Greaves 20154, 432aad6d2,
shaman gear re-rank work in progress). Sims: tankbench, all 12 presets x 6 bosses, 3,000 iterations, seed 1
(`tools/audit/tank_fairness/bench.sh`, `summary.py --tsv`); bisect by building tankbench at 105545876,
6b12ca689 and 65cedfe2c. Baseline `ref/tank_fairness/summary.tsv` refreshed (all rows, seed 1).

No new finding. Open: -20261207-1 (bear Max survival race), -20261206-2 (paladin Balanced seal),
-20261124-1 (Stoneform only on warrior APLs), -20261105-1 (paladin potion action), -20261104-2 (paladin damage
taken; user calls), -20261104-5 (legacy warrior request). None fixed: no paladin, bear or warrior request changed.

## Same terms (step 1)

| change | reaches | fair? |
|---|---|---|
| no 1% spell miss floor (Forever, user's logs) | every tank's spells | equal rule; paladin and Warden Max threat moved < 1 (bisect) |
| item proc-strike: no JoW mana, no Chili (JoW logged, settled 2026-12-07; Chili assumed) | Warden (its proc strikes); no other preset moved | equal rule |
| Holy Strength delayed 10 ms | no tank wears Crusader | n/a |
| Juju Flurry / Rage potion / Thistle Tea gates | no tank request takes Juju Flurry; all 12 take the Chili | n/a |
| Warden Balanced boots 21532 -> 20154 | Warden Balanced | gear re-rank (tank_gear); +14 ± 11, paired |

Consumables, buffs, Salvation, level and reaction time otherwise unchanged across the four specs.

## The numbers (step 2), seed 1, six-boss mean, own weight

| preset | pass 52 baseline | pass 53 | delta |
|---|---|---|---|
| Paladin MT / Bal / MS | 5315 / 4401 / 3032 | 5327 / 4406 / 3031 | +12 / +5 / 0 |
| Bear MT / Bal / MS | 5275 / 4040 / 2583 | 5269 / 4052 / 2614 | -6 / +13 / +30 |
| Warrior MT / Bal / MS | 4877 / 3823 / 2475 | 4881 / 3834 / 2489 | +4 / +12 / +13 |
| Warden MT / Bal / MS | 3406 / 2317 / -183 | 3309 / 2227 / -183 | -97 / -90 / 0 |

Paladin, bear and warrior moves are seed noise (their baseline rows mixed seeds; within about 2 sigma).
The Warden's loss is 65cedfe2c: Max threat 3400.8 -> 3309.3, TPS 1787 -> 1742 (bisect, same request); with
the Chili off it is 3372.3 -> 3280.0, so nearly all of it is the Judgement of Wisdom mana its proc strikes
no longer return. A logged, equal rule; it costs the Warden 2.7% at Max threat. Its proc-weapon picks were
ranked while those strikes paid mana, so the tank_gear re-rank (already in progress for the shaman) should
re-check them. Ranking at every weight unchanged: paladin, bear, warrior, Warden.

## What a preset rewards (step 3)

Six-boss means at w 1/3, w 1, w 3: every preset of every spec leads at its own weight (Warden MT 3309 /
Bal 2227 / MS -183 against the others' 3111 / 2062 / -423 best). The paladin's Balanced seal question stays
with -20261206-2 (requests unchanged, not re-measured).
