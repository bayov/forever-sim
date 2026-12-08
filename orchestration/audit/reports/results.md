# Results pass 135 (master 636fe9e6d)

Quiet. Changes since a557c7f2e in watched paths: bear Max survival gear sets (two json) and ui/feral_tank_druid/presets.ts
(Max survival race Tauren to Night Elf, 2026-12-08 ruling). No change in sim/, proto/, mksettings, database or
tools/dps_report/req, so none of the 68 DPS requests can move.

- Shared run (/tmp/audit-work/runs/master, 20k, seed 1) vs ui/dps_report/data/builds.json: all 68 within 1.24 (largest warlock__destruction 899.84 vs 898.6). No unexplained move.
- vs_published.txt (metas) still shows the known meta lag (results-20261206-1), unchanged.
- Bear tank numbers are out of this pass's scope (tank auditors own them).
- Open findings (results-20261208-1, 20261207-1..3, 20261206-1) unchanged; no new ones.
