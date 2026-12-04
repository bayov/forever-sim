# tank_mechanics pass 42 (2026-12-04, master bebbff3ab8)

Why due: 1 watched file changed since pass 41 (c71804655): sim/shaman/windfury_weapon.go.

## Get current

| Source | Result |
|---|---|
| Client build | 1.60.1.71139, unchanged (gate) |
| Blizzard hotfixes thread | last post 17 (Dec 1), checked 2026-12-04T12:45Z, already read in pass 40 |
| `orchestration/update_ledger.md` | no change since pass 41 |

## What changed

| Commit | Change | Tank reach | Verdict |
|---|---|---|---|
| b701f8b3d | Windfury Weapon: comment citing the logs for its 20% chance and the totem strike rolling it | none: comment only, and Warden requests use Rockbiter Weapon | matches |
| a2fd6e654 (not watched, read because it reaches the prot paladin) | Touch of the Grave: area casts (Consecration, Blizzard, Rain of Fire) roll nothing; the hits they deal at the cast roll | Undead prot paladin (all three presets): Consecration casts no longer drain | right (EV-0115: 0 drains in 49,856 lone Consecration casts, tier 1.5 logs); Consecration's ticks begin 1 s after the cast, so the new trigger never fires for it |

## Measured (tankbench, 3000 iterations, -labeled, seed 1, the Max threat request with its race swapped)

| Binary | Undead Max threat / Balanced / Max survival | Night Elf |
|---|---|---|
| a2fd6e654^ | 3206 / 2559 / 615 | 3147 / 2472 / 449 |
| master | 3205 / 2555 / 607 | 3147 / 2472 / 449 |

Undead keeps its lead (about 58 objective at Max threat on the request's own fight), so the paladin's race choice stands.

## Open findings

All six stay open; none fixed on master.

## New findings

None.
