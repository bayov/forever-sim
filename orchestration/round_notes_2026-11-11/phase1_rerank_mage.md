# Phase 1 re-rank: Mage (2026-12-10)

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
