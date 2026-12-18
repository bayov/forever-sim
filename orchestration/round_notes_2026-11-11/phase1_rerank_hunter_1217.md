# Hunter Phase 1 re-rank after the Dec 14 raid item hotfix (2026-12-17)

Branch `claude/gear-1217-hunter`, built from master 08ae04d. master was merged in at d3ea0df and later, which brought in the
Tier 1 helm "faction": "both" fix.

## Results

| Build | List dps before → after | 180 s request (verify, 20000 iterations) | Wildstalker pieces |
|---|---|---|---|
| BM (Orc) | 1099.04 → 1156.21 | 1086.02 → 1143.34 | 5 (helm, shoulders, chest, hands, feet) |
| MM (Orc) | 1098.36 → 1155.43 | 1085.51 → 1141.12 | 2 (shoulders, feet) |
| LW (Night Elf) | 1111.48 → 1163.96 | 1103.97 → 1156.41 | 5 (shoulders, chest, hands, legs, feet) |
| SV (Orc) | 1041.22 → 1133.35 | 1041.58 → 1133.03 | 5 (shoulders, chest, hands, legs, feet), from the set-trap start |

Faction copies:

| Copy | List dps | Slots that differ from the base list |
|---|---|---|
| bm_alliance (Human) | 1150.73 | Eskhandar's Pelt in place of Phantom Commander Cloak; Loop of Lingering Echoes in place of Don Julio's Band |
| mm_alliance (Human) | 1151.98 | Band of Fallen Ambition in place of Gloomrunner's Ring |
| sv_alliance (Human) | 1124.39 | none |
| lw_horde (Orc) | 1157.30 | none |

No pick is faction-bound any more. The differences in the copies come from the Human racials changing the ranking.

Pet-variant requests (verify, 20000 iterations):

| Build | Wolf | Tallstrider |
|---|---|---|
| BM | 1094.90 | 1083.44 |
| MM | 1112.51 | 1106.07 |
| SV | 1108.40 | 1099.94 |

## Slot changes (old → new)

**BM**
- Head: Black Dragonscale Helm 252605 → Wildstalker's Helm 280898.
- Shoulder: Darkspear Epaulets 272106 → Wildstalker's Spaulders 280897.
- Chest: Dawn Armor 252483 → Wildstalker's Breastplate 280896.
- Hands: Longwatch Handguards 278205 → Wildstalker's Gauntlets 280893.
- Legs: Outrider's Chain Leggings 22673 → Leggings of Borrowed Flesh 278436.
- Feet: Boots of Emerald Lightning 278444 → Wildstalker's Greaves 280894.
- Neck: Onyxia Tooth Pendant 18404 → Locket of Forbidden Love 279498.
- Ring: Gloomrunner's Ring 278426 → Band of Fallen Ambition 280212.
- Ranged: Bloodseeker 19107 → Buriza-Do Kyanon 278957.

**MM**
- Head enchant: 2543 → 1508.
- Legs: Outrider's 22673 → Leggings of Borrowed Flesh 278436.
- Feet: Boots of Emerald Lightning 278444 → Wildstalker's Greaves 280894.
- Neck: Seed of Unreason 278271 → Locket of Forbidden Love 279498.
- Ring: Don Julio's Band 19325 → Loop of Lingering Echoes 278433.

**LW**
- Chest: Dawn Armor → Wildstalker's Breastplate.
- Hands: Longwatch Handguards → Wildstalker's Gauntlets.
- Legs: Sentinel's Chain Leggings 22748 → Wildstalker's Legguards 280895.
- Feet: Boots of Emerald Lightning → Wildstalker's Greaves.
- Neck: Onyxia Tooth Pendant 18404 → Seed of Unreason 278271.
- Wrist: Kindred Bands 278499 → Nightwarden Bindings 278977.
- Ring: Gloomrunner's Ring → Band of Fallen Ambition 280212.

The LW search was run again after the helm fix and the list did not change. Wildstalker's Helm ranks 3rd at -5.99, behind
Black Dragonscale Helm and Dragonstalker's Helm.

**SV**
- Head: Black Dragonscale Helm → Thaloruun, Crown of the Wild King 278488.
- Neck: Seed of Unreason → Locket of Forbidden Love 279498.
- Back: Phantom Commander Cloak 278259 → Eskhandar's Pelt 18204.
- Chest: Dawn Armor → Wildstalker's Breastplate.
- Hands: Longwatch Handguards → Wildstalker's Gauntlets.
- Waist: Winterhide Cinch 278616 → Moonsplitter Cord 278308.
- Legs: Outrider's 22673 → Wildstalker's Legguards.
- Ring: Don Julio's Band → Band of Fallen Ambition 280212.
- Main hand: Teebu's Blazing Longsword 1728 → Deathbringer 17068.

## Guides (step 1)

