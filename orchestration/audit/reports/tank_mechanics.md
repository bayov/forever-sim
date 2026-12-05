# tank_mechanics pass 44 (2026-12-05, master b15ab7057c)

Why due: client build 1.60.1.71139 -> 1.60.1.71309. No watched file changed (fb177b9cb..b15ab7057c is the audit loop's own commit).

## Get current

| Source | Result |
|---|---|
| Client build | 1.60.1.71309 (wago latest); diffed against 71139 with `wago.py diff --by-spell` (~190 spell rows) |
| Blizzard hotfixes thread t/2403040 | posts 18 (Dec 3) and 19 (Dec 4) new since pass 43 |
| Dev notes t/2360696 | 8 posts, unchanged |
| `orchestration/update_ledger.md` | no change since pass 43 |

## Client 71309, tank-relevant rows

| Spell | Change | Sim | Verdict | Tier |
|---|---|---|---|---|
| Demoralizing Roar 99/1735/9490/9747/9898 | Attributes_6 +0x800000 (taps immediately) | no effect modelled | ok, nothing to sim | 1 |
| Battleplate of Glory 3P 1301071 | Intervene -10 s -> Challenging Shout -5 min | comment says Intervene, not simmed | stale (20261205-1) | 1 |
| Battleplate of Glory 5P 1301722 | Shield Wall -30 s -> Last Stand -60 s | Shield Wall -30 s | wrong, dormant at 2 pieces (20261205-1) | 1 |
| Guardian T1 3P 1301005 / 5P 1301249 | Challenging Roar -5 min / Barkskin -20 s | not simmed | not worn by any bear preset | 1 |
| Healing Potion, Healing Draught, Rejuvenation Potion, First Aid, food/drink | +25% | health consumables off in scoring runs | ok (Dec 1 hotfix, checked pass 40) | 1 |
| Eye for an Eye 9799 | proc mask (Dec 3 hotfix) | not simmed (Ret) | n/a | 1 |
| Dire Maul tribute buffs | Attributes_3 -0x100000 (death persistence fix) | no effect | ok | 1 |
| Thunderclap 15588, Stormbolt 19136, Emerald Dream boss spells | creature spells | not in tank encounters | n/a | 1 |

## Hotfix posts

| Post | Tank reach |
|---|---|
| Dec 3: Eye for an Eye, Sanctified Judgements, Relentless Strikes, Demonic Aegis, DM tributes | none (no prot preset takes the paladin talents) |
| Dec 4: Hunter's Mark 90, Trueshot Aura 90 RAP, hunter damage | none: both ranged only under Forever (buffs.go TrueshotAura meleeAP 0); mechanics auditor filed |

## Open findings

The six from pass 43 stay open (nothing changed on master).

## New findings

- tank_mechanics-20261205-1 (low): Battleplate of Glory 3P/5P changed in 71309; sim keeps Shield Wall -30 s. No sims run (dormant bonus).
