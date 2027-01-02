Restoration Shaman Phase 1 list re-rank from bisbeard's obtainable set.

Sim commit: 96c4c351e72dbd8b13dc0c2ca28ff9c47c5d1ca5 (origin/master when the run started).
Start: bisbeard's obtainable set (1176.48, old picks 1164.13; 2000 iterations, 3 seed blocks).
from.bis.json: groups 1 and 2 applied. Group 3 is running on the cloud session, group 4 is yours.

Command of every group, from the repo root (FROM = the previous group's OUT):

  PHASE=1 RANK_ONLY=1 SPEC=shaman_restoration FROM=<list> OUT=<out> SLOTS=<slots> ALLOW_UNLISTED=1 tools/rotopt/bis_phase0.sh

  group 1 (done):    SLOTS=trinket,finger
  group 2 (done):    SLOTS=head,neck,shoulder,back,chest
  group 3 (running): SLOTS=wrist,hands,waist,legs,feet
  group 4:           SLOTS=mainhand,offhand,ranged  FROM=rs_split/from.bis.json  OUT=rs_split/group4.bis.json

chain.sh is the cloud session's script (its paths are local to that container). Group 4 is skipped
there with a done flag.
