# Shared brief for the tank/heal fix-plan designers

The user asked: "Make a plan using multiple subagents to decide what should be fixed and how,
and decompose into tasks multiple implementors can work on."

Inputs (read them first):
- /tmp/claude-0/s/770519810663/scratchpad/tankheal/tank_compare.md  (tank gaps vs Warcraft Logs, data in tank/)
- /tmp/claude-0/s/770519810663/scratchpad/tankheal/heal_compare.md  (healer gaps vs Warcraft Logs, data beside it)
- Repo: /home/user/forever-sim (master). CLAUDE.md, docs/tank_sim.md, docs/healing_sim.md, docs/tank_*.md,
  docs/healing_*.md, tools/tankscore, tools/healscore, tools/tankbench, tools/healbench, tools/dps_report/tankheal.py,
  tools/encounters/. The new compare tools: tools/warcraftlogs/wcltanks.py, wclheal.py, tools/wclsim/{tanks,healers}.go.

Standing rules of the project that bind the plan:
- The DPS presets play ideally ("the sim plays perfectly"); the logs are evidence for game RULES and for what
  players choose, not a target to calibrate execution down to, unless the user rules otherwise. Flag any case
  where you think tanks/healers should differ and why, as a question for the user.
- Earlier user rulings are in the docs' "user's rulings" sections and "Open decisions": respect them; anything that
  would overturn one is a question for the user, not a decision.
- Changes touching the DPS Report get re-simmed (regenerate-dps-report skill, report hashes in
  sim/testdata/report_hashes.txt) and deployed. The report's Tanking and Healing modes are currently stale.
- Sim rule changes need a source by tier (client data / Forever measurement > guides) and tests.
- WCL key: 1000 points/hour shared by everyone; cache in ~/.cache/forever-sim/wcl/ is free.

Your job is design, not implementation. You may read anything and run sims/tests to check a hypothesis
(do it in your worktree; copy the gitignored sim/core/proto/*.pb.go from /home/user/forever-sim/sim/core/proto/
first). Commit nothing, push nothing. Keep your own context small: Sonnet subagents (model: sonnet) for big
reads/runs, at most one level below you.

For EACH gap in your area decide one of: FIX (rule/data bug), RETUNE (preset/rotation choice), MODEL (new
mechanic or knob), DOCUMENT (known, keep), or ASK (needs a user ruling: give the options and your
recommendation). Say why, with the evidence (n, numbers) and the code locations (file:line).

Then decompose the FIX/RETUNE/MODEL work into implementation tasks, each one a unit a separate implementor
(an agent in its own worktree) can do. Per task:
- id (your prefix + number), title, one-paragraph spec of the change
- files it owns (to avoid two implementors editing the same file; name shared files explicitly)
- depends on (task ids, including other areas' if you know them), and what it blocks
- how to verify (tests to add, sims to run, the log number it should land near)
- size (S/M/L) and whether it changes the DPS Report's numbers
Order the tasks into waves (what can run in parallel).

Write the full design to /tmp/claude-0/s/770519810663/scratchpad/tankheal/plan/<AREA>.md.
Hand back under 700 words: decisions per gap (one line each), ASK questions with your recommendation,
the task table (id | title | owns | depends | size | report?), and the path.
