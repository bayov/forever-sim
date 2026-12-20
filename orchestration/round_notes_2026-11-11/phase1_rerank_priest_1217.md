# Priest Phase 1 re-rank after the Dec 14 raid item hotfix (2026-12-17)

Brief: `briefs/phase1_rerank_1217.md`. Branch `claude/gear-1217-priest`.

Priest never got Phase 1 lists in the 1210 round (no `phase1_rerank_priest.md`), so this is its first Phase 1 rank.
The "before" numbers are the Phase 0 lists (2026-12-07). The healer Phase 0 scores predate the Dec 15 Priest tuning
and the 4-boss bench, so they don't compare with the Phase 1 scores (see Holy and Discipline).

## Setup

- `ui/shadow_priest/gear_sets/level60_phase1_smite.gear.json` was the old synthetic Smite set (ids 995016+), at the
  path the real Phase 1 Smite set writes. It moved to `level60_phase1_synthetic_smite.gear.json`
  (`ui/shadow_priest/presets.ts`, `tools/audit/fairness/audit1b.py`, `phase_gear.py` docstring and the
  `priest__smite.meta.json` note follow).
- Guides (`bis_guides.json`): method.gg Holy and Discipline Priest BiS pages (updated 2026-12-16, patch 1.60.1) list
  Phase 1 raid picks: added to `priest_holy` (157 to 185 items) and `priest_discipline` (114 to 141). No Phase 1 list
  for Shadow (timesaver.gg 12 Dec: T1 preview plus "keep pre-raid"; method.gg pre-raid) or Smite (no page anywhere).
- Unlisted items tagged in `phase0_content.json` (no source in our data, or Barrow Deeps / Hyjal with the boss
  unknown): Parallax 278671, Umbrinoth's Heart 278913, Deepburn Mantle 278946, Gloves of Distant Self 278971,
  Footpads of Final Judgment 278976, Signet of Darkhallow 278981, Darlissa's Embrace 278964, Bracers of the Unmade
  King 280208.

## Recall (`PHASE=1 SHORTLIST_CHECK=1`)

| Spec | picks | required (picks + guide items in the pool) |
|---|---|---|
| Shadow | 17 of 17 | 146 of 146 (18 guide items not in the pool) |
| Smite | 17 of 17 | 0 of 0 (no guide) |
| Holy | 17 of 17 | 163 of 163 (22 not in the pool) |
| Discipline | 16 of 16 | 125 of 125 (16 not in the pool) |

Not in the pool for the healers includes Truefaith Vestments (14154), method.gg's chest for both: Tailoring to make
and bind on pickup, and the healer rows carry no Tailoring. Recorded, not a bug.

## Shadow: 965.12 to 1050.98 (list, 180 s plus uses at 90 s)

| slot | Phase 0 | Phase 1 |
|---|---|---|
| head | Virtuous Cowl | Crown of the Hollow Queen (278615) |
| neck | Nacreous Shell Necklace | King's Covenant (278495) |
| shoulder | Rugged Mantle of the Timbermaw | Deepburn Mantle (278946) |
| back | Arcanoweave Cloak | Decayer's Drape (278270) |
| chest | Robe of Winter Night | Robe of Withered Boughs (278236) |
| wrist | Dryad's Wrist Bindings | Moonwake Bands (278210) |
| hands | Felcloth Gloves | Gloves of Distant Self (278971) |
| legs | Eternal Sarong of Shadow Wrath | Leggings of Overwhelming Power (279495) |
| feet | Eternal Boots of Shadow Wrath | Shriekstep Slippers (278463) |
| finger | Rune Band of Wizardry, Don Julio's Band | Warden's Signet of Brilliance (275982), Signet of Darkhallow (278981) |
| trinket | Eye of the Beast, Chained Essence of Eranikus | Weakness Analyzer (272438), Chained Essence of Eranikus |
| mainhand | Mindfang | Astralthorn Dagger (278454) |

Same: waist Knowledge of the Timbermaw, off hand Tome of Shadow Force, wand Ritssyn's Wand of Bad Mojo. Spell hit
12.1% (cap 16%).

