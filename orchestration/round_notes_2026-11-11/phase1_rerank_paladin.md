# Phase 1 re-rank: Paladin (2026-12-10 and 11)

Premise: the user's ruling of 2026-12-10. Phase 1 is end-of-phase BiS: all raid content, every recipe and the seed pod,
all six T1 pieces at phase 1, and the Artisan's Tier cap at 2. Each list comes from a full `PHASE=1 SPEC=<spec>
tools/rotopt/bis_phase0.sh` run on c31d5aa (master c37381a40), then a `RANK_ONLY=1` run on 5eb22a3, which has
3bdd6288 (raid epics), 56665c9b (Phase 1 item effects) and 4abda70e. Master was merged again at 84eaf4449 for Direclaw
Greaves (278459), and each build ranked its feet slot with it (`RANK_ONLY=1 SLOTS=feet`). It wins none:

| build | Direclaw Greaves against the feet pick |
|---|---|
| Ret | -6.3 |
| Prot balanced | +6.2 in the rank, -26.4 (5.1) at 5000 iterations, not confirmed |
| Prot max threat | -0.7 |
| Prot max survival | -14.9 |

Holy's full rank (on c31d5aa) was stopped by a container restart in its last stage, after round 2, before it wrote the
list. Its list was started from the round 2 set and ranked with `RANK_ONLY=1` on cf8fe39 (see Holy below).

## Guides

No WoW Forever Phase 1 raid BiS guide exists yet for any Paladin spec (checked 2026-12-10). Timesaver.gg ret, holy
and prot (Dec 9) have a Phase 1 preview only. RankedBoost ret (Dec 6) has an empty raid tab. Conquest Capped prot and
Method.gg holy are pre-raid or work in progress. Icy-Veins, Mobalytics and WowVendor answered 403. `bis_guides.json`
is unchanged.

## Results

The list column is the list's `dps` field. Ret's is the 180 s sim plus use values at 90 s. Tank scores are rotopt's
tank objective over the six bosses. Holy's is the healbench carry. The Phase 0 numbers are the 1206 round's lists.

| build | list P0 / P1 | request check (current tree) |
|---|---|---|
| Ret | 983.86 / 1059.71 | `verify.py paladin__level_60` 180 s, 20000 it: 1045.49 (se 0.39), the list's own 180 s line 1045.1 |
| Prot balanced | 4415.80 / 4747.55 | 4755.3 (2.0) |
| Prot max threat | 5307.62 / 5606.23 | 5589.3 (1.5) |
| Prot max survival | 3044.84 / 3463.60 | 3473.2 (1.9) at 200000 it, final sim line 3471.6 (8.7) |
| Holy | 145.37 / 163.27 | 4P set (before the legs move): `healbench -carry` 1000 it, tank 135.3 and raid 190.1, mean 162.67 against the list's 162.47. 5P set: rotopt eval 163.2 (0.1) at 20000 it, the list's final line 163.2 (0.1) |

Each request sims to its list within the list's own noise (the tank lists' final lines carry se 3 to 9.5). Shock Ret
(984.19, se 0.74) and Sub Holy Undead (1123.71, se 0.77) run cleanly.

## Slot changes (Phase 0 item to Phase 1 item)

### Ret

| slot | Phase 0 | Phase 1 |
|---|---|---|
| neck | Mark of Fordring | Great Bear's Mark |
| shoulder | Soulforge Spaulders | Auroral Epaulets |
| back | Arcanoweave Cloak | Astral Veil |
| chest | Timbermaw Tunic | Justice Breastplate |
| wrist | Soulforge Bracers | Vambraces of Echoing Stone |
| hands | Soulforge Gauntlets | Grips of Fading Life |
| waist | Belt of the Archmage | Winterhide Cinch |
| legs | Pristine Scorpid Leggings | Undertow Legplates |
| feet | Soulforge Warboots | Justice Greaves |
| finger | Don Julio's Band, Channeler's Ring | Don Julio's Band, Ring of Violet Diamonds |

Same: head Lionheart Helm (Arcanum of Rapidity), trinkets Chained Essence of Eranikus and Blackhand's Breadth, main
hand Destiny, libram Libram of Law. The re-rank on the new items moved hands from Huntmaster's Gauntlets to Grips of
Fading Life (1059.57 to 1059.71).

### Prot balanced

| slot | Phase 0 | Phase 1 |
|---|---|---|
| head | Stalwart Helm | Justice Greathelm |
| neck | Amulet of the Darkmoon | Great Bear's Mark |
| shoulder | Soulforge Spaulders | Thundercrest Pauldrons |
| back | Shifting Cloak | Astral Veil |
| chest | Soulforge Chestguards | Justice Breastplate |
| wrist | Soulforge Wristguards | Dream Prison Shackles |
| waist | Soulforge Waistguard | Rootbound Girdle |
| legs | Soulforge Legguards | Undertow Legplates |
| feet | Depleted Thorium Sabatons | Justice Sabatons |
| finger | Cutthroat's Signet, Don Julio's Band | Ring of Violet Diamonds, Band of the Better Half |
| off hand | Evergreen Shield | Crystalline Rampart |

Same: hands Storm Gauntlets, trinkets Chained Essence of Eranikus and Adaptive Combat Assistant, main hand Hand of
Edward the Odd, libram Steadfast Libram.

### Prot max threat

| slot | Phase 0 | Phase 1 |
|---|---|---|
| neck | Orb of the Darkmoon | Great Bear's Mark |
| back | Arcanoweave Cloak | Astral Veil |
| chest | Soulforge Chestguards | Justice Breastplate |
| wrist | Dryad's Wrist Bindings | Dream Prison Shackles |
| waist | Soulforge Waistguard | Primeval Beast Girdle |
| legs | Pristine Scorpid Leggings | Undertow Legplates |
| feet | Soulforge Warboots | Justice Sabatons |
| finger | Don Mauricio's Band of Domination, Don Julio's Band | Ring of Violet Diamonds, Band of the Better Half |
| trinket | Chained Essence of Eranikus, Adaptive Combat Assistant | Chained Essence of Eranikus, Blackhand's Breadth |
| off hand | Evergreen Shield | Crystalline Rampart |

Same: head Stalwart Helm, shoulder Soulforge Spaulders, hands Storm Gauntlets, main hand Hand of Edward the Odd,
libram Libram of Law. The re-rank on the new items moved waist from Rootbound Girdle to Primeval Beast Girdle (5590.77
to 5606.23).

### Prot max survival

| slot | Phase 0 | Phase 1 |
|---|---|---|
| head | Soulforge Faceguard | Vanguard Greathelm |
| neck | Amulet of the Darkmoon | Great Bear's Mark |
| shoulder | Defiler's Plate Spaulders | Thundercrest Pauldrons |
| back | Shifting Cloak | Astral Veil |
| chest | Soulforge Chestguards | Convergence Plate |
| wrist | Soulforge Bracers | Dream Prison Shackles |
| hands | Heavy Thorium Gauntlets | Justice Handguards |
| waist | Soulforge Belt | Rootbound Girdle |
| legs | Outrider's Plate Legguards | Soulforge Legguards |
| feet | Depleted Thorium Sabatons | Justice Sabatons |
| finger | Cutthroat's Signet, Don Julio's Band | Ring of Violet Diamonds, Warden's Signet of Brilliance |
| off hand | Evergreen Shield | Crystalline Rampart |

Same: trinkets Chained Essence of Eranikus and Adaptive Combat Assistant, main hand Hand of Edward the Odd, libram
Steadfast Libram. The full rank picked Justice Gauntlets (Battlegear) for hands. The set trap found Justice Handguards
better (Battleplate 2P with the feet), so hands was set to them and ranked again: Justice Gauntlets came back -19.5
(11.5) at 5000 iterations, not confirmed.

### Holy

| slot | Phase 0 | Phase 1 |
|---|---|---|
| head | Mooncloth Circlet | Justice Headpiece |
| neck | Tempest Talisman | Whisperchain Amulet |
| shoulder | Theramore Mantle | Justice Epaulets |
| back | Cloak of Fire | Hide of the Wild |
| chest | Crownroar Chestplate | Justice Tunic |
| wrist | Bracers of Prosperity | Shackles of Lost Sisters |
| hands | Gordok's Handwraps | Justice Gloves |
| waist | Redeemer's Waistcord | Sash of Mercy |
| legs | Martyr's Legplates | Justice Legplates |
| feet | Boots of the Full Moon | Broodweaver's Sabatons |
| finger | Amalgam's Band, Rosewine Circle | Darkened Apotheosis Signet, Rosewine Circle |
| trinket | Burst of Knowledge, Weakness Analyzer | Second Wind, Weakness Analyzer |
| main hand | Demon's Claw of Healing | Matron's Call |
| libram | Libram of Economy | Libram of Infusion |

Same: off hand Evergreen Shield. Holy's full rank was lost twice to container restarts, so its list was seeded from
the first run's log, then ranked again with `RANK_ONLY=1` on the crafted tier tree (below). The set trap then moved
legs to Justice Legplates (5P), and the set slots were ranked again from there: no other change (Tempestwing
Circlet, Final Bloom Spaulders, Hands of the Ancestors, Martyr's Legplates all within 0.0 (0.2)).

## Set trap

Each build's T1 set at its current pieces, 0 pieces, and each bonus point of both sets (the free slots keep their
picks). Deltas are against the current set.

- **Ret** (Justice Battlegear 2106, `verify.py paladin__level_60`, 20000 it, seed 1): the 2P (chest, feet) 1045.38
  (0.39). 0 pieces -12.9 and -15.0, 3P -0.7, 4P -1.4, 5P -6.8, 6P -22.2. The 2P stands. The hands change came after
  the trap and is not a tier slot.
- **Prot max threat** (`rotopt -eval -tank max-threat`, 40000 it, se about 1.5): base 5566.8 (Battlegear chest and
  Battleplate feet, no bonus). Battleplate 2P to 6P -32, -91, -97, -158, -275. Battlegear 2P to 6P -23, -67, -109,
  -91, -185. 0 pieces -34 to -40. It stands.
- **Prot balanced** (50000 it, se about 1.9): base 4755.7 (Battleplate head and feet, Battlegear chest, so
  Battleplate 2P). 0 pieces -45.5. Battleplate 3P to 6P -76.1, -34.7, -61.5, -147. Battlegear 2P to 6P -38.6, -97.4,
  -117, -100.7, -164. It stands.
- **Prot max survival** (200000 it): the full rank's set (Battlegear hands, Battleplate feet, no bonus) was 3447.3
  (1.9). 0 pieces +2.6, Battleplate 2P (hands Justice Handguards) +25.9, 3P -43.3, 4P +17.0, 5P +2.5, Battlegear 2P
  -4.4. Head Justice Greathelm alone +13.3, with the handguards +16.1. It did not stand, so the list now wears the
  handguards (above).
- **Holy** (Justice Armor 2107, rotopt eval over the 7 healbench bosses in tank and raid roles, 20000 it, se 0.1):
  base 162.5 (4P: head, shoulder, chest, hands). 5P with raid legs 163.2 (+0.7), 5P with raid feet -0.1, 6P +0.1.
  0 pieces +0.2, 3P -0.2 to +0.4, 2P +0.1 to +0.6. The 4P bonus is worth little, and the pieces carry it on their own
  stats. It did not stand, so legs moved to Justice Legplates (163.27 after the set slots ranked again).

## Gear sets and requests

| request | set | state |
|---|---|---|
| `tools/dps_report/req/paladin__level_60{,-duty-crusader,-duty-wisdom}.json` | level60_phase1_ret | equal to the set |
| `paladin__level_60_shock_ret{,-duty-crusader,-duty-wisdom}.json` | level60_phase1_ret_shock (a copy of ret, as in Phase 0) | equal |
| `paladin__level_60_sub_holy{,-duty-crusader,-duty-wisdom}.json` | level60_phase1_ret | equal |
| `paladin__level_60_sub_holy_undead.json` | level60_phase1_ret_undead (ret except trinket Chained Essence of Eranikus to Rune of the Dawn 19812 next to Blackhand's Breadth, libram 249397, as in Phase 0) | equal |
| `tools/dps_report/race_gear.json`, `req/races/paladin__level_60.Dwarf.json` | Dwarf | 1% over the hit cap re-spent, 1035.7 to 1039.5, +3.77 (0.03), KEEP. Shock and Sub Holy are under the cap for both races. |
| `tools/tankbench/req/paladin_protection_{balanced,max_threat,max_survival}.json` | the three Phase 1 Protection sets | equal |
| `tools/healbench/req/paladin_holy{,_raid}.json` | level60_phase1_paladin_holy | equal to the set |

`phase_gear.py` moved all of them. `race_gear.py` crashed on `KeyError: 'HolyPower'` (its `LABEL` had no Holy power),
fixed in cd90721.

Max survival Alliance copy: `RACE=RaceDwarf RANK_ONLY=1` over every slot that has an Alliance-only item found none
that wins (Highlander's Plate Spaulders, Sentinel's Lamellar Legguards 7.3 behind, Theramore Gauntlets, Stormpike
Insignia). Every Phase 1 Horde pick is open to the Alliance, so there is no `_alliance` set at Phase 1 and the Alliance
rows wear the Horde set. The Dwarf run also moved some non-faction slots within noise (race and hit drift).

## Flagged picks

- **Band of the Better Half (284716)**, a ring pick of Prot balanced and Prot max threat: `"avail": "doubtful"`. No
  source in our data, Binds when picked up. Its set Partners in Crime (2131, with First Mate Band 284715, item level
  22) isn't in the sim: 2P +22 Strength and a Strength proc, so the ring is ranked on its own stats.
- **The Justice pieces** (sets 2106, 2107, 2108): no source Wowhead knows. They are on every list as the ruling's T1.
- **Lionheart Helm** (Ret head) and **Soulforge** pieces: crafted, Artisan's Tier cap respected
  (`phase0_check.py --phase 1` finds no list over 2).
- **Shackles of Lost Sisters (278505)**, Holy's wrist pick (+0.55 over Deepwell Armguards): no source in our data,
  item ID among the Hyjal, Barrow and Onyxia loot. It stopped the run as unlisted, so it got a content row in master's
  wording for such items.
- **Prot max survival, `phase0_check.py` flags after the last merge**: Onyxia Tooth Pendant (neck), Omenfur Pelt and
  Cloak of the Verdant Conclave (back), Outrider's Plate Legguards (legs), Warden's and Watcher's Signets of Vigilance
  and other rings (finger) sit above their picks in the list's rank stage. Each slot's top item was tested at 5000 it
  in the rerun and none confirmed (neck +0.7 (9.2), back +0.0 (10.7), legs -6.0 (10.7), finger Warden's +16.4 (10.0)).
  A neck-only rerun gave the same. At 40000 it (se about 4), Warden's Signet of Vigilance came out +8.0 and Watcher's
  -3.2 against base 3477.1 (4.1). Neither is a real gain, so the picks stand.
- **Leggings of Ancient Council (278443)**: a ranked entry on Max threat legs (not a pick). It had no content row and
  stopped the run, so it got one (Hyjal Summit, Elder Sendariel, from Wowhead).
- **Worldspine Maul, Vaelorian's Clutches, Wild God's Favor**: no Paladin list picks one.
- **Evergreen Shield (279262)** sits 18.17 above Prot balanced's off hand pick (Crystalline Rampart) in the list
  (`phase0_check.py`). The request check (4755.3) matches the list, so it was not chased. Judgement Crown and Direclaw
  Greaves also sit within noise above their picks there.
- Rotation and talent knobs: not searched in this round (time went to the three restarts and the lost Holy run). Ret
  keeps its hit at 8.1% and its 2P, so its rotation inputs moved least. It is open for a later pass.

## Code and goldens

- `tools/rotopt/bis_phase0.sh`: the picks jq filter in parentheses (543be08), the same fix master made in 11f00f6e4.
- `sim/paladin/retribution/forever_items_test.go` (TestJusticeSets) and `sim/paladin/holy/healing_more_test.go`
  (TestJusticeArmor): the Justice pieces now have stats, which broke the bonus checks. My fix (d2c2c2a) was replaced
  by master's own fix of the same tests in the merge.
- Goldens regenerated (`go test --tags=with_db ./sim/paladin/...`). Six moved, all from the pieces' new stats:
  Protection Phase4-AllItems-JusticeArmor, -JusticeBattleplate, -JusticeBattlegear, Retribution
  Phase5-AllItems-JusticeArmor, -JusticeBattleplate, -JusticeBattlegear. Master still has the old values. The tests
  pass on this branch after the last merge.

## If T1 were held

With the T1 chest, gloves and legs held at phase 2 (the interim of 2026-12-10), the picks that would change are Ret
chest Justice Breastplate, Prot balanced and max threat chest Justice Breastplate, Max survival hands Justice
Handguards, and Holy's chest and hands.

## Crafted tier rerun (2026-12-11)

Master 70b76222 and the DB rebuild 9253c474 gave the crafted Tier 1 pieces their set ids. The crafted Justice pieces
(2106 Battlegear 273908 to 273911, 2107 Armor 273912 to 273915, 2108 Battleplate 273916 to 273919: legs, hands,
shoulder, feet) now count toward the same sets as the raid pieces. Each list ran `PHASE=1 RANK_ONLY=1` on fb0b814
(item pool rewritten, it holds 278487 and 278460), Artisan cap 2.

| build | list before / after | changed |
|---|---|---|
| Ret | 1059.71 / 1059.71 | no |
| Prot balanced | 4747.55 / 4747.55 | no |
| Prot max threat | 5606.23 / 5606.23 | no |
| Prot max survival | 3463.60 / 3463.60 | no |
| Holy | seeded list / 162.47, then 163.27 after its set trap | yes: neck, wrist, waist, feet, a ring, a trinket, then legs |

The crafted pieces rank below their raid twins and below the picks (Ret crafted Justice Spaulders -1.9, Max survival
crafted Justice Handguards -17.1 are the closest).

Crafted set trap (2 crafted pieces plus raid pieces toward each bonus, the free slots keep their picks, enchants kept):

- **Ret** (verify.py, 20000 it, seed 1, se 0.39): base 1045.49 (2106 2P). 4P with crafted shoulder and hands -4.46,
  shoulder and legs -8.95, hands and legs -14.13. 5P (crafted shoulder and hands, raid head) -17.32, (raid legs)
  -10.06. The 2P stands.
- **Prot balanced** (60000 it): base 4756.3 (1.6). 2108 4P with two crafted pieces -53.4 to -143.8. 2106 4P plus 2108
  2P -140.9 to -141.9. 2108 5P (crafted shoulder and legs, raid chest) -84.8. It stands.
- **Prot max threat** (60000 it): base 5589.6 (1.3). One crafted piece for a 2P of either set -51.1 to -75.6, both 2Ps
  -122.2 and -129.8, 2108 4P (crafted shoulder and legs, raid head) -100.7, 2106 4P -186.7. It stands.
- **Prot max survival** (100000 it): base 3472.8 (2.8). 2108 4P with crafted shoulder and legs -49.9, 5P with the
  raid head -62.5 or chest -103.6. Mixed 2106 variants -104.2 to -300.9. It stands.
- **Holy** (20000 it, se 0.1): crafted shoulder or hands in place of the raid twins 162.5 to 162.8, with crafted legs
  162.8, with crafted feet 162.4. 6P mixes with crafted pieces 162.3 to 162.4. None beats the raid 5P (163.2).
No gear set, request, race row or golden changed for Ret and Protection. Holy got its first Phase 1 gear set and
healbench requests.
