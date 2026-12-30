# dps-report reference

The detail behind SKILL.md's blocks. Read the section a block names when you run it.

## Briefs

Every brief carries SKILL.md's "every brief" rules, says what to hand back and its limit,
and that the subagent starts no agents of its own unless the brief says so.

**B1 web reader** (Sonnet, ≤25 lines, links on every line). Since state.json's `updated`:
- Blizzard's Forever dev notes and class tuning posts, by post date AND edit date (an
  "updated" stamp is often an old post edited);
- foreverchanges.pro/patch-notes entries "A hotfix to the <date> build";
- wago.tools/hotfixes?product=wowf pushes, with their date and the tables they touch;
- for each: live date, classes or systems touched, and whether the sim has it (grep the
  spell id or the post's date in `sim/`, `TASKS.md`, `orchestration/update_ledger.md`).

**B1 repo reader** (Sonnet, ≤25 lines): `python3 tools/sources/stale.py` (inputs behind
their source), `node tools/dps_report/stale.mjs` (stale builds and bench presets, counts and
the reasons in one line each), `python3 tools/dps_report/changes.py check` (uncovered
commits, counted, the 10 newest), heads vs state.json (`git log --oneline <data commit>..
origin/master -- sim proto ui/*/presets.ts tools/dps_report/req | wc -l` and the subjects
that matter), the live update's id and title (last entry of
`tools/dps_report/changes/updates.json`).

