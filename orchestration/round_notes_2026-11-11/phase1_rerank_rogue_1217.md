# Phase 1 re-rank: Rogue, after the Dec 14 raid item hotfix (2026-12-17)

Branch `claude/gear-1217-rogue`, from master 08ae04d (merged up to 525379f). Brief:
`briefs/phase1_rerank_1217.md`. Full `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` per spec from the current
Phase 1 lists, three lanes started 200 s apart (parallel runs race on `item_pool.json`), each lane two specs.

## Guides

No new Forever Phase 1 rogue guide. timesaver.gg (combat, assassination, subtlety) updated 2026-12-12 but its Phase 1
part is still the Grimstitch Armor preview with pre-raid items around it; rankedboost combat (2026-12-13) is pre-raid
only; conquestcapped and mobalytics refused the fetch. `bis_guides.json` unchanged.

## Recall

`PHASE=1 SHORTLIST_CHECK=1 SPEC=<spec>` before the runs: picks 17/17 in every spec, required (guide) items 108/108
Combat Swords, 95/95 Seal Fate Swords, 93/93 Assassination, 95/95 Combat Daggers, 95/95 Seal Fate Daggers, 96/96
Subtlety (not-in-pool items are the usual categories). Nothing above a pick.

## DPS

List dps is the list's own (`.dps`). Request dps from `tools/dps_report/verify.py`, 20000 iterations, seed 1, Undead,
180 s; it matches the rank run's own final 180 s measure (in brackets) within 0.4, Combat Swords within 1.4. The list
`.dps` sits 4 to 9 above that measure in five builds, as in the 12-10 round.

