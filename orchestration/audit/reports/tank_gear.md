# tank_gear pass 33 (master a557c7f2ec)

Changed since 27934e88: bear Max threat Horde and Max survival Alliance sets (new), Warden Balanced feet 21532 -> 20154
(Defiler's Chain Greaves, Horde; req and set agree), healer/DPS rows elsewhere. No tank row of phase0_specs.json changed.

| set | differs from list | note |
|---|---|---|
| bear Max threat _horde | ring 19514 -> 2246 | Protector's Band Alliance-only replaced; ok |
| bear Max survival _alliance | shoulder 272105 -> 20059, legs 22740 -> 226799 | 20059 avail doubtful (AB unconfirmed) |

phase0_check.py: tank rows' flags are the known noise (tank_gear-20261126-4). List scores unchanged.
Findings: 20261207-1 resolved; 20261207-2, 20261206-4 (Warden Balanced still has no Alliance set), 20261126-4 still open.
