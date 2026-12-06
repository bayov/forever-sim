# Fairness pass 77 (2026-12-06, master d7ac19d25)

Previous: pass 76 at 001cdfc3c (baseline sweep dcd34ff). Client 1.60.1.71309. Due: 57 watched files changed; the shared 20k run has 16 builds more than 0.5 DPS off their published numbers.

## What changed (001cdfc3c..d7ac19d25, gated paths)
- d3a6d1874 Shadowmeld no longer counts as stealth (Ambush, Garrote, Cheap Shot by client 71309; Ravage, Pounce by Blizzard's 2026-11-10 hotfix): sim/core/racials_forever.go, druid prowl / ravage, rogue.go, feral and Combat Daggers APLs. No meta or race table touched.
- b02ddefd1 Player.set_bonuses_on / off (rotopt values a set bonus by forcing it): opt-in, empty in every report request, so no build moves (the sweep confirms).
- defc9b47b Seal Fate Swords / Daggers weapons back to Distracting Dagger and Glacial Blade (gold line), re-simmed and published: resolves fairness-20261205-3 (already moved last pass).
- f370c4102 Protection paladin preset only (no DPS build).

## What I checked
Full 5k race sweep (sweep.py, seed 1, CLI d7ac19d25, every base request at every playable race), table.py against the dcd34ff baseline, the loop's 20k run against published, and phase0_check.py.

- **Movement against the baseline, attributed:** Feral -11.0 (Shadowmeld). BM +43.8, Subtlety +32.0 (net of Shadowmeld's -12.8), SF Daggers +16.3, Mutilate +3.3, Combat Daggers +3.0, SF Swords +2.6, Elemental +1.3, Imp GW +20.0: class tuning step 2 and defc9b47b, published at 001cdfc3c / d7ac19d25. Every other build within 0.0 of the baseline. No leak: the core change (set bonuses) moves nothing, and Shadowmeld moves only the Night Elf feral / rogue builds.
- **Published against current:** all within 1.2 except Feral -10.3 (Feral FF -11.0 in the shared run) and Subtlety -12.8. The Shadowmeld fix was not re-simmed. Feral drops 1st -> 2nd (Enhancement 1036.8 leads) and Subtlety 3rd -> 4th (behind BM). fairness-20261206-1.
- **Rotations auditor's question (Night Elf still best?):** Feral yes: Night Elf 1034.7, High Order 1032.8, Windshaper 1031.3 (5k); Feral FF Night Elf +3.3 over High Order (20k, seed 7). Subtlety no: Undead 1022.7, Orc 1014.5, Night Elf 1013.5; Undead +9.9 at 20k seed 7. Even at Undead, Subtlety stays 4th.
- **Other race gaps** (unchanged, open findings): Demonology Undead +7.3, Fury DW +4.7, Destruction +4.5, Arcane +4.3, Frostfire Gnome +2.6, Arms +2.3, Frost +2.3, Fire +2.2, Lone Wolf High Order +1.3, MM Night Elf +1.1. Balance base is Night Elf-best in this sweep; Balance Wrath still High Order +7.1.
- **Gear (standards 43):** phase0_check.py: no DPS request off its list; DPS "open" flags are the old sub-2 ones (Destruction 1.75, Enhancement 1.77, BM 1.03 / 1.18, Ret Maelstrom 1.85, fairness-20261126-4). No list was re-ranked this window, so fairness-20261205-2 (Enhancement) stands.
- **Buffs, debuffs, consumables:** no request changed except the two SF weapon swaps; nothing shared moved.

## Ranking (5k sweep, d7ac19d25, ordered by best race)
Enhancement 1036.8, Feral 1034.7, BM 1025.6, Subtlety 1022.7 (1013.5 at its Night Elf), MM 1013.9, Lone Wolf 995.9, Fury 2H 993.3 ... Frost 726.5, Smite 682.3. Top over bottom 1.52x. Full table: ref/fairness/table_baseline.md and orchestration/fairness_report.md §1.

## Findings
- New: fairness-20261206-1 (high: Shadowmeld fix not re-simmed; Feral -10.3, Subtlety -12.8, two places move; Subtlety Undead +9.2 over Night Elf).
- Updated: fairness-20261203-3 (Subtlety back on the Undead list).
- fairness-20261205-3 was already under Resolved.
- Results auditor: no results finding covers the Shadowmeld re-sim yet (results was quiet this run).

Baseline refreshed: sweep_baseline.log and table_baseline.md at d7ac19d25.
