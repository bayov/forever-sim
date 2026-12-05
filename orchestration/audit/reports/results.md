# Results pass 122, master fb177b9 (2026-12-05)

Checked: shared 20k seed-1 run of all 68 builds against ui/dps_report/data/builds.json and the metas' published.dps.

| Comparison | Result |
|---|---|
| run vs builds.json | 15 of 68 over 0.5, max 1.14 (warrior fury_2h-duty-sunder); noise at 20k. The report regeneration (fb177b9) is current. |
| run vs metas | 56 of 68 over 0.5, max +47.5 (arms_dragonkin). Metas still hold the 12-03 numbers. |

Explained moves vs the old numbers: Arms +4 to +5 pct and Ret/Ret Shock +3 pct (e3c3c5e45 Destiny over Warblade, +37 on Arms),
Enhancement +6 (bd534ba0b gear), rogues +1 pct, Survival and Affliction +0.6 pct (9855e5fac sim fixes; Mighty Intellect +1.9),
Frostfire -1 pct and Fire -0.5 pct (mage mana_gem.go change in 9855e5fac, small).

Finding: results-20261205-1 (metas lag builds.json, low). Drift check and unread fields not rerun this pass.
