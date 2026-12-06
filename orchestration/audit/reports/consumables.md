# Consumables pass 131 (master bded7595d, client 1.60.1.71309)

## Findings
No new findings. New evidence added to consumables-20261205-1 (Phase 0 mage sets, incl. the new frost horde set, wear Revelation 1248805 and Arcanum of Focus 2544).

## Verified
| Item | Result |
|---|---|
| Enhancement presets.ts | comment-only change |
| Enhancement/mage/warlock Phase 0 gear swaps | enchant ids exist in forever_enchants.go or phase0_enchants.json (1219580, 1219579, 1249057, 1254966, 1220624, 1248805); 1509 is Lesser Arcanum of Voracity (Dire Maul libram, allowed) |
| item_sets_pve.go Bloodmail Regalia | Forever rows match ItemSetSpell set 123: 9140 at 2, 1299740 at 3, 18676 at 4, 1299738 at 5 |
| scan.sh | banned list only the known Phase 0 2544 / Revelation hits (open finding); minor-armor count is 3 (Dust Cloud added with the Dec 4 commit), scan expectation updated; totems and counts unchanged |
| wago | no build newer than 71309 |

## Open items
The four open findings stand unchanged.
