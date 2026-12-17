# Phase 1 re-rank after the Dec 14 raid item hotfix: Warlock (2026-12-17)

Brief: `briefs/phase1_rerank_1217.md`. Branch `claude/gear-1217-warlock`, from master 08ae04d with aa74cab merged.
Five rows: affliction, affliction_shadow_bolt, demonology, destruction, destruction_fire.

## Summary

| Build | List dps Dec 10 | Old picks on the new DB (search start) | New list dps | 180 s measure (request, 20000 it.) | Set |
|---|---|---|---|---|---|
| Affliction | 997.22 | 1011.5 | **1022.04** | 1010.6 (1010.7) | 0P, as before |
| Shadow Bolt Affliction | 928.03 | 957.8 | **979.69** | 969.4 (969.0) | 4P → 0P |
| Demonology | 996.40 | 1017.2 | **1048.38** | 1038.4 (1038.0) | 4P → 0P |
| Destruction | 967.38 | 989.5 | **1020.31** | 1011.1 (1010.9) | 4P → 0P |
| Fire Destruction | 920.25 | 927.9 | **954.65** | 944.5 (944.7) | 5P, kept |

The Dec 10 request measures were 986.1, 917.0, 985.1, 957.8 and 910.8 (same order). Each request now sims to its
list's 180 s measure within 0.5 DPS (wowsimcli, 20000 iterations, seed 1).

## Guides (step 1)

timesaver.gg's three warlock pages were updated 2026-12-12 (still "Phase 1 BiS (preview)", pre-raid sets with
Demonheart pieces, no raid drops confirmed). Every item on them was already in `bis_guides.json`.
wowforeverbislist.com/raidp1/warlock now has a "Raid P1" list (no date shown, checked 2026-12-17): Soulrip Staff (278229)
and Tempestwing Circlet (278280) were new and went into the affliction and affliction_shadow_bolt guide lists. Its other
items (Leggings of Overwhelming Power, Shriekstep Slippers, Robe of the Void) were already there.

## Recall (step 2)

`PHASE=1 SHORTLIST_CHECK=1`: every pick and every guide item in the pool lands in the shortlist. Required recall
Affliction 249/249, Shadow Bolt 249/249, Demonology 264/264, Destruction 272/272, Fire 272/272 (the guide items not in
the pool are the same 51 to 59 as last round: Classic-only, PvP rank and phase 3 items).

## Slot changes (step 3 and the set trap)

- **Affliction:** shoulder Rugged Mantle of the Timbermaw → Deepburn Mantle; hands Felcloth Gloves → Gloves of Distant
  Self; waist Knowledge of the Timbermaw → Belt of the Archmage; ring Don Mauricio's Band of Domination → Signet of
  Darkhallow. A second full run from the new list changed nothing.
- **Shadow Bolt Affliction, Demonology, Destruction** (the same four set slots): head Demonheart Skullcap → Crown of the
  Hollow Queen; shoulder Demonheart Spaulders → Deepburn Mantle; chest Demonheart Robes → Robe of Withered Boughs; hands
  Demonheart Gloves → Gloves of Distant Self. Rings → Signet of Darkhallow + Warden's Signet of Brilliance (was Eye of
  Orgrimmar and Band of the Bound Wyrm, or Warden's for Shadow Bolt). Demonology and Destruction: main hand Dream's Divide →
  Eventide Blade.
- **Fire Destruction:** back Astral Veil → Decayer's Drape; hands Demonheart Gloves → Gloves of Distant Self; feet Master's
  Boots of Magic → Demonheart Boots (still 5P: Skullcap, Spaulders, Robes, Leggings, Boots); rings → Signet of Darkhallow +
  Warden's Signet; main hand Dream's Divide → Eventide Blade.
- Enchants: no pick changed. Affliction keeps Mighty Intellect on the main hand (its own ranking, +1.9 over Revelation),
  the others Revelation.

## Set trap (step 4)

The full searches from the Dec 10 lists kept the Demonheart 4P on Shadow Bolt, Demonology and Destruction. The Alliance
searches below, which can't wear the Skullcap or Spaulders, dropped the set and beat them. So each was searched again on
its Horde build from the no-set list (`FROM=<alliance list>`):

| Build | 4P list (180 s) | Search from 0P (180 s) | Kept |
|---|---|---|---|
| Shadow Bolt Affliction | 958.5 | **969.4** | 0P |
| Demonology | 1028.1 | **1038.4** | 0P |
| Destruction | 1001.2 | **1011.1** | 0P |
| Fire Destruction | **944.5** (5P) | went back to the same 5P list (start 925.4) | 5P |

Then by hand on the final requests (wowsimcli, 10000 iterations, seed 1, slot enchants kept, best subset of the six
raid Demonheart slots at each count):

| Build | List | 2P | 4P | 5P | 6P |
|---|---|---|---|---|---|
| Demonology (0P) | **1038.4** | 1036.0 | 1028.1 | 1015.9 | 989.4 |
| Destruction (0P) | **1011.1** | 1008.5 | 1001.2 | 994.1 | 973.3 |
| Shadow Bolt Affliction (0P) | **969.4** | 965.3 | 958.5 | 948.8 | 925.9 |
| Fire Destruction (5P) | **944.5** | n/a | n/a | n/a | 935.0 (Gloves for Gloves of Distant Self) |

