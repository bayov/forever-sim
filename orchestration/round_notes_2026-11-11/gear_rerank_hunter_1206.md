# Gear re-rank: hunters on the new pick process (2026-12-06)

Brief: `briefs/gear_rerank_group_1206.md`. Specs hunter_mm, hunter_lw, hunter_bm, hunter_sv, Phase 0, full runs
(`SPEC=<spec> tools/rotopt/bis_phase0.sh`, no RANK_ONLY). Requests are wowsimcli on the report request, 180 s, seed 1,
20000 iterations. A list's dps scores on-use items on 90 s, so it sits above its 180 s measure (the "180 s" column),
which is what the request must match.

## Runs

| Spec | Master sha | Run time | Shortlist (unique items) | Built in |
|---|---|---|---|---|
| Marksmanship | c47466044 | 9049 s, then ranged again 616 s on bbac49e21 | 496 | 4m18s |
| Lone Wolf | bbac49e21 | 5043 s | 479 | 2m58s |
| Beast Mastery | bbac49e21 | 10684 s | 499 | 13m49s |
| Survival | bbac49e21 | 8308 s | 469 | 10m44s |

- The first runs, on 4d78e5eaf, were stopped and thrown away for the enchant phase cap bug (fixed on c474660).
- **class_of bug, fixed here (bbac49e21):** e7e43abb2 removed `class_of()` from `bis_phase0.sh`, but `spec_weapon_slots`
  still called it. Every run logged "class_of: not found" and fell to the default. Hunters got no ranged weapon values in
  the shortlist, and druids got mainhand,offhand. Lone Wolf, Beast Mastery and Survival ran after the fix. Marksmanship's
  run was before it, so its ranged slot was ranked again (`RANK_ONLY=1 SLOTS=ranged`). Hyper Deluxe stays, 2.6 over
  Eaglehorn Long Bow.
- **Content check:** Lone Wolf and Beast Mastery exited 1 after writing their lists. Their top 5s held 8 Phase 0 pool
  items that `phase0_content.json` didn't list, all non-picks. They are added with their `item_pool.json` sources (the
  Arathi Basin ones as doubtful and Alliance only, as master already had Highlander's Leather Shoulders):
  Houndmaster's Bow 11628, Voone's Twitchbow 13175, Barbarous Blade 18520, and the League of Arathor rewards 20043,
  20055, 20059, 20060, 20073. The gear sets were then written with `GEAR_ONLY=1`.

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
  Forest Stalker's Bracers 19590 (19587 is a pick), Defiler's Chain Girdle 20153 (20151), Edgemaster's Handguards
  14551 (later phase) and Outrider's Chain Leggings 237824 (22673 is a pick).
- **Faction:**
  - On the Horde lists: Highlander's Chain Girdle 20043, Highborne Research Tablet 260205, Theramore Gloves 271948,
    Theramore Epaulets 271956 and Sentinel's Medallion 19538.
  - On the Alliance list (Lone Wolf): Deathguard's Cloak 20068, Raider Gloves 272100 and Darkspear Epaulets 272106.
  - The faction copies rank these.
- **Profession, bind on pickup:** Frozen 249469 and Molten Heart of the Mountain 249470, and Legionite Glaive 250619.
- **Excluded in the pool:** Warden's Signet of Ferocity 275981 (Watchers, the user's ruling) and Premier Sergeant's
  Cloak 272578 (PvP rank).

## User rulings of 2026-12-06

- **Watchers signets:** Lone Wolf and Survival had Watcher's Signet of Ferocity 275976 in their lists. Both re-ranked
  lists dropped it for Don Julio's Band, and the faction copies and race rows no longer wear it.
- **Skipped items:** no hunter list picks The Blackrock Slicer or Don Mauricio's Band.
- `phase0_check.py` flags no hunter pick as excluded or skipped.

## Capped stats of the final sets

The scorer's 8% ranged hit cap. No spell hit or Defense applies.

| Spec | Hit | Weights below / above the cap (Hit, Crit) |
|---|---|---|
| Beast Mastery | 7.6% (below) | Hit 8.99, Crit 9.23 / Hit 0.82, Crit 9.28 |
| Marksmanship | 7.6% (below) | Hit 9.46, Crit 9.41 / none, Crit 9.77 |
| Lone Wolf | 7.6% (below) | Hit 8.72, Crit 9.32 / none, Crit 9.42 |
| Survival | 8.9% (above) | Hit 10.62, Crit 8.96 / Crit 9.20 (Expertise 10.44) |

## Slot changes

Old list dps is from its old sim (5f088bfe2 for BM, MM and SV, 185c0b6f2 for LW), so it isn't comparable to the new
one. The requests' before and after are both measured, and they compare.

### Marksmanship (Orc Horde): list 1066.84 -> 1061.9, 180 s 1045.6

