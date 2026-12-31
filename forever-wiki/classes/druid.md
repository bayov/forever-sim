# Druid

Source: wowforevertalents.com dataset (BlizzCon 2026 footage overlaid on Classic Era 1.15.9 client tables), data version 2026-09-13/14. See [../README.md](../README.md) for caveats. Numbers on new talents were read off level 38 demo characters, so absolute damage and mana values are not level 60 values.

Talents: 52 total, 15 new, 23 changed, 14 unchanged (verified).

Row N needs 5*(N-1) points spent in that tree. Row 1 is the top row. Rows 3, 4, 5 and 7 hold the 11, 16, 21 and 31 point talents.

Warning on multi-rank NEW and CHANGED talents: the footage showed rank 1 only. The dataset scaled the other ranks linearly from rank 1, which sometimes produces nonsense (for example Maelstrom Weapon rank 5 reading 'stacks up to 25 times'). Treat rank 1 as observed and the rest as a guess until the beta client is out. The [ranks 2+ unverified] tag marks every multi-rank new or changed talent. Read the Note line, it says when a higher rank was actually seen on a BlizzCon slide.

Update 2026-10-12: every multi-rank talent below that is still in the tree was checked against the client's per-rank curves (TraitDefinitionEffectPoints and CurvePoint, build 1.60.1.70338) and the sim's per-rank values match them, so those are marked [ranks settled by the 70338 trait curves]. Talents marked [not in client 70338] are no longer in the tree; the current tree is in the "Beta client 1.60.1.70338" section.

## Balance rework, hotfix push 114344 (2026-11-25)

Blizzard's "Balance Druid Adjustments - November 25" (us.forums.blizzard.com t/2429007) reached the launch realms as server hotfix push 114344 on client 1.60.1.71139 (wago.tools hotfixes, region 91, 59 enUS rows; the client's own Trait tables are unchanged). `tools/forever_talents/client/druid.json` is generated from `1.60.1.71139+hf`. The tree keeps its shape: the renamed talents sit on their old squares, so talent strings keep their positions, but Improved Starfire has 2 ranks.

