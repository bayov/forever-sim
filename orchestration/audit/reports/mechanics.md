# mechanics: pass 115, master 9c69e1c64 (2026-12-01)

## Moved since 56d0bfbc3
- 9c69e1c64 "Revelation: the 2026-11-25 hotfix" (`sim/common/enchant_effects.go`, test, notes.md). Only sim commit;
  no mksettings, TASKS.md, update ledger or forever-update merges.

## Checked
- The diff against mechanics-20261126-5 and Blizzard's November 25 hotfix text (tier 1, t/2403040/16):
  - "rolls once per wave": a `(spell, time)` wave key; the first landed, damaging hit of a wave decides (rolls nothing
    if it crits, as `rolls` excludes crits). Buff activation and spending are deferred to the end of the moment, so the
    wave that gave it doesn't crit by it and every target of the wave that spends it does.
  - "no longer affects the entire duration of channeled spells": the `heldBy` hold is gone; a channel's first periodic
    tick (Blizzard, Mind Flay) or missile hit (Arcane Missiles) spends the charge; a mid-channel charge goes on the next tick.
  - Matches both halves of the proposed fix. Finding moved to Resolved.
- Left open (verdicts.md "Open items"): the crit-first-hit wave rule, and that a non-APL buffed spell hit (an item proc)
  during a buffed channel spends the charge, which it doesn't outside a channel. Rare, unmeasured, not filed.
- `go test ./sim/common -run Revelation` didn't run here (proto package not generated in this checkout); not measured.

## Current state
- Client: 1.60.1.71139 still newest (`wago.py latest --probe 300`).
- Blizzard: t/2360696 (8 posts, last 2026-11-04) and t/2403040 (14 posts, last 2026-11-25 23:25) unchanged.

## New findings
None.
