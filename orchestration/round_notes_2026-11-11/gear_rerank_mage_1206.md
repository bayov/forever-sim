# Gear re-rank: Mage (2026-12-06)

Brief: `briefs/gear_rerank_group_1206.md`. Specs: mage_arcane, mage_fire, mage_frost, mage_frostfire. Phase 0, item
pool, scored shortlist (N = 20, spell hit cap 16%), full search with 2 paired SE swaps, 20000-iteration confirms, set
search and enchants.

## Tool fix on the way (master c474660)

The rework's full run no longer passes `-gear-phase 2` (the item pool replaced it), so `enchantMaxPhase` was 0 and
the enchant ranking offered every enchant in the database. The first mage runs (on 4d78e5e) picked Presence of Sight
(Zul'Gurub), Power of the Scourge (Naxxramas) and the Ahn'Qiraj glove enchants, about +75 DPS on Fire that no one can
get in Phase 0. `tools/rotopt/gear.go`: under `-gear-pool` at phases 0 to 2 the enchants are capped at the
database's raid phase 2 again (as `-gear-phase 2` did); pool phase 3 opens all of them. The parent was told at once.
Every list below is from the re-run on c474660.

## Per spec

Command: `SPEC=<spec> tools/rotopt/bis_phase0.sh` on c474660. Recall: `SHORTLIST_CHECK=1 SPEC=<spec>` on 4d78e5e, no
`REQUIRE` (no open gear finding names a mage item).

| spec | recall picks (by score at N >=) | above a pick | shortlist (options, build s) | full run | spell hit, current -> final |
|---|---|---|---|---|---|
| Fire | 16/16 (6, Dragon Finger of Fiery Wrath) | 0/0 | 438 (20 s) | 18m32 | 11.0% -> 13.0% (below 16%) |
| Arcane | 16/16 (2) | 0/0 | 415 (16 s) | 10m45 | 12.5% -> 12.0% (below 16%) |
| Frost | 16/16 (11, Sorcerer's Mantle) | 0/0 | 453 (11 s) | 10m26 | 11.0% -> 14.0% (below 16%) |
| Frostfire | 16/16 (5, Ritssyn's Wand) | 0/0 | 432 (18 s) | 15m12 | 11.0% -> 12.0% (below 16%) |

The full run times include the item pool write, the search, the rankings with confirms, the conditional and
cooldown ranks, the enchants and the effects file, with four cores used by these runs only.

### Slot changes

List DPS is the list's own score (180 s, uses on 90 s). Request DPS is `verify.py` at 180 ± 20 s, 20000 iterations,
seed 1, the preset race. Before is the 2026-11-25 list and the 2026-12-03 verify.

| spec | slot | old | new |
|---|---|---|---|
| Fire | neck | Orb of the Darkmoon | Nacreous Shell Necklace |
| Fire | shoulder | Sorcerer's Mantle | Rugged Mantle of the Timbermaw (Tailoring) |
| Fire | wrist | Sorcerer's Bindings | Dryad's Wrist Bindings |
| Fire | finger | Watcher's Signet of Brilliance | Rune Band of Wizardry |
| Fire | ranged | Dragon Finger | Ritssyn's Wand of Bad Mojo |
| Fire | staff enchant | Spellblasting | Revelation (a tie on the last re-rank too) |
| Arcane | main hand | Staff of Sorrow (Revelation) | Ironbark Staff (Spellblasting), League of Arathor Exalted, Alliance |
| Arcane | neck | Lady Maye's Pendant | Nacreous Shell Necklace |
| Arcane | head enchant | Arcanum of Focus | Lesser Arcanum of Voracity (+0.38, a tie) |
| Frost | main and off hand | Elemental Mage Staff | Sageclaw (League of Arathor Exalted, Alliance) + Therazane's Touch |
| Frost | head | Sorcerer's Crown | Spellweaver's Turban |
| Frost | feet | Sorcerer's Sandals | Master's Boots of Magic |
| Frost | neck | Orb of the Darkmoon | Nacreous Shell Necklace |
| Frost | shoulder | Sorcerer's Mantle | Rugged Mantle of the Timbermaw |
| Frost | wrist | Sorcerer's Bindings | Dryad's Wrist Bindings |
| Frost | finger | Watcher's Signet of Brilliance | Rune Band of Wizardry |
| Frost | ranged | Dragon Finger | Ritssyn's Wand of Bad Mojo |
| Frost | trinket | Eye of the Beast | Weakness Analyzer |
| Frostfire | neck | Orb of the Darkmoon | Nacreous Shell Necklace |
| Frostfire | shoulder | Sorcerer's Mantle | Rugged Mantle of the Timbermaw |
| Frostfire | wrist | Sorcerer's Bindings | Dryad's Wrist Bindings |
| Frostfire | finger | Watcher's Signet of Brilliance | Warden's Signet of Brilliance |
| Frostfire | trinket | Chained Essence of Eranikus | Weakness Analyzer |

Sorcerer's Regalia (1671): Arcane keeps 6 pieces, Fire and Frostfire drop to 4 (crown, gauntlets, leggings, sandals), and Frost drops to 2 (gauntlets, leggings). The whole-set search found these sets above the 6-piece ones.

| spec | list DPS before / after | request DPS before / after (stderr) |
|---|---|---|
| Fire | 929.76 / 939.00 | 917.0 / 924.83 (0.38) |
| Arcane | 845.86 / 865.77 | 831.0 / 850.66 (0.29) |
| Frost | 737.52 / 738.82 | 724.2 / 730.46 (0.27) |
| Frostfire | 872.58 / 878.53 | 861.2 / 866.08 (0.51) |

The request sits 8 to 15 under its list, as before (the list counts uses on 90 s).

### Requests and faction copies

- Requests: `bin/mksettings` with each meta's arguments (`-duration 180 -sunder ramp`), which differs from the old
  request only in the equipment. Only the equipment was written, so the key order stays. Meta `verify` and `notes`
  updated, `published` left for the parent's re-sim. All four have Engineering and Tailoring, so the Rugged Mantle
  of the Timbermaw is wearable.
- Arcane Horde copy: `RACE=RaceTroll RANK_ONLY=1 SLOTS=finger,mainhand,offhand` takes Ironbark Staff 20220 (Defilers
  Exalted, the Horde twin) and Eye of Orgrimmar for Songstone of Ironforge, list 856.32 at Troll (877.29 before 3fd14b2, which counted Therazane's Touch next to the staff; same picks, same gear set).
  `level60_phase0_mage_arcane_horde.gear.json` rewritten.
- Frost Horde copy (new): `RACE=RaceTroll RANK_ONLY=1 SLOTS=mainhand,offhand` takes Mindfang 20214 (Defilers Exalted)
  + Therazane's Touch for Sageclaw, list 733.2 at Troll. `level60_phase0_mage_frost_horde.gear.json`, and race rows
  `req/races/mage__frost.{Orc,Undead,Troll}.json`.
- `race_gear.py mage__arcane mage__fire mage__frost mage__frostfire --write`: only mage rows change (20 keys).
  Fire and Frostfire have no faction pick, so they have no copy.
- Hand check: Highlander's Cloth Girdle, Ironbark Staff 20069 and Sageclaw were in the pool, open at phase 0 (PvP
  reputation), but not in `phase0_content.json`, so the run exited at the unlisted check. They are added there as
  `doubtful` with "Arathi Basin in Forever unconfirmed", like their siblings. If Arathi Basin isn't in Forever, Arcane
  falls back to Staff of Sorrow and Frost to its next main hand.

## Follow-up: The Watchers' signets out (user, 2026-12-06, master 7b1165f5)

Frostfire's Warden's Signet of Brilliance (275982) became an excluded pick. `RANK_ONLY=1 SLOTS=finger SPEC=mage_frostfire`
on 722b3c4 (55 s) picks Channeler's Ring + Don Julio's Band, list 878.53 to 874.82, spell hit 12% to 13%. The effects
file was measured again (`EFFECTS_ONLY=1`). The request (mksettings, equipment only) verifies at 866.08 to 864.80 (0.50).
`race_gear.py mage__frostfire --write`: hit 13%, no copy (Don Julio's Band is open to both factions). No other mage list
picks a Watchers signet. `phase0_check.py` flags no mage line.

## Guide items

`bis_guides.json`: Fire 152 items, 128 on the shortlist; Arcane 146 / 124; Frost 161 / 134; Frostfire 126 / 105.
The ones that miss, by reason:

- later phase (pool phase 1 or 3): 8 to 10 a spec, expected.
- Horde only (Eye of Orgrimmar, Whiteout Staff, Ironbark Staff 20220, Jewel of the Guard Captain, ...): the Alliance
  run's faction filter. The Horde copies rank them.
- Balzaphon's drop (Stratholme): excluded in the pool.
- Wrong class: Royal Seal of Eldre'Thalas 18473 (Hunter quest) and Infernal Lasso 219345 (Hunter and Druid).
- Season of Discovery ids, which the pool drops unless the hand check includes them (`isSodItem`): Personal Spellbook
  221344 (Mage off hand, quest "A Lesson in Literacy", item level 55, required level 42). It can't beat a level 60
  off hand. Open: does Forever have the quest?
- Profession: Brilliant Wand 249385 and Frozen Heart of the Mountain 249469 are Enchanting BoP crafts, and the mage
  requests are Engineering and Tailoring.
- Under the pool's item level floor (50), not in the pool: Red Mageweave Pants 10009 (43), Red Mageweave Headband
  10033 (48), Magister Cowl 270099 (49), Heart of the Primeval 274615 (40), Darkspear Insurgent's Spellblade 272086
  (33). These are leveling items the guides list, and none would beat a level 60 pick. They're recorded here, not
  fixed. The parent may want to decide whether the floor should give way to guide items.
- Not in the pool, other: Dryad's Wrist Bindings 19597 (a second id of the item; the pool's 19595 is the pick) and
  Outrider's Silk Leggings 237820 (item level 78, not in Forever's Phase 0).

No guide item was missing for a pool bug.

## Open

- Arathi Basin availability decides two main hands (Arcane, Frost) and Fire's and Frostfire's ranked Highlander's
  girdle.
- Weakness Analyzer (Pix Xizzix, 125 Reals) is now a Frost and Frostfire trinket. It is unique with the Adaptive
  Combat Assistant.
