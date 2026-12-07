# Scored pre-filter for the gear search (ruling 4)

Code: `tools/rotopt/shortlist.go` (scoring, cache, shortlist), `tools/rotopt/shortlist_out.go` (table, recall check,
whole-set search across caps), `tools/rotopt/shortlist_test.go`. Wired into `tools/rotopt/bis_phase0.sh` as the
default for every spec; `OLD_SCREEN=1` runs the old screen (and the tanks' and healers' EP trim) instead.

## Design

The hard filters stay where they were (`loadGearPool`, `markNoPick`, `applyWeaponRules`). Then, before the search,
`rotopt -gear-shortlist` replaces each slot's pool with its shortlist. Nothing after that changes: the screen (300
iterations, keep 40), swaps at 2 paired standard errors, the whole-set search, the 20000-iteration confirms of the
ranking and the enchants all run as before, on the shortlist. The effects file still values the whole pool.

**Current set.** The values are measured on the spec's current set: the picks of its current list (`FROM`, the
list itself by default; a no-pick or "out" pick gives its place the way `RANK_ONLY` does), or the report's request
when there is no list yet (`-gear-shortlist-settings`).

**Score** of an option, in the search's own unit (DPS, tank score or healer score) on the current set:

- *stats*: the option's stats (suffix included, Forever's hit and crit ratings folded in, `epStats`) times the
  spec's stat weights. The weights are `epWeights`' finite differences on the search's own objective with paired
  seeds, one vector per regime: `current` (the set as it is) and, for each cap, `below <cap>` and `above <cap>`.
  A cap regime moves the set to an anchor with bonus stats (1.5 steps below the cap, so the whole step stays
  below; half a step above) and measures every weight there.
- *effects*: each distinct item with a modelled effect (proc, use, equip effect), in its slot on the current set,
  effects on less off (`Player.item_effects_off`), one paired run each. Uses count the `-use-dur` way, like the
  search (use runs at the shortlist's iterations). Rings and trinkets go in the first slot of the pair, or in
  place of a current pick of their unique category.
- *weapon*: for a weapon in a slot of `-gear-shortlist-weapon-slots` (main and off hand; the ranged slot too for
  hunters; none for casters, healers and druids, whose weapon damage does nothing), and for any item with weapon
  skill: the item in the set with its effects off, less the set with the slot's own item's effects off, less the
  stat difference by the `current` weights. So it is damage, speed, what scales with speed and skill, next to the
  current weapon (0 for the current weapon itself). A main hand is measured as it would be worn: a two hander
  empties the off hand, a one hander next to a current two hander has an empty off hand (each weapon class keeps
  its own top, below). An off hand next to a current two hander isn't measured (its weapon value is 0).
- *set*: every bonus of every set with a piece in the pool, at each piece count, forced on less forced off on the
  current set (`Player.set_bonuses_on/off`). A piece gets the best per-piece share over the counts the pool's pieces
  can reach: max over k of (bonuses up to k) / k (`setCredit`).

Totals per regime are stats(regime) + effects + weapon + set.

**Shortlist** per slot (`selectShortlist`): under each regime the top `N` items (an item's best roll for that
regime; rolls of one item count once), in a hand also the top max(5, N/2) of each weapon class (one hand, two
hand, shield, held, ranged); plus every guide item (`tools/rotopt/bis_guides.json`, `{"<spec key>": [ids]}`, absent
for now), the current pick (start gear and the current list's picks, exact roll), every item with an effect the
scorer can't value (an unmodelled use, "Chance on hit" or equip proc from the tooltip; a set whose bonus is not
modelled, missing or clashes), and the other pieces of any set with a positive value and a piece on the shortlist,
so the set search can complete it. `N` is `-gear-shortlist-n` (default 20), per spec `shortlistN` in
`phase0_specs.json`, or `SHORTLIST_N`.

**Caps** (`-gear-shortlist-caps`, `bis_phase0.sh` `spec_caps`, overridable by a `caps` field in
`phase0_specs.json`; `none` for no caps). See the table below.

**Whole sets across a cap** (`searchCapSets`, every search round after the set search, `-gear-shortlist-cap-sets`):
for each cap regime it builds (a) the shortlist's best item of every slot by that regime's total, and (b) when the
set sits on the other side of the cap, the set with the swaps of most regime gain that move the capped stat across
(up to 6 swaps, stopping as soon as it crosses). Each is simmed at the search's iterations; the best one takes the
set's place if it beats it by the search's margin (2 paired SE), and the slot search goes on from there. The log
prints each candidate's capped totals; the final set's totals go into the log and the table.

**Table** next to the list: `ui/<dir>/bis/level60_phase0_<spec>.shortlist.md` and `.json` (from `OUT`:
`<list minus .bis.json>.shortlist`). Per slot (one ring and one trinket table): rank (by the best total over the
regimes), item, stats (current), effects, weapon, set, total under each regime ("below 8% hit", "above 8% hit",
...), why it is on the list, and whether it is a final pick. The header has the weights of each regime and the
current and final set's capped totals.

## Cache

`.cache/rotopt_shortlist/<spec>-<key>.json` at the repo root (gitignored, `/.cache/`). The key is a sha256 (first
20 hex) of:

- the sim's version: every non-test Go file under `sim/` and `tools/` (the shortlist's own files left out, so a
  table change keeps the cache), `go.sum`, `assets/database/db.bin` and `leftover_db.bin`; run from anywhere but the
  repo root it hashes the rotopt binary instead;
