# Phase 1 re-rank: Warrior (2026-12-10)

Premise: the user's ruling of 2026-12-10. Phase 1 is end-of-phase BiS, with all raid content, every recipe and the seed
pod, all six T1 pieces at phase 1, and the Artisan's Tier cap at 2. Every list comes from a full
`PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` run on a tree with 3bdd6288 (raid epics) and 56665c9b (Phase 1 item
effects), and the specs ran one at a time. Arms, Fury 2H and Fury DW were first ranked before 3bdd6288. They were
ranked again on it and kept every pick. Master was merged again at 84eaf4449. Its one new plate item, Direclaw Greaves
(278459), loses in every build's feet slot:

| build | without / with Direclaw Greaves |
|---|---|
| Arms | 1054.46 / 1048.60 |
| Fury DW | 1104.89 / 1097.70 |
| Fury 2H | 1108.68 / 1104.62 |
| Prot balanced | 4204.9 / 4163.5 |
| Prot max threat | 5261.1 / 5215.5 |
| Prot max survival | 3007.0 / 2854.3 |

## Results

The list column is the list's `dps` field. For DPS specs that is the 180 s sim plus the use values measured at 90 s.
The request column is `verify.py <req> 20000 1 Orc`, on the current tree for both sets. For tanks the score is
rotopt's tank objective over the six bosses. The stored Phase 0 tank lists predate sim changes, so their sets were
measured again on this tree (`trap_tank.py`, 2000 iterations).

| build | list P0 / P1 | request or score, P0 set / P1 set (current tree) |
|---|---|---|
| Arms | 1024.95 / 1053.72 | 1017.47 / 1054.46 (se 0.51) |
| Fury 2H | 1054.39 / 1114.96 | 1044.45 / 1108.68 (se 0.50) |
| Fury DW | 1066.55 / 1112.78 | 1045.18 / 1104.89 (se 0.42) |
| Prot balanced | 3822.62 / 4220.07 | 3701.0 / 4204.9 |
| Prot max threat | 4873.41 / 5260.66 | 4791.8 / 5261.1 |
| Prot max survival | 2475.31 / 3012.69 | 2349.3 / 3007.0 |

Each request sims to its list within noise. The list's own 180 s line is Arms 1054.2, Fury 2H 1108.8 and Fury DW
1105.5, and each tank run's `[0..5]s` line equals its trap set score. The duty variants (battle shout and sunder) and
Arms dragonkin wear the same sets, and their metas carry the new verify.

## Slot changes (Phase 0 item to Phase 1 item)

**Arms:**
- neck: Mark of Fordring to Seed of Unreason
- shoulder: Darkspear Epaulets to Shoulders of Glory
- back: Howler's Furs to Cloak of the Unerring
- chest: Timbermaw Tunic to Breastplate of Glory
- wrist: Forest Stalker's Bracers to Bearclaw Bracers
- hands: Stormshroud Gloves to Gauntlets of Glory
- waist: Valiant's Waistguard to Shattering Star Girdle
- feet: Battleboots of Heroism to Greaves of Glory
- rings: Engraved Band to Loop of Lingering Echoes, Don Julio's Band kept
- head enchant: Arcanum of Rapidity to Lesser Arcanum of Voracity (Strength)

**Fury 2H:**
- neck: Beads of Ogre Might to Onyxia Tooth Pendant
- shoulder: Darkspear Epaulets to Shoulders of Glory
- back: Howler's Furs to Cloak of the Unerring
- wrist: Berserker Bracers to Bearclaw Bracers
- hands: Raider Gauntlets to Gauntlets of Glory
- waist: Valiant's Waistguard to Winterhide Cinch
- rings: Engraved Band to Band of the Better Half, Don Julio's Band kept

**Fury DW:**
- neck: Mark of Fordring to Seed of Unreason
- shoulder: Darkspear Epaulets to Shoulders of Glory
- back: Howler's Furs to Cloak of the Unerring
- chest: Timbermaw Tunic to Breastplate of Glory
- hands: Raider Gauntlets to Gauntlets of Glory
- waist: Valiant's Waistguard to Winterhide Cinch
- feet: Furbolg Berserker's Boots to Greaves of Glory
- rings: Painweaver Band to Loop of Lingering Echoes, Don Julio's Band kept
- ranged: Satyr's Bow to Bloodseeker

