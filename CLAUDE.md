# forever-sim

- Merge finished work into `master` and push it without asking, with no PR (user ruling, 2026-10-28). A session told to
  develop on another branch still pushes there too, then fast-forwards or merges `master` to it.
- When a change touches the DPS Report (`ui/dps_report/`, `ui/scss/dps_report/`, or the sim UI code it uses, such as the
  events view and the replay), deploy it after the merge: `make dps-report-deploy`.
- The BiS work of the user's own specs goes to the sessions in `docs/spec_sessions.md` (skill `spec-bis`).

## Where to work

Several sessions work on this repo at once, so each one that changes files works in a git worktree of its
own, never in `~/projects/forever-sim` itself:

```bash
git -C ~/projects/forever-sim fetch origin master
git -C ~/projects/forever-sim worktree add --detach ~/workspaces/<name> origin/master
```

Commit and push with the `cm` skill. When the work is on `origin/master`, remove the worktree with
`git -C ~/projects/forever-sim worktree remove ~/workspaces/<name>`. It refuses while files are uncommitted,
so look at those before you force it. A cloud session's clone is its own already.

Folders in `~/workspaces` with a `.jj` and no `.git` are jj workspaces from before 2026-12-31, when we moved
back to git. Make a new worktree rather than work in one.

## One place for each fact

A fact or a rule lives in one place: a number from the game, a formula, a talent build, a
boss, a ruling. This repo and the user's addon repo (`bayovui`, in the World of Warcraft
folder) count as one system for this. A second copy works on the day it's written, then one
of the two changes and nothing fails.

- Before you type a game fact or write a helper, search both repos for it and use the one we
  have. When it nearly fits, make it shared rather than copy it.
- Read it, don't retype it: the client's tables, `presets.ts`, the DPS Report's requests, the
  sim's own functions. Text in a report or a doc that repeats a number goes stale the same
  way, so generate it or link to where it is.
- When a copy can't be avoided, name its source on the line above, and add a check that
  fails when the two differ.
- When a ruling in `docs/user_rulings.md` changes how something works, find every page, tool
  and data file that follows the old one in the same change.

## Keep the context small

Every call reads the whole conversation again, and those reads were most of our spend in
the token audit of 2026-11-03. A session at 250k costs about five times as much per call
as one at 50k. So by default, hand work that brings in a lot of text to a subagent, and
keep only its result in your own context:

- Anything that reads or produces a lot goes to a subagent (the `Agent` tool): reading
  across many files, combing a log, comparing two codebases, sim runs, test runs, builds,
  scrapes, big JSON from a tool. Ask it for the conclusion and the paths and lines that
  back it, not the raw output. Use `model: sonnet` (or the `Explore` agent) for reading and
  running, and Opus for the design, the hard debugging and the final edit.
- Do it yourself only when it's small: a file or two you're about to edit, a command whose
  output is a few lines. When you run something with long output yourself, send it to a
  file (`> out.txt 2>&1`) and read only what you need with `tail`, `grep` or `sed -n`.
- A subagent may start subagents of its own when its work really splits: independent parts
  that can run at once, or a big read it doesn't need to keep. Otherwise it does the work
  itself. Never pass a whole task down to one agent, since that adds a level that only
  waits, and never go more than two levels below the main session. Each agent's brief
  says what it must hand back.

## Waiting on workers

A session that runs workers (cloud sessions or background agents) waits for their messages:
a hand-back or task notification wakes it. Don't poll them, since every wake re-reads the
whole context: a wake every 15 minutes for two days is about 200 turns. Schedule at most
one fallback check-in, 60 minutes or more ahead, in case a worker hangs, and have it read
`get_session` before any transcript.
