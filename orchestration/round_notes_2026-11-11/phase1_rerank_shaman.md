# Phase 1 re-rank: Shaman (2026-12-11)

Branch `claude/phase1-rerank-shaman-1210`. Phase 1 is end-of-phase BiS (coordinator, 2026-12-10): all T1 slots,
recipes and raids count, Artisan's Tier cap 2. The Enhancement character list (`enh`,
`ui/enhancement_shaman/bis/level60_phase1.bis.json`, 1108.22) is master's, taken as it stands.

## Results

| Build | Phase 0 list | Phase 1 list | Request (180 s) | Recall (picks, guide items) |
|---|---|---|---|---|
| Elemental (`ele`) | 901.97 | 953.46 | 944.01 (se 0.33) | 17/17, 136/136 (21 not in pool) |
| Enhancement report (`enh_report`) | 1078.59 | 1104.48 | 1098.06 (se 0.60) | 16/16, no guide row |
| Enhancement character (`enh`, master's) | 1068.71 | 1108.22 | not re-run | 16/16, 129/129 |
| Warden Balanced (score) | 2310.5 | 2565.68 | 2551.8 (bench) | 17/17, 56/56 |
| Warden Max threat (score) | 3400.33 | 3587.53 | 3579.8 (bench) | 17/17, 56/56 |
| Warden Max survival (score) | -157.75 | 474.03 | 483.0 (bench) | 17/17, 56/56 |
| Restoration (score) | 146.05 | 162.12 | 161.94 (bench) | 17/17, 112/112 |

- Recall is `PHASE=1 SHORTLIST_CHECK=1` per spec: every Phase 0 pick and every guide item is in the Phase 1
  shortlist. Smokey's Lighter (13171, Restoration) is kept only by the current-pick rule.
- Request dps is `verify.py` at 10000 iterations, seed 1.
- A list's dps scores on-use items on a 90 s fight (USE_DUR 90), and the request is a true 180 s fight. Enhancement
  report: the set at 180 s with uses off is 1091.67, plus its uses' value at 90 s (+12.43) gives 1104.10, so the
  6.4 gap is that convention. Every slot swap in the request matches the list's loss within 0.7.
- Elemental sits 9.5 under its list, and Phase 0 sat 9.8 under (892.20 against 901.97), so that offset is not new.
- Warden scores are tankbench at 3000 iterations, labeled rands, the preset's column averaged over the six tank
  bosses. They land within 14 points of the lists.
- Restoration: the Phase 0 picks scored 161.0 on the Phase 1 run's bench, so the Phase 1 gain is +1.1, not +16.
  The rest is bench changes since the Phase 0 list. `phase0_check` flags the list 11% off
  `raw/bench/heal.tgz` (146.02), which still holds the Phase 0 preset. It clears when the report re-sims.
- Enhancement imbues (standards 40): FT Weapon on its own gear got 1030.7 against 1084.0 for WF at the same
  point of the search, so WF stays. The gap is too wide for the later Worldspine Maul swap to change it.
- Goldens: `go test --tags=with_db ./sim/shaman/...` passes, including TestForeverWardenTank, and no golden moved.

## Slot changes (Phase 0 item to Phase 1 item)

**Elemental** (901.97 to 953.46):
- head: 22267 to Spiritcaller Headdress 280963
- neck: 22403 to King's Covenant 278495
- shoulder: 227003 to Auroral Epaulets 278607
- back: 272411 to Astral Veil 278539
- wrist: 19595 to Vambraces of Echoing Stone 279494
- hands: 20133 to Spiritcaller Gloves 280958
- waist: 18405 to Waistband of Ala'ro 278320
- feet: 10257 to Phasewalkers 278301
- fingers: 22339 + 272406 to Warden's Signet of Brilliance 275982 + Band of the Bound Wyrm 278395
- trinket: Eye of the Beast 13968 to Weakness Analyzer 272438 (10455 kept)
- mainhand: Mindfang 20214 to Dream's Divide 279513

**Enhancement report** (1078.59 to 1104.48), keeps The Five Thunders and wears no T1:
- neck: 22403 to Onyxia Tooth Pendant 18404
- back: 272411 to Astral Veil 278539
- legs: 252486 to Miststalker Leggings 278414
- feet: 227007 to Treads of The Five Thunders 227023
- mainhand: The Unstoppable Force 19323 to Worldspine Maul 278427

**Enhancement character** (master's, 1068.71 to 1108.22): head 252605, neck 18404, shoulder 278959, back 278539,
chest 278314, wrist 279494, hands 278510, waist 278616, legs 278389, feet 278301, trinket Heart of Wyrmthalak 22321
for 19289, mainhand Worldspine Maul 278427.

**Warden Balanced** (2310.5 to 2565.68):
- head: 279253 to Crown of the Crescent Hunt 278302
- neck: 19491 to Great Bear's Mark 278323
- back: 18511 to Cloak of the Verdant Conclave 278446
- chest: 15141 to Cuirass of the Broken Oath 278275
- wrist: 19587 to Kindred Bands 278499
- waist: 280067 to Cord of Ancient Burden 278497
- feet: 20154 to Boots of Emerald Lightning 278444
- fingers: 19325 + 272408 to Warden's Signet of Vigilance 275984 + Gloomrunner's Ring 278426
- offhand: 279262 to Barrow Bastion 278992

**Warden Max threat** (3400.33 to 3587.53):
- neck: to 278323
- shoulder: 227019 to Darkspear Epaulets 272106 (Horde only)
- back: to 278446
- wrist: to 278499
- waist: 227018 to Winterhide Cinch 278616
- feet: 14616 to 278444
- fingers: to Ring of Violet Diamonds 278921 + Band of the Better Half 284716
- offhand: to Crystalline Rampart 278658
- Alliance copy (`_alliance`, ranked at Dwarf, SLOTS=shoulder): Theramore Epaulets 271956, 3328.52.

**Warden Max survival** (-157.75 to 474.03):
- neck: to Oath of Elune 278538
- wrist: to 278499
- waist: to 278497
- feet: to 278444
- fingers: to Gloomrunner's Ring 278426 + Nordrassil's Ward 279518
- trinket: Frostwolf Insignia 17909 to Onyxia Blood Talisman 18406
- offhand: to Barrow Bastion 278992
- It no longer wears a Horde-only item, so it needs no Phase 1 Alliance copy.

**Restoration** (146.05 to 162.12):
- hands: Raider Handwraps 272097 to Gloves of Flourishing Grace 278407
- mainhand: Gift of the Elven Magi 13360 to Fang of the Forlorn 278223 (+0.7, se 0.2, confirmed at 5000 iterations)
- Every other slot keeps its Phase 0 pick. The alternatives sit within 1.5, inside healer noise. Restoration was
  ranked in 2-slot `RANK_ONLY` groups because container restarts kept killing the full run.

## Set traps (T1, each bonus point)

| Build | Set | Worn | Best 2P | 4P | 6P |
|---|---|---|---|---|---|
| Elemental (944.0 base) | Storm 2111 | 2 (head, hands) | kept | -11.4 | -35.3 |
| Enhancement report (1098.1) | Rage 2110 | 0 | -11.5 | -23.0 | -35.5 |
| Warden Balanced (2551.8) | Rage 2110 | 0 | -47.0 | -135.8 | -278.3 |
| Warden Max threat (3579.8) | Rage 2110 | 0 | -26.2 | -96.3 | -278.8 |
| Warden Max survival (483.0) | Rage 2110 | 0 | -145.8 | -329.8 | -577.8 |
| Restoration (161.94) | Restoration 2109 | 0 | +0.26 | +0.62 | -0.47 |

Elemental 3P is -8.8 and 5P is -18.6. Restoration (healbench -carry, 1000 iterations, 7 bosses, both roles) has 3P
+0.70 as its best, under the healer noise of about 2 points, so the list keeps its picks. The traps hold: no build
gains from more T1 pieces than it wears beyond noise. Restoration
set 2109 is registered in `sim/shaman/item_sets_pve.go` (this round, with a test).

## Flags

- Worldspine Maul 278427 (both Enhancement lists' mainhand): its stats come from Wowhead only and its source isn't
  in our data yet. The next best is Wyr'raendor 278217 at -9.0.
- Warden's Signet items (275982 for Elemental, 275984 for Warden Balanced): Watchers reputation from Barrow Deeps.
  The source is only AllTheThings listing the faction under the raid.
- Doubtful Warden picks: Defiler's Chain Pauldrons 20158 (Arathi Basin unconfirmed), Mourning Handguards 279257
  (recipe source unknown, needs Malleable Essence), Onyxia Scale Breastplate 15141, Band of the Better Half 284716.
- The crafted Spiritcaller pieces 273932-273939 have no set ID in our data. They're the crafted T1 for the
  Rage/Restoration sets, so they can't give set bonuses. None is picked.
- Elemental ends at 15.7% spell hit, under the 16% cap. The search found nothing better.
- The Warden sets don't reach 440 Defense or uncrushable: Max threat 325 (50.4%), Max survival 360 (59.6%).
- `phase0_check` open rows on the Wardens are tank noise, each tested at 5000 iterations:
  - Balanced Darkspear Epaulets +5.0 (se 4.4) and Longwatch Handguards +6.9 (se 4.0), not confirmed.
  - Max survival Warden's Signet of Vigilance +26.0 (se 15.4), not confirmed.
  - Max survival Howling Peak Helm 7.61: not re-run.
- Added to the content check: Onyxia Blood Talisman 18406, Leggings of Ancient Council 278443 (Hyjal, boss
  unknown), Firemoss Boots 22275 (Guzzler, Blackrock Depths), and the enchant Lesser Deflection 13646.
- Wild God's Favor and Vaelorian's Clutches are picked by no shaman list.

## Crafted tier rerun (2026-12-11)

Brief `briefs/phase1_craftedset_rerun_1211.md`, branch `claude/phase1-crafted-shaman-1211`. The shaman branch only
merged 70b7622 and 9253c47 at 7bb8c05 (08:10 Israel time), after every rank above, so every spec's rank was stale.

| Spec | Old list | New list | Picks |
|---|---|---|---|
| Elemental (`ele`) | 953.46 | 953.46 | unchanged |
| Enhancement report (`enh_report`) | 1104.48 | 1104.48 | unchanged |
| Warden Balanced | 2565.68 | 2565.68 | unchanged |
| Warden Max threat | 3587.53 | 3587.53 | unchanged |
| Warden Max survival | 474.03 | 474.03 | unchanged |
| Restoration | 162.12 | 162.12 | not re-ranked (see below) |

- Elemental, Enhancement report and the three Wardens: `PHASE=1 RANK_ONLY=1` on the merged tree. No pick moved, so no
  gear set, request, meta, race row or faction copy changes. The Max threat Alliance copy still holds.
  `go test --tags=with_db ./sim/shaman/...` passes and no golden moved.
- Max survival ranked Albinofur Grips 280026 (Snowtalon, Forever rare) as a hands alternate at -46.6. Tagged in
  `phase0_content.json`.
- What changed for the sim since these ranks: 71 crafted pieces got a set id, 20 items lost their `hiddenStats` UI flag
  (stats unchanged), and the pool gained Wild God's Favor 278487 and Idol of the Wild Court 278460. No shaman sim code
  changed.
- Why every set trap holds: each crafted piece (ilvl 60) has a raid piece (ilvl 65) in the same slot and set with at
  least as much of every stat: Rage 273932-273935 against 280954, 280952, 280956 and 280953; Restoration 273936-273939
  against 280947, 280949, 280944 and 280945. So a crafted set at any bonus point is dominated by the raid set the
  traps above already measured. The Storm crafted pieces (276538-276541) had set 2111 before the fix.
- Enhancement report confirmation, `verify.py` at 10000 iterations, seed 1, base 1098.06 (se 0.6):

| Set | dps | vs base |
|---|---|---|
| 2P crafted legs and hands (273932, 273933) | 1078.07 | -20.0 |
| 2P raid legs and hands (280954, 280952) | 1081.61 | -16.5 |
| 4P: crafted 2 + raid shoulder and feet | 1069.69 | -28.4 |
| 4P: crafted 2 + raid head and chest | 1060.02 | -38.0 |
| 6P: crafted 2 + raid head, chest, shoulder and feet | 1058.66 | -39.4 |

- Restoration: the full `RANK_ONLY` run and then four parallel `SLOTS` groups each hit the 2 hour background limit in
  healbench, before any slot finished. The list wasn't re-ranked, because nothing a healer reads changed: the crafted
  2109 pieces are dominated (its old trap's best was 3P +0.70, under noise), and the only new pool items are a druid
  idol and Wild God's Favor (+81 AP against beasts).
- Flags: Worldspine Maul is still Enhancement report's mainhand. Band of the Better Half is still a Max threat ring,
  in both the Horde list and the Alliance copy. No shaman list picks Vaelorian's Clutches or Wild God's Favor.
