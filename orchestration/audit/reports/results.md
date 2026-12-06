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

## Pass 127 addendum (master 6069ef8be)

Shared 20k seed-1 run (68 requests) against builds.json and the metas. Moves since pass 126, all explained:

| Build | builds.json | mine | meta | cause |
|---|---|---|---|---|
| mage arcane | 831.0 | 851.0 | 850.7 | 3289048df Phase 0 gear re-rank |
| mage frostfire | 852.4 | 865.5 | new | same |
| mage fire | 913.1 | 924.4 | new | same |
| mage frost | 724.2 | 730.6 | new | same |
| Enhancement level60 / mana-tide / water-shield | 1055.2 / 946.2 / 992.1 | 1058.5 / 948.6 / 994.4 | old | 68e86a240, 7b1165f5b gear |

item_sets_pve.go (Bloodmail Regalia client rows, 8bc8a137d) moves no build in the run beyond the above. Commits quote 1067.4 for Enhancement Level 60; I get 1058.5 (reproduced). Drift check not rerun.
