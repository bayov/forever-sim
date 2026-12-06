# Fairness pass 80 (2026-12-06, master ba4bd132d)

Previous: pass 79 at 6069ef8be (baseline sweep 6069ef8be). Client 1.60.1.71309. Due: watched files changed (78 commits; gear re-rank round 1206 for warlock, warrior, Marksmanship, Elemental, Enhancement, Frostfire; Dec 7 tuning exact values for rogue, priest, paladin, hunter, shaman; set-proc registration fix).

## What changed (6069ef8be..ba4bd132d, gated paths)
- Re-ranked lists and requests: warlock x13 (759a346e2, bded7595d, 9b83eb0be), warrior (d9f2c178c, 6f4eb1351), Marksmanship (30269a378), Elemental (b14c2fb07), Enhancement (several, ending ba4bd132d, with the user's "skipped" items), Frostfire ring (ddda4b4e6).
- Class code: rogue Dec 7 values and Dual Wield Specialization 50/100% (8240672ce, c2e84a42a); Improved Mind Flay 18/35% (8db33fb83); hunter Dec 4 exact values incl. Trueshot / Hunter's Mark lower ranks (61e81e82d; level 60 casts the top rank, so no DPS move from sim/core); paladin (158e24386); shaman item procs give no Maelstrom Weapon stack (d1c2861b9).
- Shared: f6f5b6e26 (Forever set procs register a shared cast trigger once) fixes a panic only; 3b01d3787 adds the "skipped" avail to phase0_content.json.

## What I checked
Full 5k race sweep (sweep.py, every race, every base request) on the ba4bd132d CLI; table.py against the 6069ef8be baseline; phase0_check.py (184 flags); a scan of every request's equipment against the skipped item ids.

- **Movement, attributed (best race):** Marksmanship +31.7 (re-rank, already published); SF Swords +29.8, Combat Swords +41.3, Combat Daggers +38.3, SF Daggers +25.8, Mutilate -18.6, Subtlety -19.9 (rogue Dec 7 / DWS); Shadow +31.7 (Improved Mind Flay); Demonology +30.2, Destruction +30.4, Destruction Fire +29.9, Affliction +12.1 (warlock re-rank); Fury DW +21.3, Fury 2H +19.0, Arms +17.7 (warrior re-rank); Elemental +20.7 (re-rank); Enhancement -15.6, Imp GW -14.4, Mana Tide -17.6, Water Shield -17.5 (Maelstrom item-proc rule plus the skips); BM -2.3 (hunter exact values); Frostfire -1.1 (ring). Nothing moved without a class or request change: no leak.
- **Published against current:** 51 of 68 builds off by more than 0.5 (shared vs_published.txt). The report has not been re-simmed since caf43ea5b; results-20261206-1 owns the staleness. Confirmed independently here, not duplicated.
- **Best race against report race (5k):** Fury DW Undead +6.7 (was +4.7), Demonology +5.4, Destruction +4.6, Arms +1.5, Fire +9.5, Frost +3.6, Arcane +1.7, Frostfire Gnome +2.8, LW High Order +1.3, Affliction Shadow Bolt Undead +5.3 (still Orc while Affliction moved to Undead). Under fairness-20261203-3 and -20261205-1.
- **Gear (standards 43):** the re-rank round is partial (gear-20261206-3 tracks it: rogues, Shadow, Smite, Ret, BM / LW / SV, Balance, Feral not yet). New: the user's "skipped for now" items were honoured only by Enhancement's list; MM, Balance, Elemental, Ret and Destruction requests still wear them (fairness-20261206-2). List dps against the sweep for the re-ranked lists sits 0 to 11 above the report builds (ruled search scoring).
- **Buffs, debuffs, consumables:** no shared change.

## Ranking (5k sweep, ba4bd132d, best race)
Marksmanship 1045.6, Enhancement 1043.4, Feral 1034.7, BM 1023.3, SF Swords 1013.3, Fury 2H 1012.3, Fury DW 1005.4, Subtlety 1002.8, LW 995.9, Arms 994.0 ... Shadow 932.2 (19th), Elemental 888.4 (22nd), Balance 837.5 (26th), Frost 734.4, Smite 682.3. Top over bottom 1.53x. Full table: ref/fairness/table_baseline.md and orchestration/fairness_report.md §1.

## Findings
- New: fairness-20261206-2 (high, user ruling): skipped items applied to Enhancement only; MM about -29, Balance -12, Elemental -12, Ret -5 if applied to all.
- Updated: fairness-20261203-3 (race gaps after the warlock / warrior re-ranks), -20261205-1 (Frostfire Gnome +2.8).
- Confirmed for other auditors: results-20261206-1 (stale published), gear-20261206-3 (partial re-rank), gear-20261206-4 (Imp GW old set).

Baseline refreshed: sweep_baseline.log and table_baseline.md at ba4bd132d.
