# Gear re-rank: hunters on the new pick process (2026-12-06)

Brief: `briefs/gear_rerank_group_1206.md`. Specs hunter_mm, hunter_lw, hunter_bm, hunter_sv, Phase 0. Requests are
wowsimcli on the report request, 180 s, seed 1, 20000 iterations. A list's dps scores on-use items on 90 s, so it sits
above its 180 s measure (the "180 s" column), which is what the request must match.

## Runs

The lists went through five passes. Each later pass started from the list the one before it wrote.

| Pass | What | Sim / master | Marksmanship | Lone Wolf | Beast Mastery | Survival |
|---|---|---|---|---|---|---|
| 1 | Full run (`SPEC=<spec> tools/rotopt/bis_phase0.sh`) | c47466044 (MM), bbac49e21 | 9049 s + ranged 616 s | 5043 s | 10684 s | 8308 s |
| 2 | Head and legs (skip ruling), `RANK_ONLY=1 SLOTS=head,legs` | old hunter sim | 577 s | 419 s | 605 s | 434 s |
| 3 | Hunter sim 61e81e82d (Dec 4 tuning), `RANK_ONLY=1` | 61e81e82d and later | weapons and trinkets, then every slot (3902 s) | every slot (2651 s) | every slot (7870 s) | every slot (2628 s) |
| 4 | Main hand without the Brain Hacker pin, `RANK_ONLY=1 SLOTS=mainhand,offhand` | a4f31bca1 | 465 s + 352 s | 311 s + 238 s | 723 s + 572 s | 462 s + 558 s |
| 5 | Effects files on the final sets, `EFFECTS_ONLY=1`; Marksmanship neck `SLOTS=neck` (268 s) | 3fd14b2d0 | | | | |

Shortlists (pass 1): Marksmanship 496 unique items (built in 4m18s), Lone Wolf 479 (2m58s), Beast Mastery 499 (13m49s),
Survival 469 (10m44s).

- The first runs, on 4d78e5eaf, were stopped and thrown away for the enchant phase cap bug (fixed on c474660).
- **Sim change 61e81e82d.** The parent's middle path: compare the weights, re-rank the weapons and trinkets of every
  list on the new sim, and re-rank every slot where the weight ratios moved more than about 5% or a pick changed.
  Below the 8% hit cap, old sim -> new:

  | Spec | Hit | Crit | Agility | Hit / Agility | Decision |
  |---|---|---|---|---|---|
  | Marksmanship | 9.455 -> 9.776 | 9.413 -> 9.438 | 0.726 -> 0.758 | -1% | weapons and trinkets; a pick changed, so then every slot |
  | Beast Mastery | 8.988 -> 10.068 | 9.23 -> 9.288 | 0.695 -> 0.716 | +8.6% | every slot |
  | Survival | 10.621 -> 11.947 | 8.956 -> 9.097 | 0.536 -> 0.554 | +8.8% | every slot |
  | Lone Wolf | 8.723 -> 9.606 | 9.321 -> 9.403 | 0.833 -> 0.806 | +13.5% | every slot |

  Above the cap, crit rose 3 to 5% on Marksmanship, Beast Mastery and Lone Wolf. Intellect and MP5 rose a lot but stay
  minor. So every slot of every list is ranked on the new sim, and the main and off hand again on a4f31bca1 and
  3fd14b2d0 (no sim change between).

### Tool bugs found and fixed

- **class_of (bbac49e21).** e7e43abb2 removed `class_of()` from `bis_phase0.sh`, but `spec_weapon_slots` still called it.
  Every run logged "class_of: not found" and fell to the default: hunters got no ranged weapon values in the shortlist,
  and druids got mainhand,offhand. Lone Wolf, Beast Mastery and Survival ran pass 1 after the fix; Marksmanship's ranged
  slot was ranked again.
- **Brain Hacker pin.** `"pin": true` in `phase0_content.json` held for every spec, though the user picked Brain Hacker
  for Enhancement. Pass 3 put it on all four hunter lists. The parent made pins per spec (`pinFor`, 1bd0f4c2c), and
  a4f31bca1 fixed that change's bash here-string, which stopped every run under `/bin/sh` at line 378.
