# Consumables pass 132 (master ba4bd132d, client 1.60.1.71309)

## Findings
No new findings. New evidence on consumables-20261205-2: hotfix push 114597 ranks (Trueshot 15/30/45/65/90, Hunter's Mark 15/35/60/90) landed in 61e81e82d; assumptions_def.py:348 still lists the old Trueshot ranks.

## Verified
| Item | Result |
|---|---|
| buffs.go / debuffs.go | only lower-rank values and comments moved; rank 5 / rank 4 stay 90; ledger SHR-HF-23/24 agree |
| forever_dungeon_sets.go | foreverOnCast skips a duplicate aura label; no consumable effect |
| Phase 0 gear (ele, enh, hunter, mage, lock, warrior) | no enchant ids new to the sets; warrior fury_alliance is new and matches the horde set's enchants (items differ only in faction pieces) |
| presets.ts, mksettings, consumes.go, forever_enchants.go | unchanged since last pass |
| scan.sh | banned list only the known Phase 0 2544 / Revelation hits (open finding consumables-20261205-1); tank and warden sets out of scope |

## Open items
Findings file Open section (rogue poisons mismatch, standards/assumption text, flasks, etc.) unchanged apart from the evidence above.
