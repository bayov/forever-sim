# Results pass, master dcd34ff4c (Dec 5 2026)

Shared run: 68 requests, 20k, seed 1 (/tmp/audit-work/runs/master) against ui/dps_report/data/builds.json (report from fb177b9).
47 of 68 are within 2 DPS (noise). The 21 that moved are all explained by the class tuning round merged after the report:

| Builds | Move vs builds.json | Cause |
|---|---|---|
| rogue Subtlety / Mutilate / Seal Fate / Combat | +43 to +190 (Subtlety +190, Mutilate +130) | aab9b8573: Dec 4 tuning: Eviscerate +11%, poisons +20/35%, Garrote/Rupture +18%, Mutilate 100% weapon and x1.5 poisoned, Aggression x2, Hemorrhage 145/210%, Rupture/Garrote +40% on it |
| Enhancement (4 builds) | +70 to +84 | 6fa538cb2: Maelstrom Weapon 3% a stack per rank on Lightning Bolt (15% at 5/5), spell hit |
| Elemental (2) | +15 to +17 | 6fa538cb2: Call of Thunder mana, Lightning Mastery cooldown 2 min, Tier 1 5P |
| Shadow, Shadow+Holy | +50 to +52 | 22419e204: Shadow Weaving 3% a stack, Improved Mind Flay 18/25% (commit says about +6%; measured +5.8%) |
| Lone Wolf | -94 | 88182851e: Lone Wolf 20 -> 15%, Arcane Shot x0.7, Mark 90, Trueshot 90 |
| Marksmanship, Beast Mastery (6) | -36 to -41 | 88182851e: same (Arcane, Mark, Trueshot Aura) |

Not re-measured paired (no before binary built); the directions and sizes agree with each commit's own text. Ranking effect: rogues move from the bottom
to mid-table (Subtlety 985, Mutilate 955, Seal Fate Swords 981, above Fury), Marksmanship and Lone Wolf drop under Fury 2H. The old "rogues are low" settled note no longer holds; it is now driven by Blizzard's rogue tuning, not a modelling error.
Metas still lag builds.json (open finding results-20261205-1); the report will need a re-sim for these moves.
Drift and unread fields were not rerun this pass.
