# Results pass (quiet), master 30f899428e

- Watched changes since 371d54dfb: ui/enhancement_shaman/presets.ts and ui/tank_warrior/presets.ts (leveling plans and comments only, no DPS-mode data), ui/dps_report/data/builds.json (report regenerated, 6cc4ed021).
- No change in sim/, proto/, mksettings, database or requests (cce938b4b and 241f2fde0 touch only leveling presets).
- Shared 20k seed-1 run (68 builds) vs builds.json: 14 differ by more than 0.5, largest 1.1 (paladin level_60-duty-crusader -1.1, warrior arms +1.0, frostfire +1.0); all within 20k noise. 45 builds moved in builds.json versus the previous one, matching the re-sim.
- runs/vs_published.txt (46 moved, +3 to +6) looks like the pre-regeneration comparison; it is not consistent with builds.json or the metas' current numbers, so I did not use it.
- Open: results-20261203-1 (Enhancement rings/boots) unchanged.
