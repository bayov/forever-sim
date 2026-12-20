# Shaman Phase 1 re-rank after the Dec 14 raid item hotfix (1217)

Brief: `briefs/phase1_rerank_1217.md`. Branch `claude/gear-1217-shaman`.

The hotfix raised 305 raid items from ilvl 65 to 68/70/72, every T1 piece among them, and re-split stats on 73 more. Each build below was ranked again with a full `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh`. "Start" is the old picks scored on the new data.

## Guides (step 1)

Two newer guides were added to `bis_guides.json` (source `gear_pick_1206/guides/shaman.json`) for `ele` and `shaman_restoration`:

- RankedBoost, dated 2026-12-15. It is lower quality than the existing guides.
- wowtbc.gg, which is undated but lists T1 and Barrow Deeps loot.

Mobalytics and Icy Veins returned 403. The Spiritcaller guide ids were corrected to the raid versions: 280959 over 276541, and 280949 over 273937.

## Recall (step 2, `SHORTLIST_CHECK`)

| Build | Guide items | Current picks |
|---|---|---|
| Elemental | 158/158 (21 not in pool) | 17/17 |
| Enhancement (character list, not re-ranked) | 131/131 | 16/16 |
| Enhancement report | no guide row | 16/16 |
| Warden Balanced | 56/56 | 17/17 |
| Warden Max threat | 56/56 | 17/17 |
| Warden Max survival | 56/56 | 17/17 |
| Restoration | see below | |

The Elemental recall after the new guides was 351/353 listed. The 2 misses are neither picks nor guide items.

## Lists (step 3)

| Build | Old list | Start | New list | Request |
|---|---|---|---|---|
| Elemental | 953.46 | — | 1022.87 | 1013.91 (se 0.35) |
| Enhancement report | 1104.48 | 1145.7 | 1229.11 | 1223.49 (se 0.68) |
| Warden Balanced | 2565.68 | 1682.6 | 1727.5 | 1725.5 |
| Warden Max threat | 3587.53 | 2340.9 | 2407.6 | 2404.75 |
| Warden Max survival | 474.03 | -211.1 | -17.42 | -53.5 |

Request gaps:

- **Elemental:** the request is about 9 under the list, the known offset (durations [180] and use_dur 90 for the list).
- **Enhancement report:** 5.6 under, the same convention.
- **Warden old scores:** they are not comparable. Tankbench now averages 4 Hyjal bosses rather than 6 (Gharalis and Anara were re-mined after Dec 15), and the hotfix cut stamina on several items (for example, Cord of Ancient Burden Sta 26→15).
- **Max survival:** the request sits 36 under its list. At 12000 iterations it is still about -53, and unlabeled it is -35. The gear matches the list, so I read this as per-boss noise. **Flagged.**

### Slot changes (old → new)

**Elemental:**
- head 280963 → Starsong Circlet 278457
- shoulder 278607 → Deepburn Mantle 278946
- back 278539 → Decayer's Drape 278270
- chest 280057 → Robe of Withered Boughs 278236
- hands 280958 → Legionmaster's Handgrips 278988
- waist 278320 → Starcaller Cord 279489
- legs 252486 → Miststalker Leggings 278414
- ring 22339 → Signet of Darkhallow 278981
- mainhand 279513 → The Tangleclaw 278668

**Enhancement report.** The Dec 15 tuning moved Enhancement only +0.02, so the rise comes from the hotfix data.
- head 227021 → Thaloruun, Crown of the Wild King 278488 (after the set trap; the search first took Spiritcaller Crown 280957)
- shoulder 227019 → Spiritcaller Spaulders 280956
- back 278539 → Eskhandar's Pelt 18204
- chest 227024 → Spiritcaller Armor 280955
- wrist 227017 → Kindred Bands 278499
- hands 20133 → Spiritcaller Grips 280952 (after the set trap; the search first took Talons of the Iron Raven 279503)
- waist 227018 → Moonsplitter Cord 278308
- legs 278414 → Spiritcaller Leggings 280954
- feet 227023 → Spiritcaller Treads 280953
- ring 19325 → Ring of Violet Diamonds 278921
- trinket 13965 → Chained Essence of Eranikus 10455
- mainhand Worldspine Maul 278427 → Wyr'raendor 278217

