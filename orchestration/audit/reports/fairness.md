# Fairness pass 86 (2026-12-08, master 636fe9e6d)

Previous: pass 85 at a557c7f2e (baseline sweep a557c7f2e). Client 1.60.1.71309. Due: 10 watched files changed (4 commits), all the bear Max survival tank build.

## What changed (a557c7f2e..636fe9e6d, gated paths)
- Only ui/feral_tank_druid/presets.ts among the fairness paths: Max survival is a Night Elf on the Alliance Phase 0 set (fed0a3a8c, user ruling 2026-12-08), report re-simmed for it (299a5e389), docs (636fe9e6d). No sim/, proto/, tools/dps_report/req, database or standards.md change.
- A tank build: outside the DPS ranking (tank_fairness owns it). No DPS request or tools/rotopt/phase0_specs.json row wears a bear set.

## What I checked
- **Movement:** shared 20k run (seed 1, CLI /tmp/audit-cache/cli/636fe9e6d58f) against the previous shared run (ref/shared/summary.tsv, a557c7f2e): 0 of 68 builds moved more than 0.5 DPS. No leak.
- **Published against current:** all 68 within 1.2 of ui/dps_report/data/builds.json (Destruction +1.24 the largest, noise). runs/vs_published.txt again shows +0.5 to +104 because the metas' published.dps lag (results-20261206-1); builds.json is the publish.
- No full race sweep: nothing a DPS build reads changed, so pass 85's sweep and baseline stand. Race, gear and open findings unchanged.

## Ranking (unchanged: 5k sweep at a557c7f2e, best race)
Enhancement 1077.8, SF Swords 1073.3, Feral 1066.9, Fury DW 1065.6, BM 1060.2, Fury 2H 1049.9, Combat Swords 1049.8, Subtlety 1048.1, MM 1047.6, Lone Wolf 1031.8, Arms 1025.6, Survival 1023.0, SF Daggers 1016.8, Ret 992.1, Mutilate 980.1, Combat Daggers 977.1, Shadow 950.3, Affliction 949.5, Fire 937.2, Demonology 928.9, Destruction 904.7, Elemental 893.1, Balance 870.1, Frostfire 868.9, Destruction Fire 858.7, Arcane 853.7, Frost 734.4, Smite 704.9. Top over bottom 1.53x.

## Findings
- New: none. Resolved: none. Open findings unchanged (no DPS code or request changed).
