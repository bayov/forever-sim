# Results pass 126, master fec6eefac

Method: shared 20k seed-1 run (/tmp/audit-work/runs/master) vs builds.json and vs the metas. Drift and unread fields not rerun.

| build | run | builds.json | meta |
|---|---|---|---|
| enhancement-imp-gw | 1043.9 | 1043.9 | 1028.5 |
| enhancement-level60 | 1055.4 | 1055.2 | 1040.5 |
| enhancement-mana-tide | 946.4 | 946.2 | 933.5 |
| enhancement-water-shield | 992.3 | 992.1 | 977.3 |
| druid feral-cat | 1035.1 | 1034.8 | 1045.0 |
| druid feral-cat-duty-ff | 1029.0 | 1029.1 | 1040.0 |
| rogue subtlety | 1023.2 | 1022.9 | 1026.3 |

All other builds within 1.1 of builds.json (noise at 20k). The Enhancement Imp GW row now differs from Level 60 (1043.9 vs 1055.2), so the duplicate is gone. Open: results-20261205-2 (Death Mark cap) and the new results-20261206-1 (stale metas).