timesaver.gg updated its hunter Phase 1 pages on Dec 12. A new leprestore.com BM page is dated Dec 10/11. Neither covers the
Dec 14 hotfix. I added their new items to `bis_guides.json` for all four specs:
- Trueaim Gauntlets, Sash of the Grand Hunt, Infernal Trickster Leggings.
- Cleansed Vilebranch Medallion, Rune of the Guard Captain.
- Featherstorm Longbow, Initiate's Signet of Ferocity.
- Crystalstring Hornbow, Wildstalker's Spaulders 280897.
- Legionite Glaive, for SV only.

I could not check the Conquest Capped pages (403).

## Recall (step 2)

Every pick and required guide item was recalled, 100% for each spec:

| Spec | Required items recalled |
|---|---|
| BM | 117/117 |
| MM | 115/115 |
| LW | 68/68 |
| SV | 165/165 |

The looser "listed" group still misses 27 to 29 guide items per spec. They rank 19 to 68 and are pre-raid filler, the same
picture as last round.

## Set trap (step 4)

The search's own set step took Wildstalker 5P for BM in round 1 (+8.6). LW reached 5P one piece at a time. MM and SV stopped
at 2P.

Measured Wildstalker bonuses (2P / 3P / 4P / 5P):

| Build | 2P | 3P | 4P | 5P |
|---|---|---|---|---|
| BM | +6.7 | 0 | +6.5 | +13.2 |
| MM | +7.5 | 0 | +6.6 | +4.4 |
| LW | +4.8 | 0 | +7.2 | +23.8 |
| SV | +6.4 | +4.6 | +7.2 | +6.0 |

**SV was caught in the trap.** Its per-piece losses (chest +2.1, gauntlets -0.2, legguards -0.8) suggested that 5P could
win. A full search started from 5P (chest, hands and legs added) ended at **1133.35 against 1122.07** (180 s: 1133.5 against
1123.2). It also took Locket of Forbidden Love (+10.8). That result is now the SV list.

**MM did not have a winning set start.** The best 4P or 5P estimate is about -7 to -10 DPS.

**BM and LW:** the 6th piece carries no bonus, so it loses 12.2 and 6.0.

**Other sets:**
- Spirit of Eskhandar 2P and 4P measure +0.0 for every build. SV and bm_alliance wear the Pelt on its own stats.
- Scale of the Gods (Shard and Bark of the Scale, trinkets; 2P is resistances and spell damage against Dragonkin) is not
  ranked for any hunter. It is not a hunter set.

## Hand checks added to phase0_content.json

The searches stopped on items that were in the pool but had no entry yet. I added these:

**Placed, phase 1:**
- Stillwind's Bindings 278502 and Amalgamation Splitter 280207 (Hyjal Summit).
- Buriza-Do Kyanon 278957, Inverted Stopwatch 278975, Locket of Forbidden Love 279498 and Hunter's Trophy 278980 (Barrow
  Deeps, boss not known yet).

**Doubtful (no source):**
- Skullforged Pauldrons 278925, Lover's Guile 278965, Nightwarden Bindings 278977, Band of Fallen Ambition 280212.
- Drazhuul 278678 (hidden item).
- Highlander's Leather Girdle 20045 (Alliance only; Arathi Basin is not confirmed in Forever).

master added most of the same raid items while I worked. On the overlap, master's lines were kept.

## Flagged picks

- Band of Fallen Ambition 280212 (BM, LW, SV, mm_alliance): doubtful, no known source.
- Nightwarden Bindings 278977 (LW): doubtful, no known source.
- Wildstalker's Gauntlets and Legguards (BM, LW, SV): no confirmed token drop. They are in by the 2026-12-10 ruling
  (`t1Unsourced`).
- Locket of Forbidden Love 279498 (BM, MM, SV) and Buriza-Do Kyanon 278957 (BM): Barrow Deeps, boss not known yet.
- Black Dragonscale Helm 252605 (MM, LW): avail "skipped", which the report lists do not honour.
- Blackhand's Breadth 13965 (BM, MM, LW): no source in our data.
- No hidden items or unmodelled effects among the picks.

## Gear sets, requests, race rows (step 5)

- `GEAR_ONLY` was run for all four builds. Only BM's and SV's gear sets changed.
- The four copies were re-ranked with `RANK_ONLY`.
- `phase_gear.py hunter` moved all 10 requests.
- `race_gear.py --write` was run.
- Every base request sims within 0.8 DPS of its list's 180 s figure.

## Rotation and talents (step 6)

Not rerun. Hit stays near the cap: 8.2% for MM and 7.8% to 10.8% across the others. The stat mix is still Agility, crit and
hit, with no shift in kind.

## Tests

- Hunter goldens (`go test --tags=with_db ./sim/hunter/...`): no rows moved. The goldens don't read the report gear.
- `sim/testdata/report_hashes.txt`: all 10 hunter rows moved, because of the new requests. No other rows moved.

## Process notes

- Four full searches at once on 4 cores ran past the 2-hour background limit. One-at-a-time runs took 34 to 147 min each.
- A container restart lost the first SV run.
