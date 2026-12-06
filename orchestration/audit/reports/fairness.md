# Fairness pass 78 (2026-12-06, master fec6eefac)

Previous: pass 77 at d7ac19d25 (baseline sweep d7ac19d25). Client 1.60.1.71309. Due: 13 watched files changed (Enhancement and Subtlety requests, presets, Phase 0 gear).

## What changed (d7ac19d25..fec6eefac, gated paths)
- 414bc139c, 5f8c0ce3e, f019dff6e: Enhancement talents (Spirit Weapons in Imp GW, Level 60 drops the over-cap Tidal Focus point) and the Phase 0 re-rank (Blackrock Slicer, Totem of the Maelstrom, Heart of Wyrmthalak, enchants); all four Enhancement requests now wear it.
- e34528f99: Subtlety moves to Undead (Shadowmeld opens no Ambush since d3a6d1874).
- caf43ea5b: the moved builds (Feral, Feral FF, Subtlety, Enhancement x4, the Night Elf rogue rows) re-simmed and published.
- No sim/, proto or standards change, and no other request changed, so every other build carries over from the pass-77 sweep.

## What I checked
5k race sweep (sweep.py, seed 1, CLI fec6eefac) of the five changed base requests; the other rows carried from the d7ac19d25 baseline. table.py against that baseline; the loop's 20k run against ui/dps_report/data/builds.json; phase0_check.py.

- **Published against current:** all 68 builds within 1.1 of builds.json in the shared 20k run (largest Fury 2H Sunder +1.1, Combat Daggers +1.0). vs_published.txt shows Enhancement +13 to +15 and Feral / Subtlety -3 to -11 only because seven metas' `published.dps` lag builds.json: results-20261206-1 already has it; confirmed here. The table below uses builds.json for those seven.
- **Movement against the baseline, attributed:** Enhancement Level 60 +17.6, Imp GW +6.7, Mana Tide +14.3, Water Shield +16.2 (Orc), all from the re-rank and talent commits above. Subtlety's rows identical (a race swap only; the sweep already covered Undead). Nothing else moved; no leak.
- **Best race against the report race:** Enhancement Orc is best on all four (Windshaper 1.8 to 3.9 behind). Subtlety's report race is now its best (Undead 1022.7, Orc 1014.5, Night Elf 1013.5). The other gaps as before (fairness-20261203-3, -20261205-1, -20261125-1).
- **Gear (standards 43):** phase0_check.py: Enhancement list 1060.9 (made today on 46fa3f1f) vs report 1055.2; the set equals the list. Only DPS open flag on it is Lady Maye's Pendant 1.02 above the neck pick (sub-2, like the old ones). Subtlety wears its Night Elf Alliance list as Undead with a Stormpike Revered pick: gear-20261206-2 has it; the stale rogue / hunter / Shadow lists are gear-20261206-1. Not duplicated here. Elemental's list is still on 5f088bfe2ddc (fairness-20261205-2, Elemental part open).
- **Buffs, debuffs, consumables:** Enhancement requests keep Goblin Land Mine; Subtlety's change is the race line only. Nothing shared moved.

## Ranking (5k sweep, fec6eefac, best race)
Enhancement 1054.4, Feral 1034.7, BM 1025.6, Subtlety 1022.7, MM 1013.9, Lone Wolf 995.9, Fury 2H 993.3 ... Frost 726.5, Smite 682.3. Top over bottom 1.55x. Enhancement now leads Feral by 19.7. Full table: ref/fairness/table_baseline.md and orchestration/fairness_report.md §1.

## Findings
- New: none.
- Updated: fairness-20261205-2 (Enhancement part done incl. Imp GW; open for Elemental and Shadow), fairness-20261203-3 (Subtlety off the list; seven specs left).
- Results auditor: results-20261206-1 (stale metas) independently confirmed.

Baseline refreshed: sweep_baseline.log and table_baseline.md at fec6eefac.
