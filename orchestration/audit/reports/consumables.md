# Consumables pass 140 (master 53e763eba)

Findings: none new.

## Verified
| Moved file | Change | Result |
|---|---|---|
| ui/hunter/presets.ts | comment only (pet speed assumption now "settled by logs") | nothing to check |
| ui/warrior/presets.ts | comment only (Rend AP) | nothing to check |
| orchestration/standards.md | rules 23, 27, 28 wording (settled by logs 2026-12-09) | no buff, consumable or enchant text |
| tools/dps_report/assumptions_def.py | seven settled rows removed (dot_live_ticks, haste_gcd, warr_*, pal_soc_*, hunter_pet_speed, sham_mw_ppm, druid_bite_miss, wf_totem_nodamage) | none buff-related; hunter_tsa_hm_rank kept |

- changes.sh: no other watched path moved on master. Class branches listed as ahead are stale copies (gotcha 1), not audited.
- scan.sh on master: banned list shows only Phase 0 sets wearing 2544 / 1248805, already open as consumables-20261205-1. Counts differ from the 2026-10-17 baseline file (minor-armor 3, no Salvation line in main.go, Enhancement raid has no Flametongue); debuffs.go and mksettings did not move since the last pass, so these are old, not new.
- wago latest: 1.60.1.71346, same as last pass.

## Open items
The four open findings in findings/consumables.md stand (rogue poison order, TSA/HM text, standards 7, Ferocity stacking). The assumptions_def.py text for hunter_tsa_hm_rank is still unfixed.
