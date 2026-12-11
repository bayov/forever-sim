# Phase 1 re-rank: Hunter (2026-12-10)

Branch `claude/phase1-rerank-hunter-1210`. Phase 1 is end-of-phase BiS (user ruling 2026-12-10): all six Wildstalker
slots at phase 1, Artisan's Tier cap 2, every recipe and raid counts.

## Results

| Build | Phase 0 list | Phase 1 list | Request 180 s (se) | Recall (picks, guide items) |
|---|---|---|---|---|
| Beast Mastery | 1070.68 | 1099.04 | 1086.02 (0.20) | 16/16, 109/109 (11 not in pool) |
| Marksmanship | 1061.87 | 1098.36 | 1085.51 (0.25) | 16/16, 107/107 (10 not in pool) |
| Lone Wolf | 1041.12 | 1111.48 | 1103.97 (0.29) | 16/16, 60/60 (8 not in pool) |
| Survival | 989.51 | 1041.22 | 1041.58 (0.28) | 17/17, 161/161 (14 not in pool) |

- Request dps is wowsimcli on the report request, 180 s, seed 1, 20000 iterations. The pet variants:
  - Beast Mastery: wolf 1039.54, tallstrider 1028.38.
  - Marksmanship: wolf 1057.76, tallstrider 1052.08.
  - Survival: wolf 1017.95, tallstrider 1009.63.
- A list's dps scores on-use items on 90 s, so it sits above the 180 s request when the set wears an on-use item:
  - Survival wears no on-use trinket and matches to 0.4.
  - Beast Mastery and Marksmanship wear Chained Essence of Eranikus and sit about 13 below their lists. The Phase 0
    4P trap set showed the same gap (list 1091.2, 180 s 1079.5).
  - Lone Wolf sits 7.5 below.
  - The runs' 180 s lines were in logs a container restart wiped, so this gap is explained but not re-measured.
- The lists were made in full on c37381a (all six T1 slots), then all slots were re-ranked with `RANK_ONLY=1` on
  fb853b5, which carries the 21 raid epics (3bdd6288) and the Phase 1 item effects (56665c9b). Only Lone Wolf
  changed there: Chained Essence of Eranikus to Heart of Wyrmthalak (1108.9 to 1111.48).
- Recall is `SHORTLIST_CHECK=1` on the final lists. Listed items are all kept except 7 of 347 for Lone Wolf. The
  items not in the pool are faction, profession BoP or later-phase items (Core Marksman Rifle), as last round.
- Running the four checks at once broke Marksmanship's on a jq parse error, likely because each run rewrites
  `item_pool.json` at start. Run alone, it passed.
- `phase0_check.py --phase 1` is clean for hunter. No list wears more than 2 Artisan's Tier items: Wildstalker's
  Spaulders 280897 and Wildstalker's Greaves 280894 are the raid pieces, not the crafted 273902.

## Slot changes (Phase 0 item to Phase 1 item)

**Beast Mastery** (list 1070.68 to 1099.04):
- neck: Pendant of Celerity to Onyxia Tooth Pendant
- back: Cape of the Black Baron to Phantom Commander Cloak
- wrist: Beastmaster's Bindings to Kindred Bands
- hands: Mourning Handguards to Longwatch Handguards
- waist: Ranger's Belt to Moonsplitter Cord
- feet: Windreaver Greaves to Boots of Emerald Lightning
- finger: Don Julio's Band + Cutthroat's Signet to Don Julio's Band + Gloomrunner's Ring
- mainhand: Beastslayer's Trident to Blackmaw Chopper

