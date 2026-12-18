# Phase 1 re-rank: Warrior, after the Dec 14 raid item hotfix (2026-12-17)

Brief: `briefs/phase1_rerank_1217.md`. Every list comes from a full `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh`
started from the current Phase 1 list, on master 08ae04d (item DB b2382f30e, Dec 15 tuning live, Arms and Fury
re-tuned, Battleplate of Glory 4P with 1.2% expertise). Master was merged again at 525379f after the runs. Its only
change to the inputs was `"faction": "both"` on the Tier 1 helms and shoulders, which moves no Horde (Orc) build.

## Results

"Old set, current tree" is the old list's set as each run measured it at its start. The tank score is the reworked tank
objective (master 65cf009, 084e1b5, 9781f65: diminishing returns past the threat need, SafeDPS, a median DPS slot), so
the tank list fields from 2026-12-11 aren't on the same scale. Requests: `verify.py <req> 20000 1 Orc` (se about 0.5).
Tanks: rotopt `-eval` on the four Hyjal boss files at 10000 iterations.

| build | list field, old / new | old set, current tree / new set (rank log) | request |
|---|---|---|---|
| Arms | 1053.72 / 1151.34 | 1139.2 / 1150.3 | 1149.63 |
| Fury 2H | 1114.96 / 1193.79 | 1122.9 / 1188.1 | 1186.98 |
| Fury DW | 1112.78 / 1206.51 | 1120.7 / 1198.3 | 1199.21 |
| Prot balanced | 4220.07 / 2073.59 | 2004.4 / 2064.3 | 2064.3 |
| Prot max threat | 5291.09 / 2623.23 | 2599.9 / 2624.4 | 2624.4 |
| Prot max survival | 3012.69 / 820.18 | 717.2 (±15.5) / 832.9 | 832.9 |

Each request sims to its list's 180 s line within noise. The DPS list fields sit 1.7 to 7.3 over the request: that's the
use values measured at 90 s.

## Slot changes (old → new)

- **Arms** (Battlegear 4P kept): back Cloak of the Unerring (278412) → Eskhandar's Pelt (18204); neck Seed of Unreason
  (278271) → Locket of Forbidden Love (279498); waist Shattering Star Girdle (278303) → Frost Giant Belt (279517);
  finger Don Julio's Band (19325) → Band of Fallen Ambition (280212). Enchants unchanged.
- **Fury 2H** (Battlegear 2P, now shoulders and feet): chest Timbermaw Tunic (252484) → Warplate of Burden (278452);
  feet Battleboots of Heroism (226857) → Greaves of Glory (280900); hands Gauntlets of Glory (280899) → Grips of Fading
  Life (278239); main hand Destiny (647) → Wyr'raendor, the Rotcleaver (278217); neck Onyxia Tooth Pendant (18404) →
  Locket of Forbidden Love (279498); waist Winterhide Cinch (278616) → Moonsplitter Cord (278308); wrist Bearclaw
  Bracers (278322) → Bracers of Royal Authority (278549); finger Don Julio's Band (19325) → Band of Fallen Ambition
  (280212).
- **Fury DW** (Battlegear 4P → 2P, shoulders and feet): back Cloak of the Unerring → Eskhandar's Pelt (18204); chest
  Breastplate of Glory (280902) → Warplate of Burden (278452); hands Gauntlets of Glory → Grips of Fading Life
  (278239); head Lionheart Helm (12640) → Thaloruun, Crown of the Wild King (278488); main hand Teebu's Blazing
  Longsword (1728) → Deathbringer (17068); off hand Flurry Axe (871) → Yjn'raathma, Sword of the Still Wind (278224);
  neck Seed of Unreason → Locket of Forbidden Love (279498); ranged Bloodseeker (19107) → Crystalstring Hornbow
  (278666); waist Winterhide Cinch → Moonsplitter Cord (278308); wrist Battleborn Armbraces (12936) → Nightwarden
  Bindings (278977); fingers Don Julio's Band and Loop of Lingering Echoes (278433) → Ring of Last Light (278311) and
  Band of Fallen Ambition (280212).