**Prot balanced:**
- head: Lionheart Helm to Helm of the Unbreakable
- neck: Horn of Ve'han to Gorget of Remorse
- shoulder: Defiler's Plate Spaulders to Shoulders of Glory
- back: Howler's Furs to Cloak of the Unerring
- chest: Breastplate of Heroism to Breastplate of Glory
- hands: Raider Gauntlets to Gauntlets of Glory
- waist: Brigam Girdle to Shattering Star Girdle
- legs: Outrider's Plate Legguards to Legplates of Glory
- feet: Sabatons of Heroism to Greaves of Glory
- rings: Legionnaire's Band and Myrmidon's Signet to Gloomrunner's Ring and Warden's Signet of Ferocity
- ranged: Carapace Spine Crossbow to Crystalstring Hornbow
- feet enchant: Greater Agility to Wild Leather Armor Kit

**Prot max threat:**
- neck: Beads of Ogre Might to Gorget of Remorse
- shoulder: Spaulders of Containment to Shoulders of Glory
- back: Howler's Furs to Cloak of the Unerring
- chest: Breastplate of Heroism to Breastplate of Glory
- wrist: Berserker Bracers to Bearclaw Bracers
- hands: Raider Gauntlets to Gauntlets of Glory
- waist: Valiant's Waistguard to Warbelt of the Wildlord
- feet: Furbolg Berserker's Boots to Greaves of Glory
- rings: Myrmidon's Signet to Band of the Better Half, Don Julio's Band kept
- offhand: Blackskull Shield to Evergreen Shield

**Prot max survival:**
- head: Faceguard of Heroism to Helm of Wrath
- neck: Horn of Ve'han to Oath of Elune
- shoulder: Defiler's Plate Spaulders to Pauldrons of Glory
- back: Shifting Cloak to Omenfur Pelt
- chest: Chestguard of Heroism to Breastplate of Glory
- wrist: Wristguards of Heroism to Dream Prison Shackles
- hands: Handguards of Heroism to Gauntlets of Glory
- waist: Valiant's Waistguard to Belt of Fallen Kingdoms
- legs: Legguards of Heroism to Legplates of Glory
- feet: Sabatons of Heroism to Sabatons of Glory
- rings: Cutthroat's Signet and Don Julio's Band to Gloomrunner's Ring and Warden's Signet of Vigilance
- offhand: The Immovable Object to Barrow Bastion
- ranged: Blackcrow to Crystalstring Hornbow
- enchants: Wild Leather Armor Kit on chest, hands, legs and feet, for Greater Stats, Superior Strength, Lesser
  Arcanum of Voracity and Greater Agility

## Set trap

Each trap starts from the list's set and moves through each bonus point. The pieces the list doesn't wear go back to
their Phase 0 items. DPS cases use verify.py at 20000 iterations, seed 1. Tank cases use `trap_tank.py` at 2000
iterations.

- **Arms: keep Battlegear 4P.**

  | case | dps |
  |---|---|
  | set | 1054.46 |
  | 5P with helm | 1030.13 |
  | 5P with legs | 1042.95 |
  | 6P | 1009.42 |

- **Fury 2H: keep Battlegear 2P** (shoulders and hands).

  | case | dps |
  |---|---|
  | set | 1108.68 |
  | 3P with feet | 1103.96 |
  | 3P with chest | 1083.00 |
  | 4P, best case | 1103.12 |
  | 5P, best case | 1097.47 |
  | 6P | 1064.72 |

- **Fury DW: keep Battlegear 4P.**

  | case | dps |
  |---|---|
  | set | 1104.89 |
  | 3P, best case | 1092.71 |
  | 2P, best case | 1087.61 |
  | 5P with legs | 1098.23 |
  | 5P with helm | 1086.01 |
  | 6P | 1065.02 |

