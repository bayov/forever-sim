# Gear re-rank: Warrior (2026-12-06)

Brief: `briefs/gear_rerank_group_1206.md`. Specs: arms, fury (2H), fury_dw, warrior_protection_balanced,
warrior_protection_max_threat, warrior_protection_max_survival. Every list was re-ranked in full on the shortlist
process: `SPEC=<spec> tools/rotopt/bis_phase0.sh`, N = 20, Phase 0. The DPS specs ran on master c474660 (with the
enchant phase cap fix); the tanks ran after the 7b1165f5 rulings were merged. Shortlist tables are next to each
list (`ui/{warrior,tank_warrior}/bis/level60_phase0_<spec>.shortlist.md`). The Alliance lists are in
`gear_rerank_warrior_1206/`.

No gear auditor item named a Warrior list, so `REQUIRE` was empty. The first Arms run (on 4d78e5e) picked Scourge
shoulder enchants (the enchant phase bug); it was thrown away and run again on c474660.

## Recall, shortlist size and run time

The shortlist holds 36 to 40 options per slot, and the pool holds hundreds. All picks were recalled by score alone.
No list had an entry above a pick past the noise.

| spec | picks recalled | by score at N >= | above a pick | shortlist build (cold) | full run |
|---|---|---|---|---|---|
| arms | 16/16 | 5 (Gargantuan Wristguards) | 0/0 | 1m53 | 40m18 |
| fury | 16/16 | 9 (Adventurer's Bracers of the Tiger) | 0/0 | 1m50 | 45m31 |
| fury_dw | 17/17 | 5 (Thrash Blade) | 0/0 | 3m10 | 54m34 |
| prot balanced | 15/15 (+2 Watchers' signets out of the pool) | 4 (Pauldrons of Heroism) | 0/0 | 4m58 | 36m37 |
| prot max threat | 15/15 (+2 Watchers' signets) | 3 (Bracers of Heroism) | 0/0 | 2m44 | 33m47 |
| prot max survival | 15/15 (+2 Watchers' signets) | 2 (Pauldrons of Heroism) | 0/0 | 4m30 | 35m12 |

Slot re-ranks after the rulings (`RANK_ONLY SLOTS=`): Arms trinket and ranged (5m52), fury_dw finger, main hand and
off hand (5m31), and prot Balanced and Max threat shoulder, hands and off hand (about 9 min each, for the included guide
items). Max threat's full run already had them (its pool was written after the fix), so its re-rank only confirmed.

## Capped totals of the final sets (scorer.md)

| spec | current set | final set |
|---|---|---|
| arms | hit 8.0% | hit 8.0% (at the cap) |
| fury | hit 8.3% | hit 8.0% (at the cap) |
| fury_dw | hit 9.0% | hit 9.0% (above 8%; the dual-wield cap of 27% is out of reach) |
| prot balanced | hit 8.0%, Defense 328 | hit 8.0%, Defense 328 (below 440) |
| prot max threat | hit 8.0%, Defense 312 | hit 8.0%, Defense 312 (below 440) |
| prot max survival | hit 1.7%, Defense 367 | hit 4.9%, Defense 370 (below 440) |

## Slot changes

Before means the 2026-12-04 lists, and after means the lists on this branch. The tank numbers are tank scores in each
preset's own column.

### Arms (Orc)

list 979.32 -> 991.84 (list value).

| slot | old | new |
|---|---|---|
| shoulder | Hermit's Pauldron | Darkspear Epaulets |
| wrist | Gargantuan Wristguards | Forest Stalker's Bracers |
| hands | Raider Gauntlets | Stormshroud Gloves |
| feet | Furbolg Berserker's Boots | Battleboots of Heroism |
| finger | Engraved Band, Watcher's Signet of Ferocity | Don Julio's Band, Engraved Band |
| trinket | Blackhand's Breadth, Darkmoon Card: Maelstrom | Hand of Justice, Heart of Wyrmthalak |

Darkmoon Card: Maelstrom tops the trinket ranking (+2.03), but at 20000 iterations it is -0.2 (0.6) against the pick,
so it is not confirmed. `phase0_check.py` still flags it as an open item; it is noise.

### Fury 2H (Orc)

list 999.58 -> 1016.99 (list value).

| slot | old | new |
|---|---|---|
| neck | Mark of Fordring | Beads of Ogre Might |
| shoulder | Hermit's Pauldron | Darkspear Epaulets |
| wrist | Adventurer's Bracers of the Tiger | Berserker Bracers |
| hands | Stormshroud Gloves | Raider Gauntlets |
| waist | Might of the Timbermaw | Valiant's Waistguard |
| feet | Furbolg Berserker's Boots | Battleboots of Heroism |
| finger | Engraved Band, Watcher's Signet of Ferocity | Don Julio's Band, Engraved Band |
| trinket | Blackhand's Breadth, Darkmoon Card: Maelstrom | Blackhand's Breadth, Heart of Wyrmthalak |

### Fury DW (Orc)

list 983.49 -> 1003.89 (list value).

| slot | old | new |
|---|---|---|
| finger | Cutthroat's Signet, Watcher's Signet of Ferocity | Don Julio's Band, Painweaver Band |
| trinket | Blackhand's Breadth, Darkmoon Card: Maelstrom | Blackhand's Breadth, Heart of Wyrmthalak |
| mainhand | Thrash Blade | Teebu's Blazing Longsword |
| ranged | Bloodseeker | Satyr's Bow |
| head enchant | Lesser Arcanum of Voracity | Arcanum of Rapidity |

The full run picked Warden's Signet of Ferocity. That is a Watchers' ring, out under 7b1165f5, so the finger slot was
ranked again and Painweaver Band came in (1008.0 to 1003.9).

### Protection Balanced (Undead)

list 3668.03 -> 3822.62 (list value).

| slot | old | new |
|---|---|---|
| shoulder | Pauldrons of Heroism | Defiler's Plate Spaulders |
| wrist | Bracers of Heroism | Berserker Bracers |
| hands | Gauntlets of Heroism | Raider Gauntlets |
| waist | Waistguard of Heroism | Brigam Girdle |
| legs | Handcrafted Mastersmith Leggings | Outrider's Plate Legguards |
| feet | Battleboots of Heroism | Sabatons of Heroism |
| finger | Tracker's Signet of Vigilance, Watcher's Signet of Vigilance | Legionnaire's Band, Myrmidon's Signet |
| mainhand | Iceblade Hacker | Alcor's Sunrazor |
| offhand | Evergreen Shield | The Immovable Object |
| ranged | Blackcrow | Carapace Spine Crossbow |
| offhand enchant | Enchant Shield - Greater Stamina | Thorium Shield Spike |
| back enchant | Enchant Cloak - Superior Defense | Enchant Cloak - Agility |
| mainhand enchant | Enchant Weapon - Agility | Enchant Weapon - Recovery |
| neck enchant | Enchant Necklace - Agility | Enchant Necklace - Strength |

### Protection Max threat (Undead)

list 4820.24 -> 4873.41 (list value).

| slot | old | new |
|---|---|---|
| wrist | Bracers of Heroism | Berserker Bracers |
| waist | Brigam Girdle | Valiant's Waistguard |
| finger | Tracker's Signet of Vigilance, Watcher's Signet of Vigilance | Don Julio's Band, Myrmidon's Signet |
| mainhand | Iceblade Hacker | Alcor's Sunrazor |
| offhand | Evergreen Shield | Blackskull Shield |
| offhand enchant | Enchant Shield - Greater Stamina | Thorium Shield Spike |
| mainhand enchant | Enchant Weapon - Crusader | Enchant Weapon - Recovery |

### Protection Max survival (Undead)

list 1889.92 -> 2475.31 (list value).

| slot | old | new |
|---|---|---|
| neck | Amulet of the Darkmoon | Horn of Ve'han |
| shoulder | Pauldrons of Heroism | Defiler's Plate Spaulders |
| chest | Breastplate of the Chromatic Flight | Chestguard of Heroism |
| finger | Tracker's Signet of Vigilance, Watcher's Signet of Vigilance | Cutthroat's Signet, Don Julio's Band |
| mainhand | Iceblade Hacker | Alcor's Sunrazor |
| offhand | Evergreen Shield | The Immovable Object |
| ranged | Eaglehorn Long Bow | Blackcrow |
| head enchant | Lesser Arcanum of Constitution | Lesser Arcanum of Resilience |
| mainhand enchant | Enchant Weapon - Agility | Enchant Weapon - Recovery |
| offhand enchant | Enchant Shield - Greater Stamina | Thorium Shield Spike |
| legs enchant | Lesser Arcanum of Constitution | Lesser Arcanum of Voracity |
| neck enchant | Enchant Necklace - Strength | Enchant Necklace - Agility |

The bench gives the old Max survival set 1882.3 (10.1) on today's sim, so the gain of about +590 is the gear, not a sim
change. It comes from Horn of Ve'han, The Immovable Object and the Thorium Shield Spike. The old list came from the old
EP-trimmed screen.

## The user rulings of 2026-12-06 on these specs

- Watchers' signets (7b1165f5): fury_dw's new pick (Warden's Signet of Ferocity) was replaced by Painweaver Band. All
  three old prot lists wore Tracker's and Watcher's Signets of Vigilance; their re-ranks ran after the ruling, and
  none of them picks one now. Arms and Fury didn't pick one after the re-rank.
- "skipped" (The Blackrock Slicer, Don Mauricio's Band of Domination): no Warrior list picks either.
- `phase0_check.py` (master 2028c3f): it flags no Warrior pick as excluded or skipped. The one flag is Arms' Maelstrom
  noise (above).

## Guide items

Every guide item of each spec is on its shortlist, except the ones below:
- Later phases: the Glory set, Quel'Serrar, Core Marksman Rifle, Blackfury, Black Amnesty, Razorsteel Shoulders,
  Fury Visor, Boots of Heroism (21995), Persuader, Forest Defender's Axe.
- Alliance only (the builds are Orc and Undead): Magni's Will, Highlander's Plate Girdle, Sentinel's Plate
  Legguards, Theramore Gauntlets and Epaulets, Stormstrike Hammer, Cleansed Vilebranch Medallion, Highborne Research
  Tablet, Talisman of Arathor. The Alliance copies rank these.
- Profession binds on pickup: Frozen Heart of the Mountain (Enchanting) and Legionite Glaive (Blacksmithing).
- Theramore Epaulets is mail.
- Excluded by ruling: the PvP rank pieces (Premier Mortarplate Boots and Shoulders, Premier Knight-Captain's Plate
  Girdle) and Warden's Signet of Vigilance (Watchers).
- Malgen's Long Bow is out, as the hand check rules (Theldren).
- **Pool bug, fixed:** six guide items were below the pool's ilvl 50 floor (`item_pool.go:377`), so they never reached
  the shortlist: Flurry Axe 871, Precisely Calibrated Boomstick 2100, Gloves of Holy Might 867, Blackskull Shield 1169,
  Edgemaster's Handguards 14551 and Sentinel's Pauldrons 250577. They are now `include` in `phase0_content.json`
  and ranked in their slots:
  - Blackskull Shield is now Max threat's shield.
  - Flurry Axe is +0.28 against fury_dw's off hand, which is noise.
  - Precisely Calibrated Boomstick is -1.7 against the Arms ranged pick.
  - The rogue and prot paladin guides list 871 and 2100 too.

## Content check additions

These items reached a top 5 or a pick but weren't listed, so the run exited at the unlisted check:
- Defiler's plate 20204, 20205, 20208, 20211, 20212 (Horde, doubtful: Arathi Basin unconfirmed).
- Highlander's spaulders 20057, 20058, 20059 (Alliance, doubtful).
- Sentinel's Plate Legguards 22672 (Alliance).
- Outrider's Bow 19558 (Horde).
- Band of Flesh, Willey's Portable Howitzer, Sawyer Family Seal, Band of the Ogre King, Pale Moon Cloak, Bracers of
  Valor.
- The Iron, Mithril and Thorium Shield Spikes in `phase0_enchants.json`. Another worker added Mithril and Thorium
  too; master's entries were kept.

## Faction copies

`RACE=RaceHuman RANK_ONLY=1 SLOTS=<faction slots>`, then `GEAR_ONLY` to `<gearOut>_alliance.gear.json`. The numbers
include the race change.

| spec | Horde picks | Alliance picks | list (Horde to Alliance) |
|---|---|---|---|
| arms | Darkspear Epaulets | Theramore Epaulets | 991.84 to 985.94 |
| fury | Darkspear Epaulets, Raider Gauntlets | Theramore Epaulets, Theramore Gauntlets | 1016.99 to 1010.0 |
| fury_dw | Darkspear Epaulets, Raider Gauntlets | Theramore Epaulets, Theramore Gauntlets | 1003.89 to 998.25 |
| prot balanced | Defiler's Plate Spaulders, Raider Gauntlets, Outrider's Plate Legguards, Legionnaire's Band | Highlander's Plate Spaulders, Theramore Gauntlets, Handcrafted Mastersmith Leggings, Don Julio's Band | 3822.62 to 3615.62 |
| prot max threat | Raider Gauntlets | Theramore Gauntlets | 4873.41 to 4759.25 |
| prot max survival | Defiler's Plate Spaulders | Highlander's Plate Spaulders | 2475.31 to 2048.35 |

The tank Alliance sets are new for Balanced and Max survival. Nothing in the tank pipeline reads them today; only
`provenance.json` names the Max threat one.

## Requests

The DPS requests were rebuilt with `bin/mksettings`, using each meta's own arguments (`-race Orc -duration 180 -sunder ramp`).
Only the equipment was written. The meta `verify` and `notes` were updated, and `published` is left for the re-sim.
The verify is `verify.py <req> 20000 1 Orc`:

| request | before (2026-12-03 verify) | after (stderr) | list |
|---|---|---|---|
| warrior__arms | 934.7 | 991.69 (0.47) | 991.84 |
| warrior__arms_dragonkin | 965.4 | 1028.83 (0.47) | |
| warrior__arms-duty-battle-shout | | 988.47 (0.47) | |
| warrior__arms-duty-sunder | 891.4 | 947.98 (0.46) | |
| warrior__fury (DW) | 976.4 | 999.06 (0.39) | 1003.89 |
| warrior__fury-duty-battle-shout | | 995.40 (0.39) | |
| warrior__fury-duty-sunder | | 964.27 (0.39) | |
| warrior__fury_2h | 987.1 | 1011.36 (0.49) | 1016.99 |
| warrior__fury_2h-duty-battle-shout | | 1007.92 (0.49) | |
| warrior__fury_2h-duty-sunder | | 976.33 (0.49) | |

`race_gear.py warrior__arms warrior__fury warrior__fury_2h --write`: the Alliance races wear the Alliance copies,
and the Dwarf keeps a 1% hit trade on Fury 2H (+6.13 ± 0.12). Only Warrior rows changed.

The tank requests (`tools/tankbench/req/warrior_protection_<preset>.json`) were changed in equipment only. Each was
benched with `tankbench -iters 4000 -first-seed 1 -labeled` on the six bosses, as the mean of its own column:

| preset | old set on today's sim | new set | new list |
|---|---|---|---|
| Balanced | 3671.0 (5.2) | 3834.0 (5.6) | 3822.62 |
| Max threat | 4824.7 (3.7) | 4884.2 (3.6) | 4873.41 |
| Max survival | 1882.3 (10.1) | 2468.5 (9.9) | 2475.31 |

`warrior_protection.json` is the synthetic tier fixture, which tests share; it is left unchanged.

## Open

- Arms' Maelstrom flag in `phase0_check.py` is noise (not confirmed at 20000 iterations).
- Defiler's Plate Spaulders (Arathi Basin, Defilers Exalted), picked on prot Balanced and Max survival, is doubtful
  while Arathi Basin is unconfirmed in Forever. Balanced's Warsong Gulch picks (Outrider's Plate Legguards, Legionnaire's
  Band) aren't tagged doubtful in the pool.
- The ilvl 50 floor drops guide items for other classes too (871 and 2100 are in the rogue and prot paladin guides).