- **Two hander next to an off hand (3fd14b2d0).** When the set held a one hander and an empty off hand, a two hander
  challenger and an off hand challenger changed different slots, so `disjointChanges` let both in. The sim scored the
  off hand's stats next to the two hander, and the written list then dropped the off hand, so the list dps was too high.
  Marksmanship's Bear Poking Stick list said 1055.5 (really 1032.4), and Survival picked Warblade of Caer Darrow at
  1075.2 with a phantom Distracting Dagger (alone about 901; Teebu's Blazing Longsword with the Dagger is 971.3). A two
  hander now changes the off hand too (`TestDisjointChangesTwoHander`). Beast Mastery's and Lone Wolf's runs never
  moved an off hand, so their lists are clean.
- **Content check.** Runs exited 1 after writing their lists for top-5 Phase 0 pool items that `phase0_content.json`
  didn't list, all non-picks. Added with their `item_pool.json` sources (the Arathi Basin ones doubtful and Alliance
  only, as master had Highlander's Leather Shoulders): Houndmaster's Bow 11628, Voone's Twitchbow 13175, Barbarous Blade
  18520, the League of Arathor rewards 20043, 20055, 20059, 20060 and 20073, Blackhand Doomsaw 12583, Ribsplitter 12527
  and Divine Warblade 15258 (random world drop). The gear sets were then written with `GEAR_ONLY=1`.

## Recall (`SHORTLIST_CHECK=1`, on 4d78e5eaf, before the runs)

| Spec | Picks | Above a pick | Open items | Check time |
|---|---|---|---|---|
| Beast Mastery | 16 of 16 (by score at n ≥ 2) | 2 of 2 | none | 450 s |
| Marksmanship | 16 of 16 (15 without the current-pick rule; Hyper Deluxe needs n ≥ 22) | 0 | none | 260 s |
| Survival | 17 of 17 (n ≥ 5) | 0 | none | 291 s |
| Lone Wolf | 16 of 16 (n ≥ 8) | 0 | none | 167 s |

The gear auditor has no open item for a hunter spec. gear-20261206-1 names Marksmanship and Lone Wolf as stale lists,
and they are re-ranked here, so `REQUIRE` was empty. `shortlistN` stays 20.

## Guide items (`bis_guides.json`)

Every guide item that is on the shortlist reached the full sims: the per-slot "listed" counts in the logs match the
shortlist. The misses all have a reason. None is a pool bug, and none looks like the resistance-suffix case of 9f0a6c9.

| Spec | Guide items | Shortlisted | Missed |
|---|---|---|---|
| Beast Mastery | 119 | 108 | 11 |
| Marksmanship | 116 | 106 | 10 |
| Lone Wolf | 68 | 59 | 9 |
| Survival | 174 | 158 | 16 |

- **Phase later than 0:** Core Marksman Rifle 18282, and the Beastmaster set 22011, 22013, 22060 and 22061.
- **The guide's id is a later-phase copy:** the Phase 0 item of the same name is in the pool and was ranked. These are
  Forest Stalker's Bracers 19590 (19587 is a pick), Defiler's Chain Girdle 20153 (20151) and Outrider's Chain Leggings
  237824 (22673 was ranked). Edgemaster's Handguards 14551 is listed in the hand check (below the pool's ilvl floor) and
  was ranked; the Survival Alliance copy picks it.
- **Faction:**
  - On the Horde lists: Highlander's Chain Girdle 20043, Highborne Research Tablet 260205, Theramore Gloves 271948,
    Theramore Epaulets 271956 and Sentinel's Medallion 19538.
  - On the Alliance list (Lone Wolf): Deathguard's Cloak 20068, Raider Gloves 272100 and Darkspear Epaulets 272106.
  - The faction copies rank these.
- **Profession, bind on pickup:** Frozen 249469 and Molten Heart of the Mountain 249470, and Legionite Glaive 250619.
- **Excluded in the pool:** Warden's Signet of Ferocity 275981 (Watchers, the user's ruling) and Premier Sergeant's
  Cloak 272578 (PvP rank).

## User rulings of 2026-12-06

- **Watchers signets:** Lone Wolf and Survival had Watcher's Signet of Ferocity 275976. Every list now wears Don Julio's
  Band with Cutthroat's Signet, and the faction copies and race rows no longer wear a Watchers signet.
