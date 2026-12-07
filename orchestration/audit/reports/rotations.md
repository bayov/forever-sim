# Rotations and resources: pass 102

- Master: aae89c250 (last audited d20ea619b). Client 1.60.1.71309. Result: quiet (no new finding).
- Gate: sim/shaman/talents.go, sim/testdata/report_hashes.txt, tools/rotopt/{bis_phase0.sh, item_pool.json, phase0_content.json, phase0_specs.json}.

## What I checked

| Check | Result |
|---|---|
| `apl_logic_diff.py d20ea619b aae89c250` | 0 APL files touched |
| sim `.go` changes | `sim/shaman/talents.go`: comment only (Maelstrom Weapon / Brain Hacker note, wowsims/forever comparison) |
| req changes (paladin, warlock, druid gear re-ranks) | Equipment only; no embedded rotation changed, no trinket slot (items 12, 13) changed |
| report_hashes.txt | Moved with the gear re-ranks, not with rotations |

No sim change the presets reach, so no regress or A/B run was needed.

## Open findings (unchanged)

- rotations-20261206-1, rotations-20261205-1, rotations-20261204-1: still open; nothing in this range touched them.

## Optional

None this pass.