**Warden Balanced:**
- head Crown of the Crescent Hunt 278302 → Thaloruun 278488
- neck Great Bear's Mark 278323 → Locket of Forbidden Love 279498
- shoulder Defiler's Chain Pauldrons 20158 → Spiritcaller Spaulders 280956
- hands Mourning Handguards 279257 → Talons of the Iron Raven 279503
- feet Boots of Emerald Lightning 278444 → Pulsewalker Boots 278919
- offhand Barrow Bastion 278992 → Crystalline Rampart 278658
- ring Gloomrunner's Ring 278426 → The Uncertain Circle 278945
- trinket Adaptive Combat Assistant 272437 → Blackhand's Breadth 13965

**Warden Max threat:**
- head Black Dragonscale Helm 252605 → Thaloruun 278488
- neck Great Bear's Mark 278323 → Locket of Forbidden Love 279498
- shoulder Darkspear Epaulets 272106 → Spiritcaller Spaulders 280956
- chest Onyxia Scale Breastplate 15141 → Cuirass of the Broken Oath 278275
- waist Winterhide Cinch 278616 → Warbelt of the Wildlord 279497
- legs Outrider's Chain Leggings 22673 → Dusksong Dungarees 278294
- rings Ring of Violet Diamonds 278921 and Band of the Better Half 284716 → The Uncertain Circle 278945 and Warden's Signet of Vigilance 275984
- trinket Chained Essence of Eranikus 10455 → Eye of the Beast 13968

**Warden Max survival:**
- head Helm of Narv 2245 → Crown of the Crescent Hunt 278302
- shoulder Defiler's Chain Pauldrons 20158 → Darkspear Epaulets 272106
- back Shifting Cloak 18511 → Cloak of the Verdant Conclave 278446
- chest Onyxia Scale Breastplate 15141 → Cuirass of the Broken Oath 278275
- hands Mourning Handguards 279257 → Talons of the Iron Raven 279503
- rings Nordrassil's Ward 279518 and Gloomrunner's Ring 278426 → The Uncertain Circle 278945 and Warden's Signet of Vigilance 275984
- trinket Flamebreak Talisman 280071 → Frostwolf Insignia Rank 6 17909

## Set trap (step 4)

Each column is the change from the base when that many T1 pieces are forced in. The raw outputs were kept in the session scratchpad.

| Build | Base | T1 worn | 2P | 3P | 4P | 5P | 6P | Eskhandar 2P / 3P | Scale 2P |
|---|---|---|---|---|---|---|---|---|---|
| Elemental (Storm) | 1013.9 | 0 | -9.7 | -24.5 | -31.7 | -43.5 | -64.3 | -37.6 / -108.3 | -21.5 |
| Enhancement report (Rage) | 1221.2 | 5 | -1.9 | -3.3 | -3.9 | **+2.3** | -10.3 | -20.5 / -206.6 | -29.9 |
| Warden Balanced (Rage) | 1725.5 | 1 | -4.3 | -10.0 | -17.5 | -11.3 | -30.0 | -33.5 / -251.8 | -33.5 |
| Warden Max threat (Rage) | 2404.8 | 1 | -1.3 | -8.0 | -14.0 | -19.0 | -47.5 | -32.5 / -230.5 | -36.3 |
| Warden Max survival (Rage) | -53.5 | 0 | -13.5 | -50.5 | -81.0 | -110.0 | -188.5 | -59.5 / -302.0 | -76.5 |

- The Enhancement report's +2.3 at 5P is a head and hands swap: Thaloruun plus Spiritcaller Grips, for 5 Spiritcaller pieces. It held at +1.8 over 3 seeds at 50000 iterations. It was applied, and a `RANK_ONLY SLOTS=head,hands` re-rank confirms it at 1229.11.
- Shamans can't wear Eskhandar's Left Claw.
- The Scale of the Gods' Shard of the Flame is Phase 2, so only its 2P was tested.