| Slot | Old | New |
|---|---|---|
| Head | Beastmaster's Cap | Black Dragonscale Helm (Lesser Arcanum of Voracity) |
| Neck | Mark of Fordring | Pendant of Celerity |
| Shoulder | Darkspear Pauldrons | Darkspear Epaulets |
| Back | Howler's Furs | Cape of the Black Baron |
| Hands | Devilsaur Gauntlets | Mourning Handguards |
| Legs | Devilsaur Leggings | Outrider's Chain Leggings |
| Feet | Beastmaster's Treads | Windreaver Greaves |
| Finger | Eagle's Head Signet | Don Julio's Band (with Cutthroat's Signet) |

The Alliance copy (Human, list 1056.86) wears Theramore Epaulets and Sentinel's Chain Leggings.

### Lone Wolf (Night Elf Alliance): list 1103.76 -> 1044.66, 180 s 1031.6

| Slot | Old | New |
|---|---|---|
| Head | Beastmaster's Cap | Black Dragonscale Helm |
| Back | Shifting Cloak | Cape of the Black Baron |
| Wrist | Beastmaster's Bindings | Forest Stalker's Bracers |
| Hands | Devilsaur Gauntlets | Theramore Gloves |
| Waist | Ranger's Belt | Marksman's Girdle |
| Legs | Devilsaur Leggings | Sentinel's Chain Leggings |
| Feet | Beastmaster's Treads | Windreaver Greaves |
| Finger | Watcher's Signet of Ferocity | Don Julio's Band (with Cutthroat's Signet) |
| Ranged | Hawkeye Bow of Agility | Eaglehorn Long Bow |

The Horde copy (Orc, list 1043.00) wears Darkspear Epaulets, Raider Gloves and Outrider's Chain Leggings.

### Beast Mastery (Orc Horde): list 1028.9 -> 1073.12, 180 s 1068.0

| Slot | Old | New |
|---|---|---|
| Head | Beastmaster's Cap (Arcanum of Rapidity) | Black Dragonscale Helm (Lesser Arcanum of Voracity) |
| Neck | Mark of Fordring | Pendant of Celerity |
| Back | Heliotrope Cloak | Cape of the Black Baron |
| Hands | Devilsaur Gauntlets | Raider Gloves |
| Legs | Devilsaur Leggings | Outrider's Chain Leggings |
| Finger | Eagle's Head Signet | Don Julio's Band (with Cutthroat's Signet) |
| Trinket | Chained Essence of Eranikus | Heart of Wyrmthalak (with Blackhand's Breadth) |
| Ranged | Dwarven Hand Cannon | Bloodseeker |

The Alliance copy (Human, list 1063.99, 180 s 1059.3) wears Theramore Epaulets, Mourning Handguards and Sentinel's Chain
Leggings.

### Survival (Orc Horde): list 950.76 -> 989.51, 180 s 988.9

| Slot | Old | New |
|---|---|---|
| Head | Outlaw's Collar | Black Dragonscale Helm |
| Back | Howler's Furs | Cape of the Black Baron |
| Wrist | Beastmaster's Bindings | Forest Stalker's Bracers |
| Hands | Devilsaur Gauntlets | Raider Gloves |
| Waist | Ranger's Belt | Warpwood Binding |
| Legs | Devilsaur Leggings | Outrider's Chain Leggings |
| Feet | Beastmaster's Treads | Windreaver Greaves |
| Finger | Watcher's Signet of Ferocity | Don Julio's Band (with Cutthroat's Signet) |
| Trinket | Blackhand's Breadth | Heart of Wyrmthalak (with Darkmoon Card: Maelstrom) |
| Main hand | Sword of Zeal | Teebu's Blazing Longsword |
| Ranged | Ancient Bone Bow | Blackcrow |

The Alliance copy (Human, list 981.41, 180 s 980.8) wears Theramore Epaulets, Theramore Gloves and Sentinel's
Chain Leggings.

## Requests

Verify is 20000 iterations, seed 1, 180 s. The pet variants differ from their base only in petType.

| Request | Before | After |
|---|---|---|
| hunter__marksmanship | 1012.1 | 1045.58 ± 0.24 |
| hunter__marksmanship-wolf | 985.4 | 1018.61 ± 0.24 |
| hunter__marksmanship-tallstrider | 978.4 | 1011.53 ± 0.24 |
| hunter__lone-wolf | 994.7 | 1031.47 ± 0.25 |
| hunter__beast-mastery | 1025.2 | 1067.46 ± 0.20 |
| hunter__beast-mastery-wolf | 979.1 | 1021.75 ± 0.20 |
| hunter__beast-mastery-tallstrider | 965.9 | 1008.60 ± 0.20 |
| hunter__survival | 946.2 | 988.4 (se 0.26) |
| hunter__survival-wolf | 922.7 | 965.0 (se 0.26) |
| hunter__survival-tallstrider | 913.3 | 955.6 (se 0.26) |

Each matches its run's 180 s measure within noise.

**Race rows (`race_gear.py --write`):**
- The other faction's races wear the faction copy, by rule.
- Dwarf re-spends 0.6% excess hit on Marksmanship (+3.99 ± 0.04), Lone Wolf (+4.37 ± 0.02) and Beast Mastery
  (+3.10 ± 0.02). All three are kept, and the Lone Wolf Dwarf row is new.
- Survival's Dwarf trade is now -0.19 ± 0.15, so it is dropped.

## Open

- The wolf and tallstrider metas' pet-cost caveats still give the figures from before the tuning ("57.4 … 1074.3
  against 1131.8"), and so do Marksmanship's and Survival's ("995.7 against 1028.9"). Updating them needs a
  run without the pet.
