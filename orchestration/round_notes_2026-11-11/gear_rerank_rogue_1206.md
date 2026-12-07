# Rogue gear re-rank on the new pick process (2026-12-06)

Brief: `briefs/gear_rerank_group_1206.md`. Specs: rogue_assassination (request rogue__mutilate),
rogue_combat_swords, rogue_combat_daggers, rogue_seal_fate_swords, rogue_seal_fate_daggers, rogue_subtlety. All six
are Undead (Horde), the requests' race. This closes the rogue part of gear-20261206-1 (the four stale rogue lists) and
gear-20261206-2 (Subtlety's list was Night Elf with Electrified Dagger 19100, Alliance only; it is now ranked as Undead,
and 19100 is out of its pool).

## What ran, and on which master

Each spec ran `SPEC=<spec> tools/rotopt/bis_phase0.sh` in full (shortlist, screen, 2 paired SE, 20000-iteration
confirm, whole-set search, enchants). Two notices from the parent made me start runs again:

- Enchant phase cap (fixed on master c474660): my first runs started before it and were stopped before they wrote
  a list. Every list here was ranked on c474660 or later. No unlisted-enchant warning appears in any log.
- Rogue sim hotfixes (master cbe2aa310: Dual Wield Specialization 50/100%, poison and finisher base values): the
  Subtlety and Assassination lists ranked before it were thrown away and every spec ran again in full on cbe2aa310 or
  later.

| spec | full run on (merge sha) | run time | list sim |
|---|---|---|---|
| rogue_combat_swords | 4f151db11 | 38 min | e569ac5f1 (after the off hand and ranged re-rank) |
| rogue_combat_daggers | 0aa2f7bd6 | 52 min | e569ac5f1 |
| rogue_seal_fate_swords | fd538b600 | 48 min | e569ac5f1 |
| rogue_seal_fate_daggers | 4e9c89c1b | 76 min | 4e9c89c1b |
| rogue_assassination | aa1492735 | 55 min | aa1492735 |
| rogue_subtlety | 7682bf9f6 | 78 min | 7682bf9f6 |

The machine had 4 cores, and two runs shared it with a shortlist check. Flurry Axe (871) and Precisely Calibrated
Boomstick (2100) joined the pool on master 84334a4 (the ilvl 50 floor had dropped them). Combat Swords, Combat Daggers
and Seal Fate Swords had run before that. In their shortlists the axe scores 2nd to 3rd in the off hand on the swords
specs (16th on Combat Daggers) and the Boomstick 3rd to 4th in ranged. So those three got
`RANK_ONLY=1 SLOTS=offhand,ranged` (10 to 13 min each). Seal Fate Swords took the Boomstick for Bloodseeker
(1034.6 to 1035.9). The other two kept their picks. The other three specs ran after 84334a4.

## Recall check (`SHORTLIST_CHECK=1`, REQUIRE empty: the gear findings name no rogue item as open)

