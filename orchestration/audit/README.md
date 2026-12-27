# The audit loop

The DPS report's auditors (results, rotations, gear, consumables, mechanics, fairness,
and client updates for each new Forever build). The loop is **no longer scheduled** (last run
2026-12-09): the `dps-report` skill runs it on demand at the end of a pass that changed sim
inputs (its B5), with `gate.py --changes-only` and only the auditors due, never `--force` for
all. Every pass is a fresh subagent that reads everything it needs from this directory, so no
auditor carries a growing context from pass to pass.

Why: on 2026-10-17 the seven auditors lived in their own long-running sessions with 150k to 700k
tokens of context each. Every wake re-read that context, so a quiet "nothing changed" pass cost
$2 to $6, and the auditors cost about $85 a day while nothing moved (token audit:
`.agents/skills/token-audit`). A fresh pass starts from about 40k tokens.

## Pieces

| Path | What it is |
|---|---|
| `auditors.json` | The registry: each auditor's watched paths, outside sources, model, whether it sims, and the docs it owns. |
| `PASS.md` | The protocol every pass follows: what it may touch, how it reports, how it keeps its context small. |
| `passes/<id>.md` | Each auditor's pass, step by step: what to check, the commands, the tolerances, what's settled. They started as the handoffs the long-running auditor sessions wrote when they were retired (2026-10-17). |
| `state/<id>.json` | What each auditor last audited: master commit, client build, pass number, result, baselines. |
| `findings/<id>.md` | Each auditor's findings: open ones on top, resolved ones below. This replaces messages to workers and the orchestrator. |
| `reports/<id>.md` | The latest pass report per auditor, overwritten each pass. |
| `ref/<id>/` | Small reference outputs a pass compares against (sim summaries, budget tables). |
| `log.md` | One line per pass, newest last. |
| `ROUTINE.md` | The retired routine's prompt and settings, for bringing it back. |
| `tools/audit/` | The scripts: `gate.py` (who is due), `setup.sh`, `build_cli.sh`, `run_reqs.py`, `compare_runs.py`, `commit_state.sh`, and per-auditor helpers in `tools/audit/<id>/`. The client tables and the newest build come from `tools/sources/wago.py`. |

The role briefs (what each auditor is for, at length) stay where they were:
`orchestration/auditor_*.md` and `auditors_common.md`. A pass reads them only when its
`passes/<id>.md` says to; the sections there about messaging workers, sessions and 45-minute passes
no longer apply.

## A run

