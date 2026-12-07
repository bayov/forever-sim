# Fairness pass 81 (2026-12-07, master 3d9be5f2b)

Previous: pass 80 at ba4bd132d (baseline sweep ba4bd132d). Client 1.60.1.71309. Due: 68 watched files changed (19 commits, all the rogue gear re-rank round 1206, plus 3d9be5f2b Speedy Racer Goggles seen in game).

## What changed (ba4bd132d..3d9be5f2b, gated paths)
- Rogue: all six Phase 0 lists re-ranked on the new pick process and the Dec 7 hotfixes (cec2e2d47, fd1bf2a79, 0aa2f7bd6, fd538b600, e4c6d27dc, e569ac5f1, aa1492735, 7682bf9f6, 9a5e4a24a); requests wear them (b75a34ea4); Alliance copies for Assassination, SF Daggers, Combat Swords, SF Swords (989fa352a); race rows and verify at 20k (d3f25134a, round file orchestration/round_notes_2026-11-11/gear_rerank_rogue_1206.md).
- No sim, proto, standards, preset or APL change. 3d9be5f2b touches only metadata (hidden_items.json fetch date; 9653 is a cloth Agi / Int head no DPS build wants).

## What I checked
Full 5k race sweep (sweep.py, every race, every base request) on the shared 3d9be5f2b CLI; table.py against the ba4bd132d baseline; phase0_check.py (146 flags); the round file; fillerExplosive on the melee requests.

- **Movement, attributed:** only the six rogue lines changed; every other line of the sweep is byte-identical, so no leak. Combat Swords 986.3 -> 1011.8, SF Daggers 972.2 -> 994.9, SF Swords 1013.3 -> 1035.5, Subtlety 1002.8 -> 1020.0, Mutilate 939.6 -> 954.3, Combat Daggers 938.8 -> 950.5, each within 1 of the round file's verify.py (20k) number.
- **Published against current:** shared vs_published.txt: 51 of 68 builds off by more than 0.5; rogues now +49.6 to +66.7 for Combat / SF, Subtlety -6.3, Mutilate -2.7. Owned by results-20261206-1; confirmed independently, not duplicated.
- **Best race against report race:** all six rogues are Undead, the report race, best by 4.5 to 8.8. Others unchanged from pass 80 (fairness-20261203-3, -20261205-1).
- **Gear (standards 43):** rogue lists on the current sim, ranked at Undead, no skipped or excluded pick, Watchers signets out (Don Julio's Band instead), Horde-only picks given Alliance copies. One flag: Subtlety ranged Deep Jungle Rifle 1.21 over the pick in the screen, +0.4 at the 20k confirm (noise). Hit: Subtlety 7.8% against the 8% cap (search traded the last 0.2% for crit / agility), the rest 9.2 to 12.3%. List dps against the sweep: Combat Swords +0.3, the other five +5.6 to +8.0 (the search scores uses on 90 s; same convention as the other re-ranked lists, e.g. Fire +14.6, Frostfire +10.3). Other specs' lists unchanged (gear-20261206-3 tracks the partial round).
- **Explosives:** the re-rank swapped equipment only; Mutilate, Combat Swords, Combat Daggers, SF Swords still have no Goblin Land Mine (SF Daggers, Subtlety do); about +6.5 each (pass 76). Noted under fairness-20261125-2.
- **Buffs, debuffs, consumables:** no shared change.

## Ranking (5k sweep, 3d9be5f2b, best race)
Marksmanship 1045.6, Enhancement 1043.4, SF Swords 1035.5, Feral 1034.7, BM 1023.3, Subtlety 1020.0, Fury 2H 1012.3, Combat Swords 1011.8, Fury DW 1005.4, LW 995.9, SF Daggers 994.9, Arms 994.0, Ret 960.6, Mutilate 954.3, Combat Daggers 950.5 ... Frost 734.4, Smite 682.3. Top over bottom 1.53x. Full table: ref/fairness/table_baseline.md and orchestration/fairness_report.md §1.

## Findings
- New: none.
- Updated: fairness-20261125-2 (four rogues still without the mine after the re-rank), fairness-20261206-2 (rogue lists honour the skips; the five other specs unchanged).
- Confirmed for other auditors: results-20261206-1 (stale published), gear-20261206-3 (partial re-rank, rogue part now done).

Baseline refreshed: sweep_baseline.log and table_baseline.md at 3d9be5f2b.
