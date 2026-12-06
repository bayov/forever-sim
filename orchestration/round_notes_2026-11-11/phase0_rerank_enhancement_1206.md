# Phase 0 re-rank: Enhancement shaman on the Dec 7 class tuning (2026-12-06)

Brief `briefs/tuning_followup_1205.md` item 3. `RANK_ONLY=1 tools/rotopt/bis_phase0.sh` over every slot (no `SLOTS`), master 46fa3f1f,
180 s, 20000-iteration confirms, 10000 for enchants. Maelstrom Weapon now gives spell hit and Lightning Bolt damage per stack.
Out of scope: the Imp GW row (waits for the user's call) and leveling.

Ranked on `053303102-055030110051012251-02` (the Level 60 row's Spirit Weapons string; `phase0_specs.json`, `bis_phase0.sh`,
`docs/bis_lists.md` now say so, the old `...202141-03` had no Spirit Weapons). The first run on the old string was stopped after
four slots and thrown away. The ranking took three rounds (1052.7, 1058.2, 1060.9 on the list) and the third moved nothing.

## Slot changes (paired, 20000 iterations)

| Slot | Old | New | Gain |
|---|---|---|---|
| Main hand | Brain Hacker | The Blackrock Slicer | +3.4 (0.5), confirmed |
| Ranged | Burning Totem | Totem of the Maelstrom | +3.4 (0.5), confirmed |
| Trinket | Darkmoon Card: Maelstrom (doubtful) | Heart of Wyrmthalak (owned, 89 g/DPS) | +1.6 (0.5), confirmed |
| Main hand enchant | Crusader | 2H Spellblasting | +4.4 |
| Neck enchant | Strength | Spell Power | +0.40 (paired, 3 seeds, spread 0.00) |
| Feet enchant | Greater Agility | Mystic Rugged Armor Kit | +0.29 (same) |

Every other pick stands. Near ties left alone (not confirmed at 20000): Lady Maye's Pendant for Mark of Fordring (-0.1 and
+0.4, error 0.3), Coif of The Five Thunders for Face (-0.9 at the screen, not confirmed), Ironfeather Leggings for Kilt (-1.5, 0.5).
Blackhand's Breadth stays in the other trinket slot. Hit: no pick carries hit, so gear hit is unchanged (9% melee, 18% spell on the
Level 60 request at its old talents; 8% and 17% with Tidal Focus 2). Race rows stand (Dwarf's hit swap is unchanged).

## Requests (Level 60 at its own talents, seed 1, 20000 iterations, 180 s)

| Build | Before | After |
|---|---|---|
| Level 60 (`...012151-03`) | 1038.03 | 1052.98 |
| Level 60 at `...012251-02` | 1040.47 | 1055.23 |
| Mana Tide | 933.48 | 946.19 |
| Water Shield | 977.34 | 992.07 |

Imp GW's request was not changed (still on the old gear). Level 60, Mana Tide and Water Shield wear the new
`level60_phase0.gear.json` items exactly. List 1060.94 against request 1052.98 (the list scores uses on 90 s).