## Smite: 713.19 to 725.93

| slot | Phase 0 | Phase 1 |
|---|---|---|
| neck | Orb of the Darkmoon | King's Covenant (278495) |
| back | Arcanoweave Cloak | Astral Veil (278539) |
| chest | Eternal Chestguard of Magic | Robe of Withered Boughs (278236) |
| hands | Virtuous Hands | Gloves of Distant Self (278971) |
| legs | Virtuous Leggings | Moonscribe Trousers (278520) |
| finger | Maiden's Circle, Jereman's Bauble | Signet of Darkhallow (278981), Warden's Signet of Brilliance (275982) |
| mainhand | Hand of Edward the Odd | Astralthorn Dagger (278454) |

Same: head Virtuous Cowl, shoulder Rugged Mantle of the Timbermaw, wrist Dryad's Wrist Bindings, waist Knowledge of
the Timbermaw, feet Virtuous Slippers, trinkets Chained Essence of Eranikus and Weakness Analyzer, off hand
Therazane's Touch, wand Ritssyn's Wand of Bad Mojo. The full rank ended at 724.74 on Virtuous 4P; the set trap
(below) found 725.93 with Virtuous broken to 2P, ranked again with `RANK_ONLY=1` from that set.

## Set trap (Shadow, Smite)

`RANK_ONLY=1` from each start, 20000-iteration confirm; a rerun of each list gives its dps exactly (se 0.2).

- **Shadow, Raiments of Conviction (2105):** 6P start dissolves back to the list (1050.98). 5P and 4P starts end at
  1046.65 with head and chest (2P), 2P start 1049.0. On the list, Garb of Conviction loses 2.33 and Crown of
  Conviction 5.13, the other four 9 to 16. No T1.
- **Smite, Vestments of Conviction (2104):** 6P, 5P and 4P starts all end at 725.93 with no T1 piece: hands Gloves
  of Distant Self and legs Moonscribe Trousers in place of Virtuous Hands and Leggings (each alone loses 0.55 and
  3.13; together +1.19, about 4 se, so the Virtuous 4P is worth less than the two pieces). Taken.
- **Spirit of Eskhandar:** only neck and back are wearable (no fist weapons). Collar loses 14.04 and Pelt 8.54 on
  Shadow; neither is in Smite's top 20.
- **Scale of the Gods:** the 2P is dragonkin damage only (zero on the generic target); Shard and Bark are outside
  both lists' top 25.

## Gear sets, copies, requests, race rows (DPS)

- `level60_phase1_{shadow,smite}.gear.json` and `_alliance` copies (identical: no faction-only pick).
- `phase_gear.py` moved `priest__shadow`, `priest__shadow-holy`, `priest__smite` (requests and metas) to the
  Phase 1 sets. `race_gear.py --write` rewrote the Human, Dwarf, Gnome and Night Elf rows; Dwarf re-spends 1% over-cap
  hit for +5.9 (shadow), +5.7 (shadow-holy), +3.4 (smite). `race_gear.py` crashed on `ShadowPower` (its `LABEL`
  lacked the school powers): fixed. It warned the Smite race rotations were paired on the preset's gear: a rotopt
  check for them is open.
- Requests against lists (`verify.py`, 20000 it, 180 s): shadow 1040.79 (0.17) against the list's 180 s 1040.7 (0.2);
  smite 717.14 (0.11) against 716.8 (0.2); shadow-holy 994.69 (0.16), the Shadow set with Holy talents, no list.
- `sim/testdata/report_hashes.txt`: the three priest lines moved, no other.
- Goldens: `go test --tags=with_db ./sim/priest/...` passes, `TestP1Shadow`, `TestDisc`, `TestHoly` unchanged (they
  wear the synthetic sets).

## Flagged picks

- No source in our data (raid loot by item ID and level, boss unknown): Deepburn Mantle (Shadow shoulder), King's
  Covenant and Astralthorn Dagger (both DPS lists). Barrow Deeps, boss unknown: Gloves of Distant Self, Signet of
  Darkhallow (both DPS lists).