- **Prot balanced** (Battlegear 5P kept): wrist Berserker Bracers (19578), Superior Strength → Bracers of Borrowed Power
  (280211), Greater Stamina; off hand The Immovable Object (19321) with Thorium Shield Spike → Bulwark of Lost Seasons
  (278216) with Shield Greater Stamina; finger Warden's Signet of Ferocity (275981) → Basaltus' Seal (278269); trinket
  Adaptive Combat Assistant (272437) → Royal Seal of Eldre'Thalas (18466); chest Greater Stats and legs Arcanum of
  Voracity → Wild Leather Armor Kit (1306532).
- **Prot max threat** (Battlegear 5P kept): finger Don Julio's Band → Basaltus' Seal (278269); trinket Adaptive Combat
  Assistant → Royal Seal of Eldre'Thalas (18466); waist Warbelt of the Wildlord (279497) → Shattering Star Girdle
  (278303); feet enchant Greater Agility → Wild Leather Armor Kit.
- **Prot max survival** (Battlegear 3P and Battleplate 2P kept): finger Warden's Signet of Vigilance (275984) →
  Basaltus' Seal (278269); head enchant → Arcanum of Protection (2545) on the same Helm of Wrath; trinket Adaptive
  Combat Assistant → Darkmoon Card: Heroism (19287); wrist Dream Prison Shackles (278507) → Kindred Bands (278499).

## Recall

`PHASE=1 SHORTLIST_CHECK=1` on every spec, exit 0. Picks kept in full, and no item ranks above a pick. Required guide
items kept in full. Listed items: rank 20 and below drop out as before.

| build | picks | required guide items | listed |
|---|---|---|---|
| Arms | 16/16 | 107/107 | 328/347 |
| Fury 2H | 16/16 | 113/113 | 330/349 |
| Fury DW | 17/17 | 111/111 | 347/373 |
| Prot balanced | 17/17 | 144/144 | 312/371 |
| Prot max threat | 17/17 | 144/144 | 319/367 |
| Prot max survival | 17/17 | 144/144 | 336/372 |

Guides: the timesaver.gg Arms, Fury and Protection pages now read "Updated 12 December 2026". They still name no raid
drop (Tier 1 slots and pre-raid items only), so `bis_guides.json` stays as it is.

## Set trap

DPS cases use verify.py at 20000 iterations, seed 1, Orc. Tank cases use rotopt `-eval` at 10000 iterations.

| Arms (4P) | dps | Fury 2H (2P) | dps | Fury DW (2P) | dps |
|---|---|---|---|---|---|
| set | 1149.63 | set | 1186.98 | set | 1199.21 |
| 3P, Direclaw feet | 1143.18 | no bonus | 1182.40 | no bonus | 1192.70 |
| 2P, Direclaw and Grips | 1151.18 | 3P chest | 1153.95 | 3P chest | 1173.26 |
| 5P raid legs | 1146.64 | 3P hands | 1172.85 | 3P hands | 1183.67 |
| 5P crafted legs | 1139.47 | 3P legs | 1169.59 | 3P legs | 1188.23 |
| 5P helm | 1133.39 | 4P | 1147.68 | 4P | 1166.38 |
| 6P | 1115.17 | 5P | 1147.51 | 5P | 1165.01 |
| Eskhandar Pelt and Collar | 1142.03 | 6P | 1136.52 | 6P | 1156.41 |
| Scale of the Gods | 1106.49 | Eskhandar 2P | 1177.60 | Eskhandar 2P / 4P | 1185.55 / 1037.13 |
| | | Scale of the Gods | 1149.52 | Scale of the Gods | 1156.18 |

