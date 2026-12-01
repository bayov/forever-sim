# Healer mechanics, pass 37

- Master: c4c24b0243 (from b014dfa861). Run: 2026-12-01T18:50:04Z. Result: quiet.
- Client: 1.60.1.71139 (wago latest), unchanged.

## What changed

| Commit | Files | Healer effect |
|---|---|---|
| 009e4425a weapon swaps keep each weapon's imbue | sim/shaman/{flametongue,frostbrand,rockbiter,windfury}_weapon.go, weapon_imbues.go | None. New `imbueTargets` returns the worn weapon for the hand (same as the old MH/OH checks) and adds swap-set melee weapons only when ItemSwap is enabled. Restoration shaman (`sim/shaman/restoration/restoration.go:32`) applies one MH imbue with no item swap, so its TempEnchant is set exactly as before. |
| 8fbc28c5b, a4b5e0d38, 8e4abf324, b5fc2cc05, c4c24b024, 4b4787f02 | notes, rotopt, bis, log audit, TASKS | None (no heal, talent or engine code). |

## Engine and spells

No heal, healing talent, healing engine or raid damage file changed; verdicts in `ref/healer_mechanics/verdicts.md` stand.

## Findings

No new findings. Open: -19 (Oath of Light 60 min), -18 (Genesis reaches Tranquility), -17 (Mana Well MP5 scaling), -11 (Riptide cost), -10 (missing tests); none fixed in this range.