- **Skipped items:** pass 1 picked Black Dragonscale Helm 252605 on all four lists and Outrider's Chain Leggings 22673
  on the Horde lists. Both are now skipped, so pass 2 re-ranked head and legs (Beastmaster's Cap or Outlaw's Collar,
  Plaguehound Leggings or Outrider's Leather Pants). No hunter list, copy or race row picks a skipped item: The Blackrock
  Slicer and Don Mauricio's Band never came up.
- **Sentinel's Chain Leggings 22748 stays.** So the lists are asymmetric: the Horde lists lost Outrider's Chain
  Leggings, while Lone Wolf and the Alliance copies keep their Alliance twin, Sentinel's.
- **Brain Hacker** is the user's pick for Enhancement only (`pinFor`), so no hunter list wears it.

## Capped stats of the final sets

The scorer's 8% ranged hit cap. No spell hit or Defense applies.

| Spec | Hit | Weights below the cap, new sim (Marksmanship also above it) |
|---|---|---|
| Beast Mastery | 8.0% (at) | Hit 10.07, Crit 9.29 |
| Marksmanship | 8.0% (at) | Crit 9.57, Hit 9.26 / Crit 9.77 |
| Lone Wolf | 8.0% (at) | Hit 9.61, Crit 9.40 |
| Survival | 7.9% (below) | Hit 11.95, Crit 9.10 |

## Slot changes

Old list dps is from its old sim (5f088bfe2 for Beast Mastery, Marksmanship and Survival, 185c0b6f2 for Lone Wolf), so
it isn't comparable to the new one. The requests' before and after are both measured, and they compare.

### Marksmanship (Orc Horde): list 1066.84 -> 1032.37, 180 s 1018.0

| Slot | Old | New |
|---|---|---|
| Neck | Mark of Fordring | Pendant of Celerity |
| Shoulder | Darkspear Pauldrons | Darkspear Epaulets |
| Back | Howler's Furs | Cape of the Black Baron |
| Hands | Devilsaur Gauntlets | Mourning Handguards |
| Waist | Ranger's Belt | Marksman's Girdle |
| Legs | Devilsaur Leggings | Plaguehound Leggings |
| Feet | Beastmaster's Treads | Windreaver Greaves |
| Finger | Eagle's Head Signet | Don Julio's Band (with Cutthroat's Signet) |
| Main hand | Beastslayer's Trident | Bear Poking Stick |
| Ranged | Hyper Deluxe Sniper Rifle Mk XVII | Eaglehorn Long Bow |

Head stays Beastmaster's Cap. On the new sim the ranged pick moved: Eaglehorn Long Bow over Hyper Deluxe.

### Lone Wolf (Night Elf Alliance): list 1103.76 -> 1030.12, 180 s 1017.3

| Slot | Old | New |
|---|---|---|
| Neck | Mark of Fordring | Pendant of Celerity |
| Back | Shifting Cloak | Cape of the Black Baron |
| Wrist | Beastmaster's Bindings | Forest Stalker's Bracers |
| Hands | Devilsaur Gauntlets | Theramore Gloves |
| Waist | Ranger's Belt | Marksman's Girdle |
| Legs | Devilsaur Leggings | Sentinel's Chain Leggings |
| Feet | Beastmaster's Treads | Windreaver Greaves |
| Finger | Watcher's Signet of Ferocity | Don Julio's Band (with Cutthroat's Signet) |
| Main hand | Beastslayer's Trident | Bear Poking Stick |
| Ranged | Hawkeye Bow of Agility | Eaglehorn Long Bow |

Head stays Beastmaster's Cap; head and legs now take Lesser Arcanum of Voracity for Arcanum of Rapidity.

### Beast Mastery (Orc Horde): list 1028.9 -> 1040.63, 180 s 1027.5

| Slot | Old | New |
|---|---|---|
| Neck | Mark of Fordring | Pendant of Celerity |
| Back | Heliotrope Cloak | Cape of the Black Baron |
| Hands | Devilsaur Gauntlets | Gauntlets of Accuracy |
| Legs | Devilsaur Leggings | Plaguehound Leggings |
| Finger | Eagle's Head Signet | Don Julio's Band (with Cutthroat's Signet) |
| Main hand | Beastslayer's Trident | Treant's Bane |
| Ranged | Dwarven Hand Cannon | Bloodseeker |

Head stays Beastmaster's Cap, now with Lesser Arcanum of Voracity. The trinkets went to Heart of Wyrmthalak in pass 1 and
back to Chained Essence of Eranikus with Blackhand's Breadth on the new sim.

### Survival (Orc Horde): list 950.76 -> 971.28, 180 s 971.3

| Slot | Old | New |
|---|---|---|
| Back | Howler's Furs | Cape of the Black Baron |
| Wrist | Beastmaster's Bindings | Forest Stalker's Bracers |
| Hands | Devilsaur Gauntlets | Raider Gloves |
| Waist | Ranger's Belt | Warpwood Binding |
| Legs | Devilsaur Leggings | Outrider's Leather Pants |
| Feet | Beastmaster's Treads | Windreaver Greaves |
| Finger | Watcher's Signet of Ferocity | Don Julio's Band (with Cutthroat's Signet) |
| Trinket | Blackhand's Breadth | Heart of Wyrmthalak (with Darkmoon Card: Maelstrom) |
| Main hand | Sword of Zeal | Teebu's Blazing Longsword (with Distracting Dagger) |
| Ranged | Ancient Bone Bow | Blackcrow |

Head stays Outlaw's Collar. The 1076 lists of passes 2 and 3 were never right: they carried the phantom off hand.
Warblade of Caer Darrow alone measures about 901, and Teebu's with the Dagger 971.3.

## Faction copies

`RANK_ONLY=1 RACE=<race> SLOTS=<slots> FROM=<list>` with `OUT` the copy list in `phase0_step4_hunter/`, then
`GEAR_ONLY=1 GEAR_OUT=<copy gear set>`. Each copy re-ranks the slots whose list pick the other faction can't wear and
inherits the rest, so no copy wears Black Dragonscale Helm or Outrider's Chain Leggings.

| Spec | Copy race | Slots re-ranked | Copy picks that differ from the list | Copy list | Copy 180 s |
|---|---|---|---|---|---|
| Marksmanship | Human | shoulder | Theramore Epaulets | 1027.75 | 1013.7 |
| Beast Mastery | Human | shoulder | Theramore Epaulets | 1032.95 | 1020.9 |
| Survival | Human | shoulder, hands, legs | Theramore Epaulets, Edgemaster's Handguards, Sentinel's Chain Leggings | 976.93 | 975.9 |
| Lone Wolf | Orc | shoulder, hands, legs | Darkspear Epaulets, Raider Gloves, Plaguehound Leggings | 1014.63 | 998.6 |

The Survival copy sits above its list: the Human copy wears Teebu's, a sword, and Edgemaster's Handguards add sword
skill (3.23 below Raider Gloves on the Orc list). The asymmetry of the Sentinel's ruling shows here: the Alliance
Survival copy wears Sentinel's Chain Leggings, while the Lone Wolf Horde copy can't wear Outrider's Chain Leggings and
takes Plaguehound Leggings.

## Requests

Verify is 20000 iterations, seed 1, 180 s. The pet variants differ from their base only in petType. `mksettings` needed
no notes edits. Before is the request at the start of this round.

| Request | Before | After |
|---|---|---|
| hunter__marksmanship | 1012.1 | 1018.08 ± 0.22 |
| hunter__marksmanship-wolf | 985.4 | 990.24 ± 0.21 |
| hunter__marksmanship-tallstrider | 978.4 | 983.20 ± 0.21 |
| hunter__lone-wolf | 994.7 | 1017.47 ± 0.25 |
| hunter__beast-mastery | 1025.2 | 1027.84 ± 0.19 |
| hunter__beast-mastery-wolf | 979.1 | 982.12 ± 0.19 |
| hunter__beast-mastery-tallstrider | 965.9 | 969.03 ± 0.19 |
| hunter__survival | 946.2 | 971.51 ± 0.26 |
| hunter__survival-wolf | 922.7 | 947.84 ± 0.26 |
| hunter__survival-tallstrider | 913.3 | 938.31 ± 0.26 |

Each matches its list's 180 s measure within noise. The befores are on the old hunter sim and the afters on 61e81e82d,
so the change mixes gear and sim. The Lone Wolf summary now says it is level with Marksmanship (within 1 DPS).

**Race rows (`race_gear.py --write`, all ten requests):**
- The other faction's races wear the faction copy, by rule.
- Dwarf re-spends excess hit on Marksmanship (+6.29 ± 0.02, 1001.0 -> 1007.3), Beast Mastery (+5.58 ± 0.03, 1007.8 ->
  1013.4) and Lone Wolf (+7.31 ± 0.02, 1000.6 -> 1008.0). All three are kept.
- Survival's Dwarf trade is +0.18 ± 0.14, so it is dropped.
- `phase0_check.py` has no hunter flag but the Marksmanship neck below: no "equipment is not", nothing skipped or
  excluded on a list, copy, request or race row.

## Open

- Marksmanship neck: `phase0_check.py` puts Mark of Fordring 1.26 above Pendant of Celerity in the 1000-iteration rank,
  over the 1.0 noise. The neck re-rank's 20000-iteration test has it +0.4 (0.2), not confirmed, so Pendant stays.
- The wolf and tallstrider metas' pet-cost caveats still give the figures from before the tuning ("57.4 … 1074.3
  against 1131.8"), and so do Marksmanship's and Survival's ("995.7 against 1028.9"). Updating them needs a run without
  the pet.
- `go test ./tools/rotopt` fails `TestEffectsFilesMatchGearSets` for fury_dw (the warrior's file, not changed here).
