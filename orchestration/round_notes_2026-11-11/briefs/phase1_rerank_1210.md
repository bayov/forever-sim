# Phase 1 re-rank, class workers (2026-12-10)

WoW Forever's Phase 1 opened 2026-12-09/10 (Hyjal Summit, Barrow Deeps, Onyxia's Lair). The report moves to the
Phase 1 pool (standards 43, UPDATED 2026-12-10): Phase 0 plus everything Phase 1 adds. Every spec gets unlimited
access to all gear, enchants and consumables of the phase. The target stays the generic level 63 boss (19).
The Phase 0 lists stay as they are for reference. Your session prompt names your class and its specs (keys of
`tools/rotopt/phase0_specs.json`, DPS, tank and healer rows).

Read first: standards 42 and 43 (all bullets), the dps-report skill's B6, `tools/rotopt/bis_phase0.sh` (header, PHASE
paths), `orchestration/phase1_items.md` (the Phase 1 items, sources, hidden and Classic stat items), your class's
`orchestration/round_notes_2026-11-11/gear_rerank_<class>_1206.md` (how the last round ran it).

## Task, per spec

1. Merge origin/master. Guides: look for WoW Forever Phase 1 BiS guides for the spec (never Classic Era or Season
   of Discovery, Wowhead last via the scrape-wowhead script, skip it if it fails). Record what you find with URL and
   date in `tools/rotopt/bis_guides.json`, or say none exists yet.
2. Recall check: `PHASE=1 SHORTLIST_CHECK=1 SPEC=<spec> tools/rotopt/bis_phase0.sh`. Every Phase 0 pick and every
   guide item must land in the Phase 1 shortlist. Report the recall. A miss is a scorer or pool bug: fix it or record
   why.
3. Rank: `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` (the full search with the set trap, enchants after), in the
   background with output in a file, as many specs at once as `nproc` allows. Wait for the notification, never
   poll. Never ship `ALLOW_UNLISTED=1`: tag unlisted items in `phase0_content.json` (42).
4. Set trap: the Tier 1 sets now have a 4P (+24 AP or +14 spell power) and some have a 5P or more (push 114863/114864
   for priests). Check the class's T1 set (and Eskhandar, Scale of the Gods, any Phase 1 set it can wear) from a start
   at the full set and at each bonus point. Keep what wins.
5. Gear sets and requests: `GEAR_ONLY=1 PHASE=1`, the faction copies, the DPS requests and metas, the race rows
   (`tools/dps_report/race_gear.py <ids> --write`), the tank and healer requests: `PHASE=1 python3
   tools/dps_report/phase_gear.py <class>` points the metas' gearSet and the DPS, tank and healer requests at the Phase 1
   sets (bis_phase0.sh header, PHASE paths).
   Check each request sims to its list within noise.
6. Rotation and talents: where Phase 1 gear changes the stat mix a lot (hit, haste, crit, mana), re-run the knob
   search for that build and keep what wins at 120, 180 and 300s.

Flag in your notes every pick with an unmodelled effect, hidden or Classic stats, or a doubtful tag. Do not run
`pipeline.sh publish`, commit under `ui/dps_report/data`, deploy, or run the full report sims: the coordinator
re-sims every build after all classes merge. Shared files (`phase0_content.json`, `phase0_enchants.json`,
`race_gear.json`, `docs/bis_lists.md`, `bis_guides.json`): merge origin/master often, keep both sides. Sim code
fixes for your class are fine with a test. Your class's goldens (`go test --tags=with_db ./sim/<class>/...`) are stale on
master since the Phase 1 item DB: regenerate them on your branch and say which moved. Shared `sim/core` changes: ask the coordinator first.

## When done

Write `orchestration/round_notes_2026-11-11/phase1_rerank_<class>.md`: per build the slot changes (Phase 0 item to
Phase 1 item), list dps or score Phase 0 and Phase 1, recall, set trap result, guides, flagged picks. Commit on your
branch, push the branch (never force-push, never push master). Send the coordinator one message under 250 words:
branch and head commit, per build the Phase 0 to Phase 1 dps or score, recall, real problems. Then stop.
