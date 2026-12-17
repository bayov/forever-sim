# Phase 1 re-rank after the Dec 14 raid item hotfix (2026-12-17)

Your session prompt names your class, its specs (keys of tools/rotopt/phase0_specs.json) and your branch.

Task: re-rank your class's Phase 1 BiS lists after the Dec 14 raid item hotfix. Server push 114977 raised 305 raid items from ilvl 65 to 68/70/72 (every Tier 1 piece) and re-split stats on 73 more. Master b2382f30e has the refreshed item DB and tools/rotopt/item_pool.json. The worn items that changed, old→new, with the presets wearing each, are in orchestration/dec14_item_changes.md. Master also has the Dec 15 class tuning (Warrior, Paladin, Shaman, Priest lines, gated by core.ForeverDec15Tuning; the report runs with it live) and the Dec 11/14 caster hotfixes.

Follow the previous round's brief, orchestration/round_notes_2026-11-11/briefs/phase1_rerank_1210.md (read it first, with standards 42 and 43, the dps-report skill's B6 in .agents/skills/dps-report/SKILL.md, the tools/rotopt/bis_phase0.sh header, and your class's orchestration/round_notes_2026-11-11/phase1_rerank_<class>.md from that round). The differences this time:
- Step 1 (guides): only re-check guides if a newer Forever Phase 1 guide exists since that round; otherwise keep bis_guides.json.
- Step 2 (recall): run it; every current Phase 1 pick and guide item must land in the shortlist.
- Step 3 (rank): full `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` per spec, starting from the current Phase 1 list. Run up to nproc at once in the background, output to files; wait for notifications, don't poll.
- Step 4 (set trap): redo it — the Tier 1 sets, Spirit of Eskhandar and Scale of the Gods all rose in item level.
- Step 5 (gear sets, faction copies, requests, metas, race rows, tank/healer requests) as written; check each request sims to its list within noise.
- Step 6 (rotation/talents): only where the stat mix moved a lot.
Write orchestration/round_notes_2026-11-11/phase1_rerank_<class>_1217.md: per build the slot changes (old → new item), list dps or score before → after, recall, set trap result, flagged picks (unmodelled effects, hidden or Classic stats, doubtful).

Rules:
- Work on your own branch (named above), from origin/master; merge origin/master often (shared files: phase0_content.json, phase0_enchants.json, race_gear.json, docs/bis_lists.md, bis_guides.json — keep both sides). Push the branch with `git push -u origin <branch>`. Never force-push, never push master, no PR.
- Don't run pipeline.sh publish, commit under ui/dps_report/data, deploy, or run the full report sims. Sim code fixes for your class are fine with a test; shared sim/core changes: don't — note them in your report instead.
- Regenerate your class's goldens (`go test --tags=with_db ./sim/<class>/...` with the update flag the repo uses) and sim/testdata/report_hashes.txt entries for your builds; say which moved.
- Keep your context small: delegate reading and sim runs to subagents (Sonnet reads and runs, Opus judges), at most one level below you.
- Commits end with:
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  Claude-Session: https://claude.ai/code/session_01EL9ji4RXQGmLN4atLp5w9v
  No model names in files.
- Known failures on master: TestForeverBear, TestForeverWardenTank, TestSVSwingGap, TestWarriorWfGate, sim/web setup, compsearch timeout, 6 Python ProbeTests.
- Do NOT use send_message (it is refused). When done, end your turn with the report as your final message (under 300 words): branch and head commit, per build the dps or score before → after, recall, set trap result, real problems. The orchestrator reads it from your transcript.
