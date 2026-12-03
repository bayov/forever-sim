# Results audit, pass 118 (master a80418a23c, 2026-12-03)

Why: 96 watched files changed since 3123c65ce (the report re-sim 4f9d0c887 with 68 metas and builds, the hunter Phase 0 rerank, the Enhancement imbue pairing re-sim).

| Check | Result |
|---|---|
| Shared run (68, 20k, seed 1) vs published | 22 of 68 over 0.5, max 1.1 (paladin duty-crusader -1.1): noise. Arms 935.2, Lone Wolf 1088.9, Frostfire 862.2, Enhancement imp-gw 940.4 match their metas. Pass 117's lag is gone. |
| builds.json vs run | 68 checked, in line |
| Unread fields | no output beyond the expected notes |
| Drift (regen.py) | new: 4 Enhancement requests, feet 22240 vs 14616 and ring 275977 vs 19325 (0c398ab38 rerank not in them). Paired 20k seed 1: +6.1 DPS on level60 (946.6 -> 952.7) and imp-gw (940.4 -> 946.5). Finding results-20261203-1 (low). Everything else equals the reference. |

Resolved: results-20261202-1 (the report re-simmed in 4f9d0c887).
Reference req_summary.txt and drift_report.txt replaced with this run.
Ranking order unchanged in kind: Demonology, Lone Wolf, Fire/Frostfire and Affliction lead; rogues, Feral, Smite and Elemental trail (reasons as in the standing notes).
