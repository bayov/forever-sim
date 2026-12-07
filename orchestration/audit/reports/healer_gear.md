# healer_gear report, pass 28, master d20ea619

Changed: druid and shaman Resto lists, their four requests, shaman Alliance set, phase0_specs.json (re-rank 1478d1f80, 9b910ab67).

| spec | list score | faction | requests wear set | synthetic | excluded/out picks |
|---|---|---|---|---|---|
| druid_restoration | 146.81 (sim f4ee23635cbf, 12-07) | Horde | yes (tank, raid) | no | none (22659, 275977 gone) |
| shaman_restoration | 145.74 (sim 77b601fa189b, 12-07) | Horde | yes (tank, raid) | no | none; legs Ironfeather 252486 user-skipped, not picked |

- Alliance shaman set differs from Horde in one slot only (index 6: 272097 -> 20717).
- phase0_check: druid -3.7% and shaman -3.1% off the Healing bench (bench dated 12-05, stale vs the new lists); paladin_holy -2.1% (existing finding -20261126-1, evidence added).
- Resolved: -20261206-1 (Watcher signet), -20271127-2 (Medallion of the Dawn).
- Not hand-checked: per-piece sources and relic effects for the new lists (not sim'd; no sims this pass).
