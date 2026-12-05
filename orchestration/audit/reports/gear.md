# Gear pass 95 (master fb177b9cb)

Changed since pass 94: regenerated report requests (every DPS build), phase0_check.py (owned-item rule), standards 43 (already-owned pick rule, user 2026-12-02). No list or gear set changed, so no new picks to check by hand.

- phase0_check: 34 flags. Non-DPS ones are tank/healer builds (own passes). DPS ones are close calls inside search noise: Destruction mainhand 1.75, Enh mainhand 1.77, BM trinket 1.03 and ranged 1.18, Ret Maelstrom card 1.85. No request flagged for gearSet or equipment.
- Enh Bloodmail Boots and Don Julio's Band are owned picks, open under standards 43. Enh findings 1 and 2 were resolved earlier.
- List dps against the shared run (26 DPS specs): the run is 0.4 to 2.3% below the list everywhere except Enh (+0.2%). This is the known fight difference (0.9 to 1.3% typical). Widest: Frostfire 2.3% (872.6 vs 852.5), Balance 2.1%, Demonology 2.0%, Shadow 1.8%, Fire 1.8%. Report and run agree (vs_published within 1%), so requests wear the list.
- Staleness note: Ret, Rogue and Enh lists ran on sim 5f088bfe2; e3c3c5e45 (Destiny on Arms and Ret, rogue effects) and 9855e5fac came later. Ret run 960 vs list 969 (0.9%), rogue gaps 0.5 to 1.2%: within the fight difference, not flagged.
- Set bonuses, hit and enchants: no list changed, nothing new to check.
