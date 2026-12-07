# Fairness pass 84 (2026-12-07, master 86100bc47)

Previous: pass 83 at aae89c250 (baseline sweep aae89c250). Client 1.60.1.71309. Due: 105 watched files changed (48 commits).

## What changed (aae89c250..86100bc47, gated paths)
- sim/core: Windfury Totem's strike takes the special table under Forever (105545876; no glance, no dual wield miss penalty), settled on the user's logs. Enhancement's own Windfury Weapon was already a special (sim/shaman/windfury_weapon.go), so the change is even.
- sim/shaman: Maelstrom Weapon's Lightning Bolt multiplies Concussion (86e2e0f32); an item proc's crit gives no Flurry (ec95bcc0e).
- Hunter: head / legs with the skips lifted (3ef1476a7), MM / BM / LW re-ranked over every slot at 7% hit (dc5da2403), requests and race rows (a264519bc, ee7eb8e54).
- Priest: Shadow re-ranked on Improved Mind Flay, Shadow / Smite rings, requests and race rows (083899f76, 66a96e441, 2ea7e092a); Holy / Discipline (healer scope).
- Report regenerated (14bf7f2b3) and hunters re-simmed (441fdec61), both before the Windfury fix and the priest / every-slot hunter re-ranks.

## What I checked
Full 5k race sweep (tools/audit/fairness/sweep.py, all 43 base requests, CLI /tmp/audit-cache/cli/86100bc47acd); table.py against aae89c250; phase0_check.py; the shared 20k run against ui/dps_report/data/builds.json.

- **Movement, all attributed:** Windfury fix: Fury DW +46.3, Fury 2H +25.6, Arms +21.8, SF Swords +26.5, Combat Swords +25.8, Subtlety +22.8, SF Daggers +17.5, Combat Daggers +15.9, Mutilate +14.9, Ret +8.1 (Shock +7.5, Sub Holy +8.1), Feral +4.9; Survival +47.0 (Windfury plus head / legs). Re-ranks: BM +29.4, MM +29.7, LW +10.7, Shadow +17.4, Smite +17.2. Enhancement +6.8, Imp GW +6.1 (shaman fixes). No caster moved.
- **Published against current (new, fairness-20261207-3, high):** builds.json predates 105545876. 20k vs builds.json: Fury DW +48.9, SV +29.7, Fury 2H +27.3, Combat Swords +26.7, SF Swords +26.0, Subtlety +22.7, Arms +22.5, Shadow +16.8, Smite +17.2, hunters +4 to +10, Ret +9.8; warlocks, mages, Balance, Elemental within 1. Published base ranking would move SF Swords 5th -> 1st, Fury DW 10th -> 5th, LW 6th -> 10th. Metas lag further (results-20261206-1, not duplicated).
- **fairness-20261207-2:** hunters done (no phase0_check flag). Enhancement still open: no enh_report list, request still on the character head; enh list now flags The Unstoppable Force +3.86, Dryad's Wrist Bindings +1.36 after 86e2e0f32.
- **Best race against report race:** LW High Order +3.2 (fairness-20261207-1); Fury DW Undead +3.2, Arms +1.7, Fury 2H +1.1 (near noise), Fire +9.5, Demonology +5.4, Destruction +4.6, Frost +3.6, Arcane +1.7 (fairness-20261203-3); Frostfire Gnome +2.8 (fairness-20261205-1); MM variants High Order +2.4 / +1.4 (fairness-20261125-1, base now Orc-best).
- **Gear (standards 43):** list dps against the sweep within about 5 for most; Shadow 963.5 vs 949.6, Smite 708.4 vs 699.5, BM 1070.7 vs 1057.4, MM 1061.9 vs 1047.6: the lists count on-use effects over 90 s (use_dur), recorded by the priest worker (gear_rerank_priest_1206.md); same method for every list, not a finding. Melee lists were searched before 105545876 (open item: a hit piece may move for dual wielders; needs rotopt). Other flags unchanged (Arms trinket +2.0, Demonology ranged +1.4, Subtlety ranged +1.2).
- **Buffs, debuffs, consumables, explosives:** no shared change besides the Windfury strike.

## Ranking (5k sweep, 86100bc47, best race)
SF Swords 1062.0, Feral 1058.8, BM 1057.4, Fury DW 1051.7, Enhancement 1050.2, MM 1047.6, Subtlety 1042.8, Fury 2H 1037.9, Combat Swords 1037.6, Lone Wolf 1031.4, Survival 1018.2, Arms 1015.8, SF Daggers 1012.4, Ret 979.5, Mutilate 969.2, Combat Daggers 966.4, Shadow 949.6, Affliction 949.5, Fire 933.6, Demonology 928.8, Destruction 903.3, Elemental 890.6, Balance 870.1, Frostfire 867.6, Destruction Fire 857.4, Arcane 853.3, Frost 734.4, Smite 699.5. Top over bottom 1.52x.

## Findings
- New: fairness-20261207-3 (high): published report predates the Windfury Totem fix; WF melee 8 to 49 under master.
- Updated: fairness-20261207-2 (hunters done, Enhancement open), -20261207-1, -20261205-1, -20261203-3, -20261125-1.

Baseline refreshed: sweep_baseline.log and table_baseline.md at 86100bc47 (full sweep).
