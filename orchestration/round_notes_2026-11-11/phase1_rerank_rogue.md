# Phase 1 re-rank: Rogue (2026-12-10)

Branch `claude/phase1-rerank-rogue-1210`. Lists from `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` on the end of
phase premise (T1 chest, gloves and legs at phase 1, Artisan's Tier cap 2, every recipe and all raid content), then
again from those lists after master's 21 raid epics and their effects (3bdd628, 56665c9). That second pass changed no
pick in Combat Swords, Seal Fate Swords or Assassination. The daggers and Subtlety lists finished on it. Each recall ran
first with `REQUIRE=` the six Grimstitch pieces. Three lanes, starts staggered 200 s apart, since parallel runs race on
`item_pool.json`.

## DPS

List DPS (the list's own sim). Request DPS from `tools/dps_report/verify.py` at 20000 iterations, seed 1, Undead.

| build | Phase 0 list | Phase 1 list | Phase 1 request (180 s) | hit |
|---|---|---|---|---|
| Combat Swords | 1048.30 | 1084.66 | 1084.55 | 13.3% |
| Seal Fate Swords | 1078.44 | 1120.12 | 1110.85 | 12.3% |
| Assassination (Mutilate) | 962.31 | 1019.15 | 1014.72 | 13.7% |
| Combat Daggers | 955.99 | 1019.04 | 1013.94 | 15.3% |
| Seal Fate Daggers | 1002.14 | 1066.82 | 1059.74 | 12.3% |
| Subtlety | 1027.95 | 1092.19 | 1084.09 | 12.3% |

Request DPS is with the step 6 knobs. Before them each request matched the rank run's own 180 s measure within 1 DPS (1083.3, 1110.5, 1014.2, 1013.6, 1060.6, 1084.4).

## Slot changes (Phase 0 to Phase 1)

Common to all six: neck to Seed of Unreason (278271), shoulder to Grimstitch Spaulders, chest to Grimstitch Chestpiece,
wrist Darkmantle Bracers to Forest Stalker's Bracers, hands to Grimstitch Gloves, legs to Grimstitch Pants, finger
Cutthroat's Signet to Loop of Lingering Echoes (278433, Don Julio's Band kept), ranged to Crystalstring Hornbow (278666).

| build | head | back | feet | other |
|---|---|---|---|---|
| Combat Swords | Outlaw's Collar to Bloodfang Hood | Cape of the Black Baron to Phantom Commander Cloak | Grimstitch Boots | neck from Mark of Fordring |
| Seal Fate Swords | Outlaw's Collar to Bloodfang Hood | Cape of the Black Baron to Phantom Commander Cloak | Grimstitch Boots | neck from Mark of Fordring |
| Assassination | Outlaw's Collar to Grimstitch Mask | Howler's Furs to Cloak of the Unerring (278412) | Stillwater Striders (278930) | trinket Chained Essence of Eranikus to Blackhand's Breadth |
| Combat Daggers | Outlaw's Collar to Bloodfang Hood | Howler's Furs to Phantom Commander Cloak | Grimstitch Boots | waist Darkmantle Belt to Assassin's Waistguard |
| Seal Fate Daggers | Outlaw's Collar to Bloodfang Hood | Howler's Furs to Phantom Commander Cloak | Grimstitch Boots | off hand Distracting Dagger to Eskhandar's Left Claw |
| Subtlety | Outlaw's Collar to Bloodfang Hood | Cape of the Black Baron to Phantom Commander Cloak | Grimstitch Boots | waist Darkmantle Belt to Assassin's Waistguard |

Weapons and trinkets otherwise kept: Combat Swords Teebu's Blazing Longsword and Greenhammer, Heart of Wyrmthalak and
Darkmoon Card: Maelstrom. The others Felstriker main hand (Teebu's for Seal Fate Swords), Heart of Wyrmthalak and
Blackhand's Breadth (Subtlety: Chained Essence of Eranikus).

None of master's 21 new epics made a list. The closest: Gloves of Stolen Divinity (3rd in hands), Nightsaber
Leggings, Cloak of the Verdant Conclave, Sacred Glade Talwar. Worldspine Maul, Vaelorian's Clutches, Wild God's Favor
and Band of the Better Half are in no list.

## Recall

`PHASE=1 SHORTLIST_CHECK=1 REQUIRE=<6 Grimstitch> SPEC=<spec>`: picks 17/17 in every spec. Required 114/114 (Combat
Swords), 99/99 (Assassination), 101/101 (Combat Daggers, Seal Fate Daggers, Seal Fate Swords), 102/102 (Subtlety, 1
"above a pick" kept). Not-in-pool items are the usual categories (later phase, Alliance only, class, profession,
weapon filter, excluded by ruling, item level floor).

## Set trap

- Grimstitch Armor (T1): taken at 5 pieces in every build (5P +8.1 to +23.7, the Eviscerate cost matters most to Seal
  Fate). The 6th piece, Grimstitch Mask, loses to Bloodfang Hood in five builds (by 3.4 in Combat Swords, 6.4 in Seal
  Fate Swords), so they wear 5P plus the T2 Classic helm. Assassination wears the Mask and swaps the Boots for
  Stillwater Striders instead. If Bloodfang Hood's Classic stats are wrong, the Mask takes head and all six pieces are worn.
- Spirit of Eskhandar: the trap skips weapon slots, so checked by hand on each request (Pelt back, Collar neck, Left
  Claw off hand for 3P, plus Right Claw main hand for 4P), 20000 iterations: 3P Combat Swords -15.0, Seal Fate Swords
  -8.8, Combat Daggers -15.4, Subtlety -11.2, Seal Fate Daggers (already has the Left Claw) -4.5. 4P Combat Swords
  -76.9, Seal Fate Swords -44.8. Assassination 2P -11.7 (its main hand must be a dagger, so no 3P). None kept.
- Scale of the Gods is spell damage vs Dragonkin, not a rogue set.

## Flagged picks

- Bloodfang Hood (16908): T2 with Classic stats, doubtful. In five lists.
- Darkmoon Card: Maelstrom (Combat Swords): doubtful.
- Greenhammer (279261, Combat Swords and Combat Daggers off hand): phase 1 doubtful.
- Teebu's Blazing Longsword (both swords builds): no Wowhead source.
- Eskhandar's Left Claw (Seal Fate Daggers off hand): new pick, sourced (Hyjal Summit, Bandalar, AllTheThings).

## T1 hold (what would change)

Under the earlier hold (T1 chest, gloves and legs at phase 2), Combat Swords finished at 1064.68 (20 below) with no
Grimstitch piece: it kept Dawn Armor, Darkspear Pauldrons and the Darkmantle bracers, grips, pants and footpads, and
took Assassin's Waistguard. The other builds would lose the 4P and 5P the same way (the trap's 5P was worth +8.1 to
+23.7). Only Combat Swords was finished on the held pool.

## Guides

No Phase 1 rogue BiS list with item ids yet. timesaver.gg (combat, assassination, subtlety, updated 2026-12-09) has a
"Phase 1 BiS (preview)" naming only the Grimstitch Armor set. rankedboost (2026-12-06) and conquestcapped combat
(2026-12-08) are pre-raid only. mobalytics refused the fetch. `guides/rogue.json` and `bis_guides.json` unchanged.

## Requests, race rows

`PHASE=1 python3 tools/dps_report/phase_gear.py rogue` moved the six requests and metas. `race_gear.py --write`
(needs `DASH_TREE=$PWD` and `build_bins.py` in a fresh session): only Dwarf rows keep a hit trade (Seal Fate Swords
+0.33, Subtlety +1.56, Combat Daggers +0.65). The other race rows were removed (no hit over the race's target). The
Gnome rotation overrides of Mutilate and Seal Fate Swords are kept.

`python3 tools/audit/gear/phase0_check.py --phase 1`: no rogue findings after the requests moved.

## Rotation knobs

Phase 1 moved hit to 12.3 to 15.3% and added the Grimstitch 5P (Eviscerate 5 energy cheaper), so all six were
searched: rotopt on each build's request, `-combined -durs 120,180,300 -iters 2000`, race knobs frozen, then each
candidate at 20000 iterations on seeds 1 and 1000003 at every length (kept when it wins the mean by 2 standard errors
and loses at no length). Deltas 120 / 180 / 300 s, seed 1 then seed 1000003:

| build | change | seed 1 | seed 1000003 | kept |
|---|---|---|---|---|
| Combat Swords | arSnd 1 to 6 | +2.8 / +1.6 / +1.0 | +2.4 / +1.4 / +0.8 | yes |
| Combat Daggers | shankEnergy 75 to 65 | +0.9 / +0.5 / +0.3 | +0.8 / +0.5 / +0.4 | yes |
| Mutilate | shankEnergy 75 to 85 | +1.3 / +0.7 / +0.3 | +0.8 / +0.3 / +0.1 | yes (just) |
| Combat Daggers | mhGap 0.1 | +0.2 / +0.1 / +0.0 | +0.7 / +0.7 / +0.3 | no |
| Mutilate | mhGap 0.1 | +1.0 / +0.7 / +0.7 | +0.6 / +0.4 / -0.1 | no |
| Seal Fate Swords | shankEnergy 100 | -0.6 / -0.2 / +0.3 | -0.8 / -0.4 / -0.2 | no |
| Seal Fate Daggers | shankEnergy 90 | -0.2 / -0.4 / -0.1 | -0.8 / -0.7 / -0.6 | no |
| Subtlety | mhGap 0.1 | +0.3 / +0.3 / +0.2 | +0.1 / 0.0 / -0.2 | no |
| Subtlety | sndRefresh 3 | +0.6 / +0.3 / -0.7 | +0.6 / +0.2 / -0.5 | no |

Talents not searched again. `rogue_presets.sh` carries the new knobs and its three gen60 lines regenerated
`ui/rogue/apls/level60_{combat_swords,combat_daggers,mutilate}.apl.json`. The synthetic gear now puts a placeholder
trinket (994202) in the on-use line, so the old trinket ids were kept by hand: only the knob values changed. The same
values went into the requests' rotations (and the Gnome Mutilate override). Requests after the change, 20000
iterations, seed 1: Combat Swords 1084.55 (+2.0), Combat Daggers 1013.94 (+0.3), Mutilate 1014.72 (+0.6), Gnome
Mutilate 1014.25. Rogue goldens unchanged by it.

## Code and goldens

- `TestForeverGrimstitchArmorBySetID` now counts the pieces' own hit (revealed 2026-12-10) on top of the 2P's 1%.
- Goldens regenerated (`go test --tags=with_db ./sim/rogue/...`): only the three "Phase5-AllItems-GrimstitchArmor"
  keys moved (Mutilate 575.44 to 690.61, Combat Daggers 469.997 to 583.529, Sinister Strike 550.47 to 687.17).
- `bis_phase0.sh`: the picks jq parenthesized, the same fix as master 11f00f6e4 (master's copy kept).

## Crafted tier rerun (2026-12-11)

Branch `claude/phase1-crafted-rogue-1211`, on master 0ea564d (after 70b76222 and the DB rebuild 9253c474, so the
crafted Grimstitch pieces 273928 to 273931 carry set 2099). `item_pool.json` already had 278487 and 278460.
`PHASE=1 RANK_ONLY=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` per spec. No list changed a pick: `GEAR_ONLY=1` from each
new list wrote a gear set byte-identical to the committed one. So the lists, gear sets, requests, metas, race rows,
faction copies and goldens are untouched. The new rank files only moved the list dps by noise and were not kept.

| build | old list dps | new list dps |
|---|---|---|
| Combat Swords | 1084.66 | 1085.07 |
| Seal Fate Swords | 1120.12 | 1120.12 |
| Assassination (Mutilate) | 1019.15 | 1020.35 |
| Combat Daggers | 1019.04 | 1019.24 |
| Seal Fate Daggers | 1066.82 | 1066.82 |
| Subtlety | 1092.19 | 1092.19 |

Subtlety and Seal Fate Daggers hit the 2 hour background limit in their effects pass, after the ranked list was
written, so their effects and shortlist files were not rewritten (the picks and list dps above are from the written list).

Set trap for the crafted pieces. The crafted Grimstitch Pants, Gloves, Spaulders and Boots are item level 60 copies of the
raid pieces (item level 65, one to three less of each stat, same set). On each request (10000 iterations, seed 1) every
swap of one or two raid pieces for crafted ones loses only that stat gap, so the 4P and 5P still count:

| build | 1 crafted | 2 crafted |
|---|---|---|
| Combat Swords | -1.7 to -2.3 | -3.5 to -4.4 |
| Seal Fate Swords | -1.7 to -2.5 | -3.4 to -4.4 |
| Assassination | -1.4 to -2.5 | -3.4 to -3.9 |
| Combat Daggers | -2.0 to -2.6 | -3.7 to -4.5 |
| Seal Fate Daggers | -1.3 to -2.1 | -3.1 to -4.6 |
| Subtlety | -2.2 to -2.8 | -3.9 to -4.7 |

Assassination's 6th piece as crafted Boots (for Stillwater Striders): -3.4. Nothing kept.

Flags: Worldspine Maul, Vaelorian's Clutches, Wild God's Favor and Band of the Better Half are in no rogue list.
