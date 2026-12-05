# Class tuning round, December 4 and 7: worker notes (2026-12-05)

Brief: `briefs/class_tuning_1205.md`. Blizzard's post, verbatim: `class_tuning_1205_post.txt` (t/2438971, Kaivax,
2026-12-04). The Hunter lines are live (hotfix post t/2403040/19, Dec 4); every other line goes live Monday Dec 7
and is in no data yet. Model them now from Blizzard's word (standards 41), under Forever only, like the other
hotfix rules. Tier 1 3P/5P redesign: client 71309, finding mechanics-20261205-3 in
`orchestration/audit/findings/mechanics.md`; the hunter lines are finding mechanics-20261205-1 and ledger rows
SHR-HF-23/24, HUN-HF-13 to 17 (`orchestration/update_ledger.md`, build 71309 section).

## Rules for every worker

- Read CLAUDE.md (keep context small: send long output to a file and read only what you need).
- "Approximately": use the exact value from hotfix rows or a log if one exists, else Blizzard's figure. Hunter
  tracker values: Arcane Shot rank 8 280 -> 196 (x0.7), Summon Hawk 108 -> 81 (x0.75). For a figure with no
  exact value, add a bullet to notes.md "Need to Verify" under your class's section: the assumed value and what
  would settle it (a hotfix row, a log of the ability after Dec 7).
- Comments name the source: "Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7" (or "live Dec 4" for hunter).
- Update the class doc (`docs/` or wherever the class's mechanics are written up) where it states the old value.
- Step 1 (sim logic): one test per post line, `go test ./sim/<class>/... ./sim/core/...` green. Commit on your
  worktree branch with the trailer the coordinator gives. Push nothing, don't touch master or the report data.
  Hand back under 200 words: branch name, commit(s), each line and how it landed, tests, Need to Verify items,
  anything you could not model and why.
- Step 2 (re-tune and re-sim) comes in a later brief, on the merged master.
