# Dec 7 class tuning: settle the open values from client data (2026-12-06)

The user reports Blizzard's class tuning (t/2438971, "Class Tuning Incoming – December 4, 7") has landed in game,
and wants client data to settle what's open. Leveling is out of scope. Other sessions push to master often (the gear
pick rework worker session_01TXnjyQ3X5Gxv3LqN1WKyuN is re-ranking every list right now), so fetch and merge master
before each merge. Never force-push. Sim fixes go to master before any re-sim (user, 2026-12-03).

## Do

1. Find the data: the newest Forever client build and every hotfix push since 71309 (wago.tools builds and hotfixes,
   `tools/sources/wago.py`, the daily routine's sources in `tools/forever_update/ROUTINE.md`). Record builds and
   pushes in `orchestration/update_ledger.md` as the ledger does (`db2diff.py`, `table_summary.py`).
2. Check every line of the post against the data, per class, one subagent per class (Druid, Hunter, Paladin, Shadow
   Priest, Rogue, Shaman): the spell or talent id, the field, old and new value, and the sim's value (file:line).
   Settle every "approximately" value (Arcane Shot, Summon Hawk, Seal of Fury, Judgement of Fury and Holy Shield,
   Oath of Light) and every class tuning item on notes.md "Need to Verify" (Shadow Weaving, Improved Mind Flay,
   Oath of Light, the Prot Paladin x0.82, Thick Hide and the bear threat values, Eviscerate/poisons base vs final,
   Mutilate, Death Mark's cap, Boot Knife, Maelstrom Weapon, Call of Thunder, Hunter lower ranks, hawk, Lone Wolf with
   a pet, Strider Kick, the Tier 1 3P/5P). Also check Righteous Fury's two threat rows (25780) for any change that
   says how they combine.
3. Maelstrom Weapon: the user's in-game tooltip (Dec 6) reads, rank 4: "+7% spell hit, 53% chance (based on weapon
   speed) ... reduce the cast time and Mana cost of your next Lightning Bolt by 20% and increase its damage by 12%.
   Stacks up to 5 times. Lasts 30 sec."; rank 5: 9%, 58%, 20%, 15%. The sim (`sim/shaman/talents.go:615+`) has
   flat spell hit 1/3/5/7/9 by rank, 5+rank PPM (10 and 9 PPM give 58% and 52.5% on a 3.5 speed weapon), 20% a
   stack, damage 3% x rank a stack. Confirm against the client rows, then move it off Need to Verify.
4. Fix every mismatch in the sim with a test, update the class docs and ledger rows (status "landed"), move settled
   items off Need to Verify. Merge to master.
5. Tell the gear rework worker (send_message to session_01TXnjyQ3X5Gxv3LqN1WKyuN) the merge commit and which
   specs' sim values moved and by about how much (a quick 180s sim per affected build), so its final re-sim runs on
   them and it can re-rank a spec whose change is large enough to move picks.

Don't publish the report: the gear rework worker's publish picks up the merged fixes. Run the mechanics auditor on
what changed.

## Hand back

One message to the parent, under 300 words: the build and pushes found, per class each line confirmed or fixed (old
and new value), the Need to Verify items settled and left, the merge commit, the per-build DPS or score moves of the
quick sims, and what you told the gear worker. Then stop.
