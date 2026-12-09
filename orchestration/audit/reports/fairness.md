# Fairness pass 88 (2026-12-09, master bdc5bc098)

Previous: pass 87 at 53e763eba (baseline sweep a557c7f2e). Client 1.60.1.71309. Due: 7 watched files changed (orchestration/standards.md, sim/core/rage.go, target.go, unit.go, sim/warlock/pet.go, sim/warrior/reckless_swings.go, talents.go).

## What changed (55c54a4ed..bdc5bc098, gated paths)
- 5d35304c4, six rules settled by the user's Forever logs: Unbridled Wrath procs only on white swings, Windfury Totem, Heroic Strike and Cleave; warrior Flurry spends one charge a white swing (no 0.5 sec window); Reckless Swings keeps its charge when a Heroic Strike / Cleave misses every target; Rage from hits taken counts every damage taken modifier of ours; an attacker that uses mana gives 0.57 of the Rage (`Target.uses_mana`, off for the generic boss); a demon's melee crit is the warlock's spell crit. Standards 21 rewritten to match.
- 9380ad279 re-simmed and published the 10 warrior and 7 Succubus warlock DPS builds.

## What I checked
- **Movement:** shared 20k run against ref/shared: 17 of 68 moved, all warriors and Succubus warlocks, matching the commit's own numbers (Fury -15.7, Fury 2H -4.9, Arms -4.2, Demonology +6.9, Destruction +6.1, Shadow Bolt +6.2). The 5k race sweep (bdc5bc098 CLI, seed 1) agrees: Fury DW -16.9 at its best race, Arms -5.8, Fury 2H -4.4, Demonology +6.6, Destruction +5.9, Shadow Bolt +5.9; every other base build and variant 0.0. No leak.
- **Published against current:** all 68 within 1.3 of ui/dps_report/data/builds.json at 20k; at 5k the largest gap is Destruction +2.1, unchanged from pass 85. runs/vs_published.txt is still off by +5 to +104 because the metas' published.dps lag (results-20261206-1, confirmed again). `tools/audit/fairness/table.py` now takes `BUILDS=<builds.json>` so the table reads the publish directly.
- **Asymmetry:** warrior Flurry now spends a charge per swing while Enhancement keeps a 0.5 sec window. Each rule comes from its own class's logs (the user's 345 of 353 pairs; EV-0010), so this is not a finding. The mana-attacker Rage factor doesn't touch the generic boss, so no DPS build has a hidden difference. Demon crit applies to every warlock build with a Succubus, and the 9380ad279 re-sim covered all seven.
- **Gear:** phase0_check.py has the same 8 flags as the gear pass at a557c7f2e (Enhancement Unstoppable Force, Fury Hand of Justice, Demonology Stylus, Subtlety rifle, plus tank/healer). None are new.

## Ranking (5k sweep, best race)
Enhancement 1077.8, SF Swords 1073.3, Feral 1066.9, BM 1060.2, Combat Swords 1049.8, Fury DW 1048.7, Subtlety 1048.1, MM 1047.6, Fury 2H 1045.5, Lone Wolf 1031.8, Survival 1023.0, Arms 1019.8, SF Daggers 1016.8, Ret 992.1, Mutilate 980.1, Combat Daggers 977.1, Shadow 950.3, Affliction 949.5, Fire 937.2, Demonology 935.5, Destruction 910.6, Elemental 893.1, Balance 870.1, Frostfire 868.9, Destruction Fire 858.7, Arcane 853.7, Frost 734.4, Smite 704.9. Top over bottom 1.53x.
Moves: Fury DW 4th -> 6th, Fury 2H 6th -> 9th, Arms 11th -> 12th. Full table: orchestration/fairness_report.md §1 and ref/fairness/table_baseline.md (new baseline bdc5bc098).

## Findings
- New: none. Resolved: none.
- fairness-20261203-3 updated: Undead over the report race is now Fury DW +3.8 (was +5.9), Demonology +4.3, Destruction +3.8, Arms +1.8, and Shadow Bolt +5.5. Fire, Frost and Arcane are unchanged.
- Other race findings (-20261207-1 Lone Wolf, -20261205-1 Frostfire, -20261125-1 MM variants, -20261118-1 Balance Wrath) are unchanged on the sweep.