- **Prot balanced: keep Battlegear 5P.**

  | case | score |
  |---|---|
  | set | 4204.9 |
  | 4P without legs | 4197.4 |
  | 4P, other cases | 4144.0 to 4177.3 |
  | 6P | 4186.9 |
  | Battlegear 3P plus Battleplate 2P | 4146.4 |
  | Battleplate 5P | 3992.1 |

- **Prot max threat: keep Battlegear 4P.**

  | case | score |
  |---|---|
  | set | 5261.1 |
  | 3P | 5141.8 to 5209.3 |
  | 5P with legs | 5246.3 |
  | 5P with helm | 5193.2 |
  | 6P | 5137.9 |
  | Battleplate 4P | 5023.6 |
  | Battlegear 2P plus Battleplate 2P | 5158.7 |

- **Prot max survival: keep Battlegear 3P plus Battleplate 2P** (Pauldrons and Sabatons).

  | case | score |
  |---|---|
  | set | 3007.0 |
  | Battleplate 3P to 6P | 2950.6, 2911.3, 2836.7, 2878.5 |
  | Battlegear 4P | 2986.3 |
  | Battlegear 5P | 2885.3 |
  | without the Battlegear bonus | 2914.7 |
  | without the Battleplate bonus | 2965.8 |

Spirit of Eskhandar (2P Humanoid Slaying, 3P crit, 4P Call of Eskhandar, all simmed) loses at every point. Eskhandar's
Pelt is second on back in every shortlist, but it doesn't win alone or in the set:

| build | set | Eskhandar case |
|---|---|---|
| Fury DW | 1104.89 | 2P pelt and collar 1088.99, 2P pelt and left claw 1087.91, 3P 1087.52, 2P claws 1022.41, 4P 1018.75 |
| Arms | 1054.46 | 2P pelt and collar 1040.94 |
| Fury 2H | 1108.68 | 2P pelt and collar 1083.81 |
| Prot balanced | 4204.9 | 2P 4149.8 |
| Prot max threat | 5261.1 | 2P 5182.3 |
| Prot max survival | 3007.0 | 2P 2938.6 |

Scale of the Gods gives resistance and spell damage vs Dragonkin, and neither of its trinkets is on a warrior shortlist.
The Battleplate 3P (Challenging Shout) and
4P (1.2% less dodged or parried) are not simmed, and only max survival wears Battleplate, at 2P. Battleplate of Glory
(2103) wasn't registered as a set at all. It is now (`sim/warrior/item_sets_pve.go`, test
`TestForeverBattleplateOfGloryRegistered`).

## Recall

`PHASE=1 SHORTLIST_CHECK=1` was re-run on the final pool for every spec, with exit 0. Picks were kept 16/16 (Arms and
Fury 2H) or 17/17 (the other four), and no item ranks above a pick. Required guide items were kept in full:

| build | required guide items kept |
|---|---|
| Arms | 107/107 |
| Fury 2H | 113/113 |
| Fury DW | 111/111 |
| Prot (all three) | 144/144 |

Listed items were kept in full except two:
- Prot max threat: 360/369, missing items at rank 30 and below, such as Abyssal War Beads.
- Prot max survival: 354/372, missing items at rank 24 and below, such as Stockade Pauldrons.

Guide items not in the pool all have known reasons: Alliance only, later phases, professions, PvP rank.

## Guides

The guides are timesaver.gg's Phase 1 preview pages for Arms, Fury and Protection ("Updated 9 Dec 2026", read
2026-12-10, URL suffix `#phase1`). They are in `gear_pick_1206/guides/warrior.json` and `bis_guides.json`, with the
Glory ids. No guide lists raid drops yet (note `phase1_raid_drops`). Rankedboost (no raid picks yet) and mobalytics
(403) were left out.

## Flagged picks

- Band of the Better Half (Fury 2H, max threat): doubtful, with no source in our data. Its set Partners in Crime is not
  simmed. 12 Expertise is modelled.
- Lionheart Helm and Titanic Leggings (Arms, Fury 2H, Fury DW, max threat): doubtful. The Lionheart plans are a rare
  drop, and the Titanic plans have no Forever source.
