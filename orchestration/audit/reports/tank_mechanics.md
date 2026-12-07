# tank_mechanics pass 49

- master d20ea619b (last pass 3d9be5f2b), client 1.60.1.71309 (no newer build), result: quiet.
- Watched files changed: tools/tankbench/req/druid_bear_{balanced,max_survival,max_threat}.json only (b7c5bcd2d, 4ad2f939d: Feral tank gear re-rank and re-ranked rings). No ability, talent or engine file changed.
- Blizzard: hotfixes thread t/2403040 still at its Dec 5 post (no new hotfix); Nov 4 dev notes unchanged. Dec 4 class tuning thread (t/2438971) has new posts since the last pass; its blue posts were not re-scanned this pass (last check 2026-12-07T00:57Z, blue posts 1 and 537).

## Feral tank: effects the new gear brings

| Item / enchant | Client (tier 1) | Sim | Test | Verdict |
|---|---|---|---|---|
| Enraged Idol 272428 (Balanced) | 1291060: +10 tenths on Enrage effect 0 | sim/druid/items.go:115 | bear_rules_test.go:566 | right |
| Idol of Brutality 23198 (Max survival) | 28855: -2 Rage Maul and Swipe | sim/druid/bear.go:240 | bear_rules_test.go:353, 380 | right |
| Enchant Recovery 8721 (all three, on 19323) | heal on own attack dodged or parried | sim/common/leveling_enchants.go (already on warrior and Warden requests) | existing | right |
| The Unstoppable Force 19323 | proc stuns only | not modelled (item_effects.go:4118) | n/a | right, inert on a boss |
| Other new pieces (13404, 19491, 20059, 271948, 22749, 19325, 272408, 279253, 272105, 226804, 12966, 22740, 2246, 252484, 19587, 19514) | stats only | no item effect | n/a | no mechanic |

## Tests
- `go test -tags=with_db ./sim/druid/tank/ ./tools/tankscore/`: pass.
- `./sim/shaman/warden/`: TestForeverWardenTank still fails (block 0.048, parry 0.048); open finding tank_mechanics-20261206-1, unchanged.

## Engine
- No change to the attack table, threat, Rage, tank sheet or tank score files this pass.

## Open items
- Re-scan the Dec 4 tuning thread's blue posts next pass.
