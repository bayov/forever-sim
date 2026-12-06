# Gear re-rank per class on the new pick process (2026-12-06)

You are one of nine class workers. The parent round is `briefs/gear_pick_rework_1206.md`. Read it, CLAUDE.md,
and `gear_pick_1206/pool.md` and `gear_pick_1206/scorer.md`. Your prompt names your class and its spec keys
(rows of `tools/rotopt/phase0_specs.json`). Use one subagent per spec where it helps. Keep the context small.

## New rules (user, 2026-12-06)

- One item pool, `tools/rotopt/item_pool.json`, phase-tagged. Lists are Phase 0 (`PHASE=0`, the default).
- No acquisition budgets. Any item obtainable in the phase is fair, Exalted and long grinds included. No gold
  line, no "infeasible", no already-owned exception (standards 42, 43).
- Forever BiS guides are a safety net: `tools/rotopt/bis_guides.json` (from `gear_pick_1206/guides/*.json`).
  Every guide item must reach the full sims for your specs, unless its phase is later than 0 or the hard filters
  drop it (wrong class, armor type, faction, profession). Any other guide item that misses is a pool bug: fix it or
  record it with its reason.
- The scored shortlist feeds the full sims, with weights measured separately below and above each stat cap. The
  full sims still decide every pick: screen, 2 paired SE, 20000-iteration confirm, whole-set search, enchants.

## Steps per spec

1. `git fetch origin master && git merge origin/master` first, and again before every merge.
2. Build the generated Go code if `sim/core/proto` is empty: `PATH=$PATH:$HOME/go/bin make sim/core/proto/api.pb.go`
   (install protoc-gen-go with `go install google.golang.org/protobuf/cmd/protoc-gen-go@<go.mod version>` if needed).
3. Recall check: `SHORTLIST_CHECK=1 SPEC=<spec> tools/rotopt/bis_phase0.sh`, with `REQUIRE=` set to the open items
   the gear auditor found for the spec (`orchestration/audit/findings/{gear,tank_gear,healer_gear}.md`, Open). Every
   current pick and every open item must land in the shortlist. If one misses, raise `shortlistN` for the spec in
   `phase0_specs.json` (or fix the scorer if it's clearly wrong) and record it.
4. Full re-rank: `SPEC=<spec> tools/rotopt/bis_phase0.sh` in the background, output to a file. Don't poll; wait
   for the notification. Note the run time.
5. If picks changed: faction copies (RACE runs, see the script header), requests and metas with `bin/mksettings`
   (tools/dps_report/README.md), `tools/dps_report/race_gear.py <ids> --write` for DPS builds. Tanks and healers:
   `tools/tankbench/req`, `tools/healbench/req` (and `_raid`). Check each request against its list within noise.
6. Special cases: Prot Paladin Balanced must wear its own Balanced list on Seal of Fury (finding
   tank_gear-20261206-1). The seven stale lists in gear-20261206-1 (4 rogue, Marksmanship, Lone Wolf, Shadow) are
   re-ranked like every other.
7. Check that the guide items of each spec reached the shortlist (`.shortlist.json` reasons) and the full sims.

## Don't

Don't run `pipeline.sh publish`, re-sim the report, touch `ui/dps_report/data`, deploy, or run auditor passes:
the parent does that after all nine merge. Don't edit other classes' files. Never force-push.

## Merge and hand back

Write `orchestration/round_notes_2026-11-11/gear_rerank_<class>_1206.md`: per spec, the command and sha, recall
(picks and open items), shortlist size and run time, guide items that missed and why, the capped stat totals of the
final set (hit, spell hit, Defense, as scorer.md reports), and a table of slot changes old to new with list DPS
(or tank/heal score) before and after, plus the requests table. Commit (trailer from your prompt), fetch and merge
origin/master (shared files: `tools/dps_report/race_gear.json` is a keyed union, keep both sides;
`item_pool.json` take master's or regenerate it; `phase0_specs.json` keep both sides), push master. Then send the
parent one message under 250 words with send_message: master commit, per spec the gear changes and DPS or score
before and after, recall, guide misses, open problems. Then stop.
