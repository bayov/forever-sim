# Phase 1 re-rank: Mage (2026-12-10)

## Crafted tier rerun (2026-12-11)

Brief: `briefs/phase1_craftedset_rerun_1211.md`. On master 0ea564d (the crafted Tier 1 set ids from 70b76222 and the
DB rebuild 9253c474), `item_pool.json` already had 278487 and 278460. `PHASE=1 RANK_ONLY=1 SPEC=<spec>
tools/rotopt/bis_phase0.sh`, the four runs 90 s apart, 08:48 to 09:42 Israel time.

| spec | list dps old / new | pick changes |
|---|---|---|
| Arcane | 897.42 / 897.42 | none |
| Fire | 993.68 / 993.68 | none |
| Frost | 795.98 / 795.98 | none |
| Frostfire | 949.66 / 949.66 | none |

Every slot's pick and every enchant pick held. Only the runners-up moved, mostly the crafted pieces taking second place
behind their raid twins. Nothing else written: gear sets, requests, metas, race rows and goldens unchanged.

Why nothing moves: the four crafted Manaflare pieces (273904 to 273907, item level 60) are mantle, gloves, pants and
boots. Each has the same set id 2098 as its item level 65 raid twin (280451 to 280454) and no stat above it. All six raid
pieces were in the Phase 1 pool already, so a crafted piece never adds a set piece the raid twin couldn't.

Set trap (from the rank's own swaps, 180 s): a crafted piece in place of its worn raid twin loses -1.5 to -2.9 (mantle,
gloves, boots, every spec) and -0.9 to -1.2 (pants, Fire and Frost). The crafted pants would be Arcane's 5th piece
(-6.7, rank 5) and Frostfire's 6th (-10.4, rank 6), both below the raid pants (-5.6, -10.0). Two crafted pieces with raid
pieces at a bonus point keep the same count as the raid set the search already took, on lower stats, so none wins.

Flags: no mage list picks Worldspine Maul, Vaelorian's Clutches, Wild God's Favor or Band of the Better Half. Earlier
flags hold.

## Third pass (2026-12-10): rescraped raid epics and Phase 1 item effects