This is what a pass does, start to finish (a dps-report pass runs steps 2 and 4 to 6 with
`--changes-only`, and its sim passes read the report's fresh outputs instead of step 4's run:
the skill's `reference.md` "Auditors"). Run every command from the repo root.

1. **Set up.** `git fetch -q origin --prune && git checkout -q -B audit-run origin/master`, then
   `source tools/audit/setup.sh`. Work on that throwaway `audit-run` branch: never on the checkout's own
   `master`, which can be a stale copy that has diverged from `origin/master` (that stopped the first test
   run). Leave any other local branches and commits alone. If the repo isn't checked out, or
   `git push --dry-run origin HEAD:master` is refused, reply in one line saying which and stop.
2. **Gate.** `git fetch -q origin --prune`, then `python3 tools/audit/gate.py --changes-only` (a short table) and
   `python3 tools/audit/gate.py --changes-only --json > $AUDIT_WORK/gate.json`. It needs no model: due means a
   watched file changed on master since that auditor's last pass, a newer client build appeared on
   wago.tools, or (without `--changes-only`, for a scheduled loop) a periodic check is due (see `auditors.json`).
3. **Nothing due.** Run `python3 tools/audit/gate.py --advance`, then
   `tools/audit/commit_state.sh "Audit loop: quiet run"`, and reply with one line:
   `Audit loop <UTC time>: nothing due (master <sha>).` Stop.
4. **Shared sims.** If any due auditor has `"sims": true`:
   - `CLI=$(tools/audit/build_cli.sh origin/master)` (a few minutes; cached per commit);
   - `python3 tools/audit/run_reqs.py $CLI $AUDIT_WORK/runs/master` (all report requests, 20k
     iterations, seed 1);
   - `python3 tools/audit/compare_runs.py --published $AUDIT_WORK/runs/master/summary.tsv > $AUDIT_WORK/runs/vs_published.txt`;
   - **movement check:** `python3 tools/audit/gate.py --movement $AUDIT_WORK/runs/master/summary.tsv` (the table) and
     the same with `--json > $AUDIT_WORK/gate.json`. When no report build moved more than 0.5 DPS against the
     previous shared run, it drops the auditors marked `skip_if_no_movement` (rotations, fairness, results) unless a
     file in their `always_pass` list changed. Use this new gate output from here on. If nothing is due any more,
     go to step 6 with no passes.
   Every sim pass starts from this run instead of simming the same requests again.
5. **Passes.** For each due auditor, start a subagent (the Agent tool) with the auditor's `model`
   from the gate output and this prompt, filled in:

   > You are the <title> auditor, running one pass of the forever-sim audit loop. Read
   > orchestration/audit/PASS.md, then orchestration/audit/passes/<id>.md, and do the pass.
   > Why you're due: <reasons>. Changed files: <files>. Master: <sha>. Shared sims (if any):
   > CLI <path>, run $AUDIT_WORK/runs/master, comparison $AUDIT_WORK/runs/vs_published.txt.
   > Reply in at most 10 lines.

   Passes without sims can run side by side in the background. Run sim passes one at a time:
   they share the CPUs. When gear, tank_gear and healer_gear are due together, one subagent runs the
   three pass docs as one pass.
6. **Record.** For each pass, append one line to `log.md`:
   `<UTC date time> | <id> | pass <n> | master <sha> | <quiet / N new findings / error: ...> | <one-line summary>`.
   Skipped auditors get no log line. Then `python3 tools/audit/gate.py --advance` (moves the auditors that weren't
   due), adding `--movement $AUDIT_WORK/runs/master/summary.tsv` when step 4 ran so the skipped ones move too. When
   step 4 ran, also `mkdir -p orchestration/audit/ref/shared && cp $AUDIT_WORK/runs/master/summary.tsv orchestration/audit/ref/shared/summary.tsv`:
   it is the baseline the next movement check compares against. Then
   `tools/audit/commit_state.sh "Audit loop: <ids> (<N> new findings)" <owned docs of the auditors that ran>`,
   ending the commit message with your session's attribution trailer. Never commit anything else.
7. **Reply.** 2 to 4 lines to the session that started the pass:
   - which auditors ran and why, in a few words (and which were skipped because nothing moved);
   - the new findings, one line each with severity, or "no new findings"; a finding marked `needs: user ruling` leads
     with "Needs your call:" so it reaches the user, not just the findings file;
   - when there are new findings, a link to them:
     `https://github.com/bayov/forever-sim/blob/master/orchestration/audit/findings/<id>.md`.

   Don't message other sessions, don't schedule anything, and don't act on findings: fixing them is
   the orchestrator's job (`.agents/skills/dps-report`, block B13).

## Running a pass by hand

From any session: `source tools/audit/setup.sh`, then follow steps 2 to 6 with
`gate.py --force <id>`. To try a new pass doc without committing, skip `commit_state.sh` and
`git checkout -- orchestration/audit` afterwards.

## Changing the loop

- **A new auditor:** add it to `auditors.json`, write `passes/<id>.md` (copy an existing one's shape),
  add `state/<id>.json` with `{"last": {"master": "<sha to start from>"}}`, and `findings/<id>.md` with
  the two headings. The next run picks it up.
- **Watched paths:** edit `watch` / `exclude` (git globs). `python3 tools/audit/gate.py` shows the
  effect right away.
- **Cadence:** none; a dps-report pass runs the gate at its end. `ROUTINE.md` has the settings to
  schedule it again.
- **Pausing one auditor:** set `"enabled": false` in `auditors.json`.

## Keeping passes cheap

These rules are in `PASS.md` for the passes; they apply to any agent session in this repo:

- **Start fresh.** A pass, a fix or an investigation starts in a new session or subagent with a
  short written brief. Don't keep a session alive to "remember" things: write them to the repo.
- **Keep big output out of the context.** Sim results, logs, diffs and tables go to files under
  `$AUDIT_WORK`. Read summaries (`compare_runs.py`, `head`, `grep`), never whole result JSON or
  combat logs.
- **Message only when it matters.** Findings go to `findings/<id>.md`. Nothing is sent to other
  sessions, and quiet passes write one log line.
- **Pick the model for the job.** Mechanical passes (results, gear, consumables) run on Sonnet. Passes
  that judge mechanics or balance (rotations, mechanics, fairness, client updates) run on Opus.
