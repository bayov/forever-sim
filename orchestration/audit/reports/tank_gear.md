# tank_gear pass 30 (master d20ea619b)

Changed since 3d9be5f2: the bear (feral tank druid) lists, sets, requests and the Horde Balanced copy; one phase0_specs.json row (balance, not a tank row).

| preset | faction | list score | request == set | other-faction set |
|---|---|---|---|---|
| bear Balanced | Alliance | 4048.84 | yes | Horde copy: shoulders 20059 -> 20194, 271948 -> 272099, 22749 -> 22740; clean |
| bear Max threat | Alliance | 5290.14 | yes | none; no Horde-tagged pick needs swapping |
| bear Max survival | Horde | 2628.11 | yes | none; no Alliance-only pick |

- phase0_check.py: no flags on the bear rows (the list scores sit within noise of the bench).
- Watchers rings (275975, 275980) are gone from all four bear sets and requests (finding -2 narrowed to the other classes).
- No synthetic items (ids 99xxxx) in the bear requests.
- Doubtful picks (settled, in per standards 42): Drudge Boots 21532 (all four), Highlander's / Defiler's shoulders 20059 / 20194 (Arathi Basin unconfirmed; Balanced and its Horde copy), Idol of the Ursine Twins 279251 (Max threat; formula has no known source).
- Not checked this pass: paladin, Warden, warrior (unchanged since pass 29); findings -1, -3, -4 and -20261126-4 stay open.