Master gained 3bdd6288 (21 raid epics, King's Covenant, Astralthorn Dagger and Darkened Apotheosis Signet among those a
mage can use) and 56665c9b (Phase 1 item effects, spell damage vs creature type on The Tangleclaw, Vest of Unshackled
Beasts, Footwraps of the Fallen Watch, Bandalar's Grasp, Old Gloomlurker Eye, Band of the Bound Wyrm). Ranked again with
`PHASE=1 RANK_ONLY=1 SLOTS=neck,finger,chest,hands,feet,mainhand,offhand,trinket SPEC=<spec> tools/rotopt/bis_phase0.sh`,
the four runs 75 s apart. The set slots were in, so the Manaflare set trap holds: every set piece kept its place.

| spec | list before / after | pick changes |
|---|---|---|
| Arcane | 891.89 / 897.42 | neck: King's Covenant for Nacreous Shell Necklace |
| Fire | 982.59 / 993.68 | neck: King's Covenant for Nacreous Shell Necklace |
| Frost | 786.51 / 795.98 | neck: King's Covenant for Nacreous Shell Necklace, main hand: Dream's Divide for Eventide Blade (they were 0.5 apart) |
| Frostfire | 943.23 / 949.66 | neck: King's Covenant for Onyxia Tooth Pendant |

Astralthorn Dagger is second in every main hand list (-1.6 to -7.4). Darkened Apotheosis Signet, Wild God's Favor,
Worldspine Maul and Vaelorian's Clutches take no mage pick, nor does any vs-type item at its main rank.
Gear sets (`GEAR_ONLY`), requests (`PHASE=1 phase_gear.py mage`, 4 builds moved) and race rows follow. No faction copy:
King's Covenant has no faction.
`race_gear.py ... --write`: no hit-trade step for any race. Goldens (`go test --tags=with_db ./sim/mage/...`) pass
unchanged. `phase0_check.py --phase 1`: no mage finding.

**Flagged:** King's Covenant (boss not known yet, "no source"). Earlier flags hold.

## Second pass (2026-12-10): Tier 1 chest, gloves and legs at phase 1

User ruling (standards 43, last update): the Phase 1 report is end-of-phase BiS, so all six Manaflare pieces are in the
pool and the 4P (+14 spell power) and 5P (Arcane Power -60 s, a 4th Combustion charge, Fingers of Frost +5%) count.
Lists from `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` on c37381a, the four runs started 90 s apart. The first pass
below stays as the record of the 3-piece pool.

| spec | list P0 / P1 first pass / P1 now | request P0 / P1 now (stderr) | Manaflare pieces | spell hit |
|---|---|---|---|---|
| Fire | 939.00 / 967.36 / 982.59 | 924.83 / 973.90 (0.38) | 5 (crown, mantle, gloves, pants, boots) | 16.3% |
| Arcane | 865.77 / 882.92 / 891.89 | 850.66 / 876.90 (0.27) | 4 (crown, mantle, gloves, boots) | 16.3% |
| Frost | 738.82 / 766.30 / 786.51 | 730.46 / 777.78 (0.27) | 5 (mantle, robes, gloves, pants, boots) | 16.4% |
| Frostfire | 874.82 / 896.90 / 943.23 | 864.80 / 931.27 (0.45) | 5 (crown, mantle, robes, gloves, boots) | 16.4% |

Request dps is `verify.py` at 180 ± 20 s, 20000 iterations, seed 1. Each sims to its list's final 180 s measure within
noise (Arcane 877.2, Fire 973.3 with the new knob, Frost 777.8, Frostfire 932.3).

### Set trap

The search's set step (`gear_sets.go`, every round, each bonus point from the best pieces) took the set in round 1 in
every spec: Frost 5 pieces (+20.4), Fire 4 (+5.8, the crown joined in round 2 for the 5th), Frostfire 5 (+34.1),
Arcane 4 (gloves on their own, then the crown, +3.9). Arcane's 5P measures +0.0 on its set: Arcane Power waits for the
on-use trinket (`powerWithTrinket`), so the shorter cooldown buys no second use in 180 s, and the robes or pants cost
more than they bring. Set bonus values on the final sets (effects file): 4P +8.1 to +10.3, 5P Fire +7.7, Frost +19.5,
Frostfire +25.5.

### Slot changes since the first pass

| spec | slot | first pass | now |
|---|---|---|---|
| Fire | head | Sorcerer's Crown | Manaflare Crown |
| Fire | shoulder | Rugged Mantle of the Timbermaw | Manaflare Mantle |
| Fire | hands | Sorcerer's Gauntlets | Manaflare Gloves |
| Fire | legs | Sorcerer's Leggings | Manaflare Pants |
| Fire | feet | Sorcerer's Sandals | Manaflare Boots |
| Fire | trinket | Prism of Duality | Weakness Analyzer (Chained Essence kept) |
| Arcane | head | Sorcerer's Crown | Manaflare Crown |
| Arcane | hands | Sorcerer's Gauntlets | Manaflare Gloves |
| Frost | chest | Robe of the Archmage | Manaflare Robes |
| Frost | hands | Sorcerer's Gauntlets | Manaflare Gloves |
| Frost | legs | Wildweave Pants | Manaflare Pants |
| Frostfire | head | Sorcerer's Crown | Manaflare Crown |
| Frostfire | neck | Nacreous Shell Necklace | Onyxia Tooth Pendant |
| Frostfire | shoulder | Rugged Mantle of the Timbermaw | Manaflare Mantle |
| Frostfire | chest | Robe of the Archmage | Manaflare Robes |
| Frostfire | hands | Sorcerer's Gauntlets | Manaflare Gloves |
| Frostfire | legs | Sorcerer's Leggings | Wildweave Pants |
| Frostfire | feet | Sorcerer's Sandals | Manaflare Boots |
| Frostfire | finger | Channeler's Ring | Warden's Signet of Brilliance (Bound Wyrm kept) |
| Frostfire | trinket | Eye of the Beast | Chained Essence of Eranikus (Weakness Analyzer kept) |

Gear sets written by the runs. `PHASE=1 phase_gear.py mage` (4 builds, all already on the Phase 1 sets) and
`race_gear.py ... --write`: no faction picks, no hit-trade step for any race. `phase0_check.py --phase 1`: no mage
finding.

### Recall

Not rerun: the pool only gained the three Tier 1 rows since the first pass's check (16/16 picks, every guide item in
pool). Every new pick is in its run's shortlist. Guides: none new (no WoW Forever Phase 1 mage list yet).

