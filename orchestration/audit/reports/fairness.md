# Fairness pass 71 (2026-12-03, master a80418a23)

Range 3123c65ce..a80418a23 (11 commits). No sim/ code change (only testdata and a test). Watched changes:
the report re-sim after the Dec 1-2 batch (4f9d0c887, all 68 builds and meta `published`), the BM / MM / LW
Phase 0 re-rank after the hunter haste fixes (37a2cb0e3) and its requests (bd004f0d5, base, pet variants and
race rows), Enhancement imbue re-sim (c659786a6, comments only in presets.ts).

## What I ran

- Shared 20k run vs published (`/tmp/audit-work/runs/vs_published.txt`): every build within 1.1 (22 of 68
  moved 0.5 to 1.1, inside the ±1.5 noise). The published ranking now matches master.
- 5k race sweep (seed 1, every race) of the eight hunter requests whose gear changed, a80418a23 CLI. Every
  other row is the 1a6cd9c6e sweep, valid since sim/ is unchanged. Merged into `ref/fairness/sweep_baseline.log`
  and `table_baseline.md` (new baseline a80418a23).
- Each Phase 0 list's `dps` against its report build in the sweep.
- `phase0_check.py`: no new DPS '!'. Enhancement's four requests not on level60_phase0 (gear-20261202-1,
  results-20261203-1) plus small open items: BM Heart of Wyrmthalak 1.03, Bloodseeker 1.18, Ret Maelstrom 1.85,
  Enh mainhand 1.77.

## Movement against the baseline (1a6cd9c6e)

| Build | Before | Now | Move | Cause |
|---|---|---|---|---|
| Beast Mastery (Orc) | 998.6 | 1018.4 | +19.8 | re-rank 37a2cb0e3 |
| Marksmanship (Orc) | 1028.8 | 1052.7 | +23.9 | re-rank |
| Lone Wolf (Night Elf) | 1063.9 | 1089.9 | +26.0 | re-rank |
| BM tallstrider / wolf | 938.8 / 951.7 | 959.5 / 971.9 | +20.7 / +20.2 | re-rank |
| MM tallstrider / wolf | 994.9 / 1001.5 | 1018.8 / 1025.7 | +23.9 / +24.2 | re-rank |
| Survival and every other build | | | 0 | no change |

No leak: only the requests whose gear changed moved.

Ranking (best race): Lone Wolf 1090.1, MM 1055.0, Feral 1040.2, BM 1018.4, Fury 2H 991.1, Fury DW 976.7,
Ret 955.1, Enh 946.0, Survival 942.0, Arms 936.2 ... Frost 724.9, Smite 678.9. Top over bottom 1.61x (was 1.57x).
Full table in `orchestration/fairness_report.md` §1.

## New finding

- **fairness-20261203-1 (high):** the re-rank after the Dec 1-2 batch reached only Enhancement and three hunter
  lists, and was worth +20 to +26 to them. Survival and 22 other DPS lists are on pre-batch sims, including the
  specs the batch moved most (Arms -74, Balance +42, rogues +17 to +30, Ret, Demonology, Feral, Affliction,
  Shadow). Only Warblade is measured as stale (20261202-1). The gain on the other lists isn't measured.

## Lists' `dps` against their builds

Every list's `dps` reads above its request's 5k sweep DPS, even where nothing changed: mages -13 to -16, the
fresh hunter lists -10 to -13, Destruction -6, Fury 2H -6. Fixing the duration at 180 s (BM) closes only 1. So
it's the ranking's own measure (likely winner's curse), common to all lists. The pass doc's "within about 2"
doesn't hold any more, so read a list as stale when it sits well off the common ~-13. Outliers: Arms -80,
Shadow -33, Feral -27, Affliction -27, Balance +24, rogues +7 to +23, Ret +14, Demonology +7, Elemental -13.
The pass doc's tolerance line needs an update (not my file to change).

## Open findings, re-checked

| Finding | Now |
|---|---|
| 20261201-1 Revelation not republished | resolved by 4f9d0c887 (all within 0.5) |
| 20261202-1 Warblade on Arms / Ret | published at 934.7 on Warblade; 8 requests still wear 13982; open |
| 20261201-2 Mighty Intellect on Affliction | no change in range; open |
| 20261125-2 filler explosive | no request change outside hunters; open |
| 20261125-3 Demonology race | Undead +4.4 (unchanged); open |
| 20261125-1 MM race | now Night Elf +2.3 (High Order +0.5), variants +2.9 / +3.2; open, near noise on base |
| 20261124-2 Fire race | Gnome +1.2; open (low) |
| 20261118-1 Balance race | base NE best; Wrath High Order +7.1; open |
| 20261126-3 Shahram stun | unchanged; open (low) |

## Notes (no finding)

- Lone Wolf: High Order 1090.1 vs Night Elf 1089.9, noise. BM: Orc best.
- Sub Holy Dwarf +2.7 and the Affliction Shadow Bolt variant Undead +4.5 over Orc are unchanged (variants, low).
- No overlap with results-20261203-1 (Enhancement requests' old rings and boots): that is the gear pass's
  and results pass's. Here it is only one more spec whose request lags its list.