- Doubtful: Smite's Virtuous Cowl and Slippers (Dungeon Set 2 copy, quest giver unknown), Rugged Mantle of the
  Timbermaw (needs Tailoring to wear). Knowledge of the Timbermaw needs Tailoring to wear (both DPS lists).
- Master's Dec 15 to 18 data (merged in): Gloves of Distant Self and Signet of Darkhallow now read "The Barrow Deeps,
  boss not known yet" (revealed 2026-12-15); Deepburn Mantle is tagged doubtful (no known source) since the Shadow rank
  ran. Still no boss in our data: Crown of the Hollow Queen, Shriekstep Slippers, Leggings of Overwhelming Power
  (Shadow), and for both healers Shackles of Lost Sisters, plus Holy's Blackthorne Boots.
- Healers: Warden's Signet of Resolve needs the Watchers reputation (Barrow Deeps); Lei of the Lifegiver is AV Exalted
  (either faction); Royal Seal of Eldre'Thalas is the Priest Dire Maul quest. Truefaith Vestments (method.gg's chest)
  isn't in the pool: Tailoring BoP.
- Effects as in Phase 0: Weakness Analyzer and Chained Essence of Eranikus (uses, modelled).

## Holy: 150.64 (Phase 0 list, old bench) to 145.0, then 6P (about +0.65)

The Phase 0 number predates the Dec 15 Priest healer tuning and the 4-boss bench, so it doesn't compare. Three container restarts killed the full rank and two multi-slot groups (one at 6.5 hours, on its last step), so the list was ranked one slot per group (weapons together), each from the previous group's list, the first from the method.gg Phase 1 Holy picks (Truefaith kept as Devout Robe). No group moved a pick off the guide start: the guide's set is the list, every slot's best swap within about 2 se.

| slot | Phase 0 | Phase 1 |
|---|---|---|
| head, shoulder, hands, legs, chest, feet | Virtuous pieces (chest Devout Robe) | Vestments of Conviction 6P (set-trap switch, below) |
| neck | Emberfury Talisman | Animated Chain Necklace |
| wrist | Virtuous Bracers | Shackles of Lost Sisters |
| waist | Belt of the Archmage | Belt of Restorative Gales |
| rings | Blessed Band of Light, Fordring's Seal | Astraea's Promise, Warden's Signet of Resolve |
| trinkets | Adaptive Combat Assistant, Skarr's Broken Gauntlet | Darkmoon Card: Blue Dragon, Royal Seal of Eldre'Thalas |
| main hand / off hand | Gift of the Elven Magi / Brightly Glowing Stone | Matron's Call / Lei of the Lifegiver |
| wand | Ritssyn's Wand of Bad Mojo | Wand of Pale Light |

Unchanged: back Hide of the Wild. The staged rank ended on Devout Robe and Blackthorne Boots (4P, 145.0); the set trap below moved both to the set (e5ee040). Gear set `ui/healing_priest/gear_sets/level60_phase1_priest_holy.gear.json` (no faction-only pick). Tagged on the way: Gemburst Circlet, Dragonskin Cowl, Circlet of Preserved Moments (doubtful), Expeditionary's Cape (ilvl 63), Minor Protection cloak and Minor Mana chest enchants, Mooncloth Vest, Mystical and Bonecaster's Gloves, Shivery Handwraps, Arcane Sash, Sash of the Burning Heart, Arcane Leggings, Band of the Penitent, Duskwoven Branch.

## Discipline: 134.24 (Phase 0 list, old bench) to 146.0

The Phase 0 number predates the Dec 15 Priest healer tuning and the 4-boss bench, so it doesn't compare. Two container restarts killed full ranks, so the list was ranked in staged groups (`RANK_ONLY=1 SLOTS=<group>`, `-gear-shortlist-iters 250`), each group starting from the previous group's list; the first group started from the method.gg Phase 1 Disc picks (Truefaith Vestments kept as Devout Robe: it needs Tailoring, BoP).