| build | list before | list after | request (run's 180 s) | hit |
|---|---|---|---|---|
| Combat Swords | 1084.66 | 1157.57 | 1156.34 (1157.7) | 15.1% |
| Seal Fate Swords | 1120.12 | 1190.42 | 1181.34 (1181.0) | 15.9% |
| Assassination (Mutilate) | 1019.15 | 1074.62 | 1069.48 (1069.3) | 15.5% |
| Combat Daggers | 1019.04 | 1096.22 | 1089.16 (1088.8) | 16.8% |
| Seal Fate Daggers | 1066.82 | 1137.57 | 1131.26 (1131.3) | 14.8% |
| Subtlety | 1092.19 | 1164.15 | 1159.35 (1159.5) | 14.8% |

## Slot changes (old → new)

Common to all six: wrist Forest Stalker's Bracers (19587) → Nightwarden Bindings (278977); waist Assassin's
Waistguard (272395) → Moonsplitter Cord (278308); finger Don Julio's Band (19325) → Band of Fallen Ambition (280212),
Loop of Lingering Echoes kept. Grimstitch shoulder, chest, hands, legs and boots (Mask for Assassination), Heart of
Wyrmthalak and Crystalstring Hornbow kept.

| build | head | neck | back | weapons, other |
|---|---|---|---|---|
| Combat Swords | Bloodfang Hood → Thaloruun, Crown of the Wild King (278488) | Seed of Unreason kept | Phantom Commander Cloak → Omenfur Pelt (278962) | MH Teebu's Blazing Longsword → Deathbringer (17068); OH Greenhammer → Deepscar Knucklebreaker (278555) |
| Seal Fate Swords | Bloodfang Hood → Thaloruun | Seed of Unreason → Locket of Forbidden Love (279498) | Phantom Commander Cloak → Eskhandar's Pelt (18204) | MH Teebu's → Yjn'raathma (278224); OH Felstriker → Amalgamation Splitter (280207) |
| Assassination | Grimstitch Mask kept | Seed of Unreason → Locket of Forbidden Love | Cloak of the Unerring → Omenfur Pelt | MH Felstriker → Edge of Obsession (278670) |
| Combat Daggers | Bloodfang Hood → Thaloruun | Seed of Unreason → Locket of Forbidden Love | Phantom Commander Cloak → Eskhandar's Pelt | MH Felstriker → Edge of Obsession; OH Greenhammer → Deepscar Knucklebreaker |
| Seal Fate Daggers | Bloodfang Hood → Thaloruun | Seed of Unreason → Eskhandar's Collar (18205) | Phantom Commander Cloak → Eskhandar's Pelt | MH Felstriker → Edge of Obsession |
| Subtlety | Bloodfang Hood → Thaloruun (head enchant Arcanum of Rapidity → Lesser Arcanum of Voracity) | Seed of Unreason → Locket of Forbidden Love | Phantom Commander Cloak → Eskhandar's Pelt | MH Felstriker → Edge of Obsession; OH Distracting Dagger → Eskhandar's Left Claw (18202); trinket Chained Essence of Eranikus → Blackhand's Breadth (13965) |

Bloodfang Hood, Greenhammer and Teebu's Blazing Longsword left every list. No faction item is left in any list (Don
Julio's Band is gone), so no faction copies were made: `GEAR_ONLY` at RaceHuman writes the same sets.

## Set trap

- Grimstitch Armor (T1, every piece now item level 70 or 72): 5 pieces kept in every build. 4P / 5P worth Combat
  Swords +9.1 / +10.4, Seal Fate Swords +8.9 / +21.5, Assassination +7.4 / +18.4, Combat Daggers +8.4 / +8.9, Seal Fate
  Daggers +8.0 / +24.6, Subtlety +8.8 / +14.6. The 6th piece: the Mask still loses head to Thaloruun in five builds,
  Assassination wears it instead of the Boots.
- Spirit of Eskhandar: the trap values both bonuses at +0.0 and skips weapon slots; the items win on their own stats
  now (Pelt in four lists, Collar and Left Claw in Seal Fate Daggers, Left Claw in Subtlety). Hand check on the
  requests (verify.py, 20000 iterations, seed 1, 180 s, slot enchants kept), none kept: 3P Combat Swords -1.1,
  Seal Fate Swords -0.5 (noise), Combat Daggers -5.6, Subtlety (add Collar) -1.5; 4P Combat Swords (Right Claw main
  hand, the only build allowed a fist main hand) -86.1; Assassination 2P (Pelt + Collar, daggers only) -9.0. Seal Fate
  Daggers already wears 3P.
- Scale of the Gods is spell damage vs Dragonkin, not a rogue set. Bloodfang, Stormshroud, Shadowcraft, Wildheart,
  Darkmantle, Partners in Crime and Rider of the Plaguelands were measured and none is worn.

## Flagged picks

- Nightwarden Bindings (278977) and Band of Fallen Ambition (280212): doubtful, no known source. In all six lists.
- Edge of Obsession (278670): +33 AP vs Demons valued at zero (the target is not a demon). Four lists.
- Amalgamation Splitter (280207, Seal Fate Swords): source conflict (our data and wowtbc.gg The Wild King, Wowhead
  Valdrus Blackthorne).
- Locket of Forbidden Love (279498): Barrow Deeps, boss not known. Thaloruun (278488): Hyjal Summit, The Wild King.
- Grimstitch chest, gloves and pants: `t1Unsourced`, in by the 2026-12-10 ruling.
- Blackhand's Breadth (Subtlety): +0.4 over Chained Essence of Eranikus. Darkmoon Card: Maelstrom (Combat Swords 2nd
  trinket, doubtful) ties Heart of Wyrmthalak.
- Assassination's back: Eskhandar's Pelt was +0.5 over Omenfur Pelt in the final ranking but not confirmed at 20000
  iterations, so Omenfur stays. Noise.
- New `phase0_content.json` tags this round: 278502, 278670, 278945, 278977, 278980, 279503, 280207 (master already had
  278488, 278965, 279498, 280212).

## Requests, race rows, goldens

- `PHASE=1 phase_gear.py rogue`: the six requests and metas point at the new sets.
- `race_gear.py --write`: Dwarf rows kept for Combat Daggers (+0.68) and Seal Fate Swords (+0.54), Dwarf Subtlety
  removed (+0.01). Gnome Mutilate and Seal Fate Swords rotation overrides kept.
- `phase0_check.py --phase 1`: no rogue findings. It crashes on master in `heal_tables` (`float('-')` on
  `raw/bench/heal.tgz`); run with the healer pack off. Shared tool, not fixed here.
- Goldens (`go test --tags=with_db ./sim/rogue/...`): none moved. `report_hashes.txt`: the six rogue lines moved.

## Rotation and talents

Hit moved from 12.3 to 15.3% to 14.8 to 16.8%, all well over the 8% special cap, with the same 5P. Not a large enough
shift to search the knobs again; not run.
