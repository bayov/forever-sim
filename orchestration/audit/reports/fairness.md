# Fairness pass 70 (2026-12-02, master 1a6cd9c6e)

Range 3523065f4..1a6cd9c6e (48 commits): the Dec 1-2 fix batch. Shared: one elixir per stat (98574786e),
gear haste counted once (179fa0c93, 01cf2cc92), suppressed hits reach no proc listener (4ded70d27, b35c343b5),
Blood Fury (be5ece4a3). Class: Balance rework (8d1932fb5, 780bf73c3), hunter pet / hawk, rogue Shank and poisons,
warlock Decimation / Soul Siphon, Seal of Command WF roll, Windfury Weapon off the totem (c52117249), item proc
rates (Destiny, Crusader's Wrath, Chief's Enforcer), Enhancement Phase 0 re-rank (0c398ab38). Full pass.

## What I ran

- 5k race sweep (seed 1, every race, report requests), CLI 1a6cd9c6e: now `ref/fairness/sweep_baseline.log`,
  table in `ref/fairness/table_baseline.md`. Shared 20k run vs published: `/tmp/audit-work/runs/vs_published.txt`.
- Paired 20k weapon swaps (seeds 1 / 1000003) on every Warblade request; Revelation / Mighty Intellect re-check.
- `phase0_check.py`: no new DPS '!' beyond the small known open items (Destruction mainhand 1.75, Enh mainhand
  1.77, Ret Maelstrom 1.85); the rest are tank / healer lists.

## Published against current

61 of 68 builds moved more than 0.5; all attributed by results-20261202-1 (paired per commit). I confirm it
independently: the sweep's report-race DPS matches the shared 20k run within 1 on every base build. Not a leak:
specs whose code didn't change (Fire, Frost, Frostfire, Smite, Destruction Fire, Fury 2H) moved 0.5 or less.
The change is uneven by design (melee and hunters fell, rogues, Ret, Demonology, Balance rose), so the
published ranking is now wrong in many places:

| Spec | Published (rank) | Master 5k (rank) |
|---|---|---|
| Arms | 1010.5 (5) | 936.2 (10) |
| Retribution | 932.4 (11) | 955.1 (7) |
| Seal Fate Swords | 848.4 (18) | 875.7 (14) |
| Shadow | 861.7 (16) | 845.2 (21) |
| Balance | 795.5 (24) | 837.5 (22) |
| Mutilate | 787.1 (26) | 817.0 (25) |
| Lone Wolf | 1135.5 (1) | 1064.3 (1) |
| Marksmanship | 1082.8 (2) | 1028.8 (3, Feral 2nd) |

Top over bottom 1.57x (was 1.67x). Needs the full re-sim (results-20261202-1); no duplicate finding filed.

## New finding

- **fairness-20261202-1 (high):** the Warblade fix (4ded70d27, -65 on Arms) leaves Warblade of Caer Darrow
  picked on a list ranked before it. Destiny now wins: Arms 935.2 -> 973.3 (+38.2), Arms dragonkin +47.4,
  Shock Ret +22.9, Sub Holy vs Undead +24.7. Arms would go 10th -> 7th. Every Phase 0 list but Enhancement
  predates the Dec 1-2 proc fixes, so other proc-leaning picks may be stale too.

## Open findings, re-checked

| Finding | Now |
|---|---|
| 20261201-1 Revelation not republished | Shadow -16.6, Arcane -2.4, Affliction -14.4 vs published; open |
| 20261201-2 Mighty Intellect on Affliction | +1.95 over Revelation (20k paired); open |
| 20261125-2 filler explosive | still none on Fury, Arms, four rogues, Ret builds; open |
| 20261125-3 Demonology race | Undead +4.4, Destruction +1.6; open |
| 20261125-1 MM race | High Order +4.6, variants +6.5 / +6.7; open |
| 20261124-2 Fire race | Gnome +1.2, edge of noise; open (low) |
| 20261118-1 Balance race | base NE best; Wrath High Order +7.1; open |
| 20261126-3 Shahram stun | code unchanged, no request wears it; open (low) |
| 20261126-2 Arcane / Fury race | resolved: Arcane +0.6, Fury DW +0.2 (noise) |

## Notes (no finding)

- Sub Holy's best race is Dwarf (924.2 vs Undead 921.5, +2.7, as at the last baseline); Affliction Shadow Bolt
  variant Undead 817.2 vs Orc 812.7 (+4.5). Variants, low; worth a look at the re-sim.
- Lone Wolf: High Order 1064.3 vs Night Elf 1063.9, noise.
- consumables-20261202-1 (Ferocity's Agility now dropped beside Mongoose) is the consumables pass's; it hits
  every Agility melee build and hunter alike, so it is even across specs once re-picked.
