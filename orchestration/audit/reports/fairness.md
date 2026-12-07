# Fairness pass 83 (2026-12-07, master aae89c250)

Previous: pass 82 at d20ea619b (baseline sweep d20ea619b). Client 1.60.1.71309. Due: 73 watched files changed (40 commits): the skip ruling and the paladin, warlock and druid re-ranks after it.

## What changed (d20ea619b..aae89c250, gated paths)
- User ruling 2026-12-07 (8158e1880, fe05dc5b9; standards 7, 11, 42, 43): `avail: "skipped"` binds only a `character: true` list (the user's Enhancement list); the report's lists pick skipped items. New spec `enh_report` for the report's Enhancement list.
- Balance and Balance Horde: Ironfeather Leggings back (0990776bb). Affliction: Don Mauricio's Band back (54a5eb410).
- Paladin: Ret, Shock Ret, Sub Holy (and vs-Undead) waist / legs / rings re-ranked (1f8c78af5 .. ab65fd29f); Prot and Holy lists (tank / healer auditors' scope).
- sim/shaman/talents.go: comment only. No proto, database or core change.

## What I checked
5k race sweep (sweep.py) of the 7 changed base requests on the shared aae89c250 CLI; the other 36 baseline lines carried (no code or request change). table.py against d20ea619b; phase0_check.py; one-swap measures of the formerly skipped items on the builds whose lists were not redone (tools/audit/fairness/swap.py, 5k seed 1).

- **Movement, attributed:** Balance +13.5 (Wrath +12.3) to 0990776bb; Ret +10.8, Shock Ret +9.5, Sub Holy +10.9 to the paladin round; Affliction +1.6, Affliction SB +0.6 to 54a5eb410. Nothing else moved.
- **Applied unevenly (new, fairness-20261207-2, high):** the re-pick after the ruling skipped the four hunter lists and enh_report (no list yet; the Enhancement request wears the character set). One swap: BM +21.2, MM +19.6, Survival +17.8, LW +8.0 (helm only), Enhancement +4.4 (helm; The Blackrock Slicer now loses 3.8).
- **Published against current:** Balance +33.3, Affliction +14.1, Ret +11.6 join the stale metas of results-20261206-1 (rogues +50 to +67, warlocks about +30, Shadow +31.7). Confirmed, not duplicated.
- **Best race against report race:** Sub Holy Dwarf 940.9 vs Undead 939.5 (+1.4, 5k, near noise; was +1.1). Balance base Night Elf best; Wrath High Order +8.6 (fairness-20261118-1). Affliction SB Undead +5.8 over Orc (fairness-20261203-3). Others unchanged.
- **Gear (standards 43):** Balance, Affliction and Ret lists clean of flags. Still open, not from this range: Shadow and Smite open weapons / off hands (gear auditor), Demonology ranged +1.4, Arms trinket +2.0.
- **Buffs, debuffs, consumables, explosives:** no shared change.

## Ranking (5k sweep, aae89c250, best race)
Feral 1053.9, Enhancement 1043.4, SF Swords 1035.5, BM 1028.0, Lone Wolf 1020.7, Subtlety 1020.0, MM 1017.9, Fury 2H 1012.3, Combat Swords 1011.8, Fury DW 1005.4, SF Daggers 994.9, Arms 994.0, Ret 971.4, Survival 971.2, Mutilate 954.3, Combat Daggers 950.5, Affliction 949.5, Fire 933.6, Shadow 932.2, Demonology 928.8, Destruction 903.3, Elemental 890.6, Balance 870.1, Frostfire 867.6, Destruction Fire 857.4, Arcane 853.3, Frost 734.4, Smite 682.3.

## Findings
- New: fairness-20261207-2 (high): hunter lists and enh_report not re-picked after the skip ruling, 8 to 21 DPS.
- Resolved: fairness-20261206-2 by the ruling (fe05dc5b9).
- Updated: fairness-20261118-1 (Wrath High Order +8.6).
- Confirmed for other auditors: results-20261206-1 (stale published).

Baseline refreshed: sweep_baseline.log (7 lines re-simmed, 36 carried) and table_baseline.md at aae89c250.