**Marksmanship** (list 1061.87 to 1098.36):
- neck: Mark of Fordring to Seed of Unreason
- shoulder: Darkspear Epaulets to Wildstalker's Spaulders
- back: Cape of the Black Baron to Phantom Commander Cloak
- wrist: Forest Stalker's Bracers to Kindred Bands
- hands: Raider Gloves to Longwatch Handguards
- waist: Marksman's Girdle to Moonsplitter Cord
- feet: Windreaver Greaves to Boots of Emerald Lightning
- finger: Don Julio's Band + Cutthroat's Signet to Gloomrunner's Ring + Don Julio's Band
- mainhand: Beastslayer's Trident to Blackmaw Chopper
- ranged: Eaglehorn Long Bow to Crystalstring Hornbow

**Lone Wolf** (list 1041.12 to 1111.48):
- neck: Pendant of Celerity to Onyxia Tooth Pendant
- shoulder: Theramore Epaulets to Wildstalker's Spaulders
- back: Cape of the Black Baron to Phantom Commander Cloak
- wrist: Marksman Bands to Kindred Bands
- hands: Mourning Handguards to Longwatch Handguards
- waist: Marksman's Girdle to Moonsplitter Cord
- feet: Windreaver Greaves to Boots of Emerald Lightning
- finger: Don Julio's Band + Cutthroat's Signet to Loop of Lingering Echoes + Gloomrunner's Ring
- trinket: Blackhand's Breadth + Chained Essence of Eranikus to Blackhand's Breadth + Heart of Wyrmthalak
- mainhand: Bear Poking Stick to Blackmaw Chopper
- ranged: Eaglehorn Long Bow to Crystalstring Hornbow

**Survival** (list 989.51 to 1041.22):
- neck: Mark of Fordring to Seed of Unreason
- shoulder: Darkspear Epaulets to Wildstalker's Spaulders
- back: Cape of the Black Baron to Phantom Commander Cloak
- wrist: Forest Stalker's Bracers to Kindred Bands
- hands: Raider Gloves to Longwatch Handguards
- waist: Warpwood Binding to Winterhide Cinch
- feet: Windreaver Greaves to Wildstalker's Greaves
- finger: Don Julio's Band + Cutthroat's Signet to Don Julio's Band + Loop of Lingering Echoes
- ranged: Blackcrow to Crystalstring Hornbow

## Set trap (Wildstalker Armor, set 2101)

Bonuses:
- 2P: 1% attack and cast speed.
- 3P: trap cooldown.
- 4P: +24 AP.
- 5P: Aimed and Multi-Shot cooldown -1 s.

The effect values for Beast Mastery are 2P +5.7, 3P 0, 4P +6.5 and 5P +11.1.

| Build | List | 6P start, full search | 4P start (helm, spaulders, gauntlets, greaves) | 4P at 180 s |
|---|---|---|---|---|
| Beast Mastery | 1099.04 | 1093.5, keeps 5P (drops the helm) | 1091.23 | 1079.5 |
| Marksmanship | 1098.36 | 1099.1, the set dissolves to the list's pieces | 1086.0 | 1071.4 |
| Lone Wolf | 1108.9 | 1105.72, keeps 5P (helm swapped out) | 1095.22 | 1081.9 |
| Survival | 1041.22 | 1025.6 | 1039.79 | 1039.8 |

No start beats its list:
- The 6P searches either fall back to a 5P set below the list or dissolve to the list itself.
- Survival's 4P start is within noise of its list at 180 s, and the list keeps 2P (spaulders and greaves).
- The trap ran before the Lone Wolf trinket change, so its Lone Wolf column compares to 1108.9.
- A container restart killed three of the 6P runs after their search rounds had finished. Their results come from the
  logs.

## Faction copies

`RANK_ONLY=1 RACE=<race> SLOTS=<slots>`, then `GEAR_ONLY=1 GEAR_OUT=<copy>`:

| Copy | Race | Slot changes | List |
|---|---|---|---|
| `level60_phase1_hunter_bm_alliance` | Human | Darkspear Epaulets to Wildstalker's Spaulders, Outrider's Chain Leggings to Sentinel's Chain Leggings | 1090.84 |
| `level60_phase1_hunter_mm_alliance` | Human | Outrider's to Sentinel's | 1094.47 |
| `level60_phase1_hunter_sv_alliance` | Human | Outrider's to Sentinel's | 1033.42 |
| `level60_phase1_hunter_lw_horde` | Orc | Sentinel's to Outrider's | 1104.52 |