### Rotation

Knob search (rotopt on each new request at 120, 180 and 300 s), candidates checked at all three, 20000 iterations:

| spec | change | 120 / 180 / 300 s | kept |
|---|---|---|---|
| Fire | Evocation while more than 60 s are left (90) | +0.0 / +5.6 / +0.3 | yes |
| Arcane | Arcane Blast buff at 3 stacks (4) | +0.9 / -4.9 / +2.1 | no |
| Frostfire | Fire Blast above 80% mana (40) | +0.7 / -11.3 / +8.3 | no |
| Frost | none | | |

`mage_presets.sh`, `ui/mage/apls/level60_fire.apl.json`, the Fire request and its High Order row follow. High Order
gains on the new sets: Arcane +4.91 (was +4.82), Fire +0.04.

### Goldens

`go test --tags=with_db ./sim/mage/...`: every Frostfire-rotation test moved (TestP1Mage, 31 rows, for example
Phase1-Average-Default 891.63 to 868.25, the AllItems set rows by -7 to -33). The cause is the first pass's Frostfire
Evocation knob (799c95e), which landed after that pass regenerated the goldens. No sim code changed. Regenerated.

### Flagged picks (new)

- Manaflare Robes, Gloves and Pants: `t1Unsourced`, no confirmed Phase 1 source (token for the slot not known yet).
- Warden's Signet of Brilliance (Frostfire): `unsourced`, The Watchers reputation from Barrow Deeps.
- The 3P (Counterspell) is not modelled, worth 0 in a boss fight.
- Earlier flags below still hold for the picks that stayed.

## First pass (3-piece pool, superseded above)

Brief: `briefs/phase1_rerank_1210.md`. Specs: mage_arcane, mage_fire, mage_frost, mage_frostfire. Branch
`claude/phase1-rerank-mage-1210`. Lists from `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` on f24b04e (master
11f00f6e4 merged: Tier 1 chest, gloves and legs held at phase 2, Artisan's Tier cap 2, the jq fix). Two earlier rounds
of runs were stopped for those master changes (below).

## Per build

List DPS is the list's own score (180 s, uses on 90 s). Request DPS is `verify.py` at 180 ± 20 s, 20000 iterations,
seed 1, the preset race, with the Phase 1 knobs (step 6). Phase 0 request DPS is the 2026-12-06 verify.

| spec | list P0 / P1 | request P0 / P1 (stderr) | spell hit P1 | Manaflare pieces |
|---|---|---|---|---|
| Fire | 939.00 / 967.36 | 924.83 / 955.61 (0.36) | 16.5% | 0 |
| Arcane | 865.77 / 882.92 | 850.66 / 869.03 (0.27) | 16.3% | 2 (mantle, boots) |
| Frost | 738.82 / 766.30 | 730.46 / 755.97 (0.26) | 16.3% | 2 (mantle, boots) |
| Frostfire | 874.82 / 896.90 | 864.80 / 887.09 (0.47) | 14.3% | 0 |

Each request sims to its list's final 180 s measure within noise (Fire 956.4, Arcane 869.2, Frost 756.0, Frostfire
882.6 before the knob change, which moved Frostfire to 887.1).

### Slot changes (Phase 0 to Phase 1)

