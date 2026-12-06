# Results pass 125 (master d7ac19d25, client 1.60.1.71309)

Shared 20k seed-1 run vs builds.json (/tmp/audit-work/runs/vs_published.txt): 16 of 68 moved over 0.5.

| Build | builds.json | now | move | cause |
|---|---|---|---|---|
| rogue__subtlety | 1026.3 | 1013.3 | -13.0 | d3a6d1874: Shadowmeld no longer stealth (Ambush/Garrote opener lost) |
| druid__feral-cat | 1045.0 | 1035.1 | -9.9 | same commit (Ravage/Prowl from Shadowmeld) |
| druid__feral-cat-duty-ff | 1040.0 | 1029.0 | -11.0 | same |

The other 13 are within 1.1 (noise at 20k). Seal Fate requests changed weapons (defc9b47b), no move over 0.5.
Other watched changes (item set values b02ddefd1, protection paladin seal, bear template) do not move DPS builds.
Not done: drift rerun, paired before/after binaries (move direction and size fit the commit; estimate). Metas/builds.json need the next re-sim.
