# tank_mechanics pass 50

- master aae89c250 (last pass d20ea619b), client 1.60.1.71309 (no newer build), result: findings (1 low).
- Watched files changed: sim/shaman/talents.go (ceca6a3de: a comment in applyMaelstromWeapon about wowsims/forever, Enhancement only, no code), tools/tankbench/req/paladin_protection_{balanced,max_survival,max_threat}.json (21f6386ae, 569fb638c, ab65fd29f: Paladin gear re-rank). No ability, talent or engine file changed.
- Blizzard: not re-scanned this pass (no client change; Dec 4 tuning thread's blue posts still owed, see Open items).

## Protection paladin: effects the new gear brings (client tier 1, ItemXItemEffect / SpellEffect)

| Item / enchant | Client | Sim | Test | Verdict |
|---|---|---|---|---|
| Libram of Law 272435 (Max threat, replaces Steadfast Libram) | 1291086: aura 108 +4 on Judgements; hotfix t/2403040/16 adds Command | sor.go:93, soc.go:93, seal_of_fury.go:123 (x1.04) | none | right, untested (20261207-1) |
| Chained Essence of Eranikus 10455 (all three) | use 12766: summons cloud 8506 | item_effects.go:3695 | enhancement trinket tests | right (unchanged, already on earlier requests' trinket pool) |
| Adaptive Combat Assistant 272437 (all three) | 1291097: aura 69, 450 absorb, all schools | item_effects.go:3399 | item_conditions_test.go | right |
| Soulforge Armor 1673 (4-5 pieces per request) | 2/3/4/6pc as set file | forever_dungeon_set_1_reveal.go:74 | existing | right, unchanged set |
| Defiler's Plate Spaulders 20212 (set 487) | one piece, no bonus | n/a | n/a | no mechanic |
| Bracer enchant 1220624 | +16 spell power | stats | forever_enchants_test.go:25 | right |
| Recovery 8721 (Max survival weapon) | heal on own attack dodged/parried | leveling_enchants.go | existing | right |
| Other new pieces (19491, 19426, 18511, 272408, 19325, 22433, 22651, 272411, 19595, 252606, 226974, 226989) | no item effect, stats only | none | n/a | no mechanic |

## Tests
- `go test -tags=with_db ./sim/paladin/protection/ ./tools/tankscore/`: pass.
- `./sim/shaman/warden/`: TestForeverWardenTank still fails (block 0.048, parry 0.048); open finding 20261206-1, unchanged.

## Engine
- No change to the attack table, threat, Rage, tank sheet or tank score files this pass.

## New findings
- tank_mechanics-20261207-1 (low): no test pins Libram of Law's 4%, now on the Max threat paladin.

## Open items
- Re-scan the Dec 4 tuning thread's (t/2438971) blue posts next pass.
