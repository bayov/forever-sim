# tank_fairness pass 40

Master 1a6cd9c6e (last: 3523065f4). Due: 11 watched files (druid forms/talents/Innervate: the Balance rework; paladin
soc.go; shaman Windfury Weapon, fire totems, items; standards 44). Quiet: every move is a sourced rule or a user ruling
of 2026-12-01, applied to all four tanks alike. Request files and boss files unchanged in the range.

Method: tankbench built `--tags=with_db` at 3523065f4 and 1a6cd9c6e (trees from `tools/audit/build_cli.sh`), all 13
requests x six scoring bosses, 300 iterations seed 1; the old build again with `healthElixir` removed from every
request; probe builds at first-parent merges to place the rest. Then 1a6cd9c6e at 3,000 iterations, seeds 1 and 2.
Baseline refreshed: ref/tank_fairness/summary.tsv (seed 1, 3,000).

## What moved (own weight, seed 1, 300 iterations: total = 400-health rule + other)

| preset | total | health | other | other's cause |
|---|---|---|---|---|
| bear Bal / MT / MS | -61 / -22 / -169 | -64 / -22 / -169 | +3 / 0 / 0 | noise |
| paladin Bal / MT / MS | -151 / -41 / -141 | -87 / -39 / -141 | -64 / -1 / 0 | e90ebb4b8: Templar's Bulwark rolls no Crusader's Wrath (EV-0144) |
| warrior Bal / MT / MS | -126 / -163 / -302 | -84 / -52 / -114 | -42 / -111 / -188 | 4ded70d27 / b35c343b5: Iceblade Hacker's on-hit suppresses caster procs (EV-0165, client bit) |
| Warden Bal / MT / MS | -187 / -243 / -232 | -55 / -115 / -199 | -133 / -129 / -34 | c52117249: Windfury Weapon's attacks roll no Windfury Totem (TPS -56); Iceblade too |

- Health: every request drinks Elixir of the Phalanx and Greater Fortitude. 98574786e (user ruling 2026-12-01: two
  elixirs of one stat count the stronger only) drops Greater Fortitude's 400 health beside Phalanx's 400: -400 health on
  all 13 (Warden -416 to -437 with its Stamina multiplier). Equal terms; Greater Fortitude is now a dead slot in every
  tank request (no other health elixir exists to swap in, and Superior Defense + Fortitude is 50 armor worse than
  Phalanx + Fortitude), so nothing to gain.
- The legacy warrior_protection.json moves by the health rule only (no Iceblade, no trinket casts).
- Balance rework, druid forms/Innervate, paladin soc.go, fire totems, shaman items: no tank row moves beyond the above.

## The numbers (two-seed mean, 3,000 iterations, own column; pass 35 in brackets)

| weight | order | scores |
|---|---|---|
| Max threat (1/3) | Bear, Warrior, Paladin, Warden | 5541 / 4590 / 3864 / 3177 (5603 / 4720 / 3930 / 3413) |
| Balanced (1) | Bear, Warrior, Paladin, Warden | 3665 / 3207 / 2830 / 1777 (3775 / 3363 / 2952 / 1996) |
| Max survival (3) | Warrior, Bear, Paladin, Warden | 978 / 856 / 717 / -1495 (1192 / 1047 / 899 / -1214) |

Order unchanged at every weight. TPS at Balanced: bear 2813, warrior 2177, paladin 1849, Warden 1672. Healing needed at
Balanced: paladin 487, warrior 529, Warden 733, bear 793. The bear leads Balanced by 14% over the warrior (12%); the
Warden is 52% behind the bear (47%), a class gap by user ruling (standards 40), widened by the Windfury Weapon recount.
Warrior's Max survival lead over the bear is 14% (unchanged). Logs: boss files unchanged; no new disagreement.

## What each preset rewards (two-seed mean, 3,000 iterations; rows = build, columns = weight)

| build | Max threat | Balanced | Max survival |
|---|---|---|---|
| bear Balanced / Max threat / Max survival | 5148 / 5541 / 3496 | 3665 / 3775 / 2835 | -784 / -1525 / 856 |
| paladin | 3723 / 3864 / 3042 | 2830 / 2834 / 2461 | 151 / -254 / 717 |
| warrior | 4247 / 4590 / 3170 | 3207 / 2977 / 2622 | 85 / -1863 / 978 |
| Warden | 3130 / 3177 / 2668 | 1777 / 1385 / 1627 | -2280 / -3991 / -1495 |

Each preset wins its own weight except the same two Balanced presets: bear Max threat +110 at w 1 (open -20261125-1);
paladin Max threat +4 at w 1, now a tie (open -20261126-3). The three builds differ for every spec.

## Open items for other auditors (not measured here)

- Iceblade Hacker (13952), worn by all three warrior and Warden Phase 0 presets, lost its talent procs off the on-hit:
  warrior -42 / -111 / -188 at its weights. Its pick may no longer be the best weapon: a tank_gear / Phase 0 re-search.
- Paladin Balanced's Crusader's Wrath pieces lost the Bulwark rolls (-64 at w 1): same question for the paladin list.

## New findings

None. -20261125-1 and -20261126-3 got pass-40 evidence.

## Pass 35 (master f9fa79917), superseded by pass 40 numbers