| slot | Phase 0 | Phase 1 |
|---|---|---|
| head, shoulder, hands, legs, feet | Virtuous pieces | Vestments of Conviction 5P |
| wrist | Virtuous Bracers | Shackles of Lost Sisters |
| waist | Belt of the Archmage | Belt of Restorative Gales |
| rings | Fordring's Seal, Blessed Band of Light | Astraea's Promise, Warden's Signet of Resolve |
| trinkets | Second Wind, Serenity Field | Darkmoon Card: Blue Dragon, Royal Seal of Eldre'Thalas |
| main hand / off hand | Glowing Brightwood Staff | Matron's Call / Lei of the Lifegiver |
| wand | Ritssyn's Wand of Bad Mojo | Wand of Pale Light |

Unchanged: neck Animated Chain Necklace, back Hide of the Wild, chest Devout Robe. Gear set `ui/healing_priest/gear_sets/level60_phase1_priest_discipline.gear.json` (no faction-only pick, no copy); `tools/healbench/req/priest_discipline.json` repointed by `phase_gear.py`, healbench carry 145.05 (0.49) vs the fixed-set check 144.72 (0.48). Tagged on the way: Lesser Spirit bracer enchant, Coldstone Slippers, Ironweave Boots, Legwraps of Gathering Flame (doubtful), Magus Ring, Backbreaker.

## Discipline set trap (Vestments of Conviction), healbench carry, 4 bosses

Fixed-set evaluations of the Phase 1 list's gear (healbench `-role tank -carry`, 10000 iters on Gharalis and Kathris, 4000 on Dusksong and Anara; scores are about 1.3 below rotopt's list score, deltas are what count):

| variant | score (se) | vs 5P list |
|---|---|---|
| 5P (list) | 144.72 (0.48) | 0 |
| 6P (Vestments chest for Devout Robe) | 144.72 (0.49) | 0.00 |
| 4P, Celestial Crown head | 145.07 (0.34) | +0.35 |
| 4P, Devout Mantle shoulder | 145.05 (0.49) | +0.33 |
| 3P, both | 145.35 (0.35) | +0.62 |
| 2P, plus Lucid Slumber Leggings | 144.95 (0.51) | +0.23 |
| 0P, plus Gloves of Flourishing and Ironweave Boots | 144.85 (0.49) | +0.12 |

All within noise (paired se of a gap about 0.3 to 0.4): the set is neither a trap nor a must; the list keeps the guide's 5P.

## Holy set trap (Vestments of Conviction), healbench carry, 4 bosses

Same method as Discipline, paired (same seeds per variant), 10000 iters per boss; p4, p5, p6 then rerun at 30000 per boss with a new seed and a fresh carry cache:

| variant | run 1 score | run 1 vs 4P (paired se) | run 2 score | run 2 vs 4P (paired se) |
|---|---|---|---|---|
| 4P (staged-rank list) | 143.10 (0.23) | 0 | 143.43 (0.16) | 0 |
| 5P, Boots of Conviction for Blackthorne Boots | | +0.38 (0.19) | 143.78 (0.13) | +0.35 (0.14) |
| 6P, plus Robes of Conviction for Devout Robe | | +0.45 (0.19) | 144.07 (0.13) | +0.65 (0.14) |
| 3P, Crown of the Hollow Queen head | 142.97 | -0.12 (0.14) | | |
| 2P, plus Dreamless Sky Epaulets | 142.88 | -0.22 (0.15) | | |
| 0P, plus Councillor's Gloves, Necropile Leggings | 142.82 | -0.28 (0.17) | | |

6P per boss (run 2, x100 carry): Gharalis +1.30 (0.40), Kathris +0.30 (0.18), Dusksong +1.00 (0.25), Anara 0.00 (0.24). The 6P bonus is a real gain (4.6 se) that the one-slot-at-a-time rank couldn't see, since each single swap broke or missed the bonus. The list, gear set and both healbench requests now use 6P (e5ee040); tests pass, no golden or report hash moved.