## Step 5

- Gear sets, requests and Dwarf race rows were updated for Elemental, the Enhancement report and the 3 Wardens. The Enhancement report requests (imp-gw, level60, mana-tide, water-shield) now point at the report set.
- **New Alliance copies:**
  - Warden Balanced: legs → Dusksong Dungarees, 1727.22. Outrider's is Horde-only, and Dusksong is 3rd in the Horde ranking, 12.39 behind it.
  - Warden Max survival: shoulder Theramore Epaulets, legs Prestor's Stride and trinket Seed of Eternity, -109.2.
- **Removed:** the stale Warden Max threat Alliance copy, because that list no longer wears Horde-only items.
- **Spiritcaller helms:** master d3ea0df07 made Spiritcaller Helmet, Crown and Headdress available to both factions. No Horde list's head is a Spiritcaller helm, so no Alliance copy needed a change.
- **Enhancement character list:** not touched. It is the enhancement-bis session's work.

## Step 6

The Dec 15 shaman changes are healing-only (healing.go, water_totems.go, talents.go). Restoration was already re-tuned in 23913f6, so I re-tuned no DPS or tank rotations and no talents.

## Goldens

- No shaman golden moved.
- 6 `sim/testdata/report_hashes.txt` lines changed:
  - shaman__elemental-level60
  - shaman__elemental-level60-mana-tide
  - shaman__enhancement-imp-gw
  - shaman__enhancement-level60
  - shaman__enhancement-mana-tide
  - shaman__enhancement-water-shield
- The Warden package fails only TestForeverWardenTank, which is known to fail on master.

## Flagged picks

Content tags were added in b106c8c:

- **Doubtful, no source in our data:** 278977 Nightwarden Bindings, 278925 Skullforged Pauldrons.
- **Barrow Deeps, boss unknown:** Talons of the Iron Raven 279503 and The Uncertain Circle 278945 (both picks), plus 278943 and 278980.
- **Thaloruun 278488:** the Enhancement report notes call it "unsourced: likely Barrow Deeps or Hyjal Summit", although master's content file tags it.
- **Eskhandar's Pelt 18204:** now an Enhancement report pick.
- **Warden Max survival:** the request is 36 under its list (see above).

## Restoration

Full healbench search, about 23 h: the shortlist took 1h42m and each round about 3 h. The old list scored 162.12. The old picks score 144.1 on the new data: the Dec 15 Restoration re-tune (23913f6) and the 4-boss bench account for that, not the picks. The new list scores 144.8 (se 0.3, 8 seeds).

- **Gear:** neck Jeweled Amulet of Cainwyn 1443 → Beads of Ogre Mojo 22149.
- **Enchants:**
  - back Resistance → Superior Defense
  - shield Law of Nature → Stamina
  - legs Mystic Rugged Armor Kit → Lesser Arcanum of Rumination
  - feet Mystic Rugged → Mystic Medium Armor Kit
- **Recall:** picks 17/17, guide items 118/118 (18 not in pool).
- **Set trap** (T1 Earthfury, deltas from base 144.2 at 1000 iterations):
  - 2P -0.1, 3P +0.1, 4P +0.4, 5P +0.3, 6P +0.3.
  - I re-ran 6P at other seeds and 3000 iterations: about +0.7 on average. That is under the roughly 2-point healer noise, so it was not applied.
  - Eskhandar 2P +0.2, 3P -0.05. Scale of the Gods 2P -0.1.
- **Requests:** the gear set and both healbench requests now match the list. They score 144.6 on average against the list's 144.8.
- **Hashes:** report_hashes has no Restoration line.
- **Tags:** the 10 ranked but untagged items and enchant 7859 are now tagged (3bacf7c5b).
  - Doubtful: the materials for the two Leatherworking crafts (15047 and 275621) and the Reals price of 272402 are not in our data.
  - Beads of Ogre Mojo has no faction flag in our data, and its quest side is unconfirmed. **Flagged:** no Alliance copy was made.
