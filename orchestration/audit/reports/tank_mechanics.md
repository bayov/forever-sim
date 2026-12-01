# tank_mechanics pass 39 (2026-12-01, master c4c24b024)

Why due: 6 watched files changed since pass 38 (b014dfa86), all in one commit, 009e4425a
"sim: weapon swaps keep each weapon's imbue, effects, PPM and use rules".

## Get current

| Source | Result |
|---|---|
| Client build (`wago.py latest`) | 1.60.1.71139, unchanged; no verdict reopens |
| `orchestration/update_ledger.md` since b014dfa86 | no changes |
| Blizzard forums (2360696, 2403040, 2404092 JSON) | fetched this time: last posts 2026-11-04, 2026-11-25T23:25, 2026-11-17, all already seen; nothing new since pass 37's read |

## What changed (read in full)

| File | Change | Tank effect |
|---|---|---|
| `sim/core/attack.go` | PPMManager remembers its AutoAttacks, mask and item; `refresh()` rebuilds chances when `AutoAttacks.weaponSwaps` (bumped in `item_swaps.go:224`) moved. New `NewItemPPMManager(itemID, ppm)` takes the mask from the hands holding the item | None without item swaps: `swaps` starts at `aa.weaponSwaps` (0) and never differs, so `refresh` is a no-op. The shield-slam rule (no OH weapon: OH procs at MH speed, wowsims/forever b6ce30c972) and the feral `*SpecialProcChance` paths are unchanged and are rebuilt by the same function on a swap |
| `sim/shaman/weapon_imbues.go` + four imbue files | `imbueTargets` returns worn weapons plus the swap set's melee weapons (shields and held off-hands excluded) | Warden: same targets as before when item swap is off (worn MH; OH only if `HasOHWeapon`, i.e. never with a shield). No Warden preset, gear set or APL enables item swap (`ui/warden_shaman/` only exposes the `itemSwapConfig` slots) |

## Tests

`go test -tags=with_db ./sim/core/... ./sim/shaman/... ./sim/warrior/... ./sim/paladin/... ./sim/druid/...`:
15 packages ok, no failures. New `sim/shaman/enhancement/item_swap_test.go` covers the swap path (Enhancement only).

## Result

Quiet: no new findings. Open findings unchanged: 20261124-4 (Stoneform autocast), 20261124-3 (racial tests),
20261117-1 (Unbridled Wrath and Sunder, user ruling), 20261108-1, 20261107-1. Eureka! scope item stays open.
