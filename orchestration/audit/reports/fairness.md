# Fairness pass 87 (2026-12-09, master 53e763eba)

Previous: pass 86 at cf33db416 (baseline sweep a557c7f2e). Client 1.60.1.71309. Due: 3 watched files changed (orchestration/standards.md, ui/hunter/presets.ts, ui/warrior/presets.ts).

## What changed (cf33db416..53e763eba, gated paths)
- Text only. The user's logs settled several report assumptions (552adf43b, 1e02bc9c7, 72b7f204b), which left the report: standards 21 (`warr_rage_k`, `warr_rage_oh`), 27 (`haste_gcd` spell GCD) and 28 (`dot_live_ticks`, `druid_bite_miss`) now say "settled by the user's logs 2026-12-09"; hunter and warrior preset comments and three sim test comments say the same. No rule value changed: the Bite 80% refund (since 2026-11-15) and Bane of Agony keeping its cast's spell power describe the code as it already was.
- No sim/ code, proto, tools/dps_report/req, database or APL change. The settled rows were one-value rows, so no build's number moves and no spec gains or loses a scenario range unevenly.

## What I checked
- **Movement:** shared 20k run (seed 1, CLI /tmp/audit-cache/cli/53e763eba161) against the previous shared run (ref/shared/summary.tsv): 0 of 68 moved more than 0.5 DPS. Spot check, 5k seed 1, CLIs built at a557c7f2e, cf33db416 and 53e763eba: Combat Swords 1049.84, Fury 1059.73, MM 1047.32, Fire 924.72 on all three, identical; they match the a557c7f2e sweep baseline's report-race numbers. No leak.
- **Published against current:** all 68 within 1.2 of ui/dps_report/data/builds.json (Destruction +1.2 the largest, noise). runs/vs_published.txt shows +0.5 to +104 (65 of 68) only because the metas' published.dps lag the publish: independent confirmation of results-20261206-1, not a new finding.
- No full race sweep: nothing a DPS build reads changed, so pass 85's sweep and baseline a557c7f2e stand. Race, gear and open findings unchanged.

## Ranking (unchanged: 5k sweep at a557c7f2e, best race)
Enhancement 1077.8, SF Swords 1073.3, Feral 1066.9, Fury DW 1065.6, BM 1060.2, Fury 2H 1049.9, Combat Swords 1049.8, Subtlety 1048.1, MM 1047.6, Lone Wolf 1031.8, Arms 1025.6, Survival 1023.0, SF Daggers 1016.8, Ret 992.1, Mutilate 980.1, Combat Daggers 977.1, Shadow 950.3, Affliction 949.5, Fire 937.2, Demonology 928.9, Destruction 904.7, Elemental 893.1, Balance 870.1, Frostfire 868.9, Destruction Fire 858.7, Arcane 853.7, Frost 734.4, Smite 704.9. Top over bottom 1.53x.

## Findings
- New: none. Resolved: none. Open findings unchanged (no DPS code or request changed).