- the spec's settings: the request with the current set (talents, race, buffs, consumes, enchants, encounter)
  marshalled deterministically, the rotation, the fight lengths, `-use-dur`, the shortlist's iterations, caps and
  weapon slots, and every `-tank*`, `-heal*`, `-seed`, survival and health/armor weight flag (a flag naming files
  counts by their contents).

The file holds the weights of each regime, and the effect, weapon and set bonus values with their paired errors,
keyed `slot:item` and `set:pieces`, and what couldn't be valued. A new pool item only measures itself: entries
present are reused.

## Caps per spec

| cap | number | source | specs | handled |
|---|---|---|---|---|
| melee and ranged hit | 8% | `sim/core/target.go` newWeaponAttackTable: 5% + 15 x 0.2% at 300 skill vs a level 63 boss, Forever has no hit suppression (logs: 7.04% white miss at 1% hit) | melee DPS, hunters, Enhancement, Retribution, Feral, tanks | regimes below/above, cap set search |
| spell hit | 16% | `spellMissChance(3)` = 17%, 1% always misses | Elemental, Balance, mages, Shadow, Smite, warlocks | regimes below/above, cap set search |
| dual-wield white hit | 27% (8% + 19% dual-wield penalty), soft | `sim/core/attack.go` dual wield miss | Fury DW, rogues | not a regime (no gear set reaches it); the "above 8% hit" weights carry what hit past 8% still gives white swings |
| weapon skill | 305: the miss slope halves (0.2% to 0.1% a point past a 10 point gap); skill over 300 doesn't lower glancing or parry in Forever (`cappedSkill`) | `sim/core/target.go` | weapon users | valued per item as part of its weapon value on the current set, not a regime |
| Defense for crit immunity | 440 (140 over 300; 0.04% a point, 5.6% base crit of a level 63 boss) | `sim/core/tank_sheet.go` DefenseCritImmune | tanks | regimes below/above, cap set search |
| uncrushable | miss + dodge + parry + block >= 102.4% on the character sheet (15% crush) | `tank_sheet.go` CrushGap | shield tanks: Protection Warrior and Paladin, Warden (`uncrushable:102.4`) | regimes below/above, cap set search (see below) |
| Forever item hit and crit | an item's hit and crit count for melee and spells (sum of both) | `sim/core/ruleset.go` unifyEquipHitAndCrit | all | weights add hit and crit to the melee index only (see the fix below) |
| mana by fight length | Int, Spirit, MP5 are worth what the 180 s fight (DUR) needs; the uses count on 90 s (USE_DUR) | bis_phase0.sh | mana users | not a regime; weights are measured at the list's own fight lengths, so a different DUR is a different cache key |

Fix on the way: `epWeights` (and the new regimes) added a hit or crit step to both the melee and the spell index,
but Forever sums the two and pays the sum to both, so a "2% hit" step was 4% and the Hit and Crit weights came out
about twice too big. `addBonusStat` now adds it to the melee index under Forever. This also moves the tanks' and
healers' old EP trim weights (`-gear-ep-keep`, now only with `OLD_SCREEN=1`).

