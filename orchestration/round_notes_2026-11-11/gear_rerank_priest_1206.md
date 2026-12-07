# Gear re-rank, Priest (2026-12-06 to 12-07)

Brief: `briefs/gear_rerank_group_1206.md`. Specs: `shadow`, `smite`, `priest_discipline`, `priest_holy`.
Branch `claude/gear-rerank-priest-1206`.

## Commands and shas

| Run | Command | Sha |
|---|---|---|
| Recall | `SHORTLIST_CHECK=1 SPEC=<s> tools/rotopt/bis_phase0.sh` (REQUIRE empty: no open auditor items for Priest) | 4d78e5eaf |
| Shadow, Smite full | `SPEC=<s> tools/rotopt/bis_phase0.sh` | c47466044 (after the enchant cap fix c474660) |
| Shadow, Smite rings | `RANK_ONLY=1 SLOTS=finger SPEC=<s>` (Watcher's Signet ruling) | 339ef237d |
| Shadow full again | `SPEC=shadow` (Improved Mind Flay change cbe2aa310) | 79c14b673 |
| Discipline | `SPEC=priest_discipline`, from the shared start, then from the old list's picks | 79c14b673 |
| Holy | `SPEC=priest_holy`, from the old list's picks, skips counted (8158e188) | f68f1d4f9 |
| Gear sets | `GEAR_ONLY=1 SPEC=<s>` after each exit 1 on unlisted top entries | same |

The full runs exit 1 on unlisted items in a slot's top 5 even though the list is written; content rows added
(below), then `GEAR_ONLY` wrote the gear set.

## Recall (4d78e5eaf)

| Spec | Picks kept | Needs N ≥ | Shortlist build |
|---|---|---|---|
| shadow | 17/17 | 5 | 44 s |
| smite | 17/17 | 5 | 17 s |
| priest_discipline | 16/16 | 28 | 460 s |
| priest_holy | 17/17 | 45 (exactly the healer N) | 942 s |

No open items. Discipline also lists 10 Premier items not in the pool (272562, 272814, 272677, 272649, 273444,
273450, 272569, 272812, 272563, 272815). Holy's recall sits right at N = 45.

Shortlists: DPS specs top N by regime plus guide, current and unvaluable items; healers 45 to 49 per slot
(76 trinkets, 68 main hands). Run times: Shadow 1131 s, Smite 957 s, Discipline 12533 s (shared start) and
8629 s (old picks), Holy 21108 s.

## Shadow (Undead Horde)

List 863.7 (pre-round) → **963.45** (938.48 before the Improved Mind Flay change). Spell hit 5.0%.
Alliance copy: Sageclaw 20070 in the main hand, 955.06.

| Slot | Old | New |
|---|---|---|
| neck | Orb of the Darkmoon | Nacreous Shell Necklace 22403 |
| chest | Robes of Dark Summons | Robe of Winter Night 14136 |
| wrist | Flameweave Cuffs | Dryad's Wrist Bindings 19595 |
| hands | Eternal Gloves | Felcloth Gloves 18407 |
| feet | Master's Boots | Eternal Boots of Shadow Wrath 14329 |
| fingers | Watcher's Signet, Eye of Orgrimmar | Rune Band of Wizardry 22339, Don Julio's Band 19325 |
| main hand | Blade of the New Moon | Mindfang 20214 |
| off hand | Eternal Rod | Tome of Shadow Force 19309 |

## Smite (Undead Horde)

List 690.66 → **708.36**. Spell hit 2.0%. Alliance copy identical, 690.59 (made before the ring re-rank).

| Slot | Old | New |
|---|---|---|
| shoulder | Virtuous Epaulets | Rugged Mantle of the Timbermaw 227808 (Tailoring to wear, the search checks it) |
| wrist | Virtuous Wraps | Dryad's Wrist Bindings 19595 |
| fingers | (Watcher's Signet) | Maiden's Circle 13001, Jereman's Bauble 275738 |
| main hand | Darkspear Insurgent's Spellblade | Hand of Edward the Odd 2243 |
| off hand | Spirit of Aquementas | Therazane's Touch 19315 |
| ranged | Dragon Finger of Magic | Ritssyn's Wand of Bad Mojo 22408 |

## Discipline (Human Alliance)

134.28 → **134.24**, same picks; chest enchant Mystic Rugged Armor Kit → Greater Stats. The old gear scores
134.09 on the current sim (1000 iterations).

From the shared start set (Smite-based, with the excluded Watcher's Signet) the search ended at 131.96: every
single swap back toward the old picks was inside the 2 SE margin. `start` in `phase0_specs.json` is now the old
list's picks, and the run from there kept them.

## Holy (Human Alliance)

157.67 (old list, older sim) → **150.64**. Same picks as the old list except the wand: Lunar Wand of the Channeler
(suffixed, can't be a start entry) → Ritssyn's Wand of Bad Mojo; the top seven wands are within 0.2.
Back enchant Greater Resistance → Greater Defense. The old gear starts at 150.8 on the current sim, so the drop is
the sim, not the gear.

Same trap as Discipline: from the shared start the search stopped at 148.6 (run killed by a container restart in
its last stage after 12 h). `start` is now the old picks. A first rerun ran with Belt of the Archmage skipped (it
swapped the waist to Wisdom of the Timbermaw, 150.9); stopped and rerun after the 8158e188 ruling.

`phase0_check.py` flags Holy's list at −4.0% against the Healing bench's 156.90. The bench in
`raw/bench/heal.tgz` predates this round's sim; re-simming the report is not this worker's job.

## Requests

| Request | Score | List | Note |
|---|---|---|---|
| `priest__shadow` | 949.16 Undead / 941.99 Human | 963.45 | `verify.py`, 20000 iterations, seed 1 |
| `priest__shadow-holy` | 904.79 / 897.87 | – | |
| `priest__smite` | 698.97 / 681.99 | 708.36 | |
| `healbench/req/priest_discipline.json` | old gear 134.09 | 134.24 | only the chest enchant changed |
| `healbench/req/priest_holy.json`, `_raid.json` | 150.6 (0.2), the run's final sim of the set | 150.64 | back enchant and wand changed |

The DPS requests sit 8 to 14 below their lists: the list counts on-use effects over 90 s (`use_dur`), the known
gap the Mage worker found too. Race copies (`races/priest__*.{Human,Dwarf,NightElf,Gnome}.json`) and the priest
rows of `race_gear.json` were redone on the new lists.

## Guide items that missed

- Shadow: 26 of 164 missed. Alliance only (12543, 19102, 20047, 20069, 20070, 270275, 270276), class (18473),
  phase above 0 (14146, 20082, 22384, 280915, 280921 to 280923), excluded (20538, 23125, 275981, 275982),
  profession (249469), not in the pool and phase 1 or class-limited in the db (10504, 219345, 226960, 271931,
  272086, 274615).
- Smite: no guide.
- Discipline: 25 of 114. Faction (18022, 272061, 272098), class (18473), phase (19990, 280913 to 280915, 280917),
  Tailoring or Enchanting bind on pickup (14154, 254061, 254081, 254095, 249385, 249473), out (272678, 275979,
  275983), not in the pool (1713, 13102, 219345, 226945, 274615, 286428, 19597).
- Holy: 64 of 157 not on the list. 32 of them reached the shortlist and the full sims and ranked below the 37
  listed. The rest: Horde (12545, 18022, 272061, 272098), class (18473, 219345), phase above 0 (14146, 19990,
  20685, 22384, 280913 to 280915, 280917, 280921 to 280923), Tailoring bind on pickup (14154, 254061, 254081,
  254095, 254107), Tailoring to wear (227808), out (23125, 275979, 275982, 275983), not in the pool (19597,
  20427, 20428, 226945, 254049).

No miss came from the pool fix 9f0a6c9 (all-resistance suffixes).

## Rulings and fixes, how each landed

- Enchant cap bug (c474660): the first Shadow run picked Power of the Scourge; killed, reran on c47466044.
- Watcher's Signet out (7b1165f5): Shadow and Smite fingers re-ranked; Discipline and Holy never picked it. It was in
  the healers' shared start set, one reason the start moved to the old picks.
- Skipped items: first excluded 13285, 22433 and 18405 (Belt of the Archmage). Under the 8158e188 ruling they
  count again. None beats a Priest pick beyond noise. Shadow: Don Mauricio's Band 0.07 below, Belt 2.4 below,
  Outrider's Silk Leggings 2.6 below. Smite: 2.0 to 2.9 below. Discipline picks the Belt; Don Mauricio's Band
  is 0.5 over the ring pick, inside its noise of about 1.9. Holy was rerun with them counted and picks the Belt.
- Improved Mind Flay (cbe2aa310): Shadow reran in full, 938.48 → 963.45 (931.18 after the interim ring re-rank).
- Brain Hacker pin (a4f31bca1): no Priest impact.
- Off-hand search bug (3fd14b2d0): `grep 'offhand: .* takes the place'`. Shadow and Smite hit once each, in the
  final ranking stage: a one-hander and off hand replacing Ironbark Staff together at the same gain. Round 1 put
  the staff in with no off-hand swap in that round, so not the described bug. Discipline and Holy (Holy ran on
  f68f1d4f9, which has the fix) have no hits.
- `phase0_check.py`: no Priest pick flagged excluded or skipped.

## Content rows added (`phase0_content.json`)

19118 Nature's Breath (Horde quest); 12462, 13085, 13107, 254077, 254121, 284847 (Discipline run 1); 14275, 14277,
18327, 19593, 22234, 276735, 276884, 282074 (Discipline run 2); 10059, 10102, 11625, 14291, 14318, 272394 (Holy).

Doubts: The Eye of Zuldazar 19593 is tagged doubtful (Zandalar reputation quest, the pool says phase 0 open).
Penitent's Cinch 272394: the pool says world drop, but its sibling ids are Pix Xizzix Reals belts.

## Open problems

- Ironbark Staff is Alliance only, yet round 1 of the Horde Shadow and Smite searches put it in the main hand.
  Neither final list keeps it, but the faction filter let it through.
- The healers' shared start set traps the search; Discipline and Holy now start from their old picks. Other
  healers on that set may have the same problem.
- `tools/dps_report/bin` binaries predate the Improved Mind Flay change; the verify numbers used a fresh build.
- Holy's list is 4% under the stale Healing bench until the report is re-simmed.
