# Fairness pass 79 (2026-12-06, master 6069ef8be)

Previous: pass 78 at fec6eefac (baseline sweep fec6eefac). Client 1.60.1.71309. Due: watched files changed (standards 42/43, sim/common item sets, mage and Enhancement requests, mage race rows).

## What changed (fec6eefac..6069ef8be, gated paths)
- e7e43abb2 (standards 43, 42): one phased item pool, no acquisition budget (user ruling 2026-12-06); gold line, Exalted no-pick and owned exception retired. 7b1165f5b: the Watchers / Warden's / Tracker's signets are out of Phase 0 (user ruling).
- 3289048df, 6df98de01: all four mages re-ranked on the new pool; requests, metas and race rows (Arcane and new Frost Horde copies). Fire and Frostfire have no faction pick, so no copy.
- 68e86a240, 7b1165f5b: Enhancement set-combo search and ring re-rank (three of four requests; Imp GW not, gear-20261206-4).
- 8bc8a137d: Bloodmail Regalia on Forever's set rows (AP at 2, bleed at 3, +5 resists at 4, 1.5% crit at 5). Only the four Enhancement requests wear a piece (the boots, one piece), so no report build moves. The hunter lists have not been searched with the new 5-piece; their re-rank under gear-20261206-3 covers it (the whole-set search).

## What I checked
Full 5k race sweep (sweep.py, seed 1, every race) of all base requests on the shared 6069ef8be CLI; table.py against the fec6eefac baseline; phase0_check.py; paired 20k race checks for the four mages.

- **Movement against the baseline, attributed:** Enhancement Level 60 +4.6, Mana Tide +1.9, Water Shield +2.5 (gear commits); Arcane +17.4, Fire +18.1, Frostfire +13.0, Frost +7.9 at best race (3289048df). Nothing else moved, Imp GW included (its request is unchanged). No leak.
- **Published against current:** the gaps (Arcane +20.6, Enhancement +18.5, Frostfire +13.1, Fire +11.0, Frost +6.6, Feral -10.3, Subtlety -3.6) are stale `published.dps` / builds.json. results-20261206-1 and its 6069ef8be update cover them. Confirmed independently here.
- **Best race against the report race (paired 20k, seeds 1 / 1000003):**

| Build | Report race | Best | Gap |
|---|---|---|---|
| Fire | Human 924.4 | Undead 934.7 (same set) | +10.35 (was +2.2) |
| Frost | High Order 730.5 | Undead 734.0 (Horde row) | +3.5 |
| Frostfire | Human 866.5 | Gnome 868.8 | +2.35 |
| Arcane | Gnome 850.9 | Undead 852.8 (Horde row) | +1.9 |

  These go under fairness-20261203-3 (Fire's part is now 1.1%, high), -20261205-1 and -20261124-2. Other specs unchanged: Demonology +7.3, Fury DW +4.7, Destruction +4.5, Arms +2.3, MM +1.1, LW +1.3.
- **Gear (standards 43):** phase0_check.py has 259 flags. Only Enhancement and the mages are on the no-budget pool. The other DPS lists still have previously "infeasible" or over-gold items 5 to 15 above their picks, and 17 still pick the now-out signets. gear-20261206-3 has this (high); not duplicated. Ranking effect of the partial re-rank: Frostfire passes Elemental (868.7 vs 867.7, noise) and Arcane passes Balance (853.3 vs 837.5), while Elemental (Mindfang +13.4 open) and Balance (Hand of Edward the Odd +10.9) haven't had their re-rank. The places settle once every list is re-ranked.
- **List dps against the report:** the re-ranked lists sit 8 to 15 above their report builds (Arcane 865.8 / 851.0, Fire 939.0 / 924.4, Frostfire 878.5 / 865.5, Frost 738.8 / 730.6, Enhancement 1067.4 / 1058.5). That is the ruled search scoring (180 s uses-off plus 90 s use value; passes/gear.md "The search's fight"), not a finding.
- **Buffs, debuffs, consumables:** no shared change. The mage requests changed gear only.

## Ranking (5k sweep, 6069ef8be, best race)
Enhancement 1059.0, Feral 1034.7, BM 1025.6, Subtlety 1022.7, MM 1013.9 ... Fire 933.6 (17th), Frostfire 868.7 (22nd), Arcane 853.3 (24th), Frost 734.4 (27th), Smite 682.3. Top over bottom 1.55x. Full table: ref/fairness/table_baseline.md and orchestration/fairness_report.md §1.

## Findings
- New: none.
- Updated: fairness-20261203-3 (Fire +10.35, Frost +3.5, Arcane +1.9, paired), -20261205-1 (Frostfire Gnome +2.35), -20261124-2 (Fire), -20261205-2 (Elemental / Shadow still waiting).
- Confirmed for other auditors: results-20261206-1 (stale metas / builds.json), gear-20261206-3 (uneven no-budget re-rank, with its ranking effect above).

Baseline refreshed: sweep_baseline.log and table_baseline.md at 6069ef8be.
