# Gear pick rework (2026-12-06)

The user approved a rework of how the report picks gear (tools/rotopt/bis_phase0.sh and the Go ranker, the lists,
gear sets and requests), then a re-rank of every list on it. Leveling is out of scope. Other sessions push to master
often, so fetch and merge master before each merge. Never force-push. Tool and sim changes go to master before any
re-rank or re-sim (user, 2026-12-03). Use a subagent per class (DPS, tank, healer) wherever the work is per spec.

## User rulings (2026-12-06)

1. One organized item pool. Every candidate item carries its source (dungeon, raid, quest, crafted, reputation and
   standing, PvP, world drop, vendor, auction house), its **earliest phase obtainable** (the tag the user chose),
   faction, profession, class limits and unique-equip category. A phase's candidates are the pool filtered by phase,
   so the next phase adds items without a rebuild. Forever's first raids open 2026-12-09 (standards 43): tag raid
   loot with its raid's phase so Phase 1 lists work from the same pool.
2. No acquisition budgets. Any item obtainable in the phase is fair. Drop the gold line (`MAX_GOLD_PER_DPS`,
   `phase0_prices.py`'s role in picking), the tanks' and healers' 3000g per 1% line, gold-based "infeasible", the
   "300g line" in standards 42, and the already-owned exception (standards 43, it existed only to beat the gold
   line). Exalted or long-grind items count as obtainable. Update standards 42 and 43 and the gear auditor's checks
   (`phase0_check.py`, `orchestration/audit` gear pass). Fix the dps-report skill's outdated gear step (B6).
3. Online BiS guides as a safety net. Per spec, read **WoW Forever** BiS guides only, never Classic Era or Season of
   Discovery ones. Use sites other than Wowhead first (Icy Veins, class Discords' public sheets, forums, any Forever
   guide site). Try `tools`' scrape-wowhead script for Wowhead's Forever guide and blog pages (user allows it for
   these); if it fails, skip Wowhead. Record every option per slot each guide lists, with the guide URL and date.
   Every guide item must be in the pool and reach the full sims; one missing from the pool is a pool bug to fix or
   to record with its reason. If no Forever guide exists for a spec, say so.
4. A scored pre-filter in front of the full sims (they still decide every pick):
   - Hard filters first: slot, armor and weapon type, class, phase, faction.
   - Score what's left: the spec's stat weights from the sim on its current set, plus measured values for effects
     (procs, on-use, on-equip effects, set bonuses at each piece count) and weapons as a whole (damage, speed, the
     effects that scale with speed, skill). Measure each distinct effect once per spec with a paired sim and cache
     it, keyed to the sim version, so a sim change invalidates it.
   - Shortlist per slot: the top N by score (start near 20, tune by the check below), every guide item, the current
     pick, and any item with an effect the scorer can't value yet.
   - Full sims on the shortlist pick, as today (screen, 2 paired standard errors, 20000-iteration confirm,
     whole-set search for set bonuses, enchants after).
   - Write a readable per-slot table per spec: score split into stats, effects and set bonus, so a user can see why
     one item beats another.
   - Check before switching over: on the current lists, every current pick and every open item the gear auditor
     found must land in the shortlist. Report the recall and the run time against the old screen.

## Then re-rank everything

Every DPS, tank and healer list on the new process and the new rules: gear sets, requests and race rows from them.
This includes Prot Paladin Balanced on Seal of Fury (tank_gear-20261206-1), the 7 stale lists (gear-20261206-1),
and the Healing tab, which is stale since the class tuning round. Re-sim what moved (`stale.mjs`, `pipeline.sh
hydrate/run/publish`, tankbench, the heal bench), `build_data.py`, `changes.py`, one Changes entry. Run the full gear,
fairness, results, tank and healer auditor passes and resolve what this round fixes. Merge to master,
`make dps-report-deploy`, check the live page.

## Hand back

One message to the parent, under 350 words: master commit, deploy check, the pool (item count, how phases were
tagged, open tagging doubts), guides found per spec (or none), guide items that were missing from the pool, the
scorer's recall and speed, the budget rules removed, per build the gear changes and DPS or score before and after,
race or rank changes, and what's left open. Then stop.
