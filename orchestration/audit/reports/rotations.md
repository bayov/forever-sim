# Rotations and resources: pass 92

- Master: bebbff3ab (last audited c71804655). Client 1.60.1.71139. Result: quiet.

## What changed

| File | Change | Reaches presets |
|---|---|---|
| sim/core/racials_forever.go | Touch of the Grave: area casts (Consecration, Blizzard, Rain of Fire) no longer roll | Undead paladins (Consecration line) |
| sim/shaman/windfury_weapon.go | comment only (log evidence for 20%) | no |
| Level 60 APLs | `apl_logic_diff.py c71804655 bebbff3ab`: 0 APL files touched | - |

## Check

Consecration lost its Touch of the Grave roll, so its value to the Undead paladins was re-measured:
drop the Consecration line (`priorityList[3]`, spellId 20924, mana >= 20%) vs keep it.
Paired, 20k iterations (8x2500), CLI at bebbff3ab, B = no Consecration:

| Preset | Seed set | 120 s | 180 s | 300 s |
|---|---|---|---|---|
| paladin__level_60 | 1e6 | -88.9 ±0.6 | -89.9 ±0.4 | -88.1 ±0.4 |
| paladin__level_60 | 2e8 | -89.2 ±0.6 | -89.0 ±0.5 | -88.3 ±0.3 |
| paladin__level_60_sub_holy_undead | 1e6 | -92.9 ±0.7 | -93.2 ±0.5 | -93.1 ±0.2 |
| paladin__level_60_sub_holy_undead | 2e8 | -92.3 ±0.6 | -92.5 ±0.3 | -92.7 ±0.4 |

Baseline at 180 s: 957 / 1020. Consecration stays well worth its line; no rotation change needed.
Shared run vs published: paladins +3 to +4 DPS, consistent with the freed 15 s cooldown going to swings.

## Open findings

rotations-20261126-3 and rotations-20261112-1 untouched by this range; still open.

## Optional

None this pass.
