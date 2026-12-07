# Gear re-rank: Shaman on the new pick process (2026-12-06)

Brief `briefs/gear_rerank_group_1206.md`. Branch `claude/gear-rerank-shaman-1206`. Specs: `ele`, `enh`, `shaman_restoration`,
`shaman_warden_balanced`, `shaman_warden_max_survival`, `shaman_warden_max_threat`.

- Shas: runs first started at 4d78e5e, all restarted on c474660 (the enchant phase-cap fix; the 4d78e5e runs wrote nothing and were
  dropped). Later merges: 9f0a6c9 (resistance-suffix items), f78cbdb (master 3efdb4d), 9999639 (master bbac49e). The per-spec rulings
  are d1c2861 (Maelstrom item procs), dc90a47 (Five Thunders not doubtful), 7b1165f (Watchers' signets out), 3b01d37 (skipped items).
- Machine: 4 cores. Six specs at once pushed the load to about 25; full runs took 100-145 min and several hit the 2 h background cap
  (both enh full runs). A detached run to beat the cap was refused and not retried.
- Two workers ran a broad `pkill` (rotopt / bis_phase0.sh). Checked afterwards: the other runs were alive.
- Signets: ele, Max survival and Max threat full runs had picked Watchers' signets, so each got a finger-only `RANK_ONLY=1 SLOTS=finger`
  re-rank on a later sha. Warden Balanced's final set wore none.
- ALLOW_UNLISTED: appeared in the Balanced, Max survival and Max threat logs (unlisted items, none a pick, see "Pool and sim fixes").

## Elemental (`ele`)

Commands:
- Recall: `SHORTLIST_CHECK=1 SPEC=ele tools/rotopt/bis_phase0.sh`, 2m38s.
- Full: `SPEC=ele tools/rotopt/bis_phase0.sh` at c474660, 100m32s (an earlier run on an older sha was stopped and discarded).
  `ALLOW_UNLISTED` did not appear.
- Finger re-rank on 9f0a6c9: `RANK_ONLY=1 SLOTS=finger SPEC=ele tools/rotopt/bis_phase0.sh`, 3m14s.
- Ranged on f78cbdb (parent): phase0_check flagged Burning Totem 1.17 above Totem of Rage, so Burning Totem 272433 is back.
- Alliance copy: `RACE=RaceDwarf RANK_ONLY=1 SLOTS=finger,trinket,mainhand,offhand SPEC=ele FROM=<horde bis> OUT=<scratch>/alliance.bis.json`
  (27m38s), then `GEAR_ONLY=1 ... GEAR_OUT=ui/elemental_shaman/gear_sets/level60_phase0_ele_alliance.gear.json`.

Recall: picks 17/17 (worst needed n>=9, Vest of The Five Thunders). No open items for ele in gear.md. Other listed items missed 12 of 302
(ranks 20-101, mostly trinkets, rings, low weapons), none a pick. No `shortlistN` raise. Shortlist 512 options, n=20 (feet 38, finger 29
each, trinket 58 each, mainhand 41, offhand 26, ranged 7).

Guide items (157): 27 off the shortlist.
- Not Phase 0: 20556, 20682, 23199 (phase 3); 280958/9/60/62 Spiritcaller (phase 1).
- Not in the pool: 16579, 23125, 219345, 228176, 249398, 272850, 272856, 274615, 278158 (PvP rank, excluded, or see "Pool and sim fixes").
- Hard filters: Alliance-only 12543, 20070, 270275, 270276, 271928, 279903; rogue-only 18465; Leatherworking 252542, 252571;
  Enchanting 249469; Mind Carver 18396 is a Sword (Shaman can't wield it).
- Watchers' signet 275982 was a guide item and a full-run pick, now out of Phase 0 by ruling; finger re-ranked without it.
- No pool bug found. None of the misses is a resistance-suffix case.

Capped totals (final set): spell hit 13.8% of 16% (Dwarf copy 14.8%). The full run before the finger re-rank said 12.8%.

Slot changes (list DPS 855.03 -> 899.25, list scoring with uses on 90 s; 180 s request sim 867.0 published -> 888.5):

| slot | old | new |
|---|---|---|
| neck | Orb of the Darkmoon 19426 | Nacreous Shell Necklace 22403 |
| chest | Vest of The Five Thunders 227004 | Robes of Dark Summons 280057 |
| wrist | Bindings of The Five Thunders 227001 | Dryad's Wrist Bindings 19595 |
| hands | Gauntlets of The Five Thunders 227006 | Skyfury Gauntlets 20133 |
| waist | Girdle of The Five Thunders 227018 | Belt of the Archmage 18405 |
| feet | Slippers of The Five Thunders 227007 | Adventurer's Boots 10257 (suffix 2009) |
| finger1 | Channeler's Ring 272406 | Rune Band of Wizardry 22339 |
| finger2 | Eye of Orgrimmar 12545 | Channeler's Ring 272406 |
| trinket1 | Royal Seal of Eldre'Thalas 18471 | Eye of the Beast 13968 |
| trinket2 | Eye of the Beast 13968 | Chained Essence of Eranikus 10455 |
| mainhand | Darkspear Insurgent's Spellblade 272083 | Mindfang 20214 |
| offhand | Spirit of Aquementas 11904 | Therazane's Touch 19315 |
| ranged | Burning Totem 272433 | Burning Totem 272433 (Totem of Rage 22395 in the full run; reverted after the ranged re-rank, list 899.34) |

Unchanged: head 22267, shoulder 227003, back 272411, legs 252486. The finger re-rank cost 3.2 against the signet set (902.4 -> 899.25).
Alliance copy differs from the horde set in trinket2 Weakness Analyzer 272438 (for Eye of the Beast) and mainhand Sageclaw 20070 (for Mindfang);
list 884.2 at Dwarf; ranged 272433 too.

Rulings:
- d1c2861 Maelstrom item procs: not reported for ele (the rule is about Enhancement/Maelstrom Weapon).
- dc90a47 Five Thunders: no "doubtful" on any Five Thunders item in the bis file (checked). Robes of Dark Summons 280057, Mindfang and
  Therazane's Touch carry "doubtful" from the pool, as for other specs.
- 7b1165f Watchers' signets: re-ranked, see above.
- 3b01d37 skipped items: no pick is a skipped item.
- phase0_check: clean for ele (after the ranged fix).

Requests (equipment only replaced, `mksettings`, `-duration 180 -sunder ramp`, `verify.py` 20000 iterations, seed 1):

| file | before | after | vs list |
|---|---|---|---|
| tools/dps_report/req/shaman__elemental-level60.json | 867.0 (published) | 888.57 (se 0.23) | own 180 s sim of the final set 888.2; list 899.34 counts uses on 90 s; within noise |
| tools/dps_report/req/shaman__elemental-level60-mana-tide.json | 851.4 (verify) | 873.37 (se 0.23) | same gear, mana-tide APL; about 15 under main, as before |

Metas not touched (`published` / `verify` stay for the parent's re-sim). Race rows: `race_gear.json` ele Dwarf rows updated (both builds
wear `level60_phase0_ele_alliance`, hit 14.8 of 16); Orc, Tauren, Troll (hit 13.8) need no change.
Command (already run with --write; the ranged change does not move hit): `DASH_TREE=/home/user/forever-sim DASH_BIN=<bin dir> python3 tools/dps_report/race_gear.py shaman__elemental-level60 shaman__elemental-level60-mana-tide --write`.
level60_phase0_ele_alliance.gear.json (new), the two requests.
Open: list DPS reads about 10 above the 180 s request (uses on 90 s, known). Adventurer's Boots (random suffix 2009), Mindfang and
Therazane's Touch (Defilers/PvP rep, doubtful) need the gear auditor's eye. The bis file's `sim` stamp is 9f0a6c980e21+ (finger), other slots ranked at c474660.

## Enhancement (`enh`)

The Enhancement list is owned by another session (master c2988e4, 3efdb4d list 1057.6, 9a18096 list 1062.2 with Brain Hacker pinned).
This worker wrote nothing in `ui/enhancement_shaman/bis` or `gear_sets`. Its own full re-rank (`SPEC=enh tools/rotopt/bis_phase0.sh` at
c474660, plus one at 4d78e5e) was killed by the 2 h background cap with no outputs, so it is obsolete; the recall check was
`SHORTLIST_CHECK=1 SPEC=enh` at c474660 (8m25, picks 16/16, shortlist 508 options, no raise, no open items).

Rotation change (user, via parent): Lightning Bolt (5 Maelstrom stacks, 408505) above Earth Shock. Paired sims, seed 1, 20000 iterations,
`useLabeledRands`, swapped minus old, on each row's request:

| row | length | before -> after | diff +- paired SE |
|---|---|---|---|
| Level 60 | 120 s | 1069.87 -> 1071.52 | +1.65 +- 0.17 |
| Level 60 | 180 s | 1058.54 -> 1059.84 | +1.30 +- 0.17 |
| Level 60 | 300 s | 1043.40 -> 1044.65 | +1.24 +- 0.16 |
| Imp GW | 180 s | 1043.93 -> 1045.51 | +1.57 +- 0.17 |
| Water Shield | 180 s | 994.57 -> 996.98 | +2.41 +- 0.15 |
| Mana Tide | 180 s | 948.57 -> 950.30 | +1.74 +- 0.14 |

Applied to `ui/enhancement_shaman/apls/{optimized,magma,mana_tide}.apl.json`, the four requests
`tools/dps_report/req/shaman__enhancement-{level60,imp-gw,water-shield,mana-tide}.json`, and `tools/rotopt/shaman_presets.sh`
(`earthShockBeforeBolt=0`; magma `fireNova` 1 -> 2). The older grace_of_air and windfury APLs have no row and are left alone.
Template check (regenerated into scratch, files untouched): spell order matches in all three. One line differs, the Blackhand's Breadth
item id in the Shamanistic Rage hold condition (shipped 10455, generated 13965). Left as is; the parent may copy the generated files.

Requests vs the 1057.63 list on HEAD f78cbdb (180 s, seed 1, 20000 iterations, unpaired SE):

| request | DPS (SE) | vs list | note |
|---|---|---|---|
| level60 | 1050.58 (0.42) | -7.05 (0.7%) | gear equals the list's set exactly; old order 1050.03 |
| imp-gw | 1028.85 (0.43) | no list | own gear (6 slots differ) |
| water-shield | 986.98 (0.41) | no list | |
| mana-tide | 940.28 (0.41) | no list | |

Level 60 is 7 low against the list, outside noise. Cause not found: sim code is identical (d1c2861 to HEAD changes no sim/ or
tools/rotopt/ code except shaman_presets.sh) and durationVariation 0 gives 1045.97. Usual list-vs-report gap was about 5. Worth a look by the list's owner.

Hit (from master's `level60_phase0.shortlist.md`, N=20, 1057.6 list). Weights: below 8% Hit 15.35, Expertise 8.71, Crit 8.37; above 8% (= current)
Expertise 9.36, Crit 8.18, Hit 0. Top total per slot:

| slot | below 8% hit | above 8% hit | list pick |
|---|---|---|---|
| head | Mask of the Unforgiven 13404 | Coif of The Five Thunders 227002 | Face of The Five Thunders 227021 |
| neck | Star of Mystaria 12103 | Mark of Fordring 15411 | Nacreous Shell Necklace 22403 |
| shoulder | Pauldrons of The Five Thunders 227003 | Spaulders of The Five Thunders 227019 | Spaulders 227019 |
| back | Arcanoweave Cloak 272411 | Heliotrope Cloak 18496 | Arcanoweave Cloak 272411 |
| chest | Robes of Dark Summons 280057 | Chain of The Five Thunders 227024 | Chain 227024 |
| wrist | Slashclaw Bracers 13211 | Wildheart Bracers 16714 | Bands of The Five Thunders 227017 |
| hands | Skyfury Gauntlets 20133 | Fists of The Five Thunders 227022 | Gauntlets of The Five Thunders 227006 |
| waist | Girdle of The Five Thunders 227018 | Belt of the Archmage 18405 | Girdle 227018 |
| legs | Outrider's Chain Leggings 22673 | Ironfeather Leggings 252486 | Ironfeather Leggings 252486 |
| feet | Bloodmail Boots 14616 | Treads of The Five Thunders 227023 | Bloodmail Boots 14616 |
| finger | Don Julio's Band 19325 | Don Rodrigo's Band 21563 | Don Julio's Band + Amalgam's Band 22326 |
| trinket | Blackhand's Breadth 13965 | Blackhand's Breadth 13965 | Blackhand's Breadth + Heart of Wyrmthalak 22321 |
| main hand | Flameslash Crescent 280056 | The Unstoppable Force 19323 | Crystal Spiked Maul 20696 |
| ranged | Totem of the Maelstrom 272432 | same | Totem of the Maelstrom 272432 |

Single-slot tops, not final sets; the whole-set search found no set across the cap that beats the current one. Capped totals: current and
final set hit 8.0% (at the cap); no spell-hit regime for Enhancement.

Guide items off the shortlist (22 of 156, c474660): Alliance-only 12548, 20056, 271956, 270275, 270276; Enchanting 249469, 249470; phase > 0
23199, 279256, 279260, 280953, 280954, 280958, 284716; excluded in pool 22659; not in the pool 227039, 237817, 237819, 237821, 237824,
249398, 274599 (see "Pool and sim fixes"). No Phase 0 Horde guide item missed.

Rulings: Maelstrom item procs (d1c2861) and the other three live in the other session's list (made 2026-12-06 on sim d1c2861b9146);
the list marks Don Mauricio's Band 22433 and The Blackrock Slicer 13285 as `skipped`, Don Julio's Band and Crystal Spiked Maul as `doubtful`
picks. This worker applied none.
phase0_check.py on HEAD: Enhancement line clean (`enh: Orc Horde, list dps 1057.63`, no "!" line). Only enh-related flag:
`shaman__enhancement-imp-gw: its equipment is not level60_phase0`, expected (own gear).
Slot changes: none from this worker. Race rows: none needed.
Open: the list's owner decides on the 7 DPS request gap above.

## Restoration (shaman_restoration)

Finished on 2026-12-07 by a chained slot-group re-rank, since no full search fits the 2 h background cap (shortlist ~40 min,
one search round 25-56 min, then enchant rounds and confirms). History: the 9f0a6c9 run crashed in the set-bonus stage (fixed in
foreverOnCast); the 9999639 run was killed by the cap in round 2; a lighter full run (SHORTLIST_N=10, -iters 500) swapped nothing in
round 1 and was stopped before the cap.

Commands, each FROM the previous output (logs in the Shaman scratchpad, rank1..5.txt):
`RANK_ONLY=1 SLOTS=<group> FROM=<prev> OUT=rN.bis.json EFFECTS_OUT=none SPEC=shaman_restoration tools/rotopt/bis_phase0.sh`, from the
shipped list. Groups and run times: finger,ranged,head 52 min; trinket,mainhand,offhand 95 min; neck,shoulder,back 100 min;
chest,wrist 55 min; hands,waist,legs,feet 50 min. Confirms at 5000 iterations (the bench default).

Score: shipped 151.1 (older sim) / 144.90 for the shipped picks on this sim → 145.74 (+0.84).

| Slot | Before | After | Gain |
|---|---|---|---|
| neck | Orb of the Darkmoon | Jeweled Amulet of Cainwyn | +0.2 |
| shoulder | Pauldrons of The Five Thunders | Mantle of The Five Thunders | +0.2 |
| back | Battle Healer's Cloak (Fire Resistance) | Hide of the Wild (Resistance) | +0.5 |
| finger | Watcher's Signet of Brilliance (out of Phase 0) | Band of Mending | +0.6 over the next ring |
| mainhand | Masterwork Crimson Hammer | Gift of the Elven Magi | +0.4 |

Head stays Crown of The Five Thunders, ranged Totem of Urgency. Unconfirmed near-misses: head Living Crown +0.3, trinket Weakness
Analyzer +0.4 (se 0.4), chest Tunic of The Five Thunders +0.3.

- Requests `tools/healbench/req/shaman_restoration.json` and `_raid.json` wear the new set: healbench mean 145.71 (7 tank-role + 7
  raid-role bosses, 3000 iterations) against the list's 145.74.
- Alliance (Dwarf): hands and finger ranked again (the faction slots): hands Desert Bloom Gloves, finger Fordring's Seal and Band
  of Mending; the rest follows the Horde picks. 144.35. Gear set written.
- Rulings: d1c2861 n/a (3 Enhancement points, no Maelstrom Weapon); 7b1165f signet gone; 3b01d37 no skipped pick; dc90a47 Five
  Thunders pieces kept as picks. phase0_check: no excluded or skipped Restoration pick (its -3.1% against the report's Healing bench
  150.39 is the stale bench until the report is re-simmed). Healer specs have no effects file.
- Unlisted entries (not picks) need hand-check rows: 12462 Embrace of the Wind Serpent, 15049 Blue Dragonscale Shoulders,
  19121 Deep Woodlands Cloak (top 5 in back).

## Warden Balanced (`shaman_warden_balanced`, tank)

Commands:
- Recall: `SHORTLIST_CHECK=1 SPEC=shaman_warden_balanced tools/rotopt/bis_phase0.sh`, sha 4d78e5e, 13m33s (parent: result stands).
- Full: `SPEC=shaman_warden_balanced tools/rotopt/bis_phase0.sh` on 5f6da1610b75 (after 9f0a6c9 and c474660), 110m56s. Earlier runs killed
  (30 min cap; one on instruction), no outputs.
- Gear set: `GEAR_ONLY=1 ALLOW_UNLISTED=1 SPEC=shaman_warden_balanced tools/rotopt/bis_phase0.sh`.

Recall: no open items; picks 17/17 (worst needN 6, Face of The Five Thunders). No raise, n=20. Shortlist 477 items (finger 36 per ring slot).
Guide items (66): 52 on the shortlist, 14 missed.
- Alliance only (Troll Horde build): 17904, 19092, 20050, and alt ids 22750/22748.
- Alt-id duplicates whose base item is on the shortlist: 237817/237819, 237821/237824/227947 (22741, 22673, 22212).
- Watchers' signets 275975/275980/275984 out of Phase 0 (ruling); 279256 Tranquil Wristguards phase 1.
- Pool bugs: 1981 Icemail Jerkin and 249398 Polished Driftwood Icon are in no pool row nor the excluded list (see below).

Capped totals (final set): hit 8.0% (at the cap), Defense 309.0 (below 440). Start set hit 10.0%, Defense 309.
Score: list 2167.33 (old, sha 185c0b6f) -> 2300.11. Same code, old request vs new request, 10000 iterations: 2152.3 (4.2) -> 2313.9 (4.3), +161.6.

| slot | old | new |
|---|---|---|
| head | Face of The Five Thunders 227021 | Outlaw's Collar 279253 |
| shoulder | Spaulders of The Five Thunders 227019 | Defiler's Chain Pauldrons 20158 (doubtful) |
| wrist | Bands of The Five Thunders 227017 | Forest Stalker's Bracers 19587 |
| hands | Storm Gauntlets 12632 | Mourning Handguards 279257 |
| waist | Girdle of The Five Thunders 227018 | Blackmaw Chain Belt 280067 |
| legs | Legguards of the Chromatic Defier 12903 | Outrider's Chain Leggings 22673 |
| feet | Windreaver Greaves 13967 | Drudge Boots 21532 (doubtful) |
| finger | Watcher's Signet 275980 + Tracker's Signet 275975 | Cutthroat's Signet 272408 + Don Julio's Band 19325 |
| mainhand enchant | 1248805 | 8721 |

Unchanged: neck 19491, back 18511, chest 15141, trinkets 10455 + 272437, offhand Evergreen Shield 279262, ranged Totem of Rage 22395.
Enchants: head 2545, neck 1249059, back 1219587, chest 1891, wrist 1248665, hands 1887, legs 2545, feet 1887, offhand 7603, mainhand 8721.
No ZG/AQ/Naxx enchants appeared.

Rulings: d1c2861: talents `05050003-050032203451012201-050002` have 0 points in Maelstrom Weapon, no mainhand re-rank. dc90a47: no "doubtful"
on any Five Thunders item; none picked now. 7b1165f: final set wears no Watchers' signet, no finger re-rank needed. 3b01d37: Blackrock Slicer
and Don Mauricio's Band not picked. Totem of Thunder re-rank cancelled by parent.
phase0_check.py: no finding on gear set or request vs list, faction, enchant, pool phase, hand check. Six "open item above the pick" lines, all
within tank bench noise (tank_gear-20261126-4): Black Dragonscale Helm 252605 +8.1 (taken in round 2 at +18.5, final head Outlaw's Collar
+11.4 at 5000 iterations; a search-order inconsistency inside noise), Evil Eye Pendant 18381 +8.2, Talisman of Evasion 13177 +6.8,
Darkspear Epaulets 272106 +11.6, Defiler's Chain Greaves 20154 +10.4, Ash Covered Boots 18716 +8.5.

Request `tools/tankbench/req/shaman_warden_balanced.json` (equipment replaced only), 10000 iterations:

| file | before | after | vs list |
|---|---|---|---|
| shaman_warden_balanced.json | 2152.3 (4.2) | 2313.9 (4.3) | list 2300.11, +13.8 (about 3 SE, 2x the 0.5% bench noise 6.3; the list is the lower) |

the request. No faction copy (tank, no Balanced race rows).
Open: hand-check rows for 13091, 19088, 281637; pool gaps 1981 and 249398; the list's feet and shoulders are doubtful availability; the run
was on 5f6da16, not 9999639 (nothing after it touches these picks as far as the addenda say).

## Warden Max survival (`shaman_warden_max_survival`, tank; Tauren Horde list + Dwarf Alliance copy)

Commands:
- Recall: `SHORTLIST_CHECK=1 SPEC=shaman_warden_max_survival REQUIRE=11765,18047,272408,275984,275981 tools/rotopt/bis_phase0.sh`, 11 min.
- Full: `SPEC=shaman_warden_max_survival tools/rotopt/bis_phase0.sh` at c474660, 111.8 min (an earlier run on an older sha discarded).
  ALLOW_UNLISTED appeared once, only in the hint after the unlisted print (11820, 18683, 19535, 22404; none picks, not set).
- Finger: `RANK_ONLY=1 SLOTS=finger ALLOW_UNLISTED=1 SPEC=shaman_warden_max_survival tools/rotopt/bis_phase0.sh` on 1b13073, 12 min (the full run picked Warden's Signet of Vigilance 275984).
- Alliance: `RACE=RaceDwarf RANK_ONLY=1 SLOTS=shoulder,wrist,legs,feet,finger,trinket ALLOW_UNLISTED=1 FROM=<horde bis> OUT=<alliance bis>`, then
  `GEAR_ONLY=1 RACE=RaceDwarf FROM=<alliance bis> GEAR_OUT=<alliance gear>` (47 min).

Recall: picks 17/17, above-pick entries 14/14, required 5/5 (Pyremail 11765, Flame Walkers 18047 needs N>=6, and the three signets) at N=20.
No raise. Shortlist 511 items (pre-finger run).
Guide items (68): 11 missed. Alliance-only for the Tauren build: 17904, 19092, 20050; phase 1: 279256; not in the pool: 1981, 227947, 237817/19/21/24
(leather, wrong armor type), 249398 (1981, 227947, 249398 not checked further). The Alliance copy picked 17904 and 20050.
Capped totals: hit 6.0% (below 8%), Defense 321 (below 440). Cap-set candidates crossing 8% hit scored lower (-72.5 vs -48.2).

Slot changes (Horde list score -277.61 -> -157.75; the full run alone was -60.39 before the finger fix):

| slot | old | new |
|---|---|---|
| shoulder | Darkspear Epaulets 272106 | Defiler's Chain Pauldrons 20158 |
| wrist | Pyremail Wristguards (Fire Prot.) 11765 | Forest Stalker's Bracers 19587 |
| legs | Legguards of the Chromatic Defier 12903 | Outrider's Chain Leggings 22673 |
| finger | Watcher's 275980 + Tracker's 275975 Signets of Vigilance | Drakeclaw Band of Eluding 10795 + Cutthroat's Signet 272408 |
| trinket | Defender's Grip Stabilizer 272440 + Adaptive Combat Assistant 272437 | Frostwolf Insignia Rank 6 17909 + Flamebreak Talisman 280071 |

Alliance (Dwarf) copy, -396.54 -> -312.51: shoulder Theramore Epaulets 271956 -> Highlander's Chain Pauldrons 20055; wrist Pyremail (Monkey suffix);
legs Sentinel's Chain Leggings 22748; feet Flame Walkers -> Highlander's Chain Greaves 20050; finger Drakeclaw 10795 + Cutthroat's 272408;
trinket Stormpike Insignia Rank 6 17904 + Flamebreak 280071.

Rulings: d1c2861: talents `05050003-050230113541012201-050002` have 0 Maelstrom Weapon points, no mainhand re-rank. dc90a47: no Five Thunders
item picked, no doubtful marks. 7b1165f: finger re-ranked on HEAD, final list has no signet. 3b01d37: Blackrock Slicer and Don Mauricio's Band
not picked. Totem of Thunder ranged re-rank cancelled by parent.
phase0_check.py: one flag, `finger: open Band of the Steadfast Hero (22331) sits 6.49 above the pick` (-151.26 vs -157.75, inside the 1000-iteration
noise); no pick flagged excluded or skipped.

Request `tools/tankbench/req/shaman_warden_max_survival.json` (equipment replaced by the Horde gear set), tankbench 5000 iterations, mean of six bosses:

| file | before | after | vs list |
|---|---|---|---|
| shaman_warden_max_survival.json | -270.5 (list old -277.61) | -182.5 | list -157.75 (rank-only, 1000 iterations, +-13): gap 25, about 2 sigma, borderline, bench noise 5-20 |

`level60_phase0_shaman_warden_max_survival.gear.json` and `_alliance.gear.json`, the request. No race_gear needed (tank). The UI presets (`presets.ts`) not touched.
Open: Alliance old Max-survival request and UI files unchanged; Steadfast Hero 22331 within noise, no paired test.

## Warden Max threat (`shaman_warden_max_threat`, tank)

Commands:
- Recall: `SHORTLIST_CHECK=1 SPEC=shaman_warden_max_threat tools/rotopt/bis_phase0.sh` at 4d78e5e, 13m21s.
- Full: `SPEC=shaman_warden_max_threat tools/rotopt/bis_phase0.sh` at c474660, 145m15s (the 4d78e5e run killed, nothing written). ALLOW_UNLISTED appeared
  once in the closing message that the unlisted check stopped the run (Crest of Supremacy 10835, Thorium Shield Spike 16623, Mithril Shield
  Spike 9781); not set, the three rows added by hand (keep them).
- Finger: `RANK_ONLY=1 SLOTS=finger SPEC=shaman_warden_max_threat tools/rotopt/bis_phase0.sh` at f78cbdb, 10m36s (also wrote the gear set).

Recall: picks 17/17 at n=20, no open items, no raise. 297 of 329 listed items kept (the 32 misses are rank 23-146, none a pick).
Guide items (66): 14 missed. Watchers' signets 275975/275980/275984 (ruling); Alliance PvP 17904, 19092, 20050 (Troll Horde build); 279256 phase 1;
not in the pool: 1981 (Icemail Jerkin, likely a resistance-suffix item the pool kept out before 9f0a6c9, not re-checked), 249398, 227947,
237817/19/21/24 (relic/idol/other-spec or alternate ids, unresolved).
Capped totals (final set): hit 11.0% (above the 8% cap), Defense 309 (below 440). The pre-finger full run had hit 9.0%, Defense 325.

Score: list 3403.16 (old) -> 3400.33 (after the signet ruling). The full run with signets reached 3484.38. The change is within noise.

| slot | old | new |
|---|---|---|
| head | Face of The Five Thunders 227021 | Black Dragonscale Helm 252605 |
| wrist | Bands of The Five Thunders 227017 | Forest Stalker's Bracers 19587 |
| legs | Kilt of The Five Thunders 227005 | Outrider's Chain Leggings 22673 |
| feet | Treads of The Five Thunders 227023 | Bloodmail Boots 14616 |
| finger | Watcher's 275980 + Tracker's 275975 Signets | Don Julio's Band 19325 + Cutthroat's Signet 272408 |
| hands enchant | 1248645 | 1248640 |
| head enchant | 1503 | 2545 |

Unchanged: neck 19491, shoulder 227019, back 18511, chest 15141, waist 227018, mainhand Iceblade Hacker 13952, offhand Evergreen Shield 279262,
ranged Totem of Rage 22395, trinkets 272437 and 10455 (order swapped).

Rulings: d1c2861: mainhand is Iceblade Hacker, so no re-rank needed (talent string `0535-051031303351012201-050002` not checked). dc90a47: no
"doubtful" marks on any Five Thunders entry. 7b1165f: finger re-ranked, none picked. 3b01d37: Don Mauricio's Band and the Slicer not picked.
phase0_check.py: only `open Belt of the Archmage (18405) sits 7.65 above the pick` (waist, noise on a 3400 score, bench error 3.7-9); the
"request does not wear the gear set" flag is gone.

Request `tools/tankbench/req/shaman_warden_max_threat.json` (equipment replaced with the gear set):

| file | before | after | vs list 3400.33 |
|---|---|---|---|
| shaman_warden_max_threat.json | old list 3403.16 | 3393.5 +- 3.7 (3000 iterations, seed 1, six bosses) | -6.8 (0.2%), within noise |

No Alliance copy exists for this set, so no faction copy or race_gear.
the request; shared `tools/rotopt/phase0_content.json` (+10835 Crest of Supremacy, Drop: Temple of Atal'Hakkar, Shade of Eranikus) and
`tools/rotopt/phase0_enchants.json` (+9781, +16623 shield spikes, Blacksmithing craft).
Open: the effects file was not rewritten by the finger run, the parent may need `EFFECTS_ONLY=1`; the shared content/enchant rows may collide
with other Shaman runs (same three unlisted items).

## Pool and sim fixes

- Pool (parent's call): items below the ilvl 50 floor stay out: 1981, 249398, 274599, 274615. SoD re-ids of pool items: 227947 (22212),
  237817/237819/237821/237824 (22750/22748/22741/22673). 227039 Boots of The Five Thunders: id has no name in the client, left out.
  219345 Infernal Lasso: quest reward Brought to Heel, class mask hunter+druid, hard filter. PvP rank items (16579 General's Mail Leggings,
  272850, 272856, 278158 Premier Grand Marshal's) excluded by rule; 23125 Chains of the Lich hand check out.
- 228176 Totem of Thunder: Forever vendor Pix Xizzix plus an Enchanting craft; include row added in `phase0_content.json`. It is a BoP
  Enchanting craft, so the profession filter (gear.go:441) drops it for every Shaman build (none has Enchanting): never ranked. If the
  vendor sells it, the gate is wrong for it.
- Warden Max threat added enchant rows 9781 Mithril Shield Spike, 16623 Thorium Shield Spike (`phase0_enchants.json`) and content row
  10835 Crest of Supremacy (`phase0_content.json`).
- Enhancement APLs: Lightning Bolt (5 stacks) above Earth Shock in optimized, magma, mana_tide, the four requests and `shaman_presets.sh`.
- Sim fix: `sim/common/item_sets/forever_dungeon_sets.go` `foreverOnCast` skips re-registering a cast trigger (it crashed with "Aura The Furious
  Storm (Spell) already registered" in Restoration's set-bonus stage). item_sets tests pass; report hashes not re-run.

## Five Thunders pins for Enhancement only (2026-12-07)

The parent ruled that the report gives every spec all Phase 0 gear, so the seven Five Thunders pins carry `"pinFor": ["enh"]` (5db4926) and the lists they had touched were re-ranked:

- **Enhancement report (`enh_report`)**: the full run scored 1044.95, under the character list, so the list is a RANK_ONLY over every slot from an earlier rank-only set: 1063.42 (character list 1050.82 on the older sim). Against the character list it changes legs to Ironfeather Leggings (252486) and main hand to The Unstoppable Force (19323). The four Enhancement report requests wear it (level60 1054.46, was 1040.5; imp-gw 1042.34; mana-tide 951.24; water-shield 999.34); Dwarf rows remain only for mana-tide and water-shield.
- **Elemental**: shoulder re-ranked, Pauldrons of The Five Thunders stays (901.97 / Alliance 895.90).
- **Warden** (head, neck, shoulder, feet, waist, finger): Balanced 2300.11 -> 2310.50, feet Drudge Boots -> Defiler's Chain Greaves (20154); Max threat 3400.33 and Max survival -157.75 unchanged; the other flags were not confirmed.
- **Restoration** (the six Five Thunders slots): Horde 145.74 unchanged; Alliance 144.35 -> 144.81, chest Chain -> Tunic of The Five Thunders (227016).

## Open problems

1. Restoration was re-ranked slot group by slot group from the shipped list, not searched from scratch; a full search needs an uncapped run.
1. Hand-check rows for 12462, 15049, 19121 (Restoration entries) and 13091 (Medallion of Grand Marshal Morris, source unknown).
2. Pool gaps with no row: 1981, 249398 (ilvl floor by the parent's call, yet guide items); Totem of Thunder 228176 was dropped by the Enchanting-craft filter: fixed in 71ce762 (craft gates only craft-only items); Elemental now picks it for ranged (901.97).
3. Enhancement Level 60 request 7 DPS under its list, cause unknown; shipped APLs' Blackhand's Breadth id 10455 stale against 13965.
4. Ele request metas (`published` / `verify`) stale until the report re-sim (race_gear.json Dwarf rows are already written).
5. Tank flags inside noise (Max survival gap 25, about 2 sigma; Balanced six above-pick lines; Max threat Belt of the Archmage; Steadfast Hero 22331).
6. Full runs hit the 2 h cap under load; the Warden specs were not re-run on 9999639.
