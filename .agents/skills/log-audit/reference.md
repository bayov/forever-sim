# Log audit reference

## Characters

The tools know each character by GUID (`Player-4620-01872808`). Names in the digest and
reports (`Name-Realm (GUID)`) are only for reading: the log's name format changes and two
characters can share a name. When a window or script can't find us, look at the "mine" unit
flags and GUIDs in the log, not names. BayovCore writes the GUID into history records since
2026-10-16. Details: `tools/logcheck/README.md`, "The character".

## How windows are cut

- At talent and level changes in the history (not gear swaps, which the report follows, and not
  skill ups, which it warns about), item level changes on our casts the history missed, each
  logout and `/reload`, and
  breaks over 30 minutes between fights.
- Windows under 60 of our attacks on mobs are skipped, so a leveling character's first windows
  mostly are. So are windows of a class logcheck doesn't sim (priests and warriors). A character with no history waits until its log has been quiet 30 minutes.
- Logs from 2026-10-10 to 10-12 predate the history: they use pasted exports, mostly have
  `change` flags, and stay in the ledger as a baseline.
- An archived log with no waiting windows goes in `~/forever-logs/audit/settled.json` with its
  raw size, and later audits skip it unless it grew. The ledger keeps the plain name
  (`WoWCombatLog-*.txt`) for archived (`.txt.xz`) and staged logs alike.
- Details: `tools/logcheck/audit.go`.

## Game folders

`tools/combat_log/archive.sh` stages logs from, and `history.py` reads history from, the game
folders in `FLAVORS`: `_forever_`, the only client we play. The combat log archive is
`~/wow-combat-logs/<client>/` (the wow repo's `/sync` fills it). logcheck reads its `forever/`
and `classic_beta/` folders, plus the staged copies in `~/.cache/forever-sim/live-logs/<client>/`
(`tools/logcheck/logs.go`).
