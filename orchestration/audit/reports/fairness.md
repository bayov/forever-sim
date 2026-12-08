# Fairness pass 85 (2026-12-08, master a557c7f2e)

Previous: pass 84 at 27934e88d (baseline sweep 86100bc47). Client 1.60.1.71309. Due: 162 watched files changed (36 commits).

## What changed (27934e88d..a557c7f2e, gated paths)
- sim/core (log-settled, notes.md): no 1% spell miss floor, so the level 63 spell hit cap is 17% (6b12ca689); an item's chance-on-hit strike returns no Judgement of Wisdom mana and rolls no Dragonbreath Chili (65cedfe2c); Holy Strength lands after Windfury Weapon's strikes (808b16247); Juju Flurry registers for melee (91bf59051; no request takes it); rage potions skip non-rage characters (e77f3b718).
- Consumables: Juju Power in every melee Strength slot (a1df9b77a); Goblin Land Mine for Fury, Arms, rogues and Ret, Juju Power / Sapper for hunters (c7101eb03).
- Gear: melee Phase 0 lists re-ranked on master (370ebf49f); Enhancement report list enh_report (e371e6c9a, 15b2f29ff, f45d7cc65, b047ebe95); Elemental list re-ranked (77b601fa1); Shadow / Smite re-checked at 17% hit, no pick moves (ad9ed7611).
- Report re-simmed twice (848702739, d4e003ab1) plus de5ff48e7 (Enhancement, Fury).

## What I checked
Full 5k race sweep (tools/audit/fairness/sweep.py, 43 base requests, shared CLI /tmp/audit-cache/cli/a557c7f2ec44); table.py against the 86100bc47 baseline; phase0_check.py; the shared 20k run against ui/dps_report/data/builds.json.

- **Published against current:** all 68 builds within 1.2 DPS of builds.json at 20k (Destruction +1.2 the largest). The report is current: fairness-20261207-3 resolved. Note: tools/dps_report/req/*.meta.json `published.dps` still holds older numbers (results-20261206-1), so `runs/vs_published.txt` shows +5 to +104 and is misleading; table.py now reads builds.json.
- **Movement, all attributed:** Enhancement +27.6 (enh_report list, Juju Power); Fury DW +13.9, Fury 2H +12.0, Arms +9.8, Combat Swords +12.2, SF Swords +11.3, Mutilate +10.9, Combat Daggers +10.7, Ret +12.6 (Shock / Sub Holy +11.9 / +11.6), Feral +8.1, Subtlety +5.3, SF Daggers +4.4 (Juju Power, land mine, melee re-rank, Holy Strength timing); Survival +4.8, BM +2.8 (Juju Power / sapper; MM and LW level, as Strength gives a ranged hunter nothing); Smite +5.4, Fire +3.6, Elemental +2.5, Destruction / Destruction Fire +1.4 / +1.3 (no miss floor: only builds at 16% hit or more gain). No unexplained move.
- **Best race against report race:** Fire Undead +12.5, Fury DW Undead +5.9 (was +3.2), Demonology +4.6, Destruction +4.0, Frost +3.6, Arms +2.5, Arcane +1.7 (fairness-20261203-3); Lone Wolf High Order +3.2 (-20261207-1); Frostfire Gnome +2.8 (-20261205-1); MM base now a High Order / Orc tie (+0.3), variants High Order +1.6 / +1.9 (-20261125-1). Fury 2H is Orc-best again.
- **Gear (standards 43):** phase0_check: every DPS request wears its spec's set; the enh_report list has no flag (the Unstoppable Force +6.5 flag is on the character list `enh`, which no report request wears). Other open-item flags small and already known (Fury trinket Hand of Justice +2.1, Demonology ranged +1.4, Subtlety ranged +1.2). List-vs-report gaps for the dagger rogues and Survival are gear-20261207-3 / -1 (not duplicated). The caster lists ranked before the 17% cap are results-20261207-3: independently confirmed that only Priest was re-checked (ad9ed7611); mage, warlock, Balance and Elemental lists predate 6b12ca689.
- **Buffs, debuffs, consumables, explosives:** now even: every melee request takes Juju Power (42 requests) and Goblin Land Mine (35); hunters Dense Dynamite (SV the mine); casters none (their APLs throw none).

## Ranking (5k sweep, a557c7f2e, best race)
Enhancement 1077.8, SF Swords 1073.3, Feral 1066.9, Fury DW 1065.6, BM 1060.2, Fury 2H 1049.9, Combat Swords 1049.8, Subtlety 1048.1, MM 1047.6, Lone Wolf 1031.8, Arms 1025.6, Survival 1023.0, SF Daggers 1016.8, Ret 992.1, Mutilate 980.1, Combat Daggers 977.1, Shadow 950.3, Affliction 949.5, Fire 937.2, Demonology 928.9, Destruction 904.7, Elemental 893.1, Balance 870.1, Frostfire 868.9, Destruction Fire 858.7, Arcane 853.7, Frost 734.4, Smite 704.9. Top over bottom 1.53x.

## Findings
- New: none.
- Resolved: fairness-20261207-4 (Juju Power, a1df9b77a), -20261207-3 (report re-simmed, 848702739 / d4e003ab1), -20261207-2 (enh_report, 15b2f29ff), -20261205-2 (Elemental / Shadow re-checked, 77b601fa1 / ad9ed7611), -20261125-2 (land mines, c7101eb03).
- Updated: -20261207-1, -20261205-1, -20261203-3, -20261125-1.

Baseline refreshed: sweep_baseline.log and table_baseline.md at a557c7f2e (full sweep).
