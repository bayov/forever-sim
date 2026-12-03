# tank_fairness pass 41

Master 39c0f8df0 (last: 3154d8c4e). Due: 4 watched files (standards 45, druid Genesis on Tranquility and Hurricane,
shaman Chain Lightning Clearcasting). Tank-relevant in the range: the December 1 hotfixes (08ddfa19d, PR #142):
Stamina gives a player 15 health a point above 20 (was 10, `sim/core/character.go` addForeverStaminaHealth) and
healing potions, food and bandages restore 25% more (`sim/core/consumes.go`). Quiet: one Blizzard rule, applied to all
four tanks alike. Request files and boss files unchanged in the range.

Method: tankbench built `--tags=with_db` at 39c0f8df0, `tools/audit/tank_fairness/bench.sh` on all 12 presets x six
scoring bosses, 3,000 iterations seed 1; the bear and paladin Balanced / Max threat pairs again on seed 2.
Baseline refreshed: ref/tank_fairness/summary.tsv (seed 1, 3,000; the legacy warrior_protection rows are pass 40's,
not re-run).

## What moved (own weight, seed 1, 3,000 iterations, against the pass-40 baseline)

| preset | Max threat | Balanced | Max survival | health (Max survival, Magmadar) |
|---|---|---|---|---|
| bear | +117 | +416 | +1193 | 14987 |
| warrior | +227 | +454 | +901 | 13049 |
| paladin | +187 | +447 | +932 | 12106 |
| Warden | +223 | +384 | +1178 | 13486 |

- TPS and DTPS identical to pass 40 on every preset (rotations and damage taken untouched); all of the move is health,
  through healing needed (Balanced: bear 790 -> 634, warrior 528 -> 389, paladin 485 -> 329, Warden 734 -> 598).
- The gain scales with each tank's Stamina, so the bear (Dire Bear Form and Heart of the Wild Stamina) gains most at
  Max survival. Equal terms: one sourced Blizzard rule on every player (standards 41, 45).
- The +25% healing potions touch no tank: every request drinks Greater Stoneshield, Mighty Rage or Major Mana.
- Genesis and the Chain Lightning Clearcasting fix reach no tank preset (no bear heals; the Warden's Chain Lightning
  under Maelstrom Ready! is not in its tank APLs).

## The numbers (seed 1, 3,000 iterations, own column; pass 40 two-seed in brackets)

| weight | order | scores |
|---|---|---|
| Max threat (1/3) | Bear, Warrior, Paladin, Warden | 5663 / 4823 / 4053 / 3409 (5541 / 4590 / 3864 / 3177) |
| Balanced (1) | Bear, Warrior, Paladin, Warden | 4082 / 3658 / 3289 / 2156 (3665 / 3207 / 2830 / 1777) |
| Max survival (3) | **Bear**, Warrior, Paladin, Warden | 2086 / 1893 / 1653 / -283 (856 / 978 / 717 / -1495) |

- Max survival: the bear passes the warrior, 2086 ± 23 against 1893 ± 12 (+10%, well outside the error). Health
  14987 against 13049; the warrior keeps lower DTPS (361 against 603) and less healing needed (187 against 221), but
  the bear's larger pool (effective health 39655 against 36730) now outweighs that at w 3. A real consequence
  of the hotfix, not an unequal term.
- Balanced: the bear leads the warrior by 12% (12% in pass 40); the Warden is 47% behind the bear (52%), a class gap by
  user ruling (standards 40).
- Logs: the Anniversary boss files have warrior main tanks on all six and druids on four; they record who tanked, not
  how well, so the bear's Max survival lead doesn't contradict them. Boss files unchanged.

## What each preset rewards (seed 1, 3,000 iterations; rows = build, columns = weight)

| build | Max threat | Balanced | Max survival |
|---|---|---|---|
| bear Balanced / Max threat / Max survival | 5285 / 5663 / 3631 | 4082 / 4134 / 3245 | 474 / -450 / 2086 |
| paladin | 3897 / 4053 / 3174 | 3289 / 3344 / 2794 | 1466 / 1216 / 1653 |
| warrior | 4422 / 4823 / 3313 | 3658 / 3599 / 2958 | 1365 / -72 / 1893 |
| Warden | 3257 / 3409 / 2822 | 2156 / 2069 / 2046 | -1146 / -1953 / -283 |

Each preset wins its own weight except the same two Balanced presets (two-seed mean at w 1):
- bear: Max threat build 4133.9 against Balanced 4080.7, +53 (1.3%), narrower than +110 (open -20261125-1).
- paladin: Max threat build 3337.8 against Balanced 3283.6, +54 (1.7%), no longer a tie (+4 in pass 40; open
  -20261126-3). More health lets the Max threat build's damage carry further at w 1.
The three builds differ for every spec.

## Open items for other auditors

- From pass 40, still open: Iceblade Hacker's lost talent procs (warrior and Warden) and the paladin Balanced's
  Crusader's Wrath pieces want a tank_gear / Phase 0 re-search. Every tank's Stamina is now worth 1.5x the health it
  was, which may move survival-weight gear and enchant picks everywhere: the same re-search should re-weigh Stamina.

## New findings

None. -20261125-1 and -20261126-3 got pass-41 evidence.

## Pass 40 (master 1a6cd9c6e), superseded

Every tank lost 400 health (98574786e, one elixir per stat: Greater Fortitude dead beside Phalanx); warrior and Warden
lost Iceblade Hacker's talent procs (EV-0165); the Warden's Windfury Weapon rolls no Windfury Totem (TPS -56); paladin
Balanced lost Crusader's Wrath rolls off Templar's Bulwark (EV-0144). All equal rules; ranking unchanged.