**B13 triage** (Sonnet, ≤30 lines): every `## Open` entry of
`orchestration/audit/findings/*.md`. For each: open, fixed by `<sha>` (the commit that
fixes it, checked against master's code), or superseded (by which ruling or change), with
one line why. List `needs: user ruling` items first. Don't edit the files.

**Class worker**: `prompts/class_worker.md`, with the post (verbatim, in a file), the
class's lines, and the step.

**Patch-note reviewer** (Opus, one for the whole round, ≤15 lines). Before any branch that
models a post, a hotfix or patch notes is merged. It reads the post verbatim, each worker's
table (post line → value modelled → file:line) and only those hunks (`git diff
master...<branch> -- <files>`), and checks: per-rank and per-stack math; additive vs
compounding with other modifiers; which spell, rank and effect index; the live date (a
line not yet live is modelled under its own switch or held); hotfix rows (wago.tools) that
override the post's figure. It hands back disagreements only, each with the line, what the
branch does, what it should do and why. Past misreadings it exists for, all caught only
after merge: Maelstrom Weapon per stack, Mind Flay 35% vs 25%, the rogue AP shares, a
missed Flurry hotfix, Touch of the Grave 4% vs 5%. Send each disagreement back to its
worker; merge when the reviewer has none left.

**Gear guide reader** (Sonnet, per class, ≤15 lines): WoW Forever BiS guides only (never
Classic Era or Season of Discovery), sites other than Wowhead first. Writes
`$WORK/guide_<class>.json` (spec → slot → item ids, with the guide's link) and hands back
the path and the guides read. **Gear sim subagent** (Sonnet, per class): reads that file
and runs the round below; hands back the picks that changed and the DPS moved.

**Pre-deploy checker** (Sonnet, ≤20 lines), after `make dps-report-artifact`: serves
`dist/dps_report_site/`, runs the Playwright tour (regenerate-dps-report step 3: every tab
of DPS, `#tank` and `#heal`, phone and desktop width, both themes) and hands back pass or
fail per mode, console errors, and screenshot paths (it keeps the images). Then it reviews
the live update's public lines against `python3 tools/dps_report/changes.py diff
origin/master` and the commit subjects since the update's `baselineData`: each line true,
none duplicated, plain public wording (standards 30), numbers matching the diff. It hands
back only the lines to fix and why.

## Class rounds

The Dec 5 round (`orchestration/round_notes_2026-11-11/class_tuning_1205.md`) is the model.
- Save the post verbatim to a file in the round's notes folder; write a short brief there
  (live dates, hotfix rows, ledger rows, which finding it settles).
- **Step 1, model.** One Opus subagent per class, `isolation: worktree`, in parallel (they
  run no sims beyond tests). Step 1 of `prompts/class_worker.md`. "Approximately" takes the
  hotfix row or a log's value when one exists, else Blizzard's figure plus a "Need to
  Verify" line in `notes.md`.
- **Review**, then **merge** each branch (below), then a shared fix (B4) if two classes
  need the same `sim/core` change: it lands on master before any re-tune. Only one branch
  changes a given piece of shared code.
- **Step 2, re-tune and re-sim.** Sonnet subagents per class on the merged master, at most
  4 sim workers on 4 CPUs at once (the rest wait). Step 2 of `prompts/class_worker.md`. They
  never publish, run `build_data.py` or `changes.py`, or deploy: B7 does that once.
- Classes whose presets use a shared change regenerate goldens and re-run finals.

## Encounters (with B3 on a build or hotfix)

The tank and healer benches' bosses (`tools/encounters/*.json`) are mined from Warcraft Logs
kills. When the client diff or the hotfix rows change a bench boss's spells (damage, targets,
tick rate, durations; match by spell id), one Opus subagent re-mines those bosses from kills
after the patch with the repo's miner (`tools/encounters/from_logs.py`, `raid_from_logs.py`):
a few kills a boss, inside the shared Warcraft Logs budget (1000 points an hour, never retry
a 429). The logs also show what the client can't: whether the server deals the new numbers,
and boss melee. Scale by the client's ratios only as a stopgap when too few kills exist, and
mark the boss as scaled. `check_files` must pass on every side; fix the miner, not the check.
Then the bench tests; the bench scores move at B7.

## Gear round (B6)

Every DPS, tank and healer preset wears a real list made by `tools/rotopt/bis_phase0.sh`.
There is no acquisition budget: any item obtainable in the phase is fair, Exalted and long
grinds included.
1. **Pool.** `tools/rotopt/item_pool.json` holds every candidate with its sources and
   earliest phase; each run writes it again from db.json and the hand check
   `tools/rotopt/phase0_content.json`. Fix tagging there (a note, `doubtful`, a hand
   `phase`, `out` with the reason), never in the pool. Set `PHASE`. `DRY_RUN=1` shows each
   spec's pool.
2. **Guides.** Every guide item (the reader's file) must be in the pool and reach the full
   sims; one missing from the pool is a pool bug to fix or record with its reason.
3. **Scored shortlist**, then **full sims** decide every pick (screen, paired confirm,
   whole-set search for set bonuses, enchants after). The sims run in one cloud session per
   class ("Cloud workers"): the guide reader's file is committed to the round's branch first,
   so the worker reads it from git.
4. **Lists, gear sets, requests.** The run writes the list and the set (`GEAR_ONLY=1`
   rewrites sets from lists); the report's requests wear the set, the other faction's copy
   for race rows. Re-sim what moved (B7).
5. **Auditor.** One Sonnet subagent runs `passes/gear.md`, `passes/tank_gear.md` and
   `passes/healer_gear.md` as one pass (picks against the pool at the phase,
   `tools/audit/gear/phase0_check.py`), then fairness if B5 lists it.

## Cloud workers (heavy sims)

For the gear round's sims, a tuning sweep or a search past about 30 minutes of sims, and the
parallel re-sim (its own steps: regenerate-dps-report "Parallel full regeneration").
1. Commit and push everything the worker reads; pin that SHA. Pick a run id `<date>-<topic>`.
2. `create_session` per part: `source_url` the repo, `source_revision` the SHA, model Sonnet
   (Opus only when the worker must judge a design), a title `<run> <part>`, tags
   `["dps-report", "<run>"]`. Its prompt says: what to run and with what limits, to run long
   commands in the background with `timeout: 7200000`, to commit its outputs and a short
   `RESULT.md` (numbers, commands, failures) to the branch `claude/<run>-<part>` and push only
   that branch, never master; no publish, deploy or merge; then `send_message` this session
   (`get_session` gives its id) a five-line summary, and on a failure, push what it has and
   report the same way.
3. Results come from git: `git fetch origin 'claude/<run>-*'` and read each `RESULT.md`. A
   worker's message may not arrive (on 2026-12-20 every worker's message was refused for device
   trust), and this session can't be woken on a timer. So tell the user what is running and how
   long it should take; when they next write, or a message arrives, read `get_session`
   (`status_bucket`) for each worker and fetch its branch. Don't poll.
4. Merge the branches yourself after review, then `archive_session` each finished worker.

## Auditors (B5)

`source tools/audit/setup.sh`, `git fetch -q origin --prune`, then
`python3 tools/audit/gate.py --changes-only` and `--changes-only --json > $AUDIT_WORK/gate.json`.
Due means a watched file changed since its last pass or a new client build; the old
safety-net reasons don't count. When most auditors are due from a backlog (the first pass
since the loop stopped), ask the user which to run; propose the ones the pass tests:
client_update and mechanics on a new build, results and fairness after a re-sim (the user's
choice for the 71619 pass, 2026-12-27).
- Run each due auditor as a subagent with the registry's model and the prompt in
  `orchestration/audit/README.md` "A run" step 5. Passes without sims in parallel; sim
  passes one at a time.
- **No second sims.** Sim passes read B7's outputs at the same commit: the DPS run's
  `$DASH_DIR` and the raw packs (`tools/dps_report/raw/<id>.tgz`); the tank and healer
  passes read `tools/dps_report/raw/bench/{tank,heal}.tgz` instead of re-running the
  benches. Only an A/B a pass needs to file a finding is simmed.
- The gear auditors run as one pass after B6 (above). Consumables runs only when its watched
  consumables files changed. `client_update` is forced on a new build.
- Record per README step 6 (log line, `gate.py --advance --changes-only`,
  `tools/audit/commit_state.sh`).

## Checks

Scripts, so no agent has to remember them:
- **`pipeline.sh publish`** runs `tools/dps_report/publish_guard.py` twice. Before anything
  is recorded: every per-build row outside the re-simmed ids must equal origin/master's (a
  stale local `$DASH_DIR` once republished unrelated builds' old numbers): `hydrate` first.
  `DASH_GUARD_SKIP=<reason>` only for a publish meant to change other rows (a text or
  `build_data.py` change). At the end: `stale.mjs` must list 0 stale builds and 0 stale
  Tanking or Healing presets (a tank mode once stayed stale behind a DPS publish).
  `DASH_ALLOW_STALE=<reason>` only when the user scoped the pass to some classes.
- **Before a commit and a deploy:** `changes.py check --strict && changes.py build`.
- **After any merge or pull touching `proto/`** (a pull in the main checkout too: the
  generated files are gitignored, so a pull leaves them stale): regenerate before you build, test or push:
  `PATH=$PATH:$HOME/go/bin protoc -I=./proto --go_out=./sim/core ./proto/*.proto` and
  `make ui/core/proto/api.ts` (the TypeScript protos), then `go build ./...` and the tests
  below.

## Merging (B12)

One branch at a time, merged locally and pushed to master. No PRs.
1. **Order.** Shared sim changes first, then the class branches, those that touch the least
   shared code first.
2. **Merge commits**, not squash or rebase.
3. **Reach check** before merging:
   `git diff --name-only master...<branch> | grep -v -E "^sim/<class>/|^ui/<class>|\.results$|^forever-wiki/|^orchestration/"`
   Read every `sim/core`, `sim/common`, `proto/common.proto` and `tools/database` hunk and
   confirm it is gated (`Env.IsForever()` plus a class-only flag or caller). When a branch
   changes another class's numbers or the user's own presets and gear, hold it and ask.
4. **Stray files:** built binaries at the repo root, audit notes, large files: remove first.
5. **After each merge:** regenerate `assets/database/db.json` / `db.bin` with
   `go run ./tools/database/gen_db -outDir=assets -gen=db` (never hand-merge them); the
   protos when `proto/` changed (Checks); goldens (run the tests, they write
   `*.results.tmp`, then `make update-tests`, and check only the intended values moved);
   `go build ./...`; keep both entries when two classes edited the same
   `tools/database/overrides.go` line.
6. **Test before you push or say "passes":**
   `go test --tags=with_db $(go list ./sim/... | grep -v /sim/web)` (`sim/web` needs a
   built `binary_dist`).

## Report page (B8) and assumptions (B9)

- **Style:** tippy tooltips (showTT / showTip, Alt+click pins), the talent picker, the gear
  pane and character-stats markup, the report tokens (`--color-*`, `--fv-*`, `--cds-*`)
  mapped to the sim UI palette. The summary is the first card on Ranking.
- **Data:** a new dataset needs a `datasets.json` entry and a file in `data/`.
- **Landing:** a local branch from origin/master, merge master in last, every check, push as
  a fast-forward (merge again if it moved), deploy from that master build.
- **B9:** the DASH_ASSUME report switch (`sim/core/report_switches.go`; unset, every knob is
  master's constant); one-at-a-time sims per affected build (full grid with 3 or fewer
  assumptions); the `assumptions` / `assumption_dps` datasets; the Ranking-tab panel.

## B14: BayovCore for our specs

First, in this repo: `node tools/dps_report/stale.mjs --usables` lists the usables files (what
each trinket and consumable is worth on any fight, `docs/usables.md`). Measure each stale one
again with the command `tools/sources/stale.py` names (about 5 min a spec) and commit it, so
the builders below take fresh numbers. B6's list runs already do it for a spec that has one.

**Cloud part**, one Sonnet subagent (≤20 lines: commits, what each builder changed, any
builder that stopped):
1. A fresh clone of bayov/wow `main` (add the repo to the session if it lacks it); read its
   `CLAUDE.md`. A clone has no game client (`.build.info`): the builders then take the
   client version from `WOW_VERSION` (set it to the build being taken in, like
   `WOW_VERSION=1.60.1.71619`), else from the newest version in our generated headers; set
   `FOREVER_SIM=<sim>` too. `jj` isn't installed in the cloud: commit with git.
2. With this repo's master checkout as the forever-sim path, from the wow clone's root:
   `uv run bayovui/build/bis.py <sim>` (BiS lists, and the dungeon ranks Auto Swap reads),
   `uv run bayovui/build/weights.py <sim>` (level 60 weights; never the leveling ones),
   `uv run bayovui/build/rotation.py <sim>` (Enhancement, the Rotation HUD),
   `uv run bayovui/build/reveals.py <sim>`, `uv run bayovui/build/hudspells.py`, and
   `uv run bayovui/build/consumes.py <sim>` (the Raid consumes seeds for each spec). A
   builder that stops is reported, not patched around.
3. Test what changed (`--changed` needs jj, so name the test files of the changed modules:
   `uv run bayovui/test/run_addon.py --quiet core <files>`, plus `bayovui/test/build/test_*.py`
   for the builders that ran), commit only
   the files the builders wrote and push `main`, as the wow repo's `CLAUDE.md` and its `cm`
   skill say.

**BiS page**: one artifact for every spec in "Our specs", with a spec selector ("Phase 1
BiS", slug fd9cf68d-e946-4233-b14e-d5428c5ebf12; Enhancement only until the Warrior and
Priest tabs land). After B6's re-rank is merged, one Sonnet subagent builds it with the wow
clone from step 1: `python3 tools/bis_page/build.py --spec <spec> --out tmp/bis_page/out/<spec>
--wow <wow clone> --live-files <the live artifact's file list>` per spec (`tools/bis_page/README.md`:
`make sim/core/proto/api.pb.go` first in a fresh checkout; first run needs Wowhead and
wago.tools, then about 8 s cached, 15–30 min when its sims rerun). It checks the build
against the live page with `compare.py` and `screenshot.sh`, and hands back the out folder
and the differences. The main session republishes the same artifact with the manifest's files,
removing the listed ones in the same publish.

Then set state.json `bayovCore` (`simCommit`, `wowCommit`, `date`).

**PC hand-off**, given to the user as one list at the end of the pass:
1. `uv run bayovui/build/deploy.py forever`
2. `/reload` in game
3. `/update-data` for the client-fed data (classspells, healranks, hudspells, buffranks,
   enchants, consumables, usebuffs, raidloot)
4. `/update-stat-weights` for the Enhancement character