| spec | picks kept | needN for every pick | shortlist size | check time |
|---|---|---|---|---|
| assassination | 17 of 17 | 4 (Cutthroat's Signet) | 439 | 107 s |
| combat_swords | 17 of 17 | 4 (Cutthroat's Signet) | 431 | 115 s |
| combat_daggers | 17 of 17 | 4 (Cutthroat's Signet) | 479 | 102 s |
| seal_fate_swords | 17 of 17 | 6 (Ancient Bone Bow) | 402 | 88 s |
| seal_fate_daggers | 17 of 17 | 4 (Cutthroat's Signet) | 404 | 110 s |
| subtlety | 16 of 16 (19100 is Alliance, out of the Undead pool) | 6 (Ancient Bone Bow) | 429 | 147 s |

Every pick was kept without the current-pick rule, and there were no open "above a pick" items. N stays 20. The
final shortlists hold 396 to 452 options (20 to 56 a slot, the trinket slot the widest). A later check with
`REQUIRE=871,2100` kept both items on the three specs ranked before 84334a4.

## Guide items

bis_guides.json lists 115 to 131 items per spec. 88 to 103 are in the shortlist, and every one in the pool reached
the full sims. Each miss falls under one of these:

- Later phase: Darkmantle Belt and Spaulders (22002, 22008), Ebon Mask, Persuader, Black Amnesty, Core Marksman Rifle,
  the Grimstitch pieces.
- Alliance only, for these Horde requests: Theramore Pauldrons, Magni's Will, Highlander's Leather Girdle, Cloak of the
  Honor Guard, Highborne Research Tablet, both Cleansed Vilebranch trinkets, Sentinel's pieces.
- Class: Royal Seal of Eldre'Thalas (Hunter).
- Profession: Frozen Heart of the Mountain (Enchanting).
- The spec's weapon filter:
  - Assassination is daggers in both hands, so Greenhammer and Ironwood Blade drop.
  - Dagger main hands drop the main-hand-only swords and maces (Krol Blade, Ironfoe, Dal'Rend's).
- Excluded by ruling: Warden's Signet of Ferocity 275981 (no Watchers rings in Phase 0) and Malgen's Long Bow 22318
  (Banner of Provocation summon).
- Not in item_pool.json. Recorded here, not fixed:
  - 9533 Masons Fraternity Ring (ilvl 49), 275009 Emblem of Slamming (ilvl 47) and 274599 Oathbound Bracers (ilvl 39)
    are below the pool's ilvl 50 floor. The parent ruled earlier that 274599 stays out. The other two are no better
    than the picks' tier (blue items in the high 40s), so I didn't add include rows.
  - 226825 Darkmantle Tunic and 226829 Darkmantle Cap are client-invalid ids (forever_client_cache.json, hidden on
    the db). The other six pieces of that re-id set (226826 to 226832) are in the pool at Phase 0. The originals of
    these two (22009, 22005) are in the pool at Phase 3, so a rogue in Phase 0 can wear at most 6 Darkmantle pieces.
    If Forever does sell the tunic and cap, the pool is missing them; that needs a content check.

## Rulings that landed during the round

- The Watchers' signets are excluded in Phase 0 (7b1165f5). The old lists of five specs wore Watcher's Signet of
  Ferocity 275976, and Subtlety wore Warden's Signet 275981. Every new list takes Don Julio's Band in that ring slot.
- "skipped" (13285 The Blackrock Slicer, 22433 Don Mauricio's Band): no rogue list picks either one.
- `phase0_check.py` on the final lists flags no excluded or skipped pick. Its one rogue list flag:
  - Subtlety ranged: Deep Jungle Rifle sits 1.21 above the pick in the screen.
  - The 20000-iteration confirm measured it at +0.4 (SE 0.2 to 0.3), "not confirmed".
  - So the Boomstick stays; the gap is screen noise.

## Final sets: capped stats (scorer.md, shortlist json finalSet)

Melee hit 11.3% Assassination, 11.1% Combat Swords, 12.3% Combat Daggers, 9.2% Seal Fate Swords, 10.3% Seal Fate
Daggers, 7.8% Subtlety (just below the 8% cap; the search took crit and agility over the last 0.2% hit). No spell hit
or Defense regime applies.

## Slot changes and list DPS

List DPS is the list's own score (180 s, uses counted on 90 s). The old list DPS is on its old sim, before the Dec 4/5
tuning and the hotfixes. The parent's quick 180 s sims of the old sets on the new sim are in the requests table below.

**Assassination**: 831.05 (sim 5f088bfe2) → 962.31

| slot | old | new |
|---|---|---|
| head | Outlaw's Collar, enchant 2543 | Outlaw's Collar, enchant 1508 |
| back | Cape of the Black Baron | Howler's Furs |
| hands | Devilsaur Gauntlets | Darkmantle Grips |
| waist | Darkmantle Belt | Assassin's Waistguard |
| legs | Devilsaur Leggings | Outrider's Leather Pants (Horde) |
| finger | Watcher's Signet of Ferocity | Don Julio's Band |
| trinkets | Blackhand's Breadth, Darkmoon Card: Maelstrom | Heart of Wyrmthalak, Chained Essence of Eranikus |
| main hand | Glacial Blade | Felstriker |
| ranged | Bloodseeker | Satyr's Bow |

**Combat Swords**: 871.68 (5f088bfe2) → 1012.03

| slot | old | new |
|---|---|---|
| finger | Watcher's Signet of Ferocity | Don Julio's Band |
| trinkets | Maelstrom, Blackhand's Breadth | Heart of Wyrmthalak, Maelstrom |
| main hand | Sword of Zeal | Teebu's Blazing Longsword |
| ranged | Bloodseeker | Blackcrow |

**Combat Daggers**: 859.64 (5f088bfe2) → 955.99

| slot | old | new |
|---|---|---|
| head | Outlaw's Collar, enchant 2543 | Outlaw's Collar, enchant 1508 |
| back | Cape of the Black Baron | Howler's Furs |
| hands | Devilsaur Gauntlets | Darkmantle Grips |
| legs | Devilsaur Leggings | Darkmantle Pants |
| finger | Watcher's Signet of Ferocity | Don Julio's Band |
| trinket | Maelstrom | Heart of Wyrmthalak |
| main hand | Glacial Blade (Horde) | Felstriker |
| ranged | Bloodseeker | Deep Jungle Rifle |

**Seal Fate Swords**: 998.26 (dcd34ff4c) → 1042.21

| slot | old | new |
|---|---|---|
| back | Howler's Furs | Cape of the Black Baron |
| finger | Watcher's Signet of Ferocity | Don Julio's Band |
| trinket | Maelstrom | Heart of Wyrmthalak |
| main hand | Sword of Zeal | Teebu's Blazing Longsword |
| off hand | Distracting Dagger | Felstriker |
| ranged | Ancient Bone Bow | Precisely Calibrated Boomstick |

**Seal Fate Daggers**: 956.99 (dcd34ff4c) → 1002.14

| slot | old | new |
|---|---|---|
| head | Outlaw's Collar, enchant 2543 | Outlaw's Collar, enchant 1508 |
| hands | Devilsaur Gauntlets | Darkmantle Grips |
| waist | Darkmantle Belt | Assassin's Waistguard |
| legs | Devilsaur Leggings | Outrider's Leather Pants (Horde) |
| finger | Watcher's Signet of Ferocity | Don Julio's Band |
| trinket | Maelstrom | Heart of Wyrmthalak |
| main hand | Glacial Blade (Horde) | Felstriker |
| ranged | Bloodseeker | Precisely Calibrated Boomstick |

**Subtlety**: 803.73 (185c0b6f2, Night Elf) → 1027.95 (Undead)

| slot | old | new |
|---|---|---|
| head | Outlaw's Collar, enchant 1508 | Outlaw's Collar, enchant 2543 |
| neck | Mark of Fordring | Amulet of the Darkmoon |
| back | Howler's Furs | Cape of the Black Baron |
| hands | Devilsaur Gauntlets | Darkmantle Grips |
| legs | Devilsaur Leggings | Darkmantle Pants |
| finger | Warden's Signet of Ferocity | Don Julio's Band |
| trinkets | Blackhand's Breadth, Maelstrom | Heart of Wyrmthalak, Chained Essence of Eranikus |
| main hand | Electrified Dagger (Alliance) | Felstriker |
| ranged | Ancient Bone Bow | Precisely Calibrated Boomstick |

Imbues still fit: the Combat lists carry Greenhammer (a mace) in the off hand under their Dense Weightstone. Every
other weapon is a blade under a Sharpening Stone.

## Requests, Alliance copies, race rows

Only each request's equipment was replaced with its gear set, so the key order and hand edits stay. Meta `verify` and
`notes` are updated, and `published` is left for the parent. Each request was checked with `verify.py` (20000
iterations, seed 1, 180 ± 20 s, DASH_SPLITS=4) against the final set's measure in its rank run.

| request | old set on new sim (parent) | rank run | verify.py |
|---|---|---|---|
| rogue__mutilate | 939.6 | 954.1 (0.3) | 954.01 (0.23) |
| rogue__combat-swords | 986.3 | 1011.5 (0.4) | 1010.89 (0.28) |
| rogue__combat-daggers | 938.8 | 950.5 (0.3) | 950.13 (0.25) |
| rogue__seal-fate-swords | 1013.3 | 1035.9 (0.5) | 1035.73 (0.33) |
| rogue__seal-fate-daggers | 972.2 | 994.9 (0.4) | 994.10 (0.29) |
| rogue__subtlety | 1002.8 | 1019.8 (0.4) | 1019.89 (0.25) |

The Alliance copies are a `RACE=RaceHuman RANK_ONLY=1 SLOTS=<slot>` run, then `GEAR_ONLY`:

- Assassination, legs: Plaguehound Leggings (940.9).
- Seal Fate Daggers, legs: Sentinel's Leather Pants (982.8).
- Combat Swords, shoulder: Theramore Pauldrons (1000.7).
- Seal Fate Swords, shoulder: Theramore Pauldrons (1027.1).

Combat Daggers and Subtlety have no Horde-only pick left, so they have no copy. The shoulder runs exited 1 on the
content check: Highlander's Lizardhide Shoulders (20060) was ranked but not listed. I added it to phase0_content.json as
"doubtful", like its Highlander siblings. It is not the pick.

`race_gear.py <the six> --write` rewrote the rogue rows and `req/races`. The Alliance races of the four builds above
wear their copy. It warns on the Gnome rotation overrides of Mutilate and Seal Fate Swords ("gear merged beside the
race's rotation ... check it with rotopt"); those stay as they were.

## Open

- Subtlety ranged: Deep Jungle Rifle against the Boomstick is inside noise (see above).
- The Gnome rotation overrides of Mutilate and Seal Fate Swords were tuned on the old gear.
- Pool misses 9533 and 275009 stay out under the ilvl 50 floor. 226825 and 226829 are client-invalid ids.
