# tank_gear pass 34 (master 636fe9e6d5)

Changed since a557c7f2ec: bear Max survival request, gear set and other-faction set (2026-12-08 ruling: Max survival is a
Night Elf on the Alliance Phase 0 set; the Tauren set became `_horde`). No row of phase0_specs.json changed.

| check | result |
|---|---|
| request equipment == gear set (bear Max survival) | equal (script) |
| main set | Alliance set: shoulders 20059 (Alliance; avail doubtful, AB unconfirmed), legs 226799 + enchant 1505 |
| `_horde` set | 272105 Darkspear Pauldrons (Horde), 22740 + enchant 1508; no Alliance-only pick |
| phase0_check.py bear rows | race NightElf Alliance, list score 2671.02 (made on sim 46034d83d1d9); no new flags |

Open items unchanged: 20261207-2, 20261206-4 (Warden Balanced no Alliance set), 20261126-4. 20059 availability doubt is already noted at the pool.
