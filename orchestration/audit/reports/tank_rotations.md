# tank_rotations pass 39

master 39c0f8df0f, 2026-12-03. Previous pass on 3154d8c4e0 (baseline file from 1a6cd9c6e0; no sim or tank
file changed between those two). Result: quiet (no new findings).

## What changed

First-parent merges 32bf802e2 .. 39c0f8df0 (PRs #137-#142, unique-equip bands, Dec 1 rulings). No tank APL,
tankbench request, rotopt tank template, encounter file, `tools/tankbench` or `tools/tankscore` changed. Watched sim
files the loop named:

- `sim/druid/healing.go`, `sim/druid/talents.go` (PR #141, push 114405): Genesis on Tranquility and Hurricane.
  Restoration/Balance only; bear rows don't move from it.
- `sim/shaman/talents.go` (PR #140): Chain Lightning always spends Clearcasting. Warden rows don't move from it.
- Also in range: Fengus' Ferocity +115 spell power (PR #139), Blackhand's Breadth mark always lands (PR #140),
  Dec 1 hotfixes (PR #142: 15 health per Stamina, +25% healing potions/food/bandages).

## Baseline

13 requests x 7 bosses, 1,000 iterations, default seed; new `ref/tank_bench/summary.tsv`. 0 of 104 rows identical.
Scoring mean now, and change in score / SafeDPS / healing needed / TPS:

| request | score | d score | d SafeDPS | d healing needed | d TPS |
|---|---|---|---|---|---|
| druid_bear_balanced | 4058.7 | +397.2 | +0.0 | -149.1 | +0.0 |
| druid_bear_max_survival | 2038.7 | +1182.2 | +0.0 | -138.7 | +0.0 |
| druid_bear_max_threat | 5658.8 | +112.8 | +0.0 | -127.0 | +0.0 |
| paladin_protection_balanced | 3289.3 | +451.3 | +13.2 | -157.6 | +11.3 |
| paladin_protection_max_survival | 1660.0 | +951.7 | +14.0 | -108.8 | +12.0 |
| paladin_protection_max_threat | 4053.3 | +187.3 | +12.7 | -182.3 | +10.8 |
| shaman_warden_balanced | 2167.3 | +377.0 | +0.0 | -132.2 | +0.0 |
| shaman_warden_max_survival | -277.8 | +1175.4 | +10.5 | -135.2 | +8.5 |
| shaman_warden_max_threat | 3403.0 | +209.0 | +0.0 | -219.3 | +0.0 |
| warrior_protection (legacy) | -111.8 | +387.2 | +0.0 | -134.5 | +0.0 |
| warrior_protection_balanced | 3668.0 | +453.7 | +20.3 | -138.8 | +17.2 |
| warrior_protection_max_survival | 1889.8 | +890.5 | +20.8 | -94.0 | +17.4 |
| warrior_protection_max_threat | 4820.3 | +243.6 | +17.2 | -215.8 | +14.1 |

Bisected on master's first-parent merges (tankbench built at 33f88f99b, fca2024a8, b6434d5c0, c76773372,
5a5032f09; rows Warrior Balanced Golemagg, Paladin Balanced Magmadar, Warden Max survival Onyxia, Bear Balanced
Broodlord). All four rows are bit-identical to the old baseline through c76773372 and take their whole move at
5a5032f09 (PR #142, Dec 1 hotfixes: 15 health per Stamina, Blizzard t/2403040, plus the user's 2026-12-03
ruling). Healing needed falls with the larger health pool. The TPS/SafeDPS rise is only on the
Undead requests (paladin x3, warrior x3; Touch of the Dead drains 5% of max health, `sim/core/racials_forever.go:618`)
and Tauren Warden Max survival (a health-scaled racial, likely). The Orc legacy warrior, the Night Elf/Tauren bears
and the Troll Wardens keep their TPS. A sourced rule, so no regression finding.

## Rotation lines

No line changed. The tank requests use no healing potion (defaultPotion is Rage, Mana or Stoneshield), so the +25%
potions rule touches no rotation. The two open user-call findings (warrior trinket hold 20261104-11, paladin
Bulwark 13 s 20261104-3) were not re-tested; their lines are unchanged.

## Open items

- Windfury main-hand ability timing (pass doc, user request 2026-11-15): still not done. It needs swing-timer APL
  variants for every tank request that takes the totem; too big for this pass.
