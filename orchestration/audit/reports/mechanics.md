# mechanics: pass 116, master c4c24b024 (2026-12-01)

## Moved since b014dfa86
- 009e4425a "sim: weapon swaps keep each weapon's imbue, effects, PPM and use rules" (core attack.go, character.go,
  consumes.go, item_swaps.go, major_cooldown.go, apl_actions_misc.go, spell.go; common item_effects.go,
  itemhelpers/weaponprocs.go; shaman imbues). Only sim commit; no mksettings change.
- c4c24b024 TASKS.md: daily update logged server pushes 114450-114510 (Wrack flag, Muculent Rot, Band of Don, cosmetic
  items); none touches a shared mechanic the sim models. No forever-update merges.

## Checked
- Non-swap paths keep their values: `imbueStats` carries the old wizard / mana oil numbers (Forever healing parts
  included), `imbueWeaponDamage` the old 6 / 8 stone damage with the same feral gate; `NewItemPPMManager` resolves the
  same `GetProcMaskForItem` mask; Shadow / Frost Oil now also require the worn weapon to carry the oil, which the main
  set always does (Imbue set where the oil is applied, consumes.go:134-138).
- New swap rules: 30 s use cooldown on equipping a weapon (tier 3, Classic rule); in-combat swap takes a GCD and the
  Pummeler's haste ends when it comes off (user rulings 2026-12-01). Settled, recorded in verdicts.md.
- Swap-set weapons now register their item effects; procs and uses are gated on wearing them, but an item effect that
  isn't a PPM proc or a use would run from the bags. No report request sets `itemSwap`
  (`grep -il itemSwap tools/dps_report/req/*.json` is empty), so no report number moves. Not filed.

## Current state
- Client: 1.60.1.71139 still newest (gate).
- Blizzard: t/2360696 (8 posts, last 2026-11-04) and t/2403040 (last post 16, 2026-11-25 23:25) unchanged; blue
  tracker's newest Forever post is still Kaivax 2026-11-25 23:25 (newer posts are retail Midnight).

## New findings
None.
