# Consumables pass 128, master dcd34ff4c

Findings: consumables-20261205-2 (low, stale +100/+143 text for Trueshot Aura / Hunter's Mark).
Still open: consumables-20261205-1, 20261202-1, 20261125-2.

## Verified (b15ab7057..dcd34ff4c, 4 watched files)
| file | change | result |
|---|---|---|
| sim/core/buffs.go | Trueshot Aura ranks 18/32/45/68/90 (was top 100) | matches Blizzard 2026-12-04 note; tests agree |
| sim/core/debuffs.go | Hunter's Mark ranks 16/37/62/90 (was top 143) | same; order kept, top rank cast |
| ui/mage/presets.ts | comment only | none |
| ui/warrior/presets.ts | comment only | none |

scan.sh: banned list shows only the known Phase 0 Revelation / Arcanum of Focus hits (finding -1); minor-armor count 3 (known, 20261125-2); totem lines unchanged. No new client build (71309 still latest per gate).
