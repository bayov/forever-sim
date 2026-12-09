# Consumables pass 141 (master bdc5bc098)

Findings: none new. Open findings unchanged.

## Verified
| Moved file | Change | Result |
|---|---|---|
| orchestration/standards.md | one line, rage from damage taken wording | no buff, consumable or enchant text |
| tools/dps_report/assumptions_def.py | nine settled rows removed (flurry_batch, orc_bf_weapon, lock_pet_crit, warr_uw_queued, warr_rs_landed, warr_dt_rage_mods, druid_ooc_rate and others) | none buff-related; hunter_tsa_hm_rank still present (oil_proc_damage was already gone before this pass) |

No change to sim/core consumes, buffs, debuffs, totems, sim/common, presets.ts, level60 gear, mksettings or forever_enchants.go since the last pass.
Wago latest probe: 1.60.1.71346 (no new build). scan.sh banned list shows only the Phase 0 gear sets (gear pass owns legality), same as before.