- `phase_gear.py hunter` moved the 10 requests and metas to the Phase 1 sets.
- `race_gear.py <10 ids> --write` wrote the race rows. It needs `DASH_TREE` and `DASH_BIN` with a built `dashstats`.

- A test-merge of master 70b7622 put the crafted Artisan's legs, gloves and greaves (273900, 273901, 273903) in set
  2101. So I re-ranked all four lists (RANK_ONLY) on that merged master on 2026-12-11. No pick changed in any build, and
  the list dps is the same (1099.04, 1098.36, 1111.48, 1041.22). Only the alternates were re-scored. The gear sets, the
  faction copies and the race rows still hold. `phase0_check.py --phase 1` has no hunter findings, so the Artisan's cap
  of 2 holds.

## Rotation and talents (step 6)

I skipped the knob search because the stat mix moved little:
- Hit stays at the 8% cap (7.9 to 8.0 on the race rows).
- Gear Agility moves by -17 to +18, and attack power moves by 0 to +50.
- Intellect roughly doubles (+19 to +62). That only matters if mana runs out, and Lone Wolf's set runs out of mana
  at about 225 s, past the 180 s fight.
- A 300 s check of the mana knobs is the one open item.

## Goldens

`go test --tags=with_db ./sim/hunter/...`:
- Only the `AllItems-WildstalkerArmor` row moved, in all five tests (Beast Mastery 978.7 to 1163.1, Hawk 1029.3 to
  1211.9, Marksmanship 1026.7 to 1240.0, Lone Wolf 997.9 to 1239.6, Survival 796.2 to 988.6).
- Clean master fails the same way. Merge 9f49655 brought an item DB that replaced the set's hidden stats with real
  ones, so the change is expected and needs no sim change.

## Guides

- timesaver.gg has Phase 1 previews (2026-12-09) for Beast Mastery, Marksmanship and Survival, saved in
  `gear_pick_1206/guides/hunter.json` and `bis_guides.json`.
- The saved items hold one Wildstalker piece (legs 273900, alt 280895), although the page shows tier in more slots.
  The preview may not list all six.
- There is no Lone Wolf Phase 1 guide. Conquest Capped, Coach Carry and the combined timesaver page are still
  pre-raid.

## Flagged picks

- Black Dragonscale Helm 252605 (all four) and Outrider's Chain Leggings 22673 (Beast Mastery, Marksmanship,
  Survival): content tag `avail: skipped` ("Skipped for now", user 2026-12-06), yet picked, as in Phase 0.
- Boots of Emerald Lightning 278444 (Beast Mastery, Marksmanship, Lone Wolf): raid loot with no known boss.
- Darkmoon Card: Maelstrom 19289 (Survival): `avail: doubtful`, Forever card drops unconfirmed.
- Teebu's Blazing Longsword 1728 (Survival): world drop, price from the Classic AH.
- Every Hyjal and Barrow Deeps pick has stats from foreverchanges.pro (revealed by 2026-12-10).
- No list picks Worldspine Maul, Vaelorian's Clutches or Wild God's Favor.
- Band of the Better Half 284716 (`avail: doubtful`, no source) is listed only, not picked.
- 273900 legs, 273901 gloves and 273903 greaves are ilvl 60 Hyjal drops with no setId. They rank as plain items,
  not set pieces.

## Process notes

- The Go protos aren't committed. Each container needs `protoc -I=./proto --go_out=./sim/core ./proto/*.proto`
  with protoc-gen-go v1.36.6, again after any proto merge.
- Master 5246b24 broke the `$picks` jq in `bis_phase0.sh` (fixed on master 11f00f6).
- Container restarts wiped the scratch logs twice.
