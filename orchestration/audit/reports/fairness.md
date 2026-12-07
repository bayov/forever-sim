# Fairness pass 82 (2026-12-07, master d20ea619b)

Previous: pass 81 at 3d9be5f2b (baseline sweep 3d9be5f2b). Client 1.60.1.71309. Due: 134 watched files changed (67 commits): the hunter, druid and Elemental gear re-rank round 1206 and its merges.

## What changed (3d9be5f2b..d20ea619b, gated paths)
- Hunter: BM, MM, SV, LW lists re-ranked without the user's skipped items; faction copies, requests and race rows (a988fe6f7, 5512ee99b, 6590b13a9, aa8a7993f and the merges).
- Druid: Balance legs re-ranked without Ironfeather Leggings (59c8c23bd); Balance and Feral Horde copies and race rows (b53e08b70, d511219cc).
- Elemental: ranged Totem of Thunder 228176 (77b601fa1); belt and legs untouched.
- No sim, proto, database, standards, preset or APL change.

## What I checked
5k race sweep (sweep.py) of the 15 changed base requests (hunter, druid, Elemental) on the shared d20ea619b CLI; the other 28 baseline lines carried over (no code or request change for them). table.py against the 3d9be5f2b baseline; phase0_check.py (80 flags); paired 20k race check for Lone Wolf; the druid round notes for the list-vs-request offset.

- **Movement, attributed:** all to the re-rank round. LW +24.8, SV +24.0 (variants +24.8 / +26.6), Feral +19.2, Balance +19.1 (Wrath +20.4), BM +4.7, Elemental +2.2 (Mana Tide +3.7), MM -27.7 (variants about -27.5; the skipped helm and legs came off, as fairness-20261206-2 estimated). No leak.
- **Published against current:** hunter metas current (within 0.3). Balance +19.8, Feral +8.9, Elemental +23.6 still on old published numbers, plus the rest of results-20261206-1. Confirmed independently, not duplicated.
- **Best race against report race:** new: Lone Wolf High Order over Night Elf, 5k +3.4, paired 20k seeds 1 / 1000003 +3.0 / +2.9 (fairness-20261207-1). MM base: Orc best again (variants High Order +2.4 / +1.4). Balance base: Night Elf best; Wrath High Order +9.0. The rest unchanged (fairness-20261203-3, -20261205-1).
- **Gear (standards 43):** hunter, Balance and Feral lists on the current sim, no skipped or excluded pick in any list, copy, request or race row. List dps over the request (5k sweep at the report race): Balance +19.1, MM +14.5, LW +12.8, BM +12.6, Elemental +11.4, Feral +10.7, SV +0.1. This is the documented standing offset from counting uses on 90 s (druid round notes, lines 157 and 215; standards 43), applied the same way to every list, so not a finding. Still wearing skipped items: Elemental (18405, 252486), Ret (252486), Destruction (22747).
- **Buffs, debuffs, consumables, explosives:** no shared change; fairness-20261125-2 unchanged (no melee request in range).

## Ranking (5k sweep, d20ea619b, best race)
Feral 1053.9, Enhancement 1043.4, SF Swords 1035.5, BM 1028.0, Lone Wolf 1020.7, Subtlety 1020.0, MM 1017.9, Fury 2H 1012.3, Combat Swords 1011.8, Fury DW 1005.4, SF Daggers 994.9, Arms 994.0, Survival 971.2, Ret 960.6 ... Balance 856.6, Arcane 853.3, Frost 734.4, Smite 682.3. Top over bottom 1.54x. Full table: orchestration/fairness_report.md §1 and ref/fairness/table_baseline.md.

## Findings
- New: fairness-20261207-1 (low): Lone Wolf's best race is High Order, +2.9 over Night Elf.
- Updated: fairness-20261206-2 (MM and Balance now honour the skips; Elemental, Ret, Destruction left), fairness-20261125-1 (base MM settled, variants near noise), fairness-20261118-1 (base Balance settled, Wrath +9.0).
- Confirmed for other auditors: results-20261206-1 (stale published), gear-20261206-3 (hunter and druid part done).

Baseline refreshed: sweep_baseline.log (15 lines re-simmed, 28 carried) and table_baseline.md at d20ea619b.