Master f9fa79917 (last: 3e9748641, the Phase 0 tank batch now merged). Due: 80 watched files. Tank-relevant: the
Phase 0 merge's request changes (bear Balanced re-searched from the Max threat list, b7b411a01; paladin Max survival
Titans, 52572a1d7, and Max threat Spirit of Zanza, 3ae9da70a; Warden races Troll / Troll / Tauren, 3ea8c0ecc, and its
gear re-searched on them, eae898b24, 12e6132b2; warrior requests cast the worn on-use trinkets, 0741191ab, 2f20719e4).
The rest is the warrior leveling batch (rank by level, leveling-only rules), Water Shield's 4th globe with Totem of
Sustaining (no tank wears it) and a leveling kill hook in `sim/core/target_death.go`.

Method: tankbench built `--tags=with_db`, `tools/audit/tank_fairness/bench.sh` on all 12 presets x six scoring bosses,
3,000 iterations, seeds 1 and 2; the paladin Balanced / Max threat pair again at 10,000 on both seeds.
Baseline refreshed: ref/tank_fairness/summary.tsv (seed 1).

## Same terms

- Level 60, Engineering / Blacksmithing, reaction 200 ms, raid buffs and debuffs (same hash on all 12), Kings and
  improved Might: equal. The Warden alone has improved Wisdom (a mana tank; the paladin gains nothing from it, settled).
- Races now all legal: warrior and paladin Undead, bear Night Elf / Night Elf / Tauren, Warden Troll / Troll / Tauren.
  -20261105-2 resolved.
- Consumables: same tier for all; flask, food, Zanza and potion differ per preset by each worker's search. Paladin Max
  survival now on Titans (-20261126-1 resolved). The paladin still has no potion action (open -20261105-1).
- On-use trinkets: everyone wears Chained Essence of Eranikus 10455 and/or Adaptive Combat Assistant 272437. The
  warrior casts them by explicit APL lines (no autocast); the other three rely on `autocastOtherCooldowns`, which fires
  them. Equal. Before 0741191ab the warrior cast the synthetic set's ids, so it went without its trinkets: that is most
  of its +267 / +297 / +131 this pass.
- Stoneform: only the warrior's APLs cast it (open -20261124-1; the Dwarf race-table rows only).

## The numbers (two-seed mean, own column; pass 34 in brackets)

| weight | order | scores |
|---|---|---|
| Max threat (1/3) | Bear, Warrior, Paladin, Warden | 5603 / 4720 / 3930 / 3413 (5603 / 4455 / 3913 / 3400) |
| Balanced (1) | Bear, Warrior, Paladin, Warden | 3775 / 3363 / 2952 / 1996 (3696 / 3058 / 2952 / 2024) |
| Max survival (3) | Warrior, Bear, Paladin, Warden | 1192 / 1047 / 899 / -1214 (1079 / 1047 / 780 / -1401) |

Seed 1 against the pass-34 baseline: bear Max threat, Max survival and paladin Balanced identical; bear Balanced +89
(re-search), paladin Max survival +108 (Titans), paladin Max threat +22 (Zanza), warrior +267 / +297 / +131 (trinkets),
Warden +5 / -20 / +171 (legal races and gear re-search; Max survival on Tauren gains).

TPS at Balanced: bear 2823, warrior 2210, paladin 1859, Warden 1735. Healing needed at Balanced: paladin 447,
warrior 504, Warden 704, bear 761.

- The bear leads Balanced by 12% over the warrior (21% in pass 34): the warrior's trinkets closed most of the gear gap.
  The bear's TPS lead (28%) is Lacerate and Primal Bite threat (sourced, pass 33) plus its Phase 0 weapon.
- Warrior first at Max survival, 14% over the bear; the paladin third (899) with Titans, its 8271 health against the
  warrior's 10269.
- The Warden: 47% behind the bear at Balanced, below 0 at Max survival. A class gap by user ruling (standards 40).
- Logs: boss files unchanged since the last comparison; no new disagreement to report.

## What each preset rewards (two-seed mean, 3,000 iterations; rows = build, columns = weight)

| build | Max threat | Balanced | Max survival |
|---|---|---|---|
| bear Balanced / Max threat / Max survival | 5210 / 5603 / 3536 | 3775 / 3889 / 2914 | -530 / -1250 / 1047 |
| paladin | 3780 / 3930 / 3078 | 2952 / 2971 / 2533 | 468 / 93 / 899 |
| warrior | 4352 / 4720 / 3262 | 3363 / 3215 / 2744 | 396 / -1301 / 1192 |
| Warden | 3302 / 3413 / 2752 | 1996 / 1761 / 1761 | -1924 / -3195 / -1214 |

Each preset wins its own weight except two Balanced presets:
- bear: Max threat build ahead at w 1 by 114 (3%), narrower than 193 (open -20261125-1, new evidence).
- paladin: Max threat build ahead at w 1 by 31 at 10,000 iterations (2977.7 / 2948.0 and 2971.7 / 2939.3), since its
  Spirit of Zanza (new -20261126-3).
The three builds differ for every spec.

## Not re-checked

Price coverage (-20261126-2): 12e6132b2 notes the Warden's final-price flags; the lists weren't re-walked this pass.

## New findings

- tank_fairness-20261126-3 (low): paladin Max threat build beats Balanced at w 1 (+31, 1%).

Resolved: -20261126-1 (52572a1d7), -20261105-2 (3ea8c0ecc).