- Helm of Wrath (max survival): Tier 2 helm on Classic stats, since Forever still hides them. It is worth about 65
  score over the Greathelm of Glory (2941.9) or the Phase 0 helm (2936.4).
- Evergreen Shield (max threat): doubtful, its plans have no source.
- Alcor's Sunrazor (all three prot): doubtful, a random world drop.
- Helm of the Unbreakable (balanced): raid loot, boss not known yet.
- Worldspine Maul, Vaelorian's Clutches and Wild God's Favor take no warrior pick. Worldspine Maul is 92 dps under
  Destiny for Arms (963.79 vs 1055.69).
- Artisan's Tier: no list holds more than 2.

## Under the T1 hold (chest, gloves and legs at phase 2)

These were ranked on the earlier pool:
- Arms was 1037.21. It loses Breastplate, Gauntlets and Greaves of Glory and Shattering Star Girdle, and takes Timbermaw
  Tunic, Great-Horn Gauntlets, Battleboots of Heroism, Warbelt of the Wildlord, Band of the Better Half and Arcanum of
  Rapidity.
- Fury 2H was 1110.18, with Greaves of Glory on the feet for Battleboots of Heroism. It is otherwise the same list.

Fury DW and the tanks were not ranked under the hold. Each wears a held piece and would lose it:
- Fury DW: chest and hands, which breaks 4P.
- Prot balanced: chest, hands and legs, which breaks 5P.
- Prot max threat: chest and hands.
- Prot max survival: chest, hands and legs, which loses the Battlegear 2P.

## Other changes

- `tools/rotopt/bis_phase0.sh`: the picks jq filter is wrapped in parentheses. Every PHASE 1 search wrote {out, n} into
  the settings after the Artisan merge.
- `phase0_content.json` gained one tag: Onyxia Blood Talisman (18406), the Onyxia head quest reward, phase 1. Band of
  the Better Half took master's entry.
- No faction copies: no pick is Horde only, and the one faction enchant (Alliance) is on no set. `race_gear.py --write`
  keeps a Dwarf row for Arms (+5.29) and Fury 2H (+6.19), which trade 1% hit over the cap for Strength. Every other
  race row was dropped because it has no hit-trade step.
- Requests and metas point at the Phase 1 sets (`PHASE=1 phase_gear.py warrior`: 10 builds and 3 bench rows).
- Knob search: not re-run. Hit stays at the cap (Arms 8.2%, Fury 2H 8.0%, Fury DW 8.7%) and the mix shift is mostly
  Strength and AP from T1 and the raid pieces.
- Goldens: `TestP1DPSWarrior.results` (140 values moved, AllItems rows and the Undead, Troll and Tauren settings rows
  about 20 dps lower, from the Phase 1 item DB) and `TestP1TankWarrior.results` (2 AllItems rows). Both packages pass
  on the final merge.
- `phase0_check.py --phase 1`: no warrior finding after `phase_gear.py`.

## Crafted tier rerun (2026-12-11)

Before 70b76222 and 9253c474 the four crafted Battlegear of Glory pieces (Legplates, Gauntlets, Shoulders and Greaves,
273944 to 273947) and the four crafted Battleplate pieces (273948 to 273951) had no set ID. Every list was ranked
again on master 0ea564de with `PHASE=1 RANK_ONLY=1`. Item pool already had 278487 and 278460.

| build | list dps or score, old / new | list |
|---|---|---|
| Arms | 1053.72 / 1053.72 | same |
| Fury 2H | 1114.96 / 1114.96 | same |
| Fury DW | 1112.78 / 1112.78 | same |
| Prot balanced | 4220.07 / 4220.07 | same |
| Prot max threat | 5260.66 / 5291.09 | changed (from the set trap) |
| Prot max survival | 3012.69 / 3012.69 | same |

Ranked on its own, no crafted piece gets in. Each crafted piece fills a slot whose raid piece is in the same set and has
better stats, so swapping it in leaves the bonus count the same. The crafted piece ranks second or close behind:

