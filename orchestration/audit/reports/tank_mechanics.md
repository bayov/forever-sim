# tank_mechanics pass 43 (2026-12-05, master fb177b9cb)

Why due: 4 watched files changed since pass 42 (bebbff3ab), all in 9855e5fac (hotfix follow-up):
sim/paladin/holy_talents.go, sim/paladin/items.go, sim/paladin/soc.go, sim/shaman/healing.go.

## Get current

| Source | Result |
|---|---|
| Client build | 1.60.1.71139, unchanged (gate) |
| Blizzard hotfixes thread | nothing newer than post 17 (Dec 1) is cited on master; the Nov 25 notes the commit applies were already read |
| `orchestration/update_ledger.md` | no change since pass 42 |

## What changed

| Commit | Change | Tank reach | Verdict |
|---|---|---|---|
| 9855e5fac | Oath of Light (1328548) 5 -> 60 min under Forever (Nov 25 hotfix, server side) | none: a Holy talent, no tank preset takes it | n/a to tanks |
| 9855e5fac | Libram of Law raises Judgement of Command x1.04 under Forever (Nov 25 hotfix) | none: the three prot paladin requests wear libram 279247 and judge Fury/Righteousness, not Command | n/a to tanks; docs/tank_paladin.md:145 row (Law on JoR and JoF) still right for the tank's seals |
| 9855e5fac | Riptide mana from client 70790's rows (150/180/230) instead of 60% rounded | none: Warden requests don't cast Riptide | n/a to tanks |
| (not watched) | consumes.go: Healthstone / Demonic Rune share the 60 s replenish category CD | none in scoring runs: health consumables are survival cooldowns, off when `readsNoHealth()` | n/a |

## Open findings

All six stay open; none fixed on master (checked: 13 tank requests still carry Greater Fortitude; no
20594 line in the paladin or Warden requests; Unbridled Wrath still requires `result.Damage > 0`,
sim/warrior/talents.go:270).

## New findings

None. No sims run (the gate gave none and nothing tank-side moved).