| spec | slot | Phase 0 | Phase 1 |
|---|---|---|---|
| Fire | back | Arcanoweave Cloak | Astral Veil (Hyjal) |
| Fire | wrist | Dryad's Wrist Bindings | Black Court Bindings (Onyxia) |
| Fire | finger | Rune Band of Wizardry | Band of the Bound Wyrm (raid, boss unknown) |
| Fire | trinket | Eye of the Beast | Prism of Duality (Hyjal) |
| Fire | main and off hand | Elemental Mage Staff | Dream's Divide (raid, boss unknown) + Tome of Fiery Arcana |
| Arcane | shoulder | Rugged Mantle of the Timbermaw | Manaflare Mantle (T1) |
| Arcane | back | Arcanoweave Cloak | Astral Veil |
| Arcane | chest | Sorcerer's Robes | Robe of the Archmage (Tailoring) |
| Arcane | wrist | Sorcerer's Bindings | Dryad's Wrist Bindings |
| Arcane | legs | Sorcerer's Leggings (Arcanum of Focus) | Wildweave Pants (raid, boss unknown; enchant 1509) |
| Arcane | feet | Sorcerer's Sandals | Manaflare Boots (T1) |
| Arcane | finger | Songstone of Ironforge | Band of the Bound Wyrm |
| Arcane | trinket | Eye of the Beast | Weakness Analyzer |
| Arcane | main and off hand | Ironbark Staff | Dream's Divide + Ancient Cornerstone Grimoire (Onyxia) |
| Arcane | ranged | Oblivion's Touch | Wand of Forgotten Wails (Hyjal) |
| Frost | shoulder | Rugged Mantle of the Timbermaw | Manaflare Mantle (T1) |
| Frost | back | Arcanoweave Cloak | Astral Veil |
| Frost | legs | Sorcerer's Leggings | Wildweave Pants |
| Frost | feet | Master's Boots of Magic | Manaflare Boots (T1) |
| Frost | finger | Channeler's Ring | Band of the Bound Wyrm |
| Frost | main hand | Sageclaw | Eventide Blade (Hyjal), Therazane's Touch kept |
| Frostfire | back | Arcanoweave Cloak | Astral Veil |
| Frostfire | wrist | Dryad's Wrist Bindings | Black Court Bindings |
| Frostfire | finger | Don Julio's Band | Band of the Bound Wyrm |