| Prot balanced (5P) | score | Prot max threat (5P) | score | Prot max survival (BG 3P, BP 2P) | score |
|---|---|---|---|---|---|
| set | 2064.3 (se 1.8) | set | 2624.4 (se 1.2) | set | 832.9 (se 4.7) |
| 6P, Helm of Glory | 2065.9 | 6P | 2614.8 | BG 4P, BP 1P | 820.0 |
| 5P, Greathelm | 2067.0 | 5P, Greathelm | 2613.2 | BG 4P, BP 2P | 821.7 |
| 4P, no feet | 2043.1 | 4P, no feet | 2611.4 | BG 3P, BP 3P | 819.1 |
| 4P, no legs | 2037.8 | 4P, no legs | 2606.3 | Battleplate 4P | 806.6 |
| BG 3P, BP 2P | 2029.1 | BG 4P, BP 2P | 2597.4 | Battleplate 5P / 6P | 806.5 / 808.6 |
| BG 2P, BP 4P | 2036.0 | BG 2P, BP 4P | 2570.7 | Eskhandar 2P | 765.9 |
| Eskhandar 2P | 2045.6 | Eskhandar 2P | 2610.7 | Scale of the Gods | 718.1 |
| Scale of the Gods | 2008.7 | Scale of the Gods | 2586.0 | | |

Every list keeps its set. One case is over a list beyond noise. On Arms hands, Grips of Fading Life (278239) for Gauntlets
of Glory beats the list by 1.08 ± 0.27 at 160000 iterations (0.1%, the rank had Grips 0.18 under). Adding Direclaw
Greaves (278459) for Greaves of Glory makes it +1.67, but that gives up the 4P. That's a tie, and the ranked list stays.
The balanced helm cases (+1.6, +2.7) are inside the 1.8 se.

## Flagged picks

- Band of Fallen Ambition (280212; Arms, Fury 2H, Fury DW): doubtful, no known source.
- Nightwarden Bindings (278977; Fury DW): doubtful, no known source (revealed 2026-12-15, in no loot file).
- Warplate of Burden (278452; Fury 2H, Fury DW): no source Wowhead knows. Raid loot by its item ID.
- Locket of Forbidden Love (279498), Frost Giant Belt (279517), Thaloruun (278488, The Wild King): raid loot. The first
  two have no known boss.
- Wild Leather Armor Kit (1306532; balanced, max threat): doubtful enchant tag ("Phase 1 (raids of 2026-12-09)").
- Kept from the last round: Helm of Wrath (max survival, Classic stats), Alcor's Sunrazor (max survival), Titanic
  Leggings (Fury DW), Band of the Better Half (as before).
- Battlegear of Glory's 3P bonus is still "not modeled" in the logs.

## Other changes

- `tools/rotopt/bis_phase0.sh` writes the item pool to a temporary file and renames it. Every run rewrites
  `item_pool.json` first, so runs started together read it half-written: four of six died on a jq parse error and a
  bus error.
- `phase0_content.json`: 11 Phase 1 raid items the ranks found unlisted are now tagged. The three Hyjal items with a
  known boss are Bracers of Borrowed Power, Legplates of Predatory Instinct and Amalgamation Splitter. The four Barrow
  Deeps items with no boss known are Talons of the Iron Raven, Edge of Obsession, The Uncertain Circle and Hunter's
  Trophy. The four with no known source are tagged doubtful: Drazhuul, Mantle of Desire, Warden's Resolve and
  Nightwarden Bindings. `phase0_enchants.json`: Enchant Cloak - Lesser Shadow Resistance (13522), a Formula drop.
- Gear sets (`GEAR_ONLY=1 PHASE=1`) and `PHASE=1 phase_gear.py warrior`: 10 builds and 3 bench rows moved. No faction
  copies, since no pick is faction-only.
- Race rows (`race_gear.py ... --write`): Dwarf for Arms +5.97, Fury 2H +6.03, and a new Dwarf row for Fury DW
  (`warrior__fury`) +0.63. No Alliance row lacks a Tier 1 piece.
- Knob search (step 6): not re-run. The DPS rotations and talents were re-tuned for the Dec 15 changes just before this
  round. Hit stays at or over the 8% cap in the final sets: Arms 8.5%, Fury 2H 8.1%, and Fury DW 10.1%, where the
  search kept the extra hit for dual wield white swings.
- Report hashes: the 10 Warrior DPS builds moved (Arms, Arms dragonkin, Fury, Fury 2H and their duty variants). No
  other line moved. Goldens: `go test --tags=with_db ./sim/warrior/...` passes unchanged. No golden wears a report set.