| build | crafted shoulder / hands / legs / feet, loss |
|---|---|
| Arms | 1.59 / 1.59 / 14.06 / 1.07 |
| Fury 2H | 4.09 / 4.09 / not top 4 / 2.98 |
| Fury DW | 1.25 / 1.25 / 12.83 / 1.95 |
| Prot balanced | 18.97 / 20.15 / 23.10 / 16.35 |
| Prot max threat | 13.33 / 13.88 / 38.14 / 10.22 |
| Prot max survival | 45.09 (Pauldrons) / 38.33 / 50.95 / 44.57 (Sabatons) |

### Set trap with crafted pieces

DPS: verify.py at 20000 iterations, seed 1, on the requests (se about 0.5). C means crafted.

| case | dps |
|---|---|
| Arms set (4P) | 1054.46 |
| Arms 5P, C legs | 1039.94 |
| Arms 5P, C legs and C feet | 1038.89 |
| Arms 6P, C legs and raid helm | 1006.42 |
| Arms 6P, C legs, C feet and raid helm | 1005.40 |
| Fury 2H set (2P) | 1108.68 |
| Fury 2H 3P, C feet | 1102.66 |
| Fury 2H 4P, C feet and C legs | 1086.07 |
| Fury 2H 5P, plus raid chest | 1092.68 |
| Fury 2H 6P, plus raid helm | 1060.22 |
| Fury DW set (4P) | 1104.89 |
| Fury DW 5P, C legs | 1094.89 |
| Fury DW 5P, C legs and C feet | 1093.60 |
| Fury DW 6P, C legs and raid helm | 1061.84 |

Tanks: the forced set scored by `RANK_ONLY=1 SLOTS=ranged` from a list with those picks (rotopt's tank objective,
same settings as the list).

| case | score |
|---|---|
| Balanced set (5P) | 4220.07 |
| Balanced 5P, C shoulders and C hands | 4185.89 |
| Balanced 6P, C legs, C feet and raid helm | 4159.70 |
| Max survival set | 3012.69 |
| Max survival Battleplate 4P (C Legguards, C Handguards) | 2898.76 |
| Max survival same bonuses, C Gauntlets and C Legplates | 2937.74 |
| Max threat set (4P) | 5260.66 |
| Max threat 5P, C legs and C feet, Bloodseeker | 5212.97 |
| Max threat 5P, C legs and C feet, Crystalstring Hornbow | 5269.15 |
| Max threat 6P, C legs, raid helm, Hornbow | 5177.64 |

The max threat 5P case wins once ranged moves to Crystalstring Hornbow. On the list's own set the Hornbow ranks 5248.75
(control run), and Bloodseeker 5260.66. This is a three slot move that the one-slot rank can't find. A full
`RANK_ONLY` from that set then put the raid Legplates back in for the crafted ones and Evergreen Shield out:

**Prot max threat, new list 5291.09 (+30.43):**
- legs: Titanic Leggings to Legplates of Glory (raid, 280901), Battlegear 5P
- feet: Greaves of Glory (raid) kept, crafted Greaves rank 10.1 under it
- offhand: Evergreen Shield to The Immovable Object (Evergreen 1.41 under it, within noise)
- ranged: Bloodseeker to Crystalstring Hornbow (Barrow Deeps, Chillhowl)

The new list has no crafted piece. The crafted pieces only revealed a two-slot set and ranged step the old list
missed. Wrist: Berserker Bracers rank 1.13 over the kept Bearclaw Bracers, within noise. No other pick has an item over
it.

Written: the list and shortlist, `level60_phase1_warrior_protection_max_threat.gear.json` (GEAR_ONLY), and
`PHASE=1 phase_gear.py warrior` (the tankbench request changed in exactly those three items). There are no faction copies
(no faction-only pick) and no race rows for the tanks. Goldens: `go test --tags=with_db ./sim/warrior/...` passes
unchanged, because no golden wears that set. `phase0_check.py --phase 1`: no warrior finding.

Flags: Band of the Better Half is still picked by Fury 2H and Prot max threat (doubtful, no source). No list picks
Worldspine Maul, Vaelorian's Clutches or Wild God's Favor. The new max threat list drops the doubtful Evergreen Shield.
Titanic Leggings (doubtful) are now only in Arms, Fury 2H and Fury DW.
