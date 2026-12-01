# Consumables report, pass 119

Master 9c69e1c64 (previous audited 56d0bfbc3). changes.sh: watched-path change is `sim/common/enchant_effects.go` (+ its Revelation test). The diff is the Revelation weapon effect following Blizzard's 2026-11-25 hotfix (area spell rolls once per wave; a channel's first tick spends the charge). It is a mechanic, not a consumable, buff or enchant value, so nothing to check against the client tables. No presets, mksettings, consumes, buffs or debuffs moved. Client still 1.60.1.71139 (wago probe).

scan.sh: its "banned" block lists Revelation 1248805 and Arcanum 2544 in Phase 0 gear sets (gear pass owns those); not new. The pass doc's "Revelation only on the shamans" line looks stale against the Phase 0 sets, left for the orchestrator to confirm.

Result: quiet. Open findings unchanged: 20261125-2, 20261125-1, 20261110-1.
