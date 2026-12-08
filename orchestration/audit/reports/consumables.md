# Consumables pass 138, master 636fe9e6d

Result: quiet. Last audited master a557c7f2e; wago latest build 1.60.1.71309 (unchanged). 3 watched files moved, all tank druid (out of scope for this pass).

Checked:
- ui/feral_tank_druid/presets.ts: Max survival race Tauren -> Night Elf (user ruling 2026-12-08); comment only otherwise. No consumes, buffs or debuffs touched.
- level60_phase0_druid_bear_max_survival.gear.json: item swaps (272105 -> 20059, 22740 -> 226799) and enchant 1508 -> 1505 on the swapped slot. New _horde copy carries 1508 on slot 1 and 22740. Gear legality belongs to the gear pass; enchants are the known Era-style Phase 0 ids and no raid-only enchant (2504, 2544) or Revelation was added.
- No sim code, mksettings, buffs, debuffs or enchant values moved, so nothing to check against the client.
- scan.sh: banned list only the known Phase 0 2544 / 1248805 hits (finding 20261205-1).

Open findings unchanged: 20261206-1, 20261205-2, 20261205-1, 20261202-1.
