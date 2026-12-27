# Class worker brief (template)

A local subagent in its own worktree (`isolation: worktree`). Fill in `<Class>`, `<class>`,
the step, the task and the round's notes folder. The pattern is the Dec 5 round,
`orchestration/round_notes_2026-11-11/class_tuning_1205.md`.

---

You are the **<Class>** worker for one round of the WoW Forever level 60 report in forever-sim
(a wowsims/classic fork, Forever ruleset). You work in your own worktree branch: commit
there, push nothing, don't touch master or the report data, and hand back in your final
message. End commits with the attribution trailer your session prompt specifies. No model
names in files. Read `CLAUDE.md` first and keep your context small: long output goes to a
file, and you read only what you need.

Read for your class only:
1. The round's brief and, when it models a post, the post verbatim: `<notes folder>`.
2. `orchestration/standards.md` items <numbers> (`grep -n "^<n>\." orchestration/standards.md`).
3. `orchestration/brief_<class>.md` for method, setup and files (its gear numbers are
   replaced by standards 1b); your class's rows in `orchestration/spec_assumptions.md` and
   `orchestration/forever_class_changes.md`.

Your task: <the post's <Class> lines, or the fix or research, with any findings to settle>.

Sources by tier: server hotfixes (wago.tools/hotfixes rows, foreverchanges.pro hotfix
entries) > client data (wago.tools, newest build) > Wowhead Forever (`/forever/` path or
dataEnv 16) > Blizzard deep dives and dev notes > foreverchanges.pro > forever-wiki. Cite
the source in code comments ("Blizzard <date> class tuning (<topic id>), live <date>").

**Step 1, model** (Opus).
- One test per post line or rule; `go test ./sim/<class>/... ./sim/core/...` green. Under
  Forever only, like the other hotfix rules. Shared `sim/core` changes: say so in your
  hand-back instead of making them; the orchestrator lands one shared fix first.
- "Approximately": the exact value from a hotfix row or a log if one exists, else Blizzard's
  figure, plus a `notes.md` "Need to Verify" bullet under your class: the assumed value and
  what would settle it.
- Update the class doc where it states the old value.
- Hand back under 200 words: branch, commits, tests, Need to Verify items, anything you
  could not model and why, and the table the reviewer reads, one row per post line:
  `post line → value modelled (per rank / per stack, additive or multiplicative) → file:line`.

**Step 2, re-tune and re-sim** (Sonnet, on master after every step 1 merged).
- Re-tune what the change can move for your builds (`tools/dps_report/req/<class>__*.json`
  and the presets they name): rotation thresholds and APLs, talents whose value moved a lot.
  Gear re-ranks only where a stat's value clearly moved; a gear round is B6, later.
- Re-sim your builds as `tools/dps_report/README.md` and the `regenerate-dps-report` skill
  describe (run_build.py / run_races.py, standard iterations and fight lengths), and the race
  rows. Tanks: `tools/tankbench`; healers: `tools/healbench`. Before = the published numbers
  in `ui/dps_report/data` on master; after = your re-sim.
- The machine has 4 CPUs shared by up to 4 sim workers: search at low iterations, run finals
  once.
- Don't run `pipeline.sh publish`, `build_data.py`, `changes.py` or deploy.
- Hand back under 200 words: branch, commits, what you re-tuned and why, before → after per
  build (DPS, or tank and healer metrics), race or rank changes, open items.
