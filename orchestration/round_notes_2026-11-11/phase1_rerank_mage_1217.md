# Phase 1 re-rank after the Dec 14 raid item hotfix: Mage (2026-12-17)

Brief: `briefs/phase1_rerank_1217.md`. Branch `claude/gear-1217-mage` from master 08ae04d, merged with aa74cab.
Full `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` per spec from the current Phase 1 lists, the four runs 60 s apart.

## Pool fix: Manaflare Crown out of the Alliance pools

The Wowhead rescrape of Dec 14 (3715350) gave 17 items a Horde side (`qside` 2), each from its only Wowhead source, a quest.
The Arcane (Gnome), Fire and Frostfire (Human) pools lost Manaflare Crown (280455) to it, and recall reported the pick
"not in the pool". The crown's quest is the Corrupted Helm token's turn-in, The Eyes of the Spire, and the token drops for
both factions. Fix (4b42a10): a `"faction": "both"` content tag now overrides the item's side (`tools/rotopt/faction.go`,
test in `faction_test.go`), and 280455 carries it.

**For the coordinator, not fixed here:** the other 16 items with the same Horde side.
- Tier 1 helms from The Eyes of the Spire: Demonheart Skullcap, Wildstalker's Helm, Helm of Glory, Greathelm of Glory,
  Spiritcaller Helmet, Crown and Headdress, Grovekeeper Cover, Headdress, Antlers and Cowl.
- Tier 1 shoulders from The Weight of the World: Demonheart Spaulders, Shoulders of Glory, Pauldrons of Glory.
- Shen'dralar Relic and Loop of Sacrifice.

Every Alliance build of those classes is missing them. Each needs the same tag, or a fix in `tools/database/forever_wowhead.go`.

## Guides and recall

Guides: timesaver.gg's Fire page (updated 2026-12-12) has a Phase 1 preview, but it names only the Manaflare set. No other
Forever Phase 1 mage guide exists, so `bis_guides.json` is kept.

Recall (`SHORTLIST_CHECK=1`), with the crown back: every pick and every guide item is in the shortlist. Arcane 130/130,
Fire 135/135, Frost 141/141, Frostfire 113/113 (the picks 17/17 after the fix).

## Lists

| spec | list dps before / after | request dps (stderr), 180 ± 20 s, 20000 it | Manaflare pieces |
|---|---|---|---|
| Arcane | 897.42 / 924.31 | 910.06 (0.28) | 4: crown, mantle, gloves, boots |
| Fire | 993.68 / 1022.38 | 1011.13 (0.39) | 5: + pants |
| Frost | 795.98 / 835.34 | 827.47 (0.29) | 5: mantle, robes, gloves, pants, boots |
| Frostfire | 949.66 / 990.28 | 979.38 (0.46) | 5: crown, mantle, robes, gloves, boots |

Each request wears its gear set item for item. The list is measured on a fixed 180 s fight, and the request is not.
The gap between them (-14.3, -11.3, -7.9, -10.9) is the same offset as last round's (-15.0, -8.7, -8.7, -12.0).

### Slot changes

| spec | slot | old | new |
|---|---|---|---|
| Arcane | finger | Band of the Bound Wyrm | Signet of Darkhallow (Channeler's Ring kept) |
| Arcane | legs | Wildweave Pants | same, enchant changed |
| Fire | back | Astral Veil | Decayer's Drape |
| Fire | finger | Channeler's Ring | Signet of Darkhallow (Bound Wyrm kept) |
| Frost | head | Spellweaver's Turban | Crown of the Hollow Queen |
| Frost | back | Astral Veil | Decayer's Drape |
| Frost | finger | Rune Band of Wizardry | Signet of Darkhallow (Bound Wyrm kept) |
| Frost | main/off hand | Dream's Divide + Therazane's Touch | Parallax (staff) |
| Frostfire | back | Astral Veil | Decayer's Drape |
| Frostfire | legs | Wildweave Pants | Dreadspun Legwraps |
| Frostfire | finger | Band of the Bound Wyrm | Signet of Darkhallow (Warden's Signet kept) |
| Frostfire | main hand | Elemental Mage Staff | Soulrip Staff |

Close calls: Parallax leads Soulrip Staff by 0.15 (Frost), and Signet of Darkhallow ties Channeler's Ring (Fire, loss 0).

### Set trap

The search's set step (each round, each bonus point) kept the set at the same piece counts as the last round. From the
ranks, one more Manaflare piece loses, measured with the bonus counted:
- Arcane's pants (5th piece) -7.3, its robes -10.6.
- Frost's crown (6th piece) -5.6.
- Frostfire's pants -13.8.
- Fire's robes -9.0.

Spirit of Eskhandar (2P, 4P) and Scale of the Gods (2P) measure +0.0: Eskhandar's Pelt loses 10.4 to 12.8, and no spec
takes a piece. Set values: 4P +8.3 to +10.5, Frost's 5P +23.1.

## Gear sets, requests, race rows

`GEAR_ONLY=1 PHASE=1` wrote the four sets. `PHASE=1 phase_gear.py mage`: 4 builds. `race_gear.py ... --write`: no
hit-trade step for any race, and no faction copy (no pick is faction-bound once the crown is "both"). Spell hit on the
sets is 16.7 to 17.8%.

Rotation and talents (step 6) were not rerun: the stat mix moved little (hit 16.6 to 17.8% before, 16.7 to 17.8% after).

## Content tags

Each run stopped at the unlisted check after writing its list. Ten items were tagged Phase 1 in `phase0_content.json`:
- Doubtful, no known source: 278556, 278913, 278946, 278964, 278976.
- Barrow Deeps, boss not known: 278971, 278975, 279499.
- Hyjal Summit, The Wild King: 280205.
- Hyjal Summit, Valdrus Blackthorne (boss read from Wowhead's zone): 280208.

Signet of Darkhallow and Parallax were already tagged on master. The lists were written before the tags, so those two
picks have empty notes in the bis files.

## Goldens and hashes

`go test --tags=with_db ./sim/mage/...` passes unchanged: no golden moved. `sim/testdata/report_hashes.txt`: the four
mage lines moved (new gear), no other line (9bd2918).

## Flagged picks

- Signet of Darkhallow (every spec), Parallax (Frost): Barrow Deeps, boss not known yet, client stats (build 71427).
- Manaflare Crown: the faction override above.
- Warden's Signet of Brilliance (Frostfire): The Watchers reputation, as before.
- Inverted Stopwatch (not a pick): its on-use is unknown, a 300 s cooldown only.
- Winter's Chill scaling with Frostbolt's cast time is already on master (50cf933). No mage sim change this round.
- Earlier flags hold.
