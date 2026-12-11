# Phase 1 re-rank: Warlock (2026-12-10)

## Crafted tier rerun (2026-12-11, finished 10:05 Israel time)

Master 0ea564d (after 70b76222, the crafted Tier 1 set IDs, and the DB rebuild 9253c474). `item_pool.json` already had
Wild God's Favor 278487 and Idol of the Wild Court 278460. Warlock has five Phase 1 rows, not seven: affliction,
affliction_shadow_bolt, demonology, destruction, destruction_fire.

The crafted Demonheart pieces (273940 Leggings, 273941 Gloves, 273942 Spaulders, 273943 Boots, item level 60, set 2100
now) are below the item level 65 raid pieces of the same slot in every stat, and the set has no 6P. So a crafted piece
can only stand in for the raid piece of its slot at the same set count, and loses.

**Rank** (`PHASE=1 RANK_ONLY=1 SPEC=<spec>`, all slots): every pick and every enchant the same, list dps the same.

| Spec | Old list dps | New list dps | Best crafted piece in the rank |
|---|---|---|---|
| Affliction | 997.22 | 997.22 | Gloves, rank 13, -6.1 |
| Demonology | 996.40 | 996.40 | Gloves, rank 2, -1.4 |
| Destruction | 967.38 | 967.38 | Gloves, rank 2, -1.5 |
| Shadow Bolt Affliction | 928.03 | 928.03 | Spaulders, rank 2, -2.7 |
| Fire Destruction | 920.25 | 920.25 | Leggings, rank 2, -1.3 |

The rerun only moved source notes (bosses now known for Whisperchain Amulet, Riptide Pendant, Webwoven Sash and
others), so the list files were left as they were.

**Set trap** (wowsimcli on each request, 10000 iterations, 180 ± 20 s, seed 1, slot enchants kept, 2 crafted pieces each):

| Spec | Request | List set, 2 raid pieces made crafted | 4P: raid Skullcap, Robes + crafted Spaulders, Gloves | 5P: + raid Spaulders, crafted Gloves, Leggings | 6 pieces: 4 raid + crafted Leggings, Boots |
|---|---|---|---|---|---|
| Affliction (0P) | **986.1** | n/a | 960.8 | 937.4 | 924.1 |
| Demonology (4P) | **985.1** | 981.8 | 981.8 | 974.8 | 956.3 |
| Destruction (4P) | **957.8** | 953.5 | 953.5 | 953.9 | 940.0 |
| Shadow Bolt Affliction (4P) | **917.0** | 913.7 | 913.7 | 911.8 | 895.1 |
| Fire Destruction (5P) | **910.8** | 907.9 | 907.9 | 908.0 | 906.8 |

Every list wins. Nothing changed: no gear sets, requests, metas, race rows, faction copies or goldens touched.
Worldspine Maul, Vaelorian's Clutches, Wild God's Favor and Band of the Better Half: none picked by any warlock list.
Trap pitfall: swapping an item by ID in a request keeps the old item's `randomSuffix` (Fire's Master's Boots of Magic
put "of Magic" on Demonheart Boots, a false +18). Drop the field when swapping.

## Third pass: Shadow Bolt Affliction and Fire Destruction rows (2026-12-10, finished 21:10 Israel time)