- **Starlight Wrath** (16814, was Improved Wrath): 0.1 sec a point off Wrath and Starfire (cast time row 695185's class mask 1 -> 5), 10% a point off Wrath's mana cost.
- **Moon and Stars** (16821, was Improved Moonfire): its Moonfire crit and damage, plus a 50 / 100% chance that a hit taken doesn't push back Starfire (row 1375503, aura 108 misc 9; curve 129045).
- **Improved Starfire** (16850): 2 ranks, an 8 / 15% chance to stun (curve 109039). Its cast time row 695079 is a dummy now.
- **Eclipse** (408248): also 7 / 13 / 20% crit on Wrath at all times (row 1375522, aura 107 misc 7, curve 129042).
- **Dreamstate** (408258, on Moonfury's square, 5 ranks): an Innervate cast on someone else gives the druid 20% a point of its effect (curve 85335). Moonfury's 2% a point Arcane and Nature damage is gone.
- **Moonkin Form**: 10% more Arcane and Nature damage while in the form (24905's row 1375519, aura 79 misc 72).

The sim has all six (`sim/druid/talents.go`, `forms.go`, `innervate.go`). The Level 60 Balance and Balance Wrath presets are both `5532220115001301--555203` now: Improved Starfire and Dreamstate do no damage, so their 10 points go to Genesis 5 and Moonglow 3 (Moonkin Form needs 30 points above it) and to Heart of the Wild 5 and Reflection 2.

## Client 1.60.1.70753 and the November 2 development notes (2026-11-03)

Client 70753 bakes the 2026-10-30 hotfix's tree into its own tables (the druid tree below is unchanged) and adds Poised. Blizzard's notes of 2 November (post 9) also raise the cat's and Balance's damage, but none of those values is in the client, Wowhead or a hotfix yet; under standards 37 the sim takes the notes' numbers (gated under Forever, `sim/druid/tuning_70753.go`). The ledger is `orchestration/round_70753/druid.md`.

- **Poised** (passive 1328829, level 32; buff 1328827): at full Energy out of combat, the next Claw, Shred, Rake, Rip, Ferocious Bite, Ravage, Pounce or Cower costs 10 less (aura 107 misc 14 bp -10, one charge, no end). The sim gives one charge at the pull at full Energy (`sim/druid/poised.go`). The Level 60 opener is a Clearcast Ravage, which is free already and uses the charge up.
- **Notes-only values:** Shred 200% weapon damage (client 155%), Claw 140% (110%), Ravage 435% (350%); Rip, Rake, Ferocious Bite and Pounce base points and attack power part ×1.25 (Bite's damage a point of extra Energy unchanged); Starfire base damage ×1.40; Rend and Tear 3% a point (2%; `tools/forever_talents/notes/druid.json` carries the tooltip).
- Already in the sim from the hotfix: Ferocious Bite's new rank 1 at 24, Genesis and Naturalist 2% a point, Leader of the Pack and Moonkin Aura all crit and exclusive, Predatory Discipline, Shifting Power at 8 sec, Berserk gone, Heart of the Wild and Furor swapped, Reflection and Subtlety swapped.
- Bear and healer lines (Lacerate as a talent, Primal Bite, Bear Form threat 115%, Bloom, Swiftmend, Wild Growth) are the tank and healer sims'.

The presets, re-searched on 70753 with the round's race base stats (gear fixed, the generic boss, 180 ± 20 sec, 20,000 iterations, seed 1; seed 1000003 within 0.7). The talent searches (180 sec) and the knob searches (120, 180 and 300 sec together) kept every build's talents and rotation:

| Build | Talents | 120 s | 180 s | 300 s | 180 s before |
|---|---|---|---|---|---|
| Feral (Night Elf) | `05002-53200032023012125001-05502` | 1142.4 | 1131.1 | 1116.8 | 942.5 |
| Feral, Faerie Fire duty | the same | 1137.5 | 1127.8 | 1114.2 | 939.3 |
| Balance (Night Elf) | `5232220115501351--505003` | 954.1 | 951.5 | 942.1 | 892.3 |
| Balance, Faerie Fire duty | the same | 914.8 | 914.8 | 908.2 | 858.6 |
| Balance Wrath (Night Elf) | `5502220115501351--505003` | 858.3 | 861.5 | 859.3 | 853.0 |
| Balance Wrath, Faerie Fire duty | the same | 823.9 | 829.0 | 829.4 | 820.8 |

- Feral gains 20% from the notes' cat values. Balance gains 6.6% from Starfire. The Wrath builds gain 1% (Starfire only on Clearcasting).
- Balance's talent search moved two Moonglow points into Genesis: +4.0 at 180 sec, but out of mana at 300 sec (844.0 against 941.9). Its best rotation then scores 936.0 over the three lengths against the current 948.9, so Moonglow stays.
- Races (180 sec, seeds 1 and 1000003): Night Elf is best for every build and is the best Alliance race (Feral 1131.1, Balance 951.0, Wrath 861.6). The best Horde race is Windshaper Skyborne (Feral 1113.2, Balance 949.3, Wrath 857.1), ahead of the Tauren (1105.4, 940.1, 852.0). High Order Skyborne equals Windshaper.
- A wider rotation exploration the same day added three Feral lines: EZ-Thro Dark Bomb only right after a main hand swing at 60 Energy or less (its 1 sec cast restarts the swing timer), Rake at 5 combo points too, and Shadowmeld Ravage on Clearcasting at 5 combo points too. That is +8.2 / +8.0 / +7.6 at 120 / 180 / 300 sec (1139.0 at 180 sec), and the Faerie Fire duty build now takes the bomb as well (1134.1). For Balance it added Wrath when Starfire's mana is not there, rather than waiting for the mana, and dropped the Clearcasting Starfire line: +0.9 / +0.7 / +2.0 (952.2 at 180 sec; duty 915.5). No talent variant gained.
- Windfury Totem re-tune (2026-11-15). Under the November 13 hotfixes every landed main hand melee hit rolls the totem, white or special, behind its 100 ms internal cooldown: for the cat Shred, Claw, Rake's hit, Rip's application, Ferocious Bite and Ravage; for the bear Maul, Lacerate's hit, Primal Bite, Swipe and Bash. Bleed ticks, Faerie Fire, Shifting Power and the totem's own extra swings don't. The knob search (120, 180 and 300 sec, 20,000 iterations, seeds 1 and 1000003) moved the Bite's Energy 45 -> 65: +1.7 / +2.1 / +3.2, seed 1000003 +1.9 / +2.1 / +3.3 (duty +1.0 / +1.1 / +2.0). The Feral preset also holds its main hand abilities while the totem's 100 ms cooldown runs, so they can roll it: +1.1 / +0.7 / +0.8 more (seed 1000003 +0.9 / +0.6 / +0.8), noise for the duty build. Waiting 0.1 sec after every swing was worth less (+0.7 / +0.7 / +0.5), and keeping clear of both sides of the swing less again. Talents unchanged. Feral 1186.2 at 180 sec (1183.4 before the re-tune), duty 1179.9 (1178.8). The bear's presets kept their rotations and talents (docs/tank_druid.md).

## Launch-realm hotfix to 1.60.1.70707 (2026-10-30)

The launch realms' hotfix of 30 October reworked the druid tree on build 70707 without a new client (wago.tools hotfixes, product wowf, region 91, push 113283 and its neighbours, read through `tools/sources/hotfixes.py` into the cached `1.60.1.70707+hf` tables; [foreverchanges.pro](https://foreverchanges.pro/talents/druid) shows the same). `tools/forever_talents/client/druid.json` is that tree, and the sim follows it since 2026-11-01. It supersedes the sections below wherever they disagree; every druid talent string changed.

Feral Combat (20 talents):

- Berserk (417141) and Improved Shifting Power (1322670) are out of the tree.
- Shifting Power moves to row 7, third column, under Predatory Discipline, with an 8 sec cooldown (SpellCooldowns 1322605, 16000 -> 8000 ms). Still 40 Energy for 55% of base mana: the energize is effect 1's base points; the tooltip asks for `$s2` and shows "?", and foreverchanges.pro gives 40.
- Predatory Discipline (new, row 4, third column, 1328613): "Your Ferocious Bite ability no longer converts extra Energy into damage, but still deals extra damage based on your excess Energy." Its one effect is a dummy aura with base points 20 that the server reads; the tooltip names no number. The sim reads it literally, as wowsims/forever does: the Bite deals its rank's damage a point of extra Energy as before (2.5 at 60) and spends only its 35 Energy (`sim/druid/ferocious_bite.go`, report assumption `druid_predatory_discipline`, one value).
- Lacerate is a row 4 talent under Savage Fury (1328617; a new rank 1, 20 damage over 15 sec, and a trainer rank 2 at 34, the old ranks becoming 3 to 5). Bear only; simmed since 2026-11-03 (below, The bear).
- Primal Bite moves to row 7 under Leader of the Pack, 3 ranks at 40 / 50 / 60: plus 42 / 62 / 77 (was 26 / 38 / 59 / 77 from 25). Bear only.
- Furor moves to Feral row 1 (third column) and Heart of the Wild to Restoration row 1, with their values. Predatory Strikes moves to row 4 column 1, Rend and Tear to row 6 column 1 (still under Predatory Strikes), Natural Reaction to row 6 column 4.
- Leader of the Pack: 3% crit of every kind for the party or raid (see the Moonkin Form line below for the stacking).
- Ferocious Bite (a trainer spell): a new rank 1 at 24 (1328618), 33 to 43 damage with 1 combo point up to 129 to 139 with 5, and 0.6 damage a point of extra Energy. The old ranks become ranks 2 to 6 with their rows unchanged (1.0 to 2.7 a point of extra Energy), so a level 60 Bite (22829, rank 5; rank 6 is an Ahn'Qiraj book) is the same.

Balance and Restoration:

- Genesis: 2% a point more periodic damage and healing, 10% at 5 (was 1% a point; TraitDefinitionEffectPoints curves 85325 and 97153).
- Naturalist: 2% a point more damage of every school, 10% at 5 (was 1%), and its cast time cut covers Wild Growth too.
- Wild Growth has a 3 sec cast (SpellMisc CastingTimeIndex 14; Naturalist brings it down to 2.5 sec). Bloom (new, 1328621) takes Gift of the Earthmother's place: an expiring Rejuvenation or Regrowth heals for 100% of Spirit, 50% if dispelled. Reflection and Subtlety swap rows (Reflection row 2, Subtlety row 3). Swiftmend's tooltip only changed wording. None of these touch a simulated build.

The presets, re-searched on these trees (2026-11-01; gear fixed, the generic boss, 180 ± 20 sec, 20,000 iterations, seed 1, seed 1000003 within 0.2; `tools/rotopt/druid_presets.sh` and the presets' comments have the searches):

| Build | Talents | 120 s | 180 s | 300 s | 180 s before |
|---|---|---|---|---|---|
| Feral (Night Elf) | `05002-53200032023012125001-05502` | 951.2 | 942.5 | 930.9 | 885.8 |
| Feral, Faerie Fire duty | the same | 944.3 | 937.3 | 926.4 | 881.9 |
| Balance (Night Elf) | `5232220115501351--505003` | 893.3 | 891.1 | 882.2 | 846.6 |
| Balance, Faerie Fire duty | the same | 857.5 | 857.7 | 851.6 | 814.7 |
| Balance Wrath (Windshaper Skyborne) | `5502220115501351--505003` | 850.4 | 855.7 | 853.2 | 806.5 |
| Balance Wrath, Faerie Fire duty | the same | 816.8 | 823.2 | 822.9 | 775.6 |

- Feral: Shifting Power is worth 127 DPS, so the cat buys the 30 Feral points above row 7 it needs: Furor 3 (it does nothing for a cat that stays in form, but Shredding Attacks' row needs 10 points above it) and Blood Frenzy 2 come in, with Natural Shapeshifter 2 for cheaper Shifting Power. The rotation: Rip at 4 combo points, Ferocious Bite at 5 with 45 Energy or more while Rip has 4 sec left (Predatory Discipline keeps the extra Energy), Shifting Power at 60 Energy or less whether a Bite is due or not, Elune's Light held for the Strength trinket (+9.4 at 180 sec over the old knobs on the new talents).
- Balance and Wrath keep their talents in the new layout and their rotations (both knob searches kept every knob); Genesis for Moonglow and Heart of the Wild for Nature's Focus lose.
- What moved them, at 180 sec: Genesis and Naturalist at 2% a point, +55.3 Feral, +44.5 Balance, +49.2 Wrath; Predatory Discipline's literal reading +27.5 Feral; Berserk's removal cost the old Feral build 18.1. Subtlety 3 (a must-take) now costs Balance 12.6 against Genesis 5 and the Wrath build 3.0 against Heart of the Wild 3.
- Races (standards 29): Night Elf stays best for Feral (Skyborne 930.5, Tauren 923.4) and Balance (Skyborne with its own rotation 889.7, Tauren 881.3), Windshaper Skyborne for the Wrath build (Night Elf 853.2, 853.7 with Elune's Light).
- The raid sim's Feral tank (`-5522030202310212551-055`) and Restoration druid (`05302001--5053025153113051`) presets are their old talents in the new layout; the tank's Berserk point went to Lacerate (docs/raid_sim.md).

## Beta client 1.60.1.70338 (2026-10-12)

The druid tree and spells from the newest beta client on [wago.tools](https://wago.tools/db2) (TraitNode, TraitNodeEntry, TraitDefinition and TraitEdge for the tree, TraitDefinitionEffectPoints and the curves behind it for every rank, SpellEffect, SpellMisc, SpellPower, SpellCooldowns and SpellLevels for the spells), checked against [foreverchanges.pro](https://foreverchanges.pro/talents/druid)'s talent calculator for the same build. `tools/forever_talents/client/druid.json` and the sim follow it, so the BlizzCon text below is superseded where it differs.

Talent tree changes against the BlizzCon data (and the hyjal.cc tree for build 69876):

- Feral row 3 is Shredding Attacks (3 ranks, 6 / 12 / 18 Energy off Shred), Savage Fury, Feral Charge and Sharpened Claws. Row 4 is Shifting Power, Primal Bite, Predatory Strikes and Blood Frenzy. Row 5 is Improved Shifting Power, Leader of the Pack and Natural Instinct. Row 6 Natural Reaction and Rend and Tear, row 7 Berserk.
- Mangle, Primal Fury, Predatory Instincts and King of the Jungle are gone. Primal Bite (the old Mangle, bear only: 20 Rage, 100% weapon damage plus 26 to 77 by rank, 6 sec cooldown) takes Mangle's place, Blood Frenzy is Primal Fury (50 / 100% to gain 5 Rage on a bear crit, and the same chance of an extra combo point on a crit from a combo point builder), Natural Instinct is Predatory Instincts (10 / 20% more crit damage bonus on the melee abilities, plus 12 / 25% of Intellect as spell healing).
- Shifting Power (new, needs Shredding Attacks 3/3): Cat Form only, turns 55% of base mana into 40 Energy, 16 sec cooldown, 1 sec global cooldown. Natural Shapeshifter takes 10% a point off its cost. Improved Shifting Power (new, 2 ranks) takes 4 sec a point off the cooldown. It can't be cast at full Energy (development notes, 8 October, build 1.60.1.70291). Wolfshead Helm adds 5 Energy to it (spell 1310990: 20 in build 70170, 5 since 70291) and, under Forever, nothing to the shift into Cat Form. It replaces powershifting, which Forever's Furor ends (shifting into Cat Form gives back 20% a point of the Energy we left with, plus 2 Energy a point a second out of form, up to 20 a point).
- Berserk: Claw, Rake, Shred, Ravage and Pounce get 100% more crit chance for 15 sec, 3 min cooldown, off the global cooldown. Primal Bite hits 3 targets with no cooldown.
- Tiger's Fury is gone: "Tiger's Fury: (Removed.) This has been replaced with a new Feral-specific talent called Shifting Power." (Blizzard's class deep dive; the 1 October beta development notes list it as removed). The client (1.60.1.70338) still has spell 5217 (15% more Physical damage for 6 sec, 30 sec cooldown, free), but its SkillLineAbility row has AcquireMethod 3, like the talent-granted Berserk and Shifting Power, and no talent grants it, so no trainer teaches it. The sim leaves it out under Forever (24.9 DPS on the Feral preset). King of the Jungle's 60 Energy on it is gone with the talent.
- Every rank of every talent is in the client now. The values the BlizzCon data guessed that were wrong: Moonglow 8 / 17 / 25% off every damage spell, Improved Moonfire 5 / 10% damage, periodic damage and crit, Nature's Majesty 2 / 4% crit, Moonfury 2% a point on all Arcane and Nature damage, Eclipse 0.17 / 0.33 / 0.5 sec off each of the next 2 Starfires a Wrath gives (4 charges at most, 15 sec), Feral Instinct 10 / 20 / 30% Swipe damage, Heart of the Wild 2% Intellect and Cat Form Strength a point, Reflection 17 / 33 / 50% regen while casting, Living Spirit 5% Spirit a point, Naturalist 1% damage a point.
- Nature's Grace is now 10% cast speed and 10% off the Balance spells' global cooldown for 3 sec after a spell crit that is not periodic (1.12 took 0.5 sec off the next cast). The crit's damage grants it, so a Wrath's when the bolt lands, and the buff comes a spell batch after it: a cast's time is fixed when it starts, so the cast that starts as the crit lands, as the one behind a Starfire does, is not hasted (wowsims/forever e003c2dca9: a Forever combat log of 409 Wrath and 123 Starfire casts shows the buff 0-33 ms after the crit's damage). In the sim since 2026-10-23; before, a Wrath crit gave it as the cast finished and any crit at once, which hasted the next cast (Balance -10.3 DPS, the Wrath build -9.7).
- Moonkin Form costs 35% of base mana, gives the raid 3% crit with spells and attacks, not stacking with Leader of the Pack (the launch realms' hotfix push 113283 on client 1.60.1.70707, 2026-10-31; the stacking is a user ruling of 2026-11-01. Client 70425 had 3% spell crit only, and 70338 the same all-crit party aura as now), and makes Omen of Clarity proc twice as often with half its 10 sec cooldown. Omen of Clarity is a baseline passive from level 20 and procs from spells too, any druid spell that lands, caster Faerie Fire among them though it deals no damage (wowsims/forever 1a2f22fe3f: their logs list Faerie Fire in 23 of 365 procs, their issue #225), but not Faerie Fire cast in Cat, Bear or Dire Bear Form (development notes, 15 October; a51a807bf4). Clearcasting does not make Faerie Fire free: 16870's class mask leaves it out. The chance is the server's, the client has none. The sim keeps 2 procs a minute on melee hits, white hits and specials both at the swing speed (1.0 sec in Cat Form): rolling specials at the equipped weapon's speed, as 1.12 did, "is a game bug fixed in the next beta build" (wowsims/forever ca7b3ab462, their issue #225; in the sim since 2026-10-23, 8.5 to 6.2 Clearcasts a 180 sec fight on the Feral preset, -10.4 DPS).

Spell values at level 60 (1.12 in brackets):

- Wrath rank 8: 92 to 102 Nature (248 to 277), 120 mana (180), 2 sec, 57.1%. The sim deals 8.5% more (99 to 111), half of what would bring it to the level 30 rank's share of Era, as if 70291's retune of ranks 1 to 5 reached it (the user's ruling on the report assumptions, 2026-10-15).
- Starfire rank 7: 350 to 412 Arcane (496 to 584), 340 mana, 3.5 sec, 100%. Rank 6 313 to 370.
- Moonfire rank 10: 129 to 150 (195 to 228) and 60 a tick for 12 sec (384 over 12 sec), 375 mana, 15% and 13% a tick on every rank.
- Insect Swarm rank 5: 31 a tick for 12 sec, 186 (324), 160 mana, 15.8% a tick. It is a Balance talent now (row 4).
- Hurricane rank 3: 132 a tick (134), no cooldown (1 min). Each wave is a direct-damage spell of its own (1278965, 1278968, 1278759) that rolls to hit (in the sim since 2026-10-23) and crits at the druid's spell crit for x1.5, x2.0 with Vengeance 5/5, as in wowsims/forever (in the sim since 2026-12-31, user ruling: Forever's Warcraft Logs of Dec 18 to 29 have 1278759 crit 21.9% [20.4, 23.3] of 36,265 hits by 31 druids, about their Starfire's crit; the sim had them never crit before, from the rows' missing PERIODIC_CAN_CRIT, which only periodic auras need). Its crits give no Nature's Grace (0 of 3,921 lone Hurricane crits).
- Shred rank 5: 155% weapon damage (225%) on the weapon damage plus 80, so 124 extra. The tooltip still says "plus 180", 1.12's 80 times 2.25. 60 Energy.
- Claw rank 5: 110% weapon damage plus 115 (100%). Rake rank 4: 61 and 34 a tick for 9 sec (58 and 32). Rip rank 6: 15 plus 25.5 a combo point a tick for 12 sec (17 plus 28). Ferocious Bite rank 5 is unchanged.
- Rake's ticks gain 5.5% of attack power each, every rank, read when the tick lands; the initial hit gains none. The client has no coefficient (the deep dive says "Rake: Now gains increased damage from Attack Power"); 0.055 is wowsims/forever's fit to testers' rank 1 ticks at 136, 162, 217 and 237 attack power ("Aus and Chalkie, Rake and swipe AP scaling tests, 2026-10-01", their PR #149), in the sim since 2026-10-23.
- Ravage rank 4 (9867, level 58): 350% weapon damage (385%) on the weapon damage plus 98, so 343 extra; ranks 1 to 3 are 42, 62 and 78 at 32, 42 and 50. 60 Energy, 80% back on a miss, 1 combo point. It needs stealth and the target's back, and can't be dodged, parried or blocked (Attributes[0] 0x200000). Its class mask gets Clearcasting, Berserk and Natural Instinct, not Savage Fury or Shredding Attacks; Rend and Tear (a dummy on the melee abilities) and Blood Frenzy (a combo point builder) count it. The cat uses its weapon, as for Shred. In the sim since 2026-10-23 (wowsims/forever's ravage.go, 6326d4369a for the undodgeable hit).
- Prowl (5215, 6783, 9913): off the global cooldown, 10 sec cooldown, 30% slower, stops auto attack, and out of combat only (Attributes[0] 0x10000000). The sim has it (since 2026-10-23) but never casts it: the fight is in combat from the pull, and no class starts it in Prowl (orchestration/standards.md item 13). A Night Elf's Shadowmeld in combat counts as stealth, so Shadowmeld into Ravage is the only Ravage in the sim ([racials.md](../racials.md)). Pounce isn't in the sim.
- Rip gives back 80% of its cost on a miss, dodge or parry (every rank carries ATTR_EX_1_DISCOUNT_POWER_ON_MISS, 0x8000000; in the sim since 2026-10-23). Ferocious Bite carries the flag too: a missed, dodged or parried Bite gives back 80% of its 35 Energy and keeps the extra Energy and the combo points (in the sim since 2026-11-15, wowsims/forever 0384d8f98c). The user's live logs of Oct 21 to Dec 8 settled it on 2026-12-09: 90 of 111 readable avoided Bites cost exactly 7 Energy net, and 82 of the 96 next Bites had 1 to 5 combo points. From 2026-10-23 to 11-15 the sim refunded nothing, from a beta report on wowsims/forever PR #149 ("a failed Bite leaves zero energy", their c742250b22).
- Each Rip tick reads attack power and the damage modifiers when it lands; the combo points are kept from the cast (wowsims/forever's rip.go, in the sim since 2026-10-23). Natural Instinct's crit damage bonus covers Rip's ticks (its class mask, 1223242, takes in Rip).

Relics: Idol of the Dream (220606) makes Rip 2 sec longer, a seventh tick (446212). Talons of Wrath (249441) gives back 35 mana on half the Wrath casts (1248996). Mystic Mushroom (249396) gives 5% Spirit (1248751). Feralheart Raiment's 4 piece only procs when struck (27781, ProcFlags 0x28). Haruspex's Garb (set 479) gives 4 mana every 5 sec at 2 pieces, 5 sec of Faerie Fire at 3 and 3% Starfire crit at 5. Since 2026-10-24 every Level 60 Feral preset takes Feral Swiftness 2 and every Balance preset Subtlety 3 (must-take talents, standards 26; 0.1 and 6.1 DPS at 180 sec). The Level 60 Feral presets wear Idol of the Dream (3.0 ahead of Howling Idol at 180 sec, 2026-10-23), the Balance presets Swarming Idol (Talons of Wrath and Mystic Mushroom are 3.3 to 3.7 behind).

The Level 60 Feral rotation keeps Rake up since the 2026-10-23 changes (Rake's ticks gain attack power and Rend and Tear, Omen at the swing speed): 38 to 42 DPS ahead of no Rake at every fight length, with Ferocity 5 for the cheaper Rake and Shred and Rip at 5 combo points with the idol's longer Rip. The druid fishes for Clearcasting before the pull (standards 13), and a Night Elf's Shadowmeld into Ravage spends it, so the Night Elf is the best Feral race again (5.2 ahead of the Tauren at 180 sec).

Forever's crafted level 60 druid sets (item sets 2114 and 2115, leather head, shoulders, chest, hands, legs and feet): Grovekeeper Eclipse gives 1% hit (2), Nature's Grasp's cooldown 15 sec shorter (3), 21 spell damage against Demons (4) and 3 sec more Insect Swarm (5). Grovekeeper Ferocity gives 1% attack and cast speed (2), Hibernate in Cat Form (3), 36 attack power against Demons (4) and 1 sec off Shifting Power's cooldown (5). The pieces carry no stats in the client yet.

Shapeshift forms under Forever (Blizzard's World of Warcraft: Forever class deep dive, Druid; the client, 1.60.1.70338, gives Cat and Bear Form 1000 and 2500 ms swings and flags Cat, Bear and Moonkin Form CanUseItems):
- Cat, Bear and Dire Bear Form auto attack with the equipped weapon's DPS, at 1.0 sec (cat) or 2.5 sec (bear), and abilities that deal weapon damage use the same values. In the sim the cat swings its weapon's DPS times 1.0 sec, 20% either side (sim/druid/forms.go GetCatWeapon), worth 16.4 DPS on the Feral preset over the 1.12 paw. The flat damage of weapon enchants (Striking, Impact) and stones goes on each swing whole, after the scaling, as wowsims/forever has it (b5d2e0b992, a560405a65; in the sim since 2026-10-23, when a stone's 8 was 8 / 3.5 a swing on a 3.5 sec weapon and the enchants were lost). Bear Form isn't in the sim.
- Weapon enchants and procs work in form, including weightstones, sharpening stones, Crusader and Windfury Totem (sim/core/consumes.go weaponEffectsWork). Dense Weightstone is worth 18.1 to the cat at 180 sec since its 8 damage goes on each swing whole (4.9 before 2026-10-23; Elemental Sharpening Stone was 9.5, measured before that, but its plans only drop in Molten Core), a raid Windfury Totem 13.3 in place of Grace of Air (the Feral preset's melee group has it, as the warrior's and rogue's do).
- Potions and almost all similar consumables can be used in form without leaving it, and druids can drink Rage potions and Thistle Tea (sim/core/character.go canUseItemsInForm, sim/druid/thistle_tea.go). Thistle Tea is worth 12.2 to the cat, the Mighty Rage Potion's Strength 6.3. Most Engineering bombs still can't be used in form; the new SAF-T and EZ-Thro recipes can (their rows lack SPELL_ATTR0_NOT_SHAPESHIFTED). Since 2026-10-23 the sim has EZ-Thro Dark Bomb and EZ-Thro Thorium Grenade, which a druid throws in form and without Engineering.
- Racials (Shadowmeld, War Stomp, Walk on Air), Faerie Fire, Barkskin and Nature's Grasp can be used in form. The Level 60 Feral rotations put Shadowmeld into Ravage ahead of Shred for a Night Elf: on Clearcasting, or in the last 10 sec with 60 Energy (1.6 a 180 sec fight). That is +8.8 DPS on the Night Elf preset at 180 sec (776.3 to 785.1, 20,000 iterations, seed 1), which puts the Night Elf ahead of the Tauren (781.8). Ravage whenever Shadowmeld is up gains only +5.0: a free Ravage saves 60 Energy where a free Shred saves 42. Moonkin Form can cast every non-healing spell. Berserk works in Cat and Bear Form.
- Faerie Fire (Feral) doesn't exist under Forever (no client rows for 16857 and 17390 to 17392; foreverchanges.pro: "Not in Forever"). Ferals cast the caster Faerie Fire (9907 in the logs) from Cat or Bear Form, where the form passives make it free with a 6 sec cooldown, and Cat Form gives it a 1 sec GCD (1.5 in Bear Form): 505 armor for 40 sec. It doesn't reset the swing timer under Forever (development notes, 1 October, build 1.60.1.70170; the client dropped the auto attack reset, InterruptFlags 8, from the caster ranks), and the logs agree: cats' swings kept their schedule after 606 casts against 9 restarted (2026-12-30). Until 2026-10-23 the sim still reset it for a caster or Moonkin Form Faerie Fire. Forever's Faerie Fire and Curse of Recklessness share the minor armor slot (standards 20). The Faerie Fire duty presets (standards 23) keep it up: 31.5 DPS at 180 sec for Balance, 29.4 for the Wrath build, 5.2 for the cat.

## Spellbook changes (trainer abilities)

6 of 53 trainer abilities confirmed from footage. Abilities not listed below are either verified unchanged or still Classic placeholders (unverified).

### New abilities

- **Revive** (restoration)
  - Returns the spirit to the body, restoring a dead target to life. Cannot be cast when in combat. Exact values not yet captured from footage.
  - Note: Out-of-combat resurrection, Rank 3 known by level 38. Tooltip not yet captured.
- **Omen of Clarity** (balance, Passive)
  - Your spells and attacks have a chance to grant you Clearcasting, reducing the Mana, Rage, or Energy cost of your next damage or healing spell or offensive ability by 100%. Clearcasting is not consumed by Wrath or by spells or abilities that cost no resources.
  - Note: A Restoration talent in Classic, in Forever it is a baseline passive listed in the Balance tab.

### Changed abilities

- **Enrage** (feral-combat, Level 12, Instant, 1 min cooldown)
  - Instantly generates 10 Rage and another 20 Rage over 10 sec, but reduces base armor by 27% in Bear Form and 16% in Dire Bear Form. The druid is considered in combat for the duration.
  - Classic: Generates 20 rage over 10 sec, but reduces base armor by 27% in Bear Form and 16% in Dire Bear Form. The druid is considered in combat for the duration.
  - Note: Now grants 10 Rage instantly on top of the 20 Rage over 10 sec.
- **Tiger's Fury** (feral-combat, Level 24, 30 Energy, Instant, 1 sec cooldown)
  - Increases damage done by 40 for 6 sec.
  - Note: Listed without a rank at level 38, where Classic shows Rank 2, appears to be a single-rank ability now. Values not yet captured.
- **Wrath** (balance, Level 38, 80 Mana, 30 yd range, 2 sec cast)
  - Causes 38 to 43 Nature damage to the target.
  - Classic: Causes 249 to 277 Nature damage to the target.
  - Note: The Rank 6 tooltip on a level 38 druid read 80 Mana, 2 sec cast, 38 to 43 damage, where Classic Rank 6 costs 125 Mana for 149 to 167 damage. Other ranks not seen.

### Removed abilities

- **Cure Poison** (restoration, Level 14, 16% of base mana, 30 yd range, Instant)
  - Cures 1 poison effect on the target.
  - Note: Not in the level 38 demo druid's Restoration tab, which shows every other Classic spell of that level, Abolish Poison is present.

### Not yet verified (Classic text assumed)

Bear Form, Demoralizing Roar, Growl, Maul, Bash, Aquatic Form, Swipe, Cat Form, Claw, Prowl, Rip, Shred, Rake, Dash, Challenging Roar, Cower, Faerie Fire (Feral), Travel Form, Ferocious Bite, Ravage, Track Humanoids, Frenzied Regeneration, Pounce, Dire Bear Form, Feline Grace, Healing Touch, Mark of the Wild, Rejuvenation, Regrowth, Rebirth, Remove Curse, Abolish Poison, Insect Swarm, Tranquility, Innervate, Gift of the Wild, Moonfire, Thorns, Entangling Roots, Teleport: Moonglade, Faerie Fire, Hibernate, Nature's Grasp, Starfire, Soothe Animal, Hurricane, Barkskin

## Talents

### Balance

17 talents, 6 new. 31-point talent: Moonkin Form.

#### Row 1 (0 points)

- **Improved Wrath** (5 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the cast time of your Wrath spell by 0.1 sec and its Mana cost by 10%.
  - Rank 2: Reduces the cast time of your Wrath spell by 0.2 sec and its Mana cost by 20%.
  - Rank 3: Reduces the cast time of your Wrath spell by 0.3 sec and its Mana cost by 30%.
  - Rank 4: Reduces the cast time of your Wrath spell by 0.4 sec and its Mana cost by 40%.
  - Rank 5: Reduces the cast time of your Wrath spell by 0.5 sec and its Mana cost by 50%.
  - Classic (5 ranks):
    - Rank 1: Reduces the cast time of your Wrath spell by 0.1 sec.
    - Rank 2: Reduces the cast time of your Wrath spell by 0.2 sec.
    - Rank 3: Reduces the cast time of your Wrath spell by 0.3 sec.
    - Rank 4: Reduces the cast time of your Wrath spell by 0.4 sec.
    - Rank 5: Reduces the cast time of your Wrath spell by 0.5 sec.
- **Genesis** (5 ranks, column 3) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the periodic damage and healing done by your spells and abilities by 1%.
  - Rank 2: Increases the periodic damage and healing done by your spells and abilities by 2%.
  - Rank 3: Increases the periodic damage and healing done by your spells and abilities by 3%.
  - Rank 4: Increases the periodic damage and healing done by your spells and abilities by 4%.
  - Rank 5: Increases the periodic damage and healing done by your spells and abilities by 5%.
  - Note: Replaced a missing zamimg file (spell_arcane_natureguardian) with the WotLK Genesis icon.

#### Row 2 (5 points)

- **Moonglow** (3 ranks, column 1) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the Mana cost of your spells by 3%.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Classic (3 ranks):
    - Rank 1: Reduces the Mana cost of your Moonfire, Starfire, Wrath, Healing Touch, Regrowth and Rejuvenation spells by 3%.
    - Rank 2: Reduces the Mana cost of your Moonfire, Starfire, Wrath, Healing Touch, Regrowth and Rejuvenation spells by 6%.
    - Rank 3: Reduces the Mana cost of your Moonfire, Starfire, Wrath, Healing Touch, Regrowth and Rejuvenation spells by 9%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Moonfire** (2 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the damage and critical strike chance of your Moonfire spell by 5%.
  - Rank 2: Increases the damage and critical strike chance of your Moonfire spell by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage and critical strike chance of your Moonfire spell by 2%.
    - Rank 2: Increases the damage and critical strike chance of your Moonfire spell by 4%.
    - Rank 3: Increases the damage and critical strike chance of your Moonfire spell by 6%.
    - Rank 4: Increases the damage and critical strike chance of your Moonfire spell by 8%.
    - Rank 5: Increases the damage and critical strike chance of your Moonfire spell by 10%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Nature's Majesty** (2 ranks, column 3) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your critical strike chance with spells and melee attacks by 2%.
  - Rank 2: Increases your critical strike chance with spells and melee attacks by 4%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Nature's Reach** (2 ranks, column 4) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the range of your offensive Balance spells by 10% and increases the chance for all your spells and attacks to hit by 2%.
  - Rank 2: Increases the range of your offensive Balance spells by 20% and increases the chance for all your spells and attacks to hit by 4%.
  - Classic (2 ranks):
    - Rank 1: Increases the range of your Wrath, Entangling Roots, Faerie Fire, Moonfire, Starfire, and Hurricane spells by 10%.
    - Rank 2: Increases the range of your Wrath, Entangling Roots, Faerie Fire, Moonfire, Starfire, and Hurricane spells by 20%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 3 (10 points)

- **Improved Entangling Roots** (3 ranks, column 1) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the damage done by your Entangling Roots spell by 25%, and its victims can take up to 25% more damage without interrupting the effect.
  - Rank 2: Increases the damage done by your Entangling Roots spell by 50%, and its victims can take up to 50% more damage without interrupting the effect.
  - Rank 3: Increases the damage done by your Entangling Roots spell by 75%, and its victims can take up to 75% more damage without interrupting the effect.
  - Note: Higher-rank values taken from the nikftw dataset.
- **Nature's Splendor** (1 rank, column 3) [NEW]
  - Requires: Nature's Majesty (2/2)
  - Increases the duration of your Moonfire and Rejuvenation spells by 3 sec, your Regrowth spell by 6 sec, and your Insect Swarm spell by 2 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Balance of Nature** (5 ranks, column 4) [NEW] [not in client 70338]
  - Rank 1: Each time you cast a Nature spell, your next Arcane damage spell within 10 sec deals 1% increased damage. Each time you cast an Arcane spell, your next Nature damage spell within 10 sec deals 1% increased damage.
  - Rank 2: Each time you cast a Nature spell, your next Arcane damage spell within 10 sec deals 2% increased damage. Each time you cast an Arcane spell, your next Nature damage spell within 10 sec deals 2% increased damage.
  - Rank 3: Each time you cast a Nature spell, your next Arcane damage spell within 10 sec deals 3% increased damage. Each time you cast an Arcane spell, your next Nature damage spell within 10 sec deals 3% increased damage.
  - Rank 4: Each time you cast a Nature spell, your next Arcane damage spell within 10 sec deals 4% increased damage. Each time you cast an Arcane spell, your next Nature damage spell within 10 sec deals 4% increased damage.
  - Rank 5: Each time you cast a Nature spell, your next Arcane damage spell within 10 sec deals 5% increased damage. Each time you cast an Arcane spell, your next Nature damage spell within 10 sec deals 5% increased damage.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 4 (15 points)

- **Insect Swarm** (1 rank, column 1) [CHANGED]
  - Cost: 45 Mana, 30 yd range, Instant
  - The enemy target is swarmed by insects, decreasing their chance to hit by 2% and causing 55 Nature damage over 12 sec.
  - Classic: The enemy target is swarmed by insects, decreasing their chance to hit by 2% and causing 66 Nature damage over 12 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Vengeance** (5 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Requires: Improved Moonfire (2/2)
  - Rank 1: Increases the critical strike damage bonus of your Arcane and Nature spells by 20%.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Rank 4: Rank 4 values not yet captured from footage.
  - Rank 5: Rank 5 values not yet captured from footage.
  - Classic (5 ranks):
    - Rank 1: Increases the critical strike damage bonus of your Starfire, Moonfire, and Wrath spells by 20%.
    - Rank 2: Increases the critical strike damage bonus of your Starfire, Moonfire, and Wrath spells by 40%.
    - Rank 3: Increases the critical strike damage bonus of your Starfire, Moonfire, and Wrath spells by 60%.
    - Rank 4: Increases the critical strike damage bonus of your Starfire, Moonfire, and Wrath spells by 80%.
    - Rank 5: Increases the critical strike damage bonus of your Starfire, Moonfire, and Wrath spells by 100%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Starfire** (5 ranks, column 3) [unchanged]
  - Rank 1: Reduces the cast time of Starfire by 0.1 sec and Starfire has a 3% chance to stun its target for 3 sec.
  - Rank 2: Reduces the cast time of Starfire by 0.2 sec and Starfire has a 6% chance to stun its target for 3 sec.
  - Rank 3: Reduces the cast time of Starfire by 0.3 sec and Starfire has a 9% chance to stun its target for 3 sec.
  - Rank 4: Reduces the cast time of Starfire by 0.4 sec and Starfire has a 12% chance to stun its target for 3 sec.
  - Rank 5: Reduces the cast time of Starfire by 0.5 sec and Starfire has a 15% chance to stun its target for 3 sec.
  - Note: Higher-rank values taken from the nikftw dataset.

#### Row 5 (20 points)

- **Overgrowth** (2 ranks, column 1) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the maximum number of targets you may have affected by Entangling Roots by 1.
  - Rank 2: Increases the maximum number of targets you may have affected by Entangling Roots by 2.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Nature's Grace** (1 rank, column 2) [unchanged]
  - All non-periodic spell criticals grace you with a blessing of nature, increasing your spellcasting speed and reducing your global cooldown by 10% for 3 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Eclipse** (3 ranks, column 3) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Your Wrath spell reduces the cast time of your next 2 Starfire spells by 0.17 sec. Stores up to 4 charges. Lasts 15 sec.
  - Rank 2: Your Wrath spell reduces the cast time of your next 2 Starfire spells by 0.34 sec. Stores up to 4 charges. Lasts 15 sec.
  - Rank 3: Your Wrath spell reduces the cast time of your next 2 Starfire spells by 0.50 sec. Stores up to 4 charges. Lasts 15 sec.
  - Note: Higher-rank values taken from the nikftw dataset.

#### Row 6 (25 points)

- **Moonfury** (5 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the damage done by your Arcane and Nature spells by 1%.
  - Rank 2: Increases the damage done by your Arcane and Nature spells by 2%.
  - Rank 3: Increases the damage done by your Arcane and Nature spells by 3%.
  - Rank 4: Increases the damage done by your Arcane and Nature spells by 4%.
  - Rank 5: Increases the damage done by your Arcane and Nature spells by 5%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage done by your Starfire, Moonfire and Wrath spells by 2%.
    - Rank 2: Increases the damage done by your Starfire, Moonfire and Wrath spells by 4%.
    - Rank 3: Increases the damage done by your Starfire, Moonfire and Wrath spells by 6%.
    - Rank 4: Increases the damage done by your Starfire, Moonfire and Wrath spells by 8%.
    - Rank 5: Increases the damage done by your Starfire, Moonfire and Wrath spells by 10%.

#### Row 7 (30 points)

- **Moonkin Form** (1 rank, column 2) [CHANGED]
  - Cost: 283 Mana, Instant
  - Transforms the Druid into Moonkin Form. While in this form, the armor contribution from items is increased by 360% and all party members within 45 yards have their critical chance increased by 3%, exclusive with Leader of the Pack. The Moonkin cannot cast healing spells while shapeshifted. The act of shapeshifting frees the caster of Polymorph and Movement Impairing effects.
  - Classic: Transforms the Druid into Moonkin Form. While in this form the armor contribution from items is increased by 360% and all party members within 30 yards have their spell critical chance increased by 3%. The Moonkin can only cast Balance spells while shapeshifted.

The act of shapeshifting frees the caster of Polymorph and Movement Impairing effects.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

### Feral Combat

19 talents, 6 new. 31-point talent: Berserk.

#### Row 1 (0 points)

- **Ferocity** (5 ranks, column 2) [unchanged]
  - Rank 1: Reduces the cost of your Maul, Swipe, Claw, and Rake abilities by 1 Rage or Energy.
  - Rank 2: Reduces the cost of your Maul, Swipe, Claw, and Rake abilities by 2 Rage or Energy.
  - Rank 3: Reduces the cost of your Maul, Swipe, Claw, and Rake abilities by 3 Rage or Energy.
  - Rank 4: Reduces the cost of your Maul, Swipe, Claw, and Rake abilities by 4 Rage or Energy.
  - Rank 5: Reduces the cost of your Maul, Swipe, Claw, and Rake abilities by 5 Rage or Energy.
- **Heart of the Wild** (5 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your Intellect by 2%. In addition, while in Bear Form or Dire Bear Form your Stamina is increased by 4% and while in Cat Form your Strength is increased by 2%.
  - Rank 2: Increases your Intellect by 4%. In addition, while in Bear Form or Dire Bear Form your Stamina is increased by 8% and while in Cat Form your Strength is increased by 4%.
  - Rank 3: Increases your Intellect by 6%. In addition, while in Bear Form or Dire Bear Form your Stamina is increased by 12% and while in Cat Form your Strength is increased by 6%.
  - Rank 4: Increases your Intellect by 8%. In addition, while in Bear Form or Dire Bear Form your Stamina is increased by 16% and while in Cat Form your Strength is increased by 8%.
  - Rank 5: Increases your Intellect by 10%. In addition, while in Bear Form or Dire Bear Form your Stamina is increased by 20% and while in Cat Form your Strength is increased by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases your Intellect by 4%. In addition, while in Bear or Dire Bear Form your Stamina is increased by 4% and while in Cat Form your Strength is increased by 4%.
    - Rank 2: Increases your Intellect by 8%. In addition, while in Bear or Dire Bear Form your Stamina is increased by 8% and while in Cat Form your Strength is increased by 8%.
    - Rank 3: Increases your Intellect by 12%. In addition, while in Bear or Dire Bear Form your Stamina is increased by 12% and while in Cat Form your Strength is increased by 12%.
    - Rank 4: Increases your Intellect by 16%. In addition, while in Bear or Dire Bear Form your Stamina is increased by 16% and while in Cat Form your Strength is increased by 16%.
    - Rank 5: Increases your Intellect by 20%. In addition, while in Bear or Dire Bear Form your Stamina is increased by 20% and while in Cat Form your Strength is increased by 20%.
  - Note: Rank 1 from footage (2% Int, 4% Bear/Dire Bear Stam, 2% Cat Str). Ranks 2-5 use the same per-rank step as Classic (Int +2, Stam +4, Str +2 each rank).

#### Row 2 (5 points)

- **Feral Swiftness** (2 ranks, column 1) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your movement speed while in Cat Form by 15%, and increases your chance to Dodge by 2%.
  - Rank 2: Increases your movement speed while in Cat Form by 30%, and increases your chance to Dodge by 4%.
  - Note: Replaced a missing zamimg file (spell_druid_feralswiftness) with the WotLK/vanilla icon.
- **Feral Instinct** (3 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases threat caused in Bear Form and Dire Bear Form by 5% and reduces the chance enemies have to detect you while Prowling.
  - Rank 2: Increases threat caused in Bear Form and Dire Bear Form by 10% and reduces the chance enemies have to detect you while Prowling.
  - Rank 3: Increases threat caused in Bear Form and Dire Bear Form by 15% and reduces the chance enemies have to detect you while Prowling.
  - Classic (5 ranks):
    - Rank 1: Increases threat caused in Bear and Dire Bear Form by 3% and reduces the chance enemies have to detect you while Prowling.
    - Rank 2: Increases threat caused in Bear and Dire Bear Form by 6% and reduces the chance enemies have to detect you while Prowling.
    - Rank 3: Increases threat caused in Bear and Dire Bear Form by 9% and reduces the chance enemies have to detect you while Prowling.
    - Rank 4: Increases threat caused in Bear and Dire Bear Form by 12% and reduces the chance enemies have to detect you while Prowling.
    - Rank 5: Increases threat caused in Bear and Dire Bear Form by 15% and reduces the chance enemies have to detect you while Prowling.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Brutal Impact** (2 ranks, column 3) [unchanged]
  - Rank 1: Increases the stun duration of your Bash and Pounce abilities by 0.5 sec and reduces the cooldown of Bash by 15 sec.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Thick Hide** (3 ranks, column 4) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: While in Bear Form, Cat Form, Dire Bear Form, or Moonkin Form, you gain 1 additional base Armor per level and another 0.67 base Armor for each point of defense skill beyond five times your level. This amount can be further increased by multipliers from those forms.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - From Dec 7 (Blizzard 2026-12-04 class tuning, t/2438971; hotfix push 114696, 16929 effect 0 curve 85346 100 / 200 / 300, was 67 / 133 / 200): 1 / 2 / 3 base Armor a point of Defense past five times the level; the per-level part stays 1 / 2 / 3.
  - Classic (5 ranks):
    - Rank 1: Increases your Armor contribution from items by 2%.
    - Rank 2: Increases your Armor contribution from items by 4%.
    - Rank 3: Increases your Armor contribution from items by 6%.
    - Rank 4: Increases your Armor contribution from items by 8%.
    - Rank 5: Increases your Armor contribution from items by 10%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 3 (10 points)

- **Savage Fury** (2 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the damage caused by your Claw, Rake, Shred, Maul, and Swipe abilities by 5%.
  - Rank 2: Increases the damage caused by your Claw, Rake, Shred, Maul, and Swipe abilities by 10%.
  - Classic (2 ranks):
    - Rank 1: Increases the damage caused by your Claw, Rake, Maul and Swipe abilities by 10%.
    - Rank 2: Increases the damage caused by your Claw, Rake, Maul and Swipe abilities by 20%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Feral Charge** (1 rank, column 3) [CHANGED]
  - Cost: 5 Rage, 8-25 yd range, Instant, 15 sec cooldown, Feral Charge (Cat): 8-25 yd range, Instant, 30 sec cooldown
  - Charge an enemy, immobilizing them and interrupting any spell they are casting for 4 sec.

Feral Charge (Cat)
Leap behind an enemy, Dazing them for 3 sec.
  - Classic: Causes you to charge an enemy, immobilizing and interrupting any spell being cast for 4 sec.
- **Sharpened Claws** (2 ranks, column 4) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your critical strike chance while in Bear Form, Dire Bear Form, or Cat Form by 3%.
  - Rank 2: Increases your critical strike chance while in Bear Form, Dire Bear Form, or Cat Form by 6%.
  - Classic (3 ranks):
    - Rank 1: Increases your critical strike chance while in Bear, Dire Bear or Cat Form by 2%.
    - Rank 2: Increases your critical strike chance while in Bear, Dire Bear or Cat Form by 4%.
    - Rank 3: Increases your critical strike chance while in Bear, Dire Bear or Cat Form by 6%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 4 (15 points)

- **Shredding Attacks** (3 ranks, column 1) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the Energy cost of your Shred ability by 6 and reduces the Rage cost of your Lacerate ability by 1.
  - Rank 2: Reduces the Energy cost of your Shred ability by 12 and reduces the Rage cost of your Lacerate ability by 2.
  - Rank 3: Reduces the Energy cost of your Shred ability by 18 and reduces the Rage cost of your Lacerate ability by 3.
  - Classic (2 ranks):
    - Rank 1: Reduces the Energy cost of your Shred ability by 6.
    - Rank 2: Reduces the Energy cost of your Shred ability by 12.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Mangle** (1 rank, column 2) [NEW]
  - Requires: Savage Fury (2/2)
  - Cost: 20 Rage, Melee Range, Instant, 6 sec cooldown
  - Mangle the target for 100% normal damage plus 26.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Predatory Strikes** (3 ranks, column 3) [unchanged]
  - Rank 1: Increases your melee attack power in Cat, Bear, and Dire Bear Forms by 50% of your level.
  - Rank 2: Increases your melee attack power in Cat, Bear, and Dire Bear Forms by 100% of your level.
  - Rank 3: Increases your melee attack power in Cat, Bear, and Dire Bear Forms by 150% of your level.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Primal Fury** (2 ranks, column 4) [CHANGED] [not in client 70338]
  - Requires: Sharpened Claws (2/2)
  - Rank 1: Gives you a 50% chance to gain an additional 5 Rage any time you get a critical strike while in Bear Form or Dire Bear Form. In addition, your non-periodic critical strikes from Cat Form abilities that generate Combo Points have a 50% chance to add an additional Combo Point.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Classic (2 ranks):
    - Rank 1: Gives you a 50% chance to gain an additional 5 Rage anytime you get a critical strike while in Bear and Dire Bear Form.
    - Rank 2: Gives you a 100% chance to gain an additional 5 Rage anytime you get a critical strike while in Bear and Dire Bear Form.

#### Row 5 (20 points)

- **Predatory Instincts** (2 ranks, column 1) [NEW] [not in client 70338]
  - Rank 1: Increases the critical strike damage bonus of your melee abilities by 10%.
  - Rank 2: Increases the critical strike damage bonus of your melee abilities by 20%.
  - Note: Higher-rank values taken from the nikftw dataset.
- **Leader of the Pack** (1 rank, column 2) [CHANGED]
  - While in Cat Form, Bear Form, or Dire Bear Form, the Leader of the Pack increases the critical strike chance of all party members within 45 yards by 3%, exclusive with Moonkin Aura. Client 1.60.1.70425 made it a raid aura of 3% physical crit (aura 52). The launch realms' hotfix push 113283 on 70707 (2026-10-31) makes it 3% crit with everything again (aura 290), and it doesn't stack with Moonkin Aura (user ruling 2026-11-01).
  - Classic: While in Cat, Bear or Dire Bear Form, the Leader of the Pack increases ranged and melee critical chance of all party members within 45 yards by 3%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **King of the Jungle** (3 ranks, column 4) [NEW] [not in client 70338]
  - Rank 1: Tiger's Fury now instantly grants you 20 Energy.
  - Rank 2: Tiger's Fury now instantly grants you 40 Energy.
  - Rank 3: Tiger's Fury now instantly grants you 60 Energy.
  - Note: Filled the question-mark placeholder with the WotLK talent icon.

#### Row 6 (25 points)

- **Natural Reaction** (5 ranks, column 1) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your dodge chance by 1%, and gives you a 20% chance to gain 5 Rage each time you dodge.
  - Rank 2: Increases your dodge chance by 2%, and gives you a 40% chance to gain 5 Rage each time you dodge.
  - Rank 3: Increases your dodge chance by 3%, and gives you a 60% chance to gain 5 Rage each time you dodge.
  - Rank 4: Increases your dodge chance by 4%, and gives you a 80% chance to gain 5 Rage each time you dodge.
  - Rank 5: Increases your dodge chance by 5%, and gives you a 100% chance to gain 5 Rage each time you dodge.
  - From Dec 7 (Blizzard 2026-12-04 class tuning, t/2438971; hotfix push 114696, curve 85359): dodge 2 / 4 / 6 / 8 / 10%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Rend and Tear** (5 ranks, column 3) [NEW] [ranks settled by the 70338 trait curves]
  - Requires: Predatory Strikes (3/3)
  - Rank 1: Increases damage done by your melee abilities on Bleeding targets by 2%.
  - Rank 2: Increases damage done by your melee abilities on Bleeding targets by 4%.
  - Rank 3: Increases damage done by your melee abilities on Bleeding targets by 6%.
  - Rank 4: Increases damage done by your melee abilities on Bleeding targets by 8%.
  - Rank 5: Increases damage done by your melee abilities on Bleeding targets by 10%.
  - Note: Filled the question-mark placeholder with the WotLK talent icon.
  - Sim: the hits of Claw, Shred, Rake and Ferocious Bite and the Rake and Rip ticks, not white hits. The ticks since 2026-10-23, on a tester's table at 2% on wowsims/forever PR #149 (their 921f40098f): 13.5 DPS on the Feral preset.

#### Row 7 (30 points)

- **Berserk** (1 rank, column 2) [NEW]
  - Requires: Leader of the Pack (1/1)
  - Cost: Instant, 3 min cooldown
  - Causes your Mangle ability to strike up to 3 targets, removes its cooldown, and increases the critical strike chance of your Combo Point-generating abilities by 100%. Clears and grants immunity to Fear effects for the duration. Lasts 15 sec.

### Restoration

16 talents, 3 new. 31-point talent: Wild Growth.

#### Row 1 (0 points)

- **Nature's Focus** (5 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Gives you a 14% chance to avoid interruption caused by damage while casting Arcane and Nature spells.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Rank 4: Rank 4 values not yet captured from footage.
  - Rank 5: Rank 5 values not yet captured from footage.
  - Classic (5 ranks):
    - Rank 1: Gives you a 14% chance to avoid interruption caused by damage while casting the Healing Touch, Regrowth and Tranquility spells.
    - Rank 2: Gives you a 28% chance to avoid interruption caused by damage while casting the Healing Touch, Regrowth and Tranquility spells.
    - Rank 3: Gives you a 42% chance to avoid interruption caused by damage while casting the Healing Touch, Regrowth and Tranquility spells.
    - Rank 4: Gives you a 56% chance to avoid interruption caused by damage while casting the Healing Touch, Regrowth and Tranquility spells.
    - Rank 5: Gives you a 70% chance to avoid interruption caused by damage while casting the Healing Touch, Regrowth and Tranquility spells.
  - Note: Now protects all Arcane and Nature spells instead of Healing Touch, Regrowth and Tranquility. Only rank 1 seen.
  - Sim: Wrath and Starfire take its chance to avoid pushback from a hit taken (sim/druid/talents.go naturesFocusChance), which matters since every Level 60 preset takes the raid's damage hits.
- **Furor** (5 ranks, column 3) [unchanged]
  - Rank 1: Gives you a 20% chance to gain 10 Rage when you shapeshift into Bear Form or Dire Bear Form. When you shift into Cat Form, you will regain 20% of the Energy you had when you were last in Cat Form, plus 2 Energy for each second you spent not in Bear Form, Cat Form, or Dire Bear Form, up to a maximum of 20 Energy.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Rank 4: Rank 4 values not yet captured from footage.
  - Rank 5: Gives you a 100% chance to gain 10 Rage when you shapeshift into Bear Form or Dire Bear Form. When you shift into Cat Form, you will regain 100% of the Energy you had when you were last in Cat Form, plus 10 Energy for each second you spent not in Bear Form, Cat Form, or Dire Bear Form, up to a maximum of 100 Energy.
  - Note: Ranks 1 and 5 read from footage, ranks 2-4 not yet seen.

#### Row 2 (5 points)

- **Naturalist** (5 ranks, column 1) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the cast time of your Healing Touch spell by 0.1 sec and increases all damage you deal by 1%.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Rank 4: Rank 4 values not yet captured from footage.
  - Rank 5: Rank 5 values not yet captured from footage.
  - Note: Forever adds a damage bonus per rank. Only rank 1 seen.
- **Subtlety** (3 ranks, column 2) [unchanged]
  - Rank 1: Reduces the threat generated by your Healing spells by 4%.
  - Rank 2: Reduces the threat generated by your Healing spells by 8%.
  - Rank 3: Reduces the threat generated by your Healing spells by 12%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Natural Shapeshifter** (3 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the mana cost of all shapeshifting by 10%.
  - Rank 2: Reduces the mana cost of all shapeshifting by 20%.
  - Rank 3: Reduces the mana cost of all shapeshifting by 30%.

#### Row 3 (10 points)

- **Reflection** (3 ranks, column 2) [unchanged]
  - Rank 1: Allows 5% of your Mana regeneration to continue while casting.
  - Rank 2: Allows 10% of your Mana regeneration to continue while casting.
  - Rank 3: Allows 15% of your Mana regeneration to continue while casting.
- **Gift of Nature** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases the effect of all healing spells by 2%.
  - Rank 2: Increases the effect of all healing spells by 4%.
  - Rank 3: Increases the effect of all healing spells by 6%.
  - Rank 4: Increases the effect of all healing spells by 8%.
  - Rank 5: Increases the effect of all healing spells by 10%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Gift of the Earthmother** (1 rank, column 4) [NEW]
  - Reduces the global cooldown by 0.5 seconds on your Rejuvenation, Swiftmend, and Wild Growth spells.
  - Note: Placed from the third-party dataset, not yet verified in footage by us.

#### Row 4 (15 points)

- **Tranquil Spirit** (5 ranks, column 2) [unchanged]
  - Rank 1: Reduces the mana cost of your Healing Touch and Tranquility spells by 2%.
  - Rank 2: Reduces the mana cost of your Healing Touch and Tranquility spells by 4%.
  - Rank 3: Reduces the mana cost of your Healing Touch and Tranquility spells by 6%.
  - Rank 4: Reduces the mana cost of your Healing Touch and Tranquility spells by 8%.
  - Rank 5: Reduces the mana cost of your Healing Touch and Tranquility spells by 10%.
- **Improved Rejuvenation** (3 ranks, column 3) [unchanged]
  - Rank 1: Increases the effect of your Rejuvenation spell by 5%.
  - Rank 2: Increases the effect of your Rejuvenation spell by 10%.
  - Rank 3: Increases the effect of your Rejuvenation spell by 15%.
- **Swiftmend** (1 rank, column 4) [CHANGED]
  - Cost: 162 Mana, 40 yd range, Instant, 15 sec cooldown
  - Instantly heals a target with an active Rejuvenation or Regrowth effect for an amount equal to the full duration of the periodic effect of one of those spells.
  - Classic: Consumes a Rejuvenation or Regrowth effect on a friendly target to instantly heal them an amount equal to 12 sec. of Rejuvenation or 18 sec. of Regrowth.

#### Row 5 (20 points)

- **Nature's Swiftness** (1 rank, column 1) [unchanged]
  - Requires: Naturalist (5/5)
  - Cost: Instant, 3 min cooldown
  - When activated, your next Nature spell becomes an instant cast spell.
  - Since the hotfixes of November 10 it also makes Wild Growth instant (hotfix push 113885, SpellEffect 695239's class mask). The sim's Nature's Swiftness takes Healing Touch, Regrowth, Wrath and Wild Growth.
- **Living Spirit** (3 ranks, column 2) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your Spirit by 5%.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Note: Placed from the third-party dataset (rank 1 text only), not yet verified in footage by us.
- **Improved Tranquility** (2 ranks, column 4) [unchanged]
  - Rank 1: Reduces threat caused by Tranquility by 50%.
  - Rank 2: Reduces threat caused by Tranquility by 100%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 6 (25 points)

- **Improved Regrowth** (5 ranks, column 3) [unchanged]
  - Requires: Improved Rejuvenation (3/3)
  - Rank 1: Increases the critical effect chance of your Regrowth spell by 10%.
  - Rank 2: Increases the critical effect chance of your Regrowth spell by 20%.
  - Rank 3: Increases the critical effect chance of your Regrowth spell by 30%.
  - Rank 4: Increases the critical effect chance of your Regrowth spell by 40%.
  - Rank 5: Increases the critical effect chance of your Regrowth spell by 50%.
  - Note: Placed from the third-party dataset, not yet verified in footage by us.

#### Row 7 (30 points)

- **Wild Growth** (1 rank, column 2) [NEW]
  - Requires: Living Spirit (3/3)
  - Cost: 550 Mana, 40 yd range, Instant, 6 sec cooldown
  - Heals the target and their party for 285 over 7 sec. Party members must be within 43 yards of target. The amount healed is applied quickly at first, and slows down as Wild Growth reaches its full duration.
  - Note: Replaced a missing zamimg file (ability_druid_wildgrowth) with the WotLK talent icon.

## The bear (2026-11-03)

The Feral tank is in the sim (`sim/druid/bear.go`, `bear_attacks.go`, `sim/druid/tank`), built from client 1.60.1.70707 with the launch realms' hotfixes and, where the client is silent, wowsims/forever's bear (fbcd9a3), whose measurements this repo cites elsewhere:

- **Dire Bear Form** (9634, its passive 9635): armor from items +360%, health +600 and 32 a level from 40 (1,240 at 60), attack power +120 and 3 a level (180), threat x1.5 (Bear Form (Passive2) 21178, A_MOD_THREAT 50). It swings the weapon's DPS at 2.5 sec, 20% either side (SpellShapeshiftForm 8: 2500 ms, DamageVariance 0.4), with the weapon enchant's and stone's flat damage on top, and gets Rage at the two-hander's rate whatever the weapon (wowsims/forever's log: 11.25 Rage a 2.5 sec swing). Bear Form below 40 (1178: 180%, 20 + 18 a level, 30 + 3 a level).
- **Maul** rank 7 (9881): the weapon's damage plus 128, 15 Rage, on the next swing. **Swipe** rank 5 (9908): 83 plus 3% of attack power (wowsims/forever's override) to up to 3 enemies, 20 Rage. **Demoralizing Roar** rank 5 (9898): 204 attack power for 30 sec, 10 Rage, 48 flat threat a target. **Enrage** (5229): 10 Rage and 2 a second for 10 sec, 1 min cooldown, 16% less armor from items while it lasts (the tooltip; 27% in Bear Form). **Frenzied Regeneration** (22842, Forever's only rank): up to 10 Rage a second into 1% of max health a point for 10 sec, 3 min cooldown.
- **Lacerate** (talent, rank 5 1235827 at 58): 15 Rage, a bleed of 15 a stack every 3 sec for 15 sec, 5 stacks, and a hit of 10% of weapon damage a stack (20% from Dec 7, Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7; hotfix push 114696 sets effect 1 of all five ranks 1328617, 1328616, 414644, 1235826 and 1235827 from 10 to 20). **Primal Bite** (talent, rank 4 1238073): 100% weapon damage plus 77, 20 Rage, 6 sec cooldown.
- **Threat**: none of them states a threat effect, and the tooltips' "high amount of threat" isn't a number, so each threatens for its damage times the form's 1.5, as wowsims/forever has it. Classic's Maul and Swipe had 1.75 on top; a bear tank's log settles it. From Dec 7 (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7), under Forever: Maul x1.2, Lacerate's hit x1.5 and ticks x2.3, Primal Bite x2.1, each before the form's (2.15 under Forever). These are Blizzard's figures: the hotfix pushes carry no threat row (no client row states a bear threat value).
- **Talents**: Feral Instinct is 10% more Swipe damage a point (it was threat), Savage Fury 5% a point on Maul and Swipe too, Thick Hide 1 base armor a level a point plus 0.67 a point of Defense past five times the level (1 / 2 / 3 at 1 / 2 / 3 points from Dec 7: hotfix push 114696 sets 16929 effect 0's curve 85346 to 100 / 200 / 300, was 67 / 133 / 200; the per-level part, effect 1, stays 1 / 2 / 3), both scaled by the form, Heart of the Wild 4% Stamina a point in the bear forms, Natural Reaction 1% dodge a point (2% from Dec 7: hotfix push 114696, 417051 curve 85359 2 / 4 / 6 / 8 / 10) and 5 Rage at 20% a point on a dodge, Blood Frenzy 5 Rage at 50% a point on a crit, Feral Swiftness's dodge in the bear forms too, Rend and Tear on Lacerate's bleed.
- The bench's bears (`tools/tankbench/req/druid_bear_{max_threat,balanced,max_survival}.json`, docs/tank_druid.md) are Night Elves on the bear's synthetic set with Furor's points in Shredding Attacks and Brutal Impact, keeping their own Demoralizing Roar up (the bench drops the raid's Roar and Shout, docs/tank_sim.md), then Primal Bite on cooldown, Lacerate to 5 stacks and as the filler, Barkskin on its timer, and Maul at 30 Rage (20 at Max threat).