No Phase 1 pick has a faction, so no spec has a faction copy now. `race_gear.py --write` removed the old Horde rows
(`mage__arcane.{Orc,Undead,Troll}`, `mage__frost.{Orc,Undead,Troll}`), since the Arathi Basin weapons are gone. No
race has a hit-trade step. Every build but Frostfire is at the 16% spell hit cap (the Bound Wyrm, Prism of Duality and
Dream's Divide carry hit).

## Recall (step 2)

`PHASE=1 SHORTLIST_CHECK=1` on the first base (before the T1 and Artisan changes, which only remove or add pool rows):

| spec | picks | required (picks + guides) | shortlist |
|---|---|---|---|
| Fire | 16/16 (n >= 7) | 134/134 | 468 |
| Arcane | 16/16 (n >= 3) | 129/129 | 443 |
| Frost | 17/17 (n >= 5) | 140/140 | 473 |
| Frostfire | 16/16 (n >= 7) | 112/112 | 461 |

The guide items not in the pool are the ones the 12-06 round recorded (later phase: Sorcerer's Robes 22069, Fire
Ruby, Arcane Crystal Pendant, Sageblade, Chains of the Lich, Gloves of Spell Mastery; Horde only; Season of Discovery
ids; Enchanting BoP crafts; under the item level floor). No miss is a scorer or pool bug.

## Guides (step 1)

No WoW Forever Phase 1 mage list exists yet (checked 2026-12-10, `guides/mage.json` `none.mage_phase1`):
timesaver.gg has a "Phase 1 BiS (preview)" naming the Manaflare Regalia and "keep until raid drops" items (already in
`specs`), method.gg and rankedboost are pre-raid only. Wowhead skipped. `bis_guides.json` unchanged.

## Set trap (step 4)

With T1 chest, gloves and legs at phase 2, the Manaflare Regalia (2098) reaches 3 pieces in Phase 1 (crown, mantle,
boots): the 2P (+1% hit) and the 3P (Counterspell cooldown, not modelled). The crafted Manaflare pieces (273904 to
273907, item level 60, Artisan's Tier) have no set ID in our data, so they don't count.

Hand swaps on the request, slot enchant kept, 10000 iterations at 180 s, against the request:

| spec | 1 piece | 2 pieces | 3 pieces |
|---|---|---|---|
| Fire | -4.9 (mantle) to -15.4 | -14.8 to -20.8 | -26.6 |
| Frostfire | -4.9 (mantle) to -19.7 | -12.7 to -17.5 | -21.6 |
| Arcane (wears 2) | | | -3.2 (adds the crown) |
| Frost (wears 2) | | | -5.5 |

No count wins. Spirit of Eskhandar (2P, 4P) and the Shard of the Gods set are worth 0 to a mage in the sim (melee and
Dragonkin bonuses); Eskhandar's Pelt ranks 8 to 11 under each back pick.

### If the user opens T1 chest, gloves and legs again

The first runs (stopped, on master before 263c78908, without the Artisan cap) took the set in round 1 for every spec:
Fire 5 pieces (+17.9), Arcane 4 (+3.9), Frost 5 (+24.3, and its finished list was 786.12 with crown, mantle, robes,
gloves, boots), Frostfire 5 (+33.6). So head, shoulder, chest, hands and feet (and Fire's legs) would move to Manaflare,
and the lists would re-rank.

## Rotation (step 6)

Phase 1 moved the spell hit to the cap (12 to 14% before) and Frost's mana pool up. A knob search at 120, 180 and 300 s
(rotopt on each request) kept every knob at 120 s, and found only Evocation thresholds at 180 or 300 s. Checked at all
three, 20000 iterations:

| spec | change | 120 / 180 / 300 s |
|---|---|---|
| Arcane | Evocation below 10% mana after 60 s (had none) | +0.0 / +0.0 / +21.1 |
| Fire | Evocation below 30% mana (20%) | +0.0 / +0.1 / +2.0 |
| Frostfire | Evocation below 30% mana (10%) | +0.0 / +4.8 / +1.0 |
| Frost | none | |

Rejected: Arcane after 30 s (-1.3 at 180 s), Frostfire 40% (+8.4 at 180 s, -3.9 at 300 s). `mage_presets.sh`,
`ui/mage/apls`, the requests' rotation and the High Order rows (Arcane +4.82 and Fire +0.04 over the preset rotation
at High Order) follow. Talents not searched again: the stat change is hit to the cap, which the hit-trade rows already
cover (no step).

## Goldens

`go test --tags=with_db ./sim/mage/...`: only `TestP1Mage-Phase1-AllItems-ManaflareRegalia` moved, 654.80 to 874.43
(the pieces got their stats). Regenerated.

## Flagged picks

- Band of the Bound Wyrm, Dream's Divide, Wildweave Pants: raid loot, boss not known yet (item ID only).
- Manaflare Mantle and Boots: `unsourced` in the list (tokens from Hyjal trash bosses, per the pool note).
- Ancient Cornerstone Grimoire: Onyxia's Classic drop, on the stats our data has for it (not on the Dec 10 reveal list).
- Sorcerer's Crown and Rugged Mantle of the Timbermaw (Fire, Frostfire): doubtful, as in Phase 0.
- Robe of the Archmage (Arcane): phase 1 craft, its mana use measured (+3.5 on Arcane).
- The crafted Manaflare pieces (273904 to 273907): no set ID in our data. If they count toward set 2098 in game, the
  4P and 5P come back within reach (2 crafted + crown, mantle, boots) and the set trap needs a rerun.
- `phase0_check.py --phase 1`: no mage finding.