The coordinator gave both builds spec rows of their own (standards 43, +29 and +13.6 in the set trap below):
`affliction_shadow_bolt` and `destruction_fire` in `tools/rotopt/phase0_specs.json`, guide lists copied from their parent
specs in `bis_guides.json`. `bis_phase0.sh`'s `spec_caps` now gives `affliction_*` and `destruction_*` the 16% spell hit
cap (the first Fire run fell through to melee 8%; its picks didn't move on the rerun). No Phase 0 list for either: the
Phase 1 searches started from the parent's Phase 1 list (`FROM`). Both ran on master with 3bdd628 (21 raid epics) and
56665c9 (Phase 1 item effects), as did the King's Covenant re-ranks of the three specs (on a6f84b1).

| Build | On the parent set | Own list | Alliance copy | Verify (20000, 180 ± 20 s) |
|---|---|---|---|---|
| Shadow Bolt Affliction | 875.1 | **928.03** | 925.72 (Songstone of Ironforge for Eye of Orgrimmar) | 917.07 (0.35) |
| Fire Destruction | 884.7 | **920.25** | 909.71 (Warden's Signet for Eye of Orgrimmar, Astralthorn Dagger for Dream's Divide) | 910.65 (0.19) |

- Shadow Bolt Affliction, against the Affliction list: Demonheart 4P (Skullcap, Spaulders, Robes, Gloves), Astral Veil,
  Eye of Orgrimmar, Eye of the Beast and Chained Essence of Eranikus, Therazane's Touch. Spell hit 15.2%. The list's own
  enchant ranking puts Revelation (1248805) on Eventide Blade, so `phase_gear.py` and `race_gear.py` keep it now: the
  hand fix of the earlier passes is gone.
- Fire Destruction, against the Destruction list: Demonheart 5P (Leggings in, Shriekstep kept on feet; was Leggings of
  Overwhelming Power), Black Court Bindings, Master's Boots of Magic. Spell hit 17.2%. The search's set start found the
  5P from the Destruction list in round 1 (Leggings +15.9, then wrist and feet).
- Requests: the meta `gearSet` of both builds (and Fire's duty variants) set to the new sets, then `phase_gear.py`,
  `race_gear.py --write`. Each request sims to its list's final 180 s measure (917.0, 910.8).
- Talent and knob search on both new sets: nothing above +0.3. Baselines 120 / 180 / 300 s: Shadow Bolt 927.1 / 917.5 /
  897.8, Fire 922.2 / 910.8 / 891.3.
- Goldens unchanged and passing. `phase0_check.py --phase 1`: both rows listed, no Warlock problem line.
- Open: the DPS report's spec pages and docs/bis_lists.md don't know the two new rows yet (coordinator).

## Second pass: end-of-phase BiS, all six Tier 1 slots (2026-12-10, finished 19:35 Israel time)

Standards 43, update of 2026-12-10: the Phase 1 lists are end-of-phase BiS, so Demonheart Robes, Gloves and Leggings
are at phase 1 again and the 4P (+14 spell power) and 5P (Life Tap +20% mana) are in reach. The first pass below
stands except where this section says otherwise. Branch `claude/phase1-rerank-warlock-1210`, master c37381a merged.

**Full runs** (`PHASE=1 SPEC=<spec>`, started from the first pass lists, run a few minutes apart):

| Spec | List dps first pass | Second pass | Change |
|---|---|---|---|
| Affliction | 991.56 | 991.56 | none, no set count won (round 1 found nothing) |
| Demonology | 974.31 | 986.47 | round 1 took the 4P: Demonheart Robes (280883) for Robe of the Void, Demonheart Gloves (280888) for Felcloth Gloves (+12.6) |
| Destruction | 946.29 | 957.36 | round 1 took the 4P: Demonheart Robes for Robe of the Void, Demonheart Gloves for Deathmist Wraps (+9.8) |

The search's set start (gear_sets.go) tried every bonus count of Demonheart Raiment in each round. Demonology and
Destruction now carry 16.6% spell hit (the 2P's 1% on top), 0.6 over the cap. Every other slot and every enchant is the
first pass's. Recall was not run again: the pool only gained the three Tier 1 pieces.

**New raid items (master 4e1461f, Wowhead stats of 2026-12-10).** The merge after the full runs revealed 12 items a
warlock can wear, King's Covenant (278495, neck, in both timesaver.gg tables) among them. `PHASE=1 RANK_ONLY=1` (all
slots) for each spec: King's Covenant takes the neck everywhere, Affliction for Orb of the Darkmoon (+5.4), Demonology
and Destruction for Nacreous Shell Necklace (+9.3, +9.4). Nothing else moved. Next best of the new items (Affliction):
Darkened Apotheosis Signet -6.0, Astraea's Promise -6.4, Shackles of Lost Sisters -7.3, Astralthorn Dagger -8.0, Gloves
of Flourishing Grace -9.0. Final lists: **Affliction 997.22, Demonology 996.40, Destruction 967.38.** Alliance copies
(`RACE=RaceHuman RANK_ONLY=1 SLOTS=neck`, then `GEAR_ONLY`): Affliction 993.75, Demonology 993.10, Destruction 966.46.
King's Covenant has no known boss yet ("no source"), flagged. The set trap and knob results below were measured before
it and are not run again: a neck with no set link does not move the set counts.

**Set trap by hand** (every subset of the six raid slots, best at each count, slot enchants kept, 10000 iterations,
180 ± 20 s, seed 1; the non-set item in a slot is the Affliction list's):

| Build (list count) | 0P | 2P | 3P | 4P | 5P | 6P |
|---|---|---|---|---|---|---|
| Affliction (0P) | **980.1** | 971.3 | 960.7 | 958.2 | 944.4 | 921.2 |
| Demonology (4P) | 955.5 | 967.0 | 965.8 | **975.3** | 964.6 | 950.7 |
| Destruction (4P) | 921.7 | 937.2 | 937.9 | **948.1** | 942.4 | 932.4 |
| Shadow Bolt Affliction (0P) | **881.5** list | 891.5 | 889.8 | 895.1 | 892.9 | 875.5 |
| Fire Destruction (4P, 864.7) | 818.6 | 862.5 | 875.8 | 886.6 | **893.7** | 891.8 |

The three spec lists win at their count. Two builds that wear another spec's set do not:

- **Fire Destruction** gains +29.0 on the 5P Skullcap, Spaulders, Gloves, Leggings, Boots (no Robes), and +21.9 on a 4P
  with Leggings and Boots for Robes and Spaulders. Fire values the 5P's Life Tap mana and less hit. Not applied: it
  wears the Destruction set, and its own set would be a new spec row in `phase0_specs.json` (coordinator's call).
- **Shadow Bolt Affliction** gains +13.6 on the 4P Skullcap, Spaulders, Robes, Gloves (+10.0 on Robes and Gloves). Same
  reason, not applied.

**Alliance copies** (`PHASE=1 RACE=RaceHuman RANK_ONLY=1`, all slots, then `GEAR_ONLY`): Demonology 984.88 and
Destruction 956.05, both with the 4P and Warden's Signet of Brilliance for Eye of Orgrimmar. Affliction's copy stands.

**Requests:** `PHASE=1 python3 tools/dps_report/phase_gear.py warlock` moved the Demonology, Destruction and Fire
requests (with duty variants) to the new sets. It also set Shadow Bolt Affliction's Eventide Blade back to 2568, and
`race_gear.py --write` did the same to its Human and Gnome rows: all three put back to Revelation (1248805) by hand.
race_gear needs `DASH_TREE=$PWD DASH_BIN=<build_bins.py output>` in a cloud container. Gnome rotations still paired on
the preset's gear (its warning). Verify (wowsimcli, 20000 iterations, seed 1, 180 ± 20 s; plain 180 s after):

| Request | 4P, before King's Covenant | Final | Plain 180 s (before) |
|---|---|---|---|
| warlock__affliction | 980.21 (0.16) | 985.72 (0.16) | 983.65 |
| warlock__affliction_shadow_bolt | 881.46 (0.39) | 890.99 (0.39) | 877.64 |
| warlock__demonology | 975.01 (0.32) | 984.63 (0.32) | 969.80 |
| warlock__destruction | 947.69 (0.34) | 957.30 (0.35) | 941.94 |
| warlock__destruction_fire | 864.59 (0.19) | 874.14 (0.19) | 859.12 |

Final against the first pass verify: Affliction +5.5, Shadow Bolt +9.5, Demonology +19.8, Destruction +22.6, Fire +19.5.
Each final request is within noise of its list's final 180 s measure (986.1, 985.1, 957.8).

**Rotation and talents:** talent search (2000 iterations, 180 s, Demonology `-require suppression`) and knob search
(3000 iterations) on Demonology, Destruction and Fire: nothing above +0.3, no change. Plain baselines 120 / 180 / 300 s:
Affliction 984.8 / 983.6 / 974.1, Shadow Bolt 875.2 / 877.6 / 864.4, Demonology 978.2 / 969.8 / 945.4, Destruction
939.8 / 941.9 / 925.0, Fire 865.3 / 859.1 / 840.9.

**Goldens:** `go test --tags=with_db ./sim/warlock/...` passes unchanged (the tests wear the synthetic sets).
**`phase0_check.py --phase 1`:** no Warlock problem line.

**Flagged:** Demonheart Robes and Gloves (raid drop unconfirmed, `t1Unsourced`, in by the 43 ruling). King's Covenant (boss unknown). The rest as
below.

## First pass

Brief: `briefs/phase1_rerank_1210.md`. Specs `affliction`, `demonology`, `destruction`. Branch
`claude/phase1-rerank-warlock-1210`, finished 2026-12-10 15:40 Israel time.

## Runs

| Spec | Recall check | Full run (`PHASE=1 SPEC=<spec>`) | Shortlist | Four-slot re-rank | Alliance (Human, all slots) |
|---|---|---|---|---|---|
| Affliction | 27 s | 2105 s, 5586 sims | 485 | 71 s | 1031 s |
| Demonology | 27 s | 2266 s, 6547 sims | 515 | 76 s | 1581 s |
| Destruction | 27 s | 2570 s, 8395 sims | 508 | 80 s | 1311 s |

- Affliction ran on the pool before master 263c78908 (Tier 1 chest, gloves and legs held at phase 2). It picked none of
  them, so it stands. Demonology and Destruction were stopped and run again on 263c78908.
- Master 5246b2458 (Artisan's Tier cap, 25 Malleable Essence crafts at phase 1) came in after the full runs. All three
  ranked shoulder, hands, legs and feet again on it (`RANK_ONLY=1 SLOTS=shoulder,hands,legs,feet`, master 11f00f6e4's
  script fix merged). No pick moved. The crafted Demonheart pieces rank: Affliction shoulder 7th (8.1 behind), hands 12th
  (6.0), feet 19th (14.5); Demonology shoulder 4th (12.8), hands 4th (2.1), legs 3rd (14.6), feet 15th (20.4); Destruction
  shoulder 4th (14.7), hands 3rd (2.8), legs 3rd (10.4), feet 14th (20.6). No list holds a crafted tier piece.
- Parallel runs race on `tools/rotopt/item_pool.json` (each run writes it first): two recall checks started together
  failed on a half-written pool (`jq: parse error`). Start runs a minute or two apart.

**Recall** (`PHASE=1 SHORTLIST_CHECK=1`, n = 20): Phase 0 picks 17 of 17 for every spec. Guide items in the pool: 246 of
246 Affliction, 264 of 264 Demonology, 271 of 271 Destruction, all kept. Demonology's one item above a pick: 1 of 1. No
miss, no fix. Items not in the pool: the same leveling items, Alliance or Hunter only items, Armaments of Battle and
Scourge Invasion rewards and later phase items as in `gear_rerank_warlock_1206.md`, plus King's Covenant (278495, below).

**Capped stats of the final sets:** spell hit 8.2% Affliction, 14.6% Demonology, 15.6% Destruction (was 6, 11 and 12%), all
below the 16% cap.

## Guides

timesaver.gg is the only Forever Phase 1 source for warlocks: "Phase 1 BiS (preview)" pages for all three specs, updated
2026-12-09 (data checked 2026-12-07), at https://timesaver.gg/tools/wow-forever/bis/warlock/affliction, `/demonology` and
`/destruction`. Their main lists are pre-raid sets already in the guides. Their "new level 60 epics" tables (Affliction
and Destruction, with ids) went into `tools/rotopt/bis_guides.json`: 13 shared items plus 4 per spec. The Demonology page
has no epics table. wowforeverbislist.com/raidp1/warlock is an empty placeholder (2026-12-09). No Wowhead page was used.

- King's Covenant (278495, neck, both guide tables) was not in the item database at the first pass. Revealed since, and
  every list takes it (second pass).
- Guide picks taken: Shawl of the Seventh Vision, Leggings of Overwhelming Power, Shriekstep Slippers, Band of the Bound
  Wyrm, Eventide Blade, Wand of Forgotten Wails, Astral Veil, Demonheart Skullcap. Demonheart Robes and Gloves (raid) are
  out since 263c78908 (phase 2). Not taken, on the shortlists but losing in the full sims: Dreamless Sky Epaulets,
  Webwoven Sash, Gloomrunner's Ring, Prism of Duality, Seed of Eternity, Despair's End, Moonwake Bands, Mirewoven Mitts,
  Black Court Bindings, Wildweave Pants.

## Gear changes

List DPS is the list's own measure (uses on a 90 s fight). Enchants are unchanged in every slot.

### Affliction: list 960.32 -> 991.56

| Slot | Phase 0 | Phase 1 |
|---|---|---|
| head | Eternal Crown of Shadow Wrath (14332) | Shawl of the Seventh Vision (279484) |
| legs | Eternal Sarong of Shadow Wrath (14334) | Leggings of Overwhelming Power (279495) |
| feet | Eternal Boots of Shadow Wrath (14329) | Shriekstep Slippers (278463) |
| finger | Eye of Orgrimmar (12545) | Warden's Signet of Brilliance (275982), beside Don Mauricio's Band of Domination |
| main hand | Mindfang (20214) | Eventide Blade (278221) |
| ranged | Skul's Ghastly Touch (13396) | Wand of Forgotten Wails (278226) |

### Demonology: list 931.19 -> 974.31

| Slot | Phase 0 | Phase 1 |
|---|---|---|
| head | Spellweaver's Turban (22267) | Demonheart Skullcap (280887) |
| shoulder | Rugged Mantle of the Timbermaw (227808) | Demonheart Spaulders (280882) |
| back | Arcanoweave Cloak (272411) | Astral Veil (278539) |
| legs | Leggings of Torment (22342) | Leggings of Overwhelming Power (279495) |
| feet | Eternal Boots of Shadow Wrath (14329) | Shriekstep Slippers (278463) |
| fingers | Channeler's Ring, Rune Band of Wizardry | Band of the Bound Wyrm (278395), Eye of Orgrimmar (12545) |
| trinkets | Eye of the Beast, Weakness Analyzer | Chained Essence of Eranikus (10455), Weakness Analyzer |
| main hand | Mindfang (20214) | Dream's Divide (279513) |
| ranged | Skul's Ghastly Touch (13396) | Wand of Forgotten Wails (278226) |

### Destruction: list 904.72 -> 946.29

| Slot | Phase 0 | Phase 1 |
|---|---|---|
| head | Spellweaver's Turban (22267) | Demonheart Skullcap (280887) |
| shoulder | Rugged Mantle of the Timbermaw (227808) | Demonheart Spaulders (280882) |
| back | Arcanoweave Cloak (272411) | Astral Veil (278539) |
| legs | Outrider's Silk Leggings (22747) | Leggings of Overwhelming Power (279495) |
| feet | Master's Boots of Magic (10247) | Shriekstep Slippers (278463) |
| fingers | Channeler's Ring, Rune Band of Wizardry | Band of the Bound Wyrm (278395), Warden's Signet of Brilliance (275982) |
| trinkets | Eye of the Beast, Weakness Analyzer | Chained Essence of Eranikus (10455), Weakness Analyzer |
| main hand | Mindfang (20214) | Dream's Divide (279513) |
| ranged | Bonecreeper Stylus (13938) | Wand of Forgotten Wails (278226) |

**Alliance copies** (`PHASE=1 RACE=RaceHuman RANK_ONLY=1`, all slots, then `GEAR_ONLY` to
`level60_phase1_<spec>_alliance.gear.json`): Demonology takes Songstone of Ironforge for Eye of Orgrimmar (973.47).
Affliction (988.08) and Destruction (943.78) are the Horde sets, written anyway so the race rows find their copy.

## Set trap

Demonheart Raiment (set 2100: 2P 1% hit, 3P Banish only, 4P +14 spell power, 5P Life Tap +20% mana). In Phase 1 only
the raid Skullcap, Spaulders and Boots are in reach (chest, gloves and legs held at phase 2 since 263c78908). The
crafted Demonheart legs, gloves, shoulders and boots (273940 to 273943) carry no set ID in db.json, so they don't count
toward the set. Each Demonheart piece swapped into the final set with the slot's enchant kept, then 2, 3, and (as if the
held pieces were open) 4, 5 and 6 pieces by least loss. 10000 iterations at 180 s on the request:

| Spec | List set | Phase 1 best | 2P | 3P | 4P (held) | 5P (held) | 6P (held) |
|---|---|---|---|---|---|---|---|
| Affliction (no pieces) | 980.1 | list | 966.2 | 952.4 | 958.1 | 944.4 | 921.2 |
| Demonology (2P worn) | 965.2 | list | 965.2 | 944.0 | **975.3** | 964.6 | 950.7 |
| Destruction (2P worn) | 934.8 | list | 934.8 | 917.9 | **947.1** | 942.2 | 931.4 |

The lists stand. **If the raid Tier 1 chest and gloves open in Phase 1** (the user may flip `t1Unsourced`), Demonology
and Destruction would take the 4P: Demonheart Robes for Robe of the Void and Demonheart Gloves for Felcloth Gloves or
Deathmist Wraps, +10.1 and +12.4 at 180 s. Re-rank both then. Affliction keeps its list either way. Eskhandar and Scale of
the Gods have no cloth pieces.

## Requests

`PHASE=1 python3 tools/dps_report/phase_gear.py warlock` moved all 13 requests and metas to the Phase 1 sets.
Shadow Bolt Affliction wears the Affliction set with Revelation (1248805) on Eventide Blade: 881.46 against 854.54 with
the set's 2568 and 876.7 on Mindfang with Revelation (20000 iterations, 180 s). Set by hand in the request and in its Human
and Gnome race rows, which `race_gear.py --write` gave 2568 again (880.12 Human, 879.01 Gnome). race_gear warns again
that the Gnome rotations were paired on the preset's gear.

wowsimcli, 20000 iterations, seed 1, 180 ± 20 s (`verify.py`):

| Request | Phase 0 verify | Phase 1 | List plain 180 s |
|---|---|---|---|
| warlock__affliction | 949.04 | 980.21 (0.16) | 980.7 (0.2) |
| warlock__affliction_shadow_bolt | 835.52 | 881.46 (0.39) | none |
| warlock__demonology | 922.06 | 964.84 (0.34) | 964.6 (0.5) |
| warlock__destruction | 897.56 | 934.68 (0.34) | 934.6 (0.5) |
| warlock__destruction_fire | 857.10 | 854.68 (0.19) | none |

Fire Destruction wears the Destruction set, picked for Shadow Bolt Destruction, and is 2.4 below its Phase 0 verify. Its
gear is not searched on its own: a Fire list would be a new spec row. `tools/audit/gear/phase0_check.py --phase 1`: no
Warlock line.

## Rotation and talents

Talent search (2000 iterations, 180 s, Demonology with `-require suppression`) and knob search (3000 iterations) on each
build's Phase 1 set: nothing moved for any of the five builds. The one knob step, Shadow Bolt Affliction without
Immolate, gave +1.5 / +0.2 / 0.0 at 120 / 180 / 300 s (20000 iterations), not a win at all three. Baselines on Phase 1
gear at 120 / 180 / 300 s: Affliction 986.7 / 981.0 / 975.2, Shadow Bolt 882.2 / 876.7 / 861.4 (Mindfang), Demonology
979.5 / 964.3 / 937.9, Destruction 943.1 / 935.5 / 915.9, Fire 867.4 / 855.5 / 835.1.

## Goldens

`go test --tags=with_db ./sim/warlock/...`: all five moved, on the `level60_phase1_synthetic` sets the tests wear
(the Phase 1 item DB). Affliction 846.70 -> 973.65, Shadow Bolt 767.98 -> 914.30, Demonology 815.04 -> 987.16,
Destruction 805.46 -> 967.13, Fire 757.04 -> 905.11. Refreshed.

## Flagged picks

- Robe of the Void (all three chests): its use is unmodelled, as in Phase 0.
- Knowledge of the Timbermaw (all three waists) and Rugged Mantle of the Timbermaw (Affliction shoulders): Classic stats.
  The Mantle is also doubtful (Loom blueprint unseen).
- Fel Cape (Affliction back): doubtful, its Tailoring pattern has no known source and it needs Malleable Essence of
  Nature. It is not an Artisan's Tier item (no category 708).
- Tome of Shadow Force and Therazane's Touch (off hands): AV reputation, open to both factions.
- Don Mauricio's Band of Domination (Affliction ring): "skipped" for the user's character only (42), so the report takes it.
- The crafted Demonheart pieces have no set ID in db.json. If they count toward Demonheart Raiment in game, raid helm,
  shoulders and boots plus crafted legs and gloves would be a 5P in Phase 1. Worth checking in the client's ItemSet data.

## Open

- Re-rank Demonology and Destruction for the 4P if the Tier 1 chest and gloves become Phase 1.
- The Gnome race rotations were tuned on the preset's gear (race_gear's warning).
- The meta `published` and `verify` fields are unchanged. The coordinator re-sims.