## Recall check

`SHORTLIST_CHECK=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` (any spec, `REQUIRE=<ids>` for more items, `SHORTLIST_N`
to try another N, `SHORTLIST_OUT` for the table, a temporary file by default). It builds the shortlist (from the
cache when it can), prints the recall of the current list's picks, of its entries above a pick (what the gear
auditor flags as open items: loss below 0, not a pick), of every listed entry, and of `REQUIRE`, and fails (exit 3)
when a pick, an entry above a pick or a required item is missing. Each kind also says how many are kept without the
current-pick rule and the smallest N that keeps those by score alone (`by score at n >= ...`), which is what N is
tuned on, since the current-pick rule keeps every current pick by construction. A `recall-json` line has it all.

"Above a pick" follows the gear auditor (`tools/audit/gear/phase0_check.py`): an entry counts only when it beats
the pick by more than its noise (`-gear-shortlist-noise`, which the script sets to 1 DPS, or 0.5% of `scoreRef` for
tanks and 1.5% for healers), and never when its `avail` is `infeasible` or `out`. The auditor's gold-per-day line
isn't repeated here, so the check is a little stricter than the auditor.

## Recall (2026-12-06, N = 20, healers 45)

Each spec's current list against its shortlist. "by score" is the smallest N that keeps every pick (or every entry
above a pick) without the current-pick rule. All picks and all entries above a pick are kept in every spec. The
listed recall (every entry of the list, informational) is 75 to 90%.

| spec | picks | by score at N >= | above a pick | by score at N >= | shortlist build (cold) |
|---|---|---|---|---|---|
| enh | 16/16 | 3 | 3/3 | 2 | 1m45 |
| fury_dw | 17/17 | 5 | 8/8 | 12 (Iceblade Hacker) | 3m15 |
| arms | 16/16 | 5 | 10/10 | 4 | 2m15 |
| hunter_mm | 16/16 | 2 | 3/3 | 2 | 3m46 |
| rogue_combat_swords | 17/17 | 4 | 5/5 | 4 | 2m30 |
| mage_fire | 16/16 | 6 | 7/7 | 5 | 26s |
| warrior_protection_balanced | 17/17 | 5 | 2/2 | 2 | 3m07 |
| priest_holy | 17/17 | 43 (Adaptive Combat Assistant) | 0/0 past the noise (37 before it, 31 kept) | | 13m28 |

N = 20 keeps every DPS and tank pick by score alone with room (the largest need is 12). The healer is the exception:
its effects (trinkets, procs) mostly measure exactly 0, the stat totals of a slot's top 40 lie within a point of
each other, and 3 picks only stay through the current-pick rule (the worst by score is rank 43, Adaptive Combat
Assistant). Before the noise threshold, 6 of its 37 "above a pick" entries (down to rank 111, Naglering) were
noise-level wins the auditor doesn't flag either. Healers get N = 45.

Capped totals of the current sets: Enhancement 8.0% hit (at the cap), fury, prot and hunter below 8%, rogue 10.2%
(above), fire mage 11.0% spell hit (below 16%), prot 352 Defense (below 440).

### Enhancement below and above 8% hit

Below the cap Hit weighs 14.9 a point; above it and on the current set (8.0%) it weighs 0 for a two-handed
Enhancement shaman, so `above` and `current` are the same vector. The top pick of each slot by regime:

- same in both: Blackrock Slicer, Totem of the Maelstrom, Blackhand's Breadth;
- below 8%: Arcanoweave Cloak, Robes of Dark Summons, Bloodmail Boots, Don Julio's Band, Gauntlets of the Fiery
  Tempest, Mask of the Unforgiven, Kilt of the Fiery Tempest, Star of Mystaria, Observer's Shield, Pauldrons of the
  Fiery Tempest, Girdle of the Fiery Tempest, Blackmist Armguards (the hit pieces);
- above 8%: Heliotrope Cloak, Chain of the Fiery Tempest, Treads of the Fiery Tempest, Warden's Signet of
  Brilliance, Fists of the Fiery Tempest, Coif of the Fiery Tempest, Ironfeather Leggings, Lady Maye's Pendant,
  Obsidian Bauble, Spaulders of the Fiery Tempest, Belt of the Archmage, Wildheart Bracers (the strength, agility
  and crit pieces).

