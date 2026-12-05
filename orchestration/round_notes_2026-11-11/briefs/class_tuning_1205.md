# Class tuning round, December 4 and 7 (2026-12-05)

The user approved one round for Blizzard's "Class Tuning Incoming – December 4, 7" (Kaivax, 2026-12-04 19:36 UTC,
raw text https://us.forums.blizzard.com/en/wow/raw/2438971/1) and the Tier 1 redesign in client 71309. The user asked
for a subagent per DPS class, per tank class and per healer class. Leveling is out of scope. Other sessions push to
master often (the audit loop, the daily update), so fetch and merge master before each merge. Never force-push.

The Hunter lines went live as a hotfix on Dec 4 (official hotfix post https://us.forums.blizzard.com/en/wow/raw/2403040/19,
tracker values: Arcane Shot rank 8 280 -> 196, Summon Hawk 108 -> 81). Every other class's lines go live Monday Dec 7
and are in no data yet. Model them now from Blizzard's word (standard 41). Where the post says "approximately", use
the exact value from hotfix rows or a log if one exists, else Blizzard's figure, and add it to notes.md "Need to
Verify" with what would settle it. The ledger already lists the Dec 4 hunter lines and the Tier 1 redesign
(`orchestration/update_ledger.md`, build 71309 section: SHR-HF-23/24, HUN-HF-13 to 17, SHR-71309-03; findings
mechanics-20261205-1 and -3). Add ledger rows for every Dec 7 line.

## Subagents

One subagent per class and role the post or the Tier 1 redesign touches, each in its own worktree
(`isolation: "worktree"`). A class with no change gets none, since none of its inputs moved.

- DPS: Hunter (every Dec 4 line, Tier 1 3P traps), Rogue (every line), Shadow Priest (Shadow Weaving, Improved Mind
  Flay), Shaman (Elemental: Call of Thunder, Lightning Mastery, Tier 1 5P; Enhancement: Maelstrom Weapon), Warrior
  (Tier 1 5P Bloodrage), Mage (Tier 1 5P Arcane Power, Combustion, Fingers of Frost). Retribution only if a Paladin
  line reaches it.
- Tanks: Bear (every Druid line), Paladin (Righteous Fury 80%, Improved Righteous Fury 4/8/12%, Seal of Fury,
  Judgement of Fury and Holy Shield about -18%, Seal of Fury absorb 100%).
- Healers: Holy Paladin (Holy Shock +20% base, Oath of Light about +50%).

Each subagent works in two steps and hands back under 200 words (commits, tests, before and after numbers):

1. Sim logic: the change in the sim, with a test per line, `go test` on its class package and `sim/core`. Push
   nothing. The coordinator merges every step 1 to master before any step 2 starts (user, 2026-12-03).
2. On the merged master: re-tune what the change can move for its builds (rotation thresholds and APLs, talents
   where a talent's value moved a lot, e.g. Aggression, Hemorrhage, Mutilate, Call of Thunder, Lone Wolf vs pet, the
   tank threat presets after Righteous Fury and the Lacerate/Maul threat cuts), then re-sim its builds, race rows and
   tank or healer presets. Gear re-ranks only where a stat's value clearly moved (hunter RAP, rogue poison weapons).

## Publish

The coordinator: `stale.mjs`, `pipeline.sh hydrate/run/publish`, `tools/tankbench`, `build_data.py`, `changes.py`,
one Changes entry naming the post, the Dec 4 lines as live and the Dec 7 lines as announced for Monday, with the
per-build moves. Run the results, rotations, fairness, tank, healer and mechanics auditors on what moved and resolve
what this round fixes. Merge to master, `make dps-report-deploy`, check the live page.

## Hand back

One message to the parent, under 300 words: master commit, deploy check, per class the lines landed and the
before and after numbers (DPS, tank presets, healer presets), race or rank changes, the Need to Verify items added,
and what's left open (including what to re-check once the Dec 7 hotfix ships). Then stop.
