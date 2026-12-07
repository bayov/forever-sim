# Gear re-rank: Paladin (2026-12-06)

Brief: `briefs/gear_rerank_group_1206.md`. Specs: ret, paladin_holy, paladin_protection_balanced,
paladin_protection_max_threat, paladin_protection_max_survival. Phase 0, N = 20, shortlist process.

- Ret: full run `SPEC=ret tools/rotopt/bis_phase0.sh` on master c474660 (with the enchant phase cap fix).
- The three Protection lists: full runs on the Protection hotfix (cbe2aa310) merged into the branch, started
  2026-12-06 19:37. Finding tank_gear-20261206-1 holds: Balanced ranks on its own list with Seal of Fury (its
  request already had Seal "Fury").
- Holy: a first full run was killed by a container restart in its ranking stage, after two search rounds (139.5 →
  141.4). A second rank-only pass from the committed list was killed by another restart about 11 hours in. Its
  log had confirmed three swaps (legs Martyr's Legplates, shoulder Theramore Mantle, off-hand Evergreen Shield), so
  those went into the start list and `RANK_ONLY=1 SLOTS=head,neck,shoulder,hands,waist,legs,finger,offhand`
  ranked the rest (2h49). Finger, trinket and off-hand were ranked again after three include rows (see below).

Later slot re-ranks (`RANK_ONLY=1 SLOTS=...`):

- Finger, after the Watchers and skipped rulings: ret, Balanced.
- Head and chest, for the Soulforge rows (6f01fa3): ret and the three Protection lists, whose full runs started
  four minutes before those rows were committed.
- Guide-item slots, after the include rows below: ret main hand, trinket and back; Protection main hand, shoulder
  and legs. No pick moved.
- Waist and legs, after master skipped Belt of the Archmage (18405) and Pristine Scorpid Leggings (252606): ret
  waist and legs (5m24), Max threat legs (9m02).
- Then the user ruled (2026-12-07, master 8158e18) that skips bind only the Enhancement character list, so the
  report's lists may pick them again: ret waist, legs and finger (3m34), Max threat legs and finger (4m56).

The Alliance copy of Max survival ranks shoulder and legs for RaceDwarf, then `GEAR_ONLY` writes
`level60_phase0_paladin_protection_max_survival_alliance.gear.json`.

The gear auditor had no open item for a Paladin list, so `REQUIRE` was empty.

## Recall, shortlist size and run time

| spec | picks recalled | by score at N >= | above a pick | shortlist (options) | full run |
|---|---|---|---|---|---|
| ret | 16/16 | 7 (Libram of Law) | 1/1 | 572 | 50m22 (+ rings 2m24, head/chest 7m47, guide slots 15m44) |
| prot balanced | 17/17 | 5 | 1/1 | 575 | 50m47 (+ head/chest 14m15, guide slots 11m33) |
| prot max threat | 17/17 | 20 (Breastplate of the Chromatic Flight) | 0/0 | 627 | 38m04 (+ head/chest 10m28, guide slots 6m08) |
| prot max survival | 17/17 | 4 | 7/7 (N >= 6) | 565 | 55m52 (+ head/chest 9m04, guide slots 5m55) |
| prot max survival (Alliance) | ranked shoulder and legs only | | | 568 | 12m17 |
| holy | 17/17 | 112 (Cloak of Fire) | 0/0 | 797, then 815 | search rounds 1h04 and 1h02 (killed); rank-only 11h (killed); 8 slots 2h49; finger, trinket, off-hand 1h18 |

The recall checks (`SHORTLIST_CHECK=1`) ran on the lists from before this round.

## Guide items that missed the shortlist

Ret reaches 173 of its 195 guide items; each Protection list reaches 159 of 186; Holy reaches 108 of 147. Reasons
for the misses:

- **Other faction:** Alliance-only items. The Ret and Protection builds are Undead. This includes Hammer of the
  Fallen Thane (227935).
- **Later phase:** Phase 1 to 3 items, such as the Justice set, Soulforge 22088 and 22089, and Sageblade.
- **Excluded:**
  - PvP rank gear (250598, Premier Chevalier 272743).
  - Balzaphon (23125).
  - The Watchers signets (2759xx).
  - Darkrune 20550 and 20551 (they need Dark Rune, and Forever has no Scourge invasion).
- **Profession bind-on-pickup crafts:** Smoking Heart (11811) and Frozen Heart of the Mountain (249469), and Tenets
  of the Silver Hand (249397, Enchanting, ilvl 25). Also 252590.
- **Fixed in this round, now on the shortlists:**
  - The Soulforge heads and chests (226973, 226976, 226981, 226984, 226989, 226992). They are quest rewards
    from Mokvar, and the hand check had missed them.
  - Six guide items with new include rows:
    - Hammer of the Fallen Thane (227935): a Forever mace revealed in game, in the SoD id range, avail doubtful.
    - Five items below the ilvl-50 floor, following the Warrior precedent: Stoneslayer 9418, Heart of the
      Primeval 274615, Tattered Kirin Tor Cloak 286994, Warder's Pauldrons 250578, Krol'dok Warplate Legplates
      287013.
  - No pick moved.
- **Holy:** 4 Horde-only items (Holy is Human), 13 later-phase items, 3 excluded (Balzaphon, two Warden's
  signets), 3 PvP rank items, 13 profession bind-on-pickup crafts (Prefect's and Mender's pieces, Enriched Thorium,
  Thorium Greatmace, Dormant Heart of the Mountain, Justicar's Waistguard), and 3 class-locked items Paladins can't
  take (Eye of the Beast, the Hunter Royal Seal 18473, Infernal Lasso 219345). Include rows added for Infernal
  Lasso, Painwalker Buckler (274290) and Band of Bossman (286428); the last two reached the shortlist, and the
  finger, trinket and off-hand re-rank kept every pick.
- **Listed as doubtful:** Silithid Queen's Husk (286590), which Balanced's full run picked. It is a Forever plate
  chest with no known source. Soulforge Chestguards replaced it after the head and chest re-rank.

## Capped totals of the final sets (scorer.md)

No spell hit regime is reported for these specs.

| spec | final set |
|---|---|
| ret | hit 8.0% (at the cap) |
| prot balanced | hit 8.0%, Defense 328 (below 440) |
| prot max threat | hit 8.0% (at the cap) after the last finger re-rank, Defense 316 (below 440) |
| prot max survival | hit 7.0%, Defense 321 (below 440) |
| prot max survival (Alliance) | hit 7.0%, Defense 330 (below 440) |
| holy | no hit or Defense regime (healer); nothing capped |

## Slot changes, old to new

The scores are the list scores: DPS for Ret; tank or heal score for the others. The old Protection list scores
come from the scorer before the Protection hotfix and are in other units. For before and after numbers on the same
scale, the parent's tankbench gives balanced 3403 → 3352, max survival 1246 → 1193, max threat 4148 → 4136 for
the hotfix alone.

**ret: 969.42 → 983.86**

| slot | old | new |
|---|---|---|
| chest | Dawn Armor | Timbermaw Tunic |
| waist | Vindicator's Belt | Belt of the Archmage |
| legs | Ironfeather Leggings | Pristine Scorpid Leggings |
| finger | Watcher's Signet of Brilliance | Don Julio's Band (Channeler's Ring kept) |

**prot balanced: 3295.98 → 4415.80**

| slot | old | new |
|---|---|---|
| neck | Orb of the Darkmoon | Amulet of the Darkmoon |
| back | Stalwart Cloak | Shifting Cloak |
| chest | Breastplate of the Chromatic Flight | Soulforge Chestguards |
| wrist | Soulforge Bracers | Soulforge Wristguards |
| hands | Soulforge Handguards | Storm Gauntlets |
| waist | Soulforge Belt | Soulforge Waistguard |
| feet | Soulforge Sabatons | Depleted Thorium Sabatons |
| finger | Tracker's and Watcher's Signet of Vigilance | Cutthroat's Signet, Don Julio's Band |
| enchants | chest Greater Stats, feet Greater Agility, head Lesser Arcanum of Constitution, legs Lesser Arcanum of Voracity | chest and feet Mystic Rugged Armor Kit, head and legs Arcanum of Focus |

**prot max threat: 4053.48 → 5307.62**

| slot | old | new |
|---|---|---|
| neck | Nacreous Shell Necklace | Orb of the Darkmoon |
| back | Regal Direhorn Drape | Arcanoweave Cloak |
| chest | Breastplate of the Chromatic Flight | Soulforge Chestguards |
| wrist | Soulforge Bracers | Dryad's Wrist Bindings |
| waist | Soulforge Belt | Soulforge Waistguard |
| legs | Soulforge Legguards | Pristine Scorpid Leggings |
| feet | Depleted Thorium Sabatons | Soulforge Warboots |
| finger | both Vigilance signets | Don Mauricio's Band of Domination, Don Julio's Band |
| ranged | Steadfast Libram | Libram of Law |

**prot max survival: 1660.41 → 3044.84** (Alliance copy 1321.93 → 2734.78)

| slot | old | new (Alliance copy where it differs) |
|---|---|---|
| head | Enriched Thorium Helm | Soulforge Faceguard |
| shoulder | Darkspear Mantle (Alliance: Theramore Mantle) | Defiler's Plate Spaulders, Horde (Alliance: Highlander's Plate Spaulders) |
| chest | Breastplate of the Chromatic Flight | Soulforge Chestguards |
| wrist | Soulforge Wristguards | Soulforge Bracers |
| waist | Redeemer's Waistcord | Soulforge Belt |
| legs | Soulforge Legguards | Outrider's Plate Legguards, Horde (Alliance: Soulforge Legguards) |
| finger | both Vigilance signets | Cutthroat's Signet, Don Julio's Band |
| enchants | mainhand Revelation, wrist Superior Deflection | mainhand Recovery, wrist Greater Spellpower (Alliance legs: Arcanum of Protection) |

**holy: 145.88 → 145.37**

Checked for a trapped search (as the Priest healers were): the old picks score 143.0 ± 0.2 on the sim at
8158e18 (rank-only from the old list), below the new list's 145.37, so the search was not re-run from them.

The small drop from the old list's own score comes from the rulings: the old list wore Belt of the Archmage (now skipped) and Don Mauricio's Band
(skipped 22433).

| slot | old | new |
|---|---|---|
| shoulder | Eternity Pauldrons | Theramore Mantle |
| waist | Belt of the Archmage | Redeemer's Waistcord |
| legs | Devout Skirt | Martyr's Legplates |
| finger | Don Mauricio's Band of Domination, Amalgam's Band | Amalgam's Band, Rosewine Circle |
| off-hand | Exalted Shield of the Hierophant | Evergreen Shield |
| enchants | head Lesser Arcanum of Constitution, legs Mystic Rugged Armor Kit | head Lesser Arcanum of Resilience, legs Lesser Arcanum of Voracity, neck Healing Power |

## Requests

| request | set | state |
|---|---|---|
| `tools/dps_report/req/paladin__level_60{,-duty-crusader,-duty-wisdom}.json` | level60_phase0_ret | equal to the set |
| `paladin__level_60_shock_ret{,-duty-crusader,-duty-wisdom}.json` | level60_phase0_ret_shock (a copy of ret) | equal |
| `paladin__level_60_sub_holy{,-duty-crusader,-duty-wisdom}.json` | level60_phase0_ret | equal |
| `paladin__level_60_sub_holy_undead.json` | level60_phase0_ret_undead (ret except trinkets 13965 and 19812, libram 249397) | equal |
| `tools/dps_report/race_gear.json`, `req/races/paladin__level_60.Dwarf.json` | Dwarf | redone after each waist and legs change, now 958.8 → 961.5, +2.69 ± 0.03, KEEP (1% over-cap hit re-spent). Shock and Sub Holy are below the cap for both races. |
| `tools/tankbench/req/paladin_protection_{balanced,max_threat,max_survival}.json` | the three Protection sets | equal |
| `tools/healbench/req/paladin_holy.json`, `paladin_holy_raid.json` | level60_phase0_paladin_holy | equal |

## Rulings

- **Enchant fix c474660:** every list was ranked after it.
- **The Watchers signets out of Phase 0:** ret, Balanced and Max threat had picked them. No list picks one now.
- **Skips bind only the Enhancement character (user, 2026-12-07, 8158e18):** 18405, 252606, 22433 and the
  other skipped items are available again for these lists. The interim skip had moved ret's waist and legs and Max
  threat's legs; the re-ranks put Belt of the Archmage and Pristine Scorpid Leggings back, and Max threat now wears
  Don Mauricio's Band. Holy's flags were within 0.2 (noise), so it was not ranked again.
- **Skipped 13285 and 22433 (superseded by the ruling above):** honoured while it stood; Max threat now wears 22433.
- **Protection hotfix cbe2aa310:** all three Protection lists were re-run in full on it. Holy was ranked after it.
- **Pool fixes 9f0a6c9 and 84334a4:** guide items checked above. Six include rows were added and their slots
  re-ranked.
- **Brain Hacker pin (fixed at 1bd0f4c2):** no Paladin list wears it. Ret ranks it fifth in the main hand,
  −19.6 DPS.
- **Off-hand bug (fixed at 3fd14b2d0):** `grep 'offhand: .* takes the place'` finds nothing in any Paladin log. No
  list is suspect.
- **`phase0_check.py`:** no Paladin list picks an excluded or skipped item. It flags Holy's list (145.37 now) as off the heal bench's 148.94: the report isn't re-simmed this round. It also flags Max survival's wrist (below).

## Open

- Max survival's wrist: the Phase 0 check says Soulforge Wristguards (226985) sits 17.11 above the pick (14.0 ± 7.4
  in the list). Not confirmed by the rank pass; recorded as noise, not re-ranked.

- Max survival's Defense (321) and hit (7%) both sit below their caps; the list prefers the Soulforge pieces'
  stamina. It also takes a spell power wrist enchant (Greater Spellpower) and Recovery on the weapon in place of
  Superior Deflection and Revelation. I haven't traced why; worth a look by the tank auditor.
- Hammer of the Fallen Thane has no known source. If it turns out to be Horde-usable, the Protection main hands
  should be ranked again.