Affliction wore no set before and its search found none. Spirit of Eskhandar and Scale of the Gods have no cloth
pieces. The items that replace the set are item level 70 to 72 after the hotfix (Deepburn Mantle 72, Gloves of Distant
Self 70, Signet of Darkhallow 72) while the 4P bonus is +14 spell power.

**Search gap (shared code, not changed):** the search's set start (gear_sets.go) only tries adding set pieces at each
bonus count, never dropping a worn set. A list that starts at 4P stays there when single swaps out each lose the bonus.
The warlock lists only found 0P through the faction copies. Other classes starting from a Tier 1 list may have the same gap.

## Faction copies, requests, race rows (step 5)

Client build 71427 marks all 15 Tier 1 helm and shoulder pieces Horde-only (`factionRestriction` 2 in db.json). The
Alliance searches ran before master's d3ea0df opened them to both factions, so they could not wear Demonheart Skullcap or
Spaulders (`RACE=RaceHuman`, full search, `OUT` in scratch):
- Shadow Bolt, Demonology, Destruction: same picks as the new Horde lists (list dps 976.94, 1047.11, 1017.58 on Human).
  Affliction has no faction-bound pick.
- Fire: Crown of the Hollow Queen and the crafted Spaulders (273942), still 5P, 923.5 at 180 s. With d3ea0df merged, its
  Alliance copy is the Horde list (no faction-bound pick left), written again from it.

So every Alliance copy now has the same items as its Horde set. `GEAR_ONLY` wrote the five Horde sets and the five
`_alliance` sets. `PHASE=1 phase_gear.py warlock` moved all 13 requests
(duty variants included), and `race_gear.py ... --write` the Human and Gnome rows. Gnome rotations are still paired on the
preset's gear (its warning, as before).

## Rotation and talents (step 6)

Spell hit stays at the cap (16.2 to 16.8%), but without the set, time-to-OOM at 180 s fell from about 194 s to 174 s
(Destruction) and 177 s (Shadow Bolt), and Demonology sits at 191 s. So all three got a talent search (`rotopt -template
warlock -settings <request> -durs 180 -talent-search -iters 2000`, Demonology `-require suppression`) and a knob search
(`-durs 120,180,300 -iters 3000 -confirm-iters 10000`, knobs from `warlock_presets.sh`). Talents came back identical.
The best knob steps were inside noise (Demonology `prepullAt=3` +0.7/+0.4/+0.2, Shadow Bolt +0.5/+0.2/+0.2,
Destruction `corruptionMinTime=12` +0.2/+0.1/0.0). Nothing changed. Baselines 120/180/300 s: Demonology
1055.7/1037.4/1007.3, Destruction 1020.8/1011.0/988.6, Shadow Bolt 980.1/969.9/948.4.

Pre-existing, not changed: the Destruction and Fire request rotations gate a cooldown on Eye of the Beast's (13968)
time to ready, but neither build wears it (both wear Chained Essence of Eranikus and 272438, as on Dec 10). The
Shadow Bolt and Demonology rotations reference 10455, which is worn. The rotations want regenerating from the template
(`withRealTrinket`) at some point.

## Flagged picks

- **Deepburn Mantle** (278946, shoulder, ilvl 72; Affliction, Shadow Bolt, Demonology, Destruction): no known source.
  Tagged `doubtful` in phase0_content.json ("Forever raid loot by its item ID and item level 72").
- **Gloves of Distant Self** (278971, all five) and **Signet of Darkhallow** (278981, all five): Barrow Deeps, boss not known.
- **Crown of the Hollow Queen** (278615, Barrow Deeps, Chillhowl), **Robe of Withered Boughs** (278236) and **Decayer's
  Drape** (278270, Hyjal Summit, Ancient of Decay): sourced, no flags.
- **Chained Essence of Eranikus**: use counted, as before. No pick has an unmodelled effect or Classic stats.
- New content tags: Deepburn Mantle and Footpads of Final Judgment (doubtful, no source), Gloves of Distant Self, Bracers
  of the Unmade King, Cloak of Wild Majesty, Pyric Caduceus (it appeared in an Alliance top 5).

## Goldens and hashes

`go test --tags=with_db ./sim/warlock/...` passes unchanged (the tests wear synthetic sets). `report_hashes.txt`: the 13
warlock lines moved (all five builds and their duty variants), nothing else.

## Run notes

- Parallel starts race on rewriting `item_pool.json` (jq read a half-written file: two runs died at start). Stagger them
  by a minute or more.
- A full Phase 1 warlock run takes 1.5 to 2 h with four at once, past the background tool's 2 h limit (two were killed
  after writing their lists). Run them detached (`setsid nohup`).
- `tools/audit/gear/phase0_check.py --phase 1` crashes on the healer table (`float('-')` in heal_tables), not on the warlock rows.
