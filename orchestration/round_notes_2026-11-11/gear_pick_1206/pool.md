# The item pool (2026-12-06)

`tools/rotopt/item_pool.json` comes from `go run --tags=with_db ./tools/rotopt -item-pool-write
tools/rotopt/item_pool.json` (`tools/rotopt/item_pool.go`). It holds 4708 items and 956 excluded
ones. The rules are in docs/bis_lists.md, The item pool.

## Counts

| phase | items | what |
|---|---|---|
| 0 | 3308 | Forever now |
| 1 | 185 | Barrow Deeps, Hyjal Summit, Onyxia's Lair (2026-12-09) |
| 2 | 186 | Molten Core (no date) |
| 3 | 1029 | later content (no date) |

An item with several kinds of source counts once for each kind.

| kind | phase 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| dungeon | 773 | | | |
| quest | 461 | 1 | 12 | 285 |
| crafted | 447 | 73 | 30 | 44 |
| world drop | 459 | | 1 | 41 |
| pvp reputation | 155 | | | |
| vendor | 128 | | | |
| reputation | 70 | | | 25 |
| auction house | 45 | | | |
| pvp | 1 | | | |
| raid | | 16 | 139 | 512 |
| world boss | | | | 53 |
| no source | 948 | 95 | 5 | 106 |

The excluded items:

- 923 are PvP rank gear.
- 6 are Dark Rune crafts.
- 9 are Armaments of Battle rewards.
- 3 are Scourge Invasion drops.
- 3 are missing from Forever's client data.
- The other 12 are the hand check's out items: Revanchion, Balzaphon, Blackwood, Theldren, and one deprecated item.

## How phases are tagged

The rules are checked in order:

1. The hand check (`phase0_content.json`) decides first: out means excluded, a hand phase is used as given, and include means phase 0. Its Hyjal tier sets, Malleable Essence crafts and Quel'Serrar are phase 1. Its Molten Core quests are phase 2.
2. Legendaries are phase 2 or 3.
3. The Onyxia head rewards are phase 1.
4. Molten Core material crafts are phase 2, and other raid-material crafts are phase 3.
5. An item whose every source is a raid or world boss takes that raid's phase: Onyxia 1, Molten Core 2, the others 3.
6. A Forever item with no source at ilvl 66 or higher is phase 1.
7. An item after Classic phase 2 is phase 3.
8. Everything else is phase 0.

The overlay lost its gold, goldPerDps and owned fields. Its 61 infeasible items became open (33) or doubtful (28). The out items moved to phase 1 (166), phase 2 (17) or phase 3 (59), and 24 stayed out.

## Tagging doubts

- Phase 2 has no date, and neither does phase 3. Forever may change or drop phase 3 content. Every such row carries this doubt.
- Phase 1 rows from the ilvl 66+ rule are a guess at raid loot. Our data has no Forever raid. Only 2 rows fall here today.
- 126 phase 0 Forever items have no source on wowhead yet. They are open but marked doubtful.
- 40 Arathi Basin reputation rewards are phase 0 but doubtful, because Arathi Basin in Forever is unconfirmed.
- PvP rank gear stays excluded. Open question: does ruling 2 let it in?
- The Argent Dawn Undead Slaying sets need Necrotic Runes, so they are tagged 3.
- About 41 world drops and 106 unsourced items are tagged 3 only because Classic added them in its phase 3 or later.
- The Dark Rune crafts and Scourge Invasion drops are excluded, assuming Forever has no invasion.

## Old against new (DRY_RUN pool reports)

| spec | old | new |
|---|---|---|
| enhancement | 2292 | 2291 |
| balance | 1672 | 1692 |
| protection warrior (balanced) | 2558 | 2560 |
| fire mage | 1252 | 1262 |

- Lost: three items the hand check had marked doubtful, now excluded because they are not in Forever's client data:
  - 19111 Winteraxe Epaulets
  - 14867 Warleader's Leggings
  - 22764 Ironvine Belt
- Gained: the Arathi Basin reputation rewards that the old include list missed, now doubtful:
  - League of Arathor Highlander's items for Alliance builds
  - Defiler's plate 20204, 20205, 20208, 20211 and 20212
- The old no-picks (48, 39, 37 and 30 Exalted or gold items) are still candidates, and the search can now pick them.
- PHASE=1 adds raid items: enhancement goes to 2337 and fire mage to 1286.