The list's 16 picks are all on the union shortlist (by score at N >= 3), and its 3 entries above a pick too.

## Uncrushable (2026-12-06)

`uncrushable:102.4` (`spec_caps`: every tank except the druids) is a cap like the others, with these differences:

- **Total** (`uncrushTotal`): a one-iteration sim of the set reads the tank sheet (`sim/core/tank_sheet.go`), and
  the total is 100 x (coverage + crit) + 2.4. The sim's coverage is against the boss (each of the four already
  loses 0.6% to its 15 skill), so this is the character sheet's sum. Crit sits before crush on the table, so the
  total reaches 102.4 exactly where CrushGap reaches 0, and it is the sheet's plain sum once Defense has crits at 0.
  No tank sheet (the boss doesn't attack the player) drops the cap with a message.
- **Regimes**: bonus block chance (the last of the four on the table, so it moves the total point for point) puts the
  set at 99.4 (below) or 103.4 (above), and every weight is measured there.
- **Cap set search**: the crossing candidate steers by each item's dodge + parry + block chance + 0.12 x Defense
  (0.04% a point on each of the four, less the 0.04% it takes off crit).
- The table has a `total below uncrushable` and a `total above uncrushable` column, and its header shows the current
  and final sets' miss+dodge+parry+block.

| spec | picks | by score at N >= | above a pick | uncrushable total (current set) | build (cold, 7 regimes) |
|---|---|---|---|---|---|
| warrior_protection_balanced | 17/17 | 5 | 0/0 | 50.6% (Defense 352) | 211 s |
| paladin_protection_balanced | 17/17 | 5 | 1/1 | 43.1% (Defense 346) | 207 s |

Weights of the warrior below and above: Parry 21.0 and 16.8, Dodge 17.4 and 14.9, Block 3.4 and about 0 (Block
Value takes its place). Avoidance loses about a fifth of its worth once crushes are off the table. The paladin's
Block weight is 10.8 on the current set and about 0 at either anchor.

## Timings

mage_fire, gear search alone (`-gear-rank-out ""`, `EFFECTS_OUT=none`), 4 cores shared with another worker's sims:

| | screen + search | rounds | sim runs | final set |
|---|---|---|---|---|
| old screen (`OLD_SCREEN=1`) | 616 s | 4m59 + 5m15 | 15429 | 829.8 (0.5) |
| shortlist (cache warm) | 221 s | 2m03 + 1m37 | 1201 | 829.8 (0.5), same set |

A cold shortlist build adds 26 s on mage_fire (1m45 to 3m46 on the melee, hunter and tank specs, 13m28 on
priest_holy, see the recall table); later runs read it from the cache. The shortlist holds 22 to 28 options a slot,
against 330 to 980 in the pool.

## Open issues

- Healers: the scores sit near the noise at 1000 (bench 500) iterations, so N is 45 and the current-pick rule does
  real work. More iterations for the healer's effect runs, or a healer weight run per role, would sharpen it.
- Uncrushable uses the passive sheet, without Shield Block or Holy Shield, so the current tanks sit 50 to 60 points
  under it and the "above" weights are an extrapolation (about 53 points of bonus block). The crossing search can't
  reach it in 6 swaps, so only the "best by" sets run for it. Neither part of it has been tried in a full search yet,
  only in the check.
- On the paladin the uncrushable anchors take Block's weight down to about 0 (the bonus block already covers the
  table), so block items rank only under the other regimes.
- An off hand next to a current two hander has no weapon value (0); the one-hand class keeps its own top 5+.
- Items with an effect the scorer can't value (mostly trinkets with tooltip-only procs) all go on the shortlist,
  which inflates the trinket slot.
- A Forever item whose effect has no tooltip and no sim model measures 0 without a flag.
- `run.go -weights` may add hit and crit to both indexes the way `epWeights` did (not checked).
- `tools/rotopt/bis_guides.json` doesn't exist yet; the guide rule is wired but empty.
- The check doesn't apply the auditor's gold-per-day line, so it may require an item the auditor would skip.
