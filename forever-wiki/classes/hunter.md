# Hunter

Source: wowforevertalents.com dataset (BlizzCon 2026 footage overlaid on Classic Era 1.15.9 client tables), data version 2026-09-13/14. See [../README.md](../README.md) for caveats. Numbers on new talents were read off level 38 demo characters, so absolute damage and mana values are not level 60 values.

Talents: 50 total, 15 new, 20 changed, 15 unchanged (verified).

Row N needs 5*(N-1) points spent in that tree. Row 1 is the top row. Rows 3, 4, 5 and 7 hold the 11, 16, 21 and 31 point talents.

Warning on multi-rank NEW and CHANGED talents: the footage showed rank 1 only. The dataset scaled the other ranks linearly from rank 1, which sometimes produces nonsense (for example Maelstrom Weapon rank 5 reading 'stacks up to 25 times'). The beta client's rank curves (TraitDefinitionEffectPoints, build 1.60.1.70338) have since settled every rank, see the section above; the tags below say so. Read the Note line, it says when a higher rank was actually seen on a BlizzCon slide.

## Blizzard class tuning of December 4, 2026

Blizzard's "Class Tuning Incoming - December 4, 7" (t/2438971, Kaivax, 2026-12-04), live for the hunter on Dec 4 (hotfix post t/2403040/19). Client 71309 bakes none of it; hotfix push 114597 (wago.tools, logged 2026-12-04) carries it, and the sim takes the push's values under Forever (checked 2026-12-06).

- Hunter's Mark grants 90 ranged attack power at max rank (was 143), lower ranks in proportion: 15 / 35 / 60 / 90 (were 26 / 59 / 98 / 143; push 114597's rows for 1130, 14323, 14324, 14325). This retires the 2026-10-23 ruling on 143.
- Trueshot Aura grants 90 at max rank (was 100), lower ranks in proportion: 15 / 30 / 45 / 65 / 90 (were the 2026-11-03 hotfix's 20 / 35 / 50 / 75 / 100; push 114597's rows for 1299346, 1299348, 19506, 20905, 20906).
- Arcane Shot deals 30% less at every rank, rounded down: 18 / 25 / 35 / 60 / 84 / 122 / 154 / 196 (push 114597's rows for 3044 and 14281-14287). Its attack power share is server side; the push shows nothing of it, so the sim keeps 15%.
- Lone Wolf: 15% damage done with no pet out (was 20%): both of 415370's effects, the damage done aura and the dummy, go 20 -> 15.
- Volley has a 30 sec cooldown (it had none), one category (2521) for its three ranks.
- Strider Kick shares a cooldown with Aimed Shot and Multi-Shot: push 114597 puts it in their category 2 with an 8 sec category cooldown (Aimed Shot's and Multi-Shot's is 6 sec), and its tooltip now says so. A Strider Kick holds both shots 8 sec, a shot holds Strider Kick 6 sec, as the sim's one timer does.
- Summon Hawk's dive bomb deals about 25% less: 24 / 35 / 64 / 81 (were 32 / 47 / 85 / 108) plus 4% of ranged attack power (was 5%, the spell's fourth effect, $s4 in the tooltip). Push 114597's rows for rank 4 and for the 4% are logged on build 71139 only (wago.tools caught the rest on 71309 too). No row touches the hawk's own swings (its scaling is server side), so they are left as they were (notes.md Need to Verify).
- Client 71309 also widens Wildstalker Armor's 3 piece (1301012) from Frost and Freezing Trap to all four traps, 3 sec off each (finding mechanics-20261205-3).

The Level 60 presets after it (re-tuned 2026-12-05; knob searches at 120, 180 and 300 sec, `tools/rotopt/hunter_presets.sh`; 180 sec, 20,000 iterations):

- Beast Mastery takes Summon Hawk for its Spirit Bond point (5021201505101251-00520503005). With Arcane Shot 30% weaker, two hawks on the cooldown they share are worth more than Arcane Shot even after the hawk's own cut: +41 / +43 / +50 at 120 / 180 / 300 sec. Its weave may now cost a shot 0.5 sec (+3 / +3 / +2). 1018.8 -> 1025.2, the best hunter preset.
- Marksmanship, Lone Wolf and Survival keep their rotations. Arcane Shot stays on cooldown above Aimed Shot at any mana (4 to 5 DPS over below it). Strider Kick's shared cooldown changes nothing: only Survival takes it, and Survival casts neither Aimed Shot nor Multi-Shot.
- Lone Wolf falls behind the pet: Lone Wolf 1088.8 -> 994.7, Marksmanship with a cat 1052.9 -> 1012.1. Survival doesn't move (946.2): its marks and auras are ranged attack power.
- Ranged attack power's worth to the gear barely moves (crit and hit against ranged attack power 4 to 10% lower, Agility 1%), so the gear lists stay.

## Blizzard hotfixes of December 1, 2026

- "Stamina now provides 15 health per point (was 10 health per point) of Stamina above 20 points of Stamina" names players. The sim gives the hunter 15 and the pet 10 a point of its Stamina still (user ruling 2026-12-03, orchestration/standards.md 45; notes.md Need to Verify).

## Launch: client 1.60.1.70753 and the 2026-11-03 hotfix

Blizzard's development notes of 2026-11-02 (post 9) raise the hunter's damage. Client 1.60.1.70753 has none of the numbers, but the launch realms' server hotfix of 2026-11-03 (push 113534 on client 1.60.1.70707, in wago.tools' hotfix log; foreverchanges.pro's "November 3 hotfix") has all of them, rank by rank:

- Aimed Shot adds 40 / 70 / 115 / 185 / 260 / 350 (was 20 / 34 / 55 / 89 / 125 / 166).
- Arcane Shot deals 25 / 35 / 50 / 85 / 120 / 175 / 220 / 280 (was 20 to 217; x0.7 since the 2026-12-04 class tuning, above). The notes raise its attack power share from 0.10 to 0.15; no table has it (server side). Since the server hotfix of 2026-11-10 every rank costs 11% of base mana (189 at 60, was 25 to 190 by rank).
- Serpent Sting deals 15 / 35 / 70 / 130 / 200 / 290 / 375 / 500 / 675 over 15 sec (was 10 to 555). The notes raise its attack power share from 3% to 5% a tick; no table has it.
- Sniper Shot adds 320 / 450 / 590 (was 160 / 225 / 295).
- Aspect of the Hawk gives 20 / 35 / 50 / 70 / 90 / 110, Classic's values, replacing the 2026-10-28 hotfix's 15 / 22 / 30 / 38 / 47 / 55 (which client 70753 still has). Rank 7 stays 120.
- Trueshot Aura gives 20 / 35 / 50 / 75 / 100 (client 70753 and the 10-28 hotfix: 15 / 22 / 30 / 40 / 50). Superseded by the 2026-12-04 class tuning (15 / 30 / 45 / 65 / 90, above).
- Barrage is 5 / 10 / 15% on Aimed Shot, Multi-Shot and Volley, and Lightning Reflexes 3% Agility a rank, as in Classic (client 70753: 3 / 7 / 10% and 2% a rank).

From client 70753 itself: every trap shares one 30 sec cooldown (Freezing Trap and Frost Trap join the Fire traps' category 411, renamed "Hunter Traps"). The notes also fix Hunter's Mark (rank 4 above rank 3, and no stacking of ranks), Lacerating Strikes (a new bleed always replaces the old one) and pets keeping their attack speed passives; the sim already had those. Efficiency covers Lacerate (its class mask has Lacerate's bit on every client since 70425). The hunter talent tree is the same as the 10-30 hotfix's.

## Beta client 1.60.1.70338 (2026-10-12)

The hunter tree and spellbook from the beta client: wago.tools' DB2 tables for build 1.60.1.70338 (TraitNode, TraitDefinitionEffectPoints and the Spell tables), with the layout of hyjal.cc's 1.60.1.69876 tree, which 70338 kept. `tools/forever_talents/data/hunter.json` in the sim repo is regenerated from the client tree (`client/hunter.json`), so the per-talent text below is superseded where it differs. The sim follows the client. Each rank below is the client's rank curve. On 2026-10-12 every curve of a talent the sim models was checked against the sim's per-rank values (TraitDefinition, TraitDefinitionEffectPoints, CurvePoint); all match. Lightning Reflexes has a second definition at 3% a rank on an orphan node (104982); the tree's node (110859) is 2% a rank, as the sim has it. Resourcefulness carries a third curve (-20 / -40) on its proc trigger effect, which does nothing.

Beast Mastery:

- Deadly Aspects (replaces Improved Aspect of the Hawk): 2% a rank for Auto Shot to give Quick Shots (30% ranged attack speed, 12 sec) while Aspect of the Hawk is up, and for a melee auto attack to give Quick Strikes (30% melee attack speed, 12 sec) while Aspect of the Beast is up. The haste and duration do not grow with the ranks.
- Endurance Training 3% pet health and armor a rank. Focused Fire 1% a rank on everything the hunter and the pet deal while the pet is out. Unleashed Fury 3% a rank on pets and hawks. Ferocity 2% crit a rank on pets and hawks. Frenzy is Classic's.
- Improved Mend Pet 15 / 50% cleanse and 10 / 20% cheaper (the cost curve read +10 / +20, a cost increase, until client 1.60.1.70425 turned it to -10 / -20; the sim casts no Mend Pet). Spirit Bond 1% health every 10 / 5 sec. Bestial Discipline 10 / 20% pet focus regen and 25 / 50% mana regen while casting.
- Summon Hawk (16 points): the dive bomb deals 32 / 47 / 85 / 108 (24 / 35 / 64 / 81 since the 2026-12-04 class tuning) (ranks at 25 / 36 / 48 / 60) plus 5% of ranged attack power (4% since the 2026-12-04 class tuning), for 11% of base mana at every rank (189 at 60; server hotfix of 2026-11-10, was 80 / 105 / 135 / 190). The hawk it leaves attacks for 18 sec, at most 2 at once. 6 sec cooldown shared with Arcane Shot.
- Intimidation gives the pet's next attack 100% more crit, 8% of base mana, 1 min. Bestial Wrath is Classic's (50% pet damage for 18 sec, 2 min, 12% of base mana).
- Gone: Improved Aspect of the Hawk, Thick Hide (folded into Endurance Training), Improved Eyes of the Beast (baseline).
- The launch realms' hotfix of 2026-10-30 (wago.tools hotfix rows, region 91, on client 1.60.1.70707, read with `tools/sources/hotfixes.py`) moves Pathfinding from row 2 column 3 to row 3 column 1 and Improved Revive Pet from column 4 to column 3 of row 2, so the two swap places in the talent string (5th and 6th digit). With Pathfinding out of row 2, rows 1 and 2 hold one point less, so the Level 60 Beast Mastery build (`5020121505021241-00520503005`) no longer reaches row 3; its Pathfinding point went to Improved Aspect of the Monkey (`5021201505021241-00520503005`, 2026-11-01). Neither talent is simulated, so no result moved.

Marksmanship:

- Lethal Attacks (Lethal Shots) 1% crit a rank with every attack. Efficiency 3% a rank on shots, stings and melee abilities (its class mask leaves out Strider Kick; Sniper Shot is in it since client 1.60.1.70425).
- Improved Stings: Serpent Sting 6 / 13 / 20%, Viper Sting's cooldown 2 / 4 / 6 sec shorter, Scorpid Sting 15 / 30 / 45 sec longer.
- Careful Aim: 20% of Intellect a rank as melee and ranged attack power. Mortal Shots needs it, 6% crit damage a rank on Auto Shot, Aimed, Arcane and Multi-Shot, Serpent Sting, Volley and, since client 1.60.1.70425, Sniper Shot (the dev notes' "Sniper Shot was not benefitting from a few Marksmanship talents": Efficiency's and Mortal Shots' masks gained its bit).
- Rapid Killing: Rapid Fire's cooldown 1 min shorter a rank, and 10 / 20% on the next shot within 20 sec of a kill. Rapid Recuperation: a Serpent Sting hit gives 25 / 50% of mana regen while casting for 15 sec, using Rapid Killing 50 / 100%.
- Improved Arcane Shot 0.3 sec a rank, on Arcane Shot only. Lone Wolf 20% damage with no pet out (15% since the 2026-12-04 class tuning; the sim divides a pet's damage by 1.15 now). With a pet out the server takes the 20% back off the hunter and the pet both, so the hunter gains nothing and the pet deals 1/1.2 of its damage (wowsims/forever a4d0d9e4fc and 56e9bc08e0: a level 30 Cat at 1.3 sec and 152 attack power read 36-48 with the talent against 43.7-57.8 without; the sim since 2026-10-23).
- Trueshot Aura (row 4, 21 points) is a party aura of ranged attack power only, with trainer ranks at 25 / 32 / 40 / 50 / 60. The client (70338 to 70658) gives 30 / 40 / 50 / 75 / 50; the launch realms' server hotfix of 2026-10-28 (foreverchanges.pro, read from the realms' hotfix cache, not in Blizzard's notes) lowers ranks 1-4 to 15 / 22 / 30 / 40, so rank 5's 50 is the top of the curve, and the sim casts rank 5 at 50 (user ruling 2026-10-28, which replaced the 2026-10-15 ruling of 100; report assumption hunter_tsa_hm_rank is one value now). Hunter's Mark rank 4 is 143 from the server hotfix foreverchanges.pro saw on 2026-10-21 (the client still reads 71; 90 since the 2026-12-04 class tuning, above). Since client 1.60.1.70425 made Trueshot Aura a raid aura, a hunter in a raid with a Marksmanship hunter gains nothing from its own: the Level 60 Beast Mastery build puts that point in Mortal Shots (+12.2 at 180 sec, 2026-10-23). Superseded by the 2026-11-03 hotfix (see "Launch" above).
- Barrage 3 / 7 / 10% on Aimed Shot (5 / 10 / 15% since the 2026-11-03 hotfix), Multi-Shot and Volley. Ranged Weapon Specialization 1% a rank.
- Sniper Shot (31 points): normalized ranged weapon damage plus 160 / 225 / 295 (ranks at 40 / 48 / 58), 4 sec cast, 15 sec cooldown, 365 mana, 45 yards, and 10 yards more range on the next 3 shots.
- Gone: Aimed Shot (trained now), Improved Hunter's Mark (baseline), Improved Scorpid Sting. Improved Serpent Sting is still in the client data but parked far off the tree, so no one can take it.

Survival:

- Improved Tracking (Monster and Humanoid Slaying): 1% damage a rank against the tracked creature type. Deflection 1% parry a rank (2% in the earlier beta builds). Entrapment roots for 1 to 5 sec.
- Savage Strikes 2% crit a rank on the melee abilities (Raptor Strike, Mongoose Bite, Wing Clip, Strider Kick, Lacerate, Lacerating Strikes, Counterattack). Predator's Edge 6% crit damage a rank on the same abilities and 10% off hand damage a rank.
- Survivalist 2% health a rank. Improved Wing Clip 7 / 13 / 20%. Clever Traps 15% a rank. Surefooted 1% hit a rank on every attack. Survival Tactics (Trap Mastery) 5% trap and Feign Death hit a rank.
- Resourcefulness: traps and the melee abilities 30% cheaper a rank (not Lacerate; Strider Kick since client 1.60.1.70425, which added its bit to the cost effect's mask), and a crit has a 50% chance a rank to give 50% mana regen while casting for 30 sec (the tooltip shows "?%"; the chance's trait curve read -20 / -40 in 70338 and 50 / 100 in 70425, the 50 a rank the sim already took). 70425 also narrowed its proc to melee and ranged ability crits (proc flags 272, no autos or traps), as the 15 October dev notes say.
- Client 1.60.1.70425 also raised the pet's Natural Armor aura from 22 to 674. Bosses hit the tank, not the pet, so it changes no damage in the sim.
- Expose Prey: an attack on a target with Hunter's Mark has a 5% chance a rank to open Mongoose Bite, for 10 sec since build 70291 (5 before).
- Survivalist's Discipline 20% off trap and Deterrence cooldowns a rank. Lightning Reflexes 2% Agility a rank (a 3% twin is parked off the tree); 3% a rank since the 2026-11-03 hotfix.
- Counterattack (16 points): 50% weapon damage plus 26 / 110 at ranks 1 and 4, after a parry. Strider Kick (21 points): 100% normalized weapon damage, 8 sec cooldown (shared with Aimed Shot and Multi-Shot since the 2026-12-04 class tuning), 5.81% of base mana, 30% run speed for 3 sec. Lacerating Strikes (31 points): Mongoose Bite also bleeds 40% of its damage over 21 sec, the ticks can crit.
- Gone: Humanoid Slaying, Improved Feign Death, Killer Instinct, Wyvern Sting, Trap Mastery.

Spellbook at level 60:

- Aimed Shot is trained from level 20. Rank 6: +166 (Classic 600), 2 sec cast (Classic 3), 310 mana, 6 sec cooldown shared with Multi-Shot. The ranks below: 20 / 34 / 55 / 89 / 125.
- Multi-Shot has one rank: no flat bonus, 6 sec cooldown shared with Aimed Shot, 13.9% of base mana. It had a 0.5 sec cast until client 1.60.1.70425 made it instant (SpellMisc casting time 500 ms to none; not in the patch notes). From 2026-10-25 the Level 60 Marksmanship and Lone Wolf presets put Multi-Shot on the shared cooldown and never cast Aimed Shot, instant and less than half its mana (+1.8 and +1.6 at 180 sec then). The recheck of 2026-11-02 on the DPS report's requests takes Aimed Shot back while the mana is at least 40%, with Multi-Shot on the cooldown below that: Marksmanship +6.0 / +2.7 / -0.3 at 120 / 180 / 300 sec, Lone Wolf +7.6 / +2.6 / +0.2 (20000 iterations, seed 1; seed 1000003 +6.5 / +3.0 / +0.1 and +7.5 / +2.9 / -0.2). A 300 sec fight runs out of mana 8 sec sooner with it, which takes the gain back there. Beast Mastery keeps Aimed Shot at any mana.
- Arcane Shot rank 8: 217 Arcane (Classic 183), no spell power coefficient (Classic 42.9%). Ranks 20 / 26 / 39 / 65 / 94 / 134 / 170 / 217.
- Serpent Sting rank 9: 555 over 15 sec, no spell power coefficient. The ranks below are lower than Classic's: 10 / 30 / 60 / 110 / 170 / 240 / 320 / 415.
- Aspect of the Hawk: the client gives 20 / 35 / 50 / 70 / 90 / 55 ranged attack power; the launch realms' server hotfix of 2026-10-28 lowers ranks 1-5 to 15 / 22 / 30 / 38 / 47, so rank 6 (level 58, 55) is the best a level 60 hunter casts (rank 7, 120, is an Ahn'Qiraj book). Aspect of the Beast has 4 ranks of 50 / 70 / 90 / 110 melee attack power. Hunter's Mark rank 4: 71 (rank 3 98), 143 on the server since the 2026-10-21 hotfix, 90 since the 2026-12-04 class tuning. Superseded by the 2026-11-03 hotfix (see "Launch" above).
- Raptor Strike rank 8: weapon damage +70 (Classic 140); the sim takes the client's +70 since 2026-12-23 (user ruling, Forever's Warcraft Logs: 75 [72, 78] over 2,906 hits); it took +96, halfway to the level 24 rank's 0.88 of Era, before (report assumption hunter_raptor_31plus, user ruling 2026-10-15). Mongoose Bite rank 4: normalized weapon damage +57 (Classic a flat 115). Wing Clip is Classic's.
- Volley rank 3: 112 Arcane a second plus 0.03 x ranged attack power for 6 sec (Classic 80; the attack power and no Ranged Weapon Specialization settled 2026-12-23 by Forever's Warcraft Logs) and no cooldown (30 sec since the 2026-12-04 class tuning). Rapid Fire speeds up melee attacks too. Traps go down in combat and have a 30 sec cooldown, Fire and Frost traps one each.
- Lacerate is new, trained from level 30: a bleed for 21 sec, 406 at rank 4 and level 60 (58 a tick, +0.8 a level), 95 mana.
- Survival in melee is short of global cooldowns, not mana: the Level 60 preset ends a fight with about 3,700 of its 3,750 mana, with Wing Clip in every free global cooldown and Resourcefulness making the melee abilities cheap. Its mana floors (Wing Clip 50%, Immolation Trap 30%, Lacerate 20%) never bind: every floor the search tried (0 to 60%, Wing Clip to 80%) sims the same to the cent (2026-11-02, 120 / 180 / 300 sec; all three at 0 also at 20000 iterations), so the knob search moved nothing. Since Wing Clip rolls Windfury Totem (standards 17) the Wing Clip floor is gone: 0% instead of 50% is +1.0 DPS at 180 sec and +3.6 at 300 (2026-11-12).
- Hunter's Mark rank 4 is 60 mana for 2 min. Scorpid Sting has one rank, learned at 22: 2% off the target's chance to hit for 20 sec (Improved Stings 15 / 30 / 45 sec longer), 94 mana at level 38, which is 9% of that level's base mana by Multi-Shot's 13.9% and 145, so 155 at 60. One sting a hunter on a target, so it takes Serpent Sting's place. Every Level 60 preset casts its own Hunter's Mark, 1.5 sec before the pull and again before it drops, with the raid's mark off (standards 23, user ruling 2026-10-25: Mark duty is assumed, it costs 0.5 to 2.5 DPS at 180 sec, so there is no separate Mark duty preset). No preset casts Scorpid Sting; all take it from the raid's debuff. It is no duty (standards 23, user ruling 2026-10-25): it shares Insect Swarm's slot, which Balance druids keep up for its own damage, so a hunter on it would give up Serpent Sting's slot (about 85 to 100 DPS at 180 sec) for nothing. The ranged Scorpid Sting duty presets are gone.

What the beta shows that the client data does not (from beta combat logs: ElliotWood/Forever's fits and the community forever-hunter wiki):

- Arcane Shot adds about 0.11 of ranged attack power, Serpent Sting about 0.035 a tick, read live each tick (the log fit); the forever-hunter wiki says 10% and 3% a tick, and the sim takes the wiki's (user ruling 2026-10-15). The ticks crit with ranged crit.
- Auto Shot keeps firing while the hunter casts.
- Auto Shot needs 0.5 sec standing still before it shoots (the 15 October developer notes). The sim since 2026-10-23: a 0.5 sec unhasted windup inside the swing, which moving cancels; the shot waits out the move and winds up a reaction time after the hunter stops, as the player starts Auto Shot again by hand (wowsims/forever's positioned weaving log on the Gordok Spirit: 0.20 to 0.35 sec after each walk out). Starting Auto Shot turns the melee attack off. Bows, guns and crossbows can't fire inside 11.67 yd: Auto Shot's 8 yd minimum counted from both units' combat reach, 6.67 yd past melee range (wowsims/forever 8a192337d8, from the log's positions). The hunter runs 7 yd a sec, Strider Kick adds its row's 30% for 3 sec, and only the highest run speed bonus counts.
- Melee weaving: between Auto Shots a hunter can walk from 12 yd into melee for a main hand swing with Raptor Strike queued and walk back out, about 1.0 sec each way. In the sim it pays when Raptor Strike is ready, the next Auto Shot waits 1.2 sec or less for it and the shot cooldowns stay down meanwhile: +9.8 Beast Mastery, +2.7 Marksmanship at 180 sec, so the ranged presets weave since 2026-10-23 (turret rotations kept as `bm_turret`, `mm_turret`, `lw_turret`). Weaving for white swings too (until 2026-11-17 for Beast Mastery), or for longer Auto Shot delays, loses. Raptor Strike's mana and the shots a weave pushes back cost a long fight its mana: after the 8% hit cap regear (2026-10-23) Marksmanship and Lone Wolf weave only while the mana covers 25 a second of the fight left, which is 3.0 and 12.9 ahead of always weaving at 180 and 300 sec, and 4.7 ahead of standing at range at 120 sec (1.3 and 1.8 behind it at 180 and 300; the presets weave because standing at range lost to the earlier rotation at 120 sec); Beast Mastery weaves throughout (+9.5 over standing at range). Since 2026-11-17 (the pet's white swings no longer take the hunter's crit, Predator's Edge twice on Raptor Strike) Beast Mastery walks in for every main hand swing the weave fits, with Raptor Strike queued when it is ready: +0.2 / +0.4 / +2.3 at 120 / 180 / 300 sec over weaving only for Raptor Strike. Survival stays in melee: stepping out for each Auto Shot is 874.0 against 997.2.
- The weapon specialization racials give no ranged crit.
- Crit per Agility: Classic's 0.0189% a point (53 Agility a 1%) at 60, from Forever's game files (PlayerExpectedStat, client 70532; wowsims/forever generates its level 60 value from the same table). Low levels get more: 22% more than Classic at level 1 (what the beta's level 1 character sheets showed), 5% at 20, 1.5% at 30, and within half a percent of Classic from 40. The sim follows the table level by level under Forever (report row hunter_crit_per_agi, user ruling 2026-10-25; until then it carried the level 1 ratio to 60). At 60 that cost the Level 60 presets 2.5% to 2.8% at 180 sec. Agility is still the ranged specs' best stat a budget point (Beast Mastery 0.689 DPS a point against crit rating's 0.664), so the synthetic gear and the talents, Lightning Reflexes included, stay as they were; Marksmanship then played best as a Human (3.0 ahead of the Windshaper). Since the 2026-10-27 race re-pick (orchestration/standards.md items 29 and 16, after the 10-26 racial pass) the Beast Mastery, Marksmanship and Survival presets are Orc (12.5, 6.1 and 8.6 ahead of the Human at 180 sec) and Lone Wolf is Night Elf (2.0 ahead of the Windshaper).
- Pets swing every 2.0 sec and a passive per beast (Faster Attack I to VII: 17, 25, 33, 43, 54, 67 and 100% attack speed; Slower Attack II and III: -20 and -26%, so 2.5 and 2.7 sec; client skill line 270) moves them to the beast's Classic speed, with hits that stay the size of a 2.0 sec pet's. The sim treats that as a bug and scales the hit with the speed, as in Classic (user ruling 2026-10-15). The user's live logs settled it on 2026-12-09: 110 pets at level 55+ hit for a mean 123 at a 0.73 sec swing, 152 at 1.09 sec and 229 at 1.68 sec (7,773 non-crit hits). Pets take 10% of the hunter's highest attack power and all of its crit, the higher of melee and ranged, with no crit of their own from Agility (and 2 health a Stamina point, 30% of armor), take no player buffs, and regenerate 10 focus a second. A pet's own swing is the creature auto attack dps for its level over 2.0 sec, 20% either side (60.45 a second at 60, so 97 to 145 a 2.0 sec swing; Classic's pet 36 to 55), on its own 30% of the creature dps as attack power (254 at 60), with none from Strength (wowsims/forever's fits to level 11, 17 and 30 pet sheets, 643d636345; e56aaeb1a9 for the crit, from Ragefire Chasm logs). It takes the hunter's hit as melee hit and 17/8 of it as spell hit (forever-bugs #394, wowsims/forever 9ce48b6aba). The sim has all of this since 2026-10-23. Since 2026-11-01 (user ruling) the swing before attack power is the creature dps less the pet's own attack power's share: (60.45 - 254/14) x 2 = 84.6 a 2.0 sec swing at 60, 68 to 102, from wowsims/forever's 152 logged swings of a level 30 Cat (71d4f46012); the full creature dps counted the pet's own attack power twice.
- Beast Training under Forever (the sim since 2026-10-23, wowsims/forever's pets.go): Pet Aggression rank 5 (6317) adds 8 physical damage to every pet hit, white or Bite and Claw (bonus coefficient 1 on both rows), and the sim always has it. Cobra Reflexes (25076, taught by 25077 on skill line 261) is 30% attack speed "but reduces damage" with no number; the sim shrinks its hits with the speed, as for a faster beast (user ruling 2026-10-23), so it is worth only Pet Aggression's 8 on the extra hits and the procs (+6 Beast Mastery). It is a pet option, on in the presets as in wowsims/forever's; the training point costs aren't known. The pet starts at the hunter's distance and runs in at the pull (2.8 sec from 25 yd). Since 2026-11-02 (standards 33, weaving hunters stand where weaving does best) Beast Mastery and its pet variants start at 12 yd, where every ranged rotation shoots from anyway (+3 to +4 at 120 + 180 + 300 sec); Marksmanship and Lone Wolf start at 25 (within 2 standard errors, and the same without a pet). Since 2026-11-01 (user ruling) the pet has no Pet Aggression: its ranks are on the pet's own skill line 270, but its teaching spells (6312, 6318 to 6321) are on no skill line and Beast Training's line 261 has no Pet Aggression, in 70707 as in Era, where it was never trainable (wowsims/forever 8aa26ccb4d dropped it too). Without it Cobra Reflexes ties (-0.8 to +0.9 at 180 sec) and stays in the presets.
- Family abilities from the client's skill lines (70532 SkillLineAbility, "Pet - <family>"): Bat Bite and Dive (Sonic Blast, on skill line 653, is taught by no hunter family); Bear Bite, Claw, Dash and Swipe; Bird of Prey Claw, Dive and Mine!; Boar Bite, Charge and Dash; Carrion Bird Bite, Claw, Demoralizing Screech and Dive; Cat Bite, Claw, Dash and Prowl; Core Hound Bite and Lava Breath; Crab Claw, Dash and Pinch; Crocilisk Bite, Dash and Dismember; Fox Bite, Dash and Trickster's Dance; Gorilla Bite, Dash and Thunderstomp; Hyena Bite, Dash and Tendon Rip; Raptor Bite, Claw, Dash and Savage Rend; Scorpid Claw, Dash and Scorpid Poison; Spider Bite, Dash and Web; Tallstrider Bite, Dash and Dust Cloud; Turtle Bite, Dash and Shell Shield; Wind Serpent Bite, Dive and Lightning Breath; Wolf Bite, Dash and Furious Howl. Since 2026-10-23 the sim casts all of them but Prowl and Shell Shield, at the client 70532 rows (wowsims/forever's pets.go has the same): Savage Rend a bleed of 26 a tick every 3 sec for 18 sec (60 sec cooldown, 50 focus), Tendon Rip a bleed of 20 a tick for 9 sec (30 sec, 25), Web 13 Nature a sec for 4 sec (40 sec, 20; rolls the ranged table), all three ticking with crits and the bleeds through armor; Pinch 95 (30 sec, 50), Dismember 54 (15 sec, 35), Mine! 44 (90 sec, 20), Swipe 21 chained to 3 enemies (5 sec, 20) and Thunderstomp 132 Nature to up to 4 enemies within 8 yd (60 sec, 60), none of their rows carrying a bonus coefficient; Furious Howl 83 melee attack power for 60 sec (82 and 0.4 a level from 56, rounded down) on a 30 sec cooldown for the pet and the hunter's party, in Battle Shout's slot (wowsims/forever b1c943e9ac), so worth nothing to a party with Battle Shout; Dust Cloud 505 armor in the minor armor slot, cast only when nothing as strong is on the enemy, so never beside the raid's Faerie Fire; Trickster's Dance 30% pet attack speed for 12 sec every 3 min (and 50% dodge); Charge from 8 to 25 yd, closing in at once (the sim takes 42 yd a sec) with 490 attack power on the next melee hit, which the run-in makes usable at the pull; Dash and Dive 80% movement speed, sharing Charge's cooldown category. The pet runs in with its Charge, Dash or Dive and in melee range casts the first ability it can, longest cooldown first, waiting for focus when a cooldown is up rather than spending it on Claw (wowsims/forever's ExecuteCustomRotation). The Fox is a new family on skill line 3016 with the Wolf's passive (17223). The Core Hound's skill line (2897) is in the client, but its rows are Season of Discovery's (Lava Breath 444678 and 444681, the learn spells 444680 and 444682, the passive 444831, all at most level 54 and none with a Forever rank), and it was tamed only through that season's Beast Mastery rune, so the sim leaves it out. The Bat lost the Screech it had in the sim on 2026-10-23 and the Carrion Bird gained it. Demoralizing Screech's attack power cut reaches every enemy within 5 yd of the pet (24579 effect 2).
- Summon Hawk's hawk is a guardian that swings on arrival and every 2.5 sec at the hunter's ranged speed (quiver, Quick Shots, Rapid Fire; not Berserking), following each change while it is up. Its swing is 0.0815 of the creature auto attack dps over 2.5 sec, a third either side (10.7 at 60), plus 80% of the hunter's ranged attack power at 112 attack power a point of dps, all before Unleashed Fury: about 12.3 + 0.0179 × ranged attack power a swing with Unleashed Fury 5/5 at 60, before armor and crits (the level 30 logs: 3.3 to 6.7 + 0.0179 × ranged attack power). Since 2026-11-11 the sim deals 80% more on top of that, Blizzard's hotfix post of 2026-11-10 ("increased by about 80%"; no server row shows it, so it is a notes value until a log refits it). It crits at half the hunter's crit plus Ferocity whole (10 + half the owner's with 5/5), takes the hunter's hit and expertise and the hunter's damage done at the summon on top of Unleashed Fury, and gets no player buffs and no Hunter's Mark (a ranged bonus). From wowsims/forever's fits to level 30 logs (81651da664: 2,862 swings; b89878e6f9: 4,340 swings with Ferocity 5/5; 0fc13fcb30 for the speed). The sim has it since 2026-10-23, where it had the ElliotWood fit (0.35 of the dive bomb's base a swing, no crits, 534 swings of rank 1 at levels 25 to 30). At 1700 ranged attack power that is about 53 a swing with crits against 43.5.

Cross-check against wowhead's Forever database (2026-10-13). Wowhead serves Forever as data environment 16 (`nether.wowhead.com/tooltip/<type>/<id>?dataEnv=16`): Sniper Shot 1310786 exists only there. Environment 17 is retail's squished data (Giantstalker's Helmet at item level 13), not Forever. Against the client and the sim:

- Ammo and quivers are unchanged, and Forever adds Engineering 300 ammo: Swiftfeather Arrow (274387, from Schematic: Swiftfeather Arrow 274389) and Swiftstrike Shot (274388, from Schematic: Swiftstrike Shot 274390), item level 65 and epic, 24.5 damage a second (ItemDamageAmmo 24.62, client 70532), 200 a craft. The sim has both since 2026-10-23 and the Level 60 presets shoot Swiftfeather Arrows (user decision; +1.4% Beast Mastery, +1.7% Marksmanship, +2.0% Lone Wolf over Thorium Headed Arrow). Thorium Headed Arrow and Thorium Shells add 17.5 damage a second (item level 57), Ice Threaded Arrow 16.5. Ancient Sinew Wrapped Lamina and Harpy Hide Quiver give 15% ranged attack speed (Haste 29414, client aura 557 at 15). Quickdraw Quiver gives 13%. The sim's Thorium Headed Arrow at 17.5 and the 15% quiver match.
- These match the client (the sim follows the 2026-11-03 hotfix for Aspect of the Hawk and Trueshot Aura, see "Launch" above): Aspect of the Hawk rank 5 is 90, rank 6 is 55 and rank 7 (an Ahn'Qiraj book) is 120. Aspect of the Beast is 50 / 70 / 90 / 110. Serpent Sting rank 8 is 415 over 15 sec. Arcane Shot is 217. Aimed Shot is +166 with a 2 sec cast. Rapid Fire is 40% ranged and melee for 15 sec. Immolation Trap is 690 over 15 sec with a 30 sec cooldown. Raptor Strike is +70, Mongoose Bite +57, Wing Clip 50 and Strider Kick 100%. Sniper Shot is +295, 4 sec, 365 mana. Summon Hawk is 108 + 0.05 of ranged attack power. Hunter's Mark rank 4 is 71. Trueshot Aura ranks 4 and 5 are 75 and 50. Bestial Wrath is 50% for 18 sec. Elune's Light is 10% crit for 15 sec on a 3 min cooldown.
- Lacerate reads 451 over 21 sec, which is its level 68 cap (58 + 0.8 x 8 a tick). It is 406 at 60.
- The cat's Claw is 43 to 59 and its Bite 81 to 99 at level 60. The sim had Bite at 81 to 91 and is fixed (+0.4 to +0.7 DPS for the pet builds).
- The other level 60 pet abilities from the client rows (the sim since 2026-10-23, Classic's numbers before): Lightning Breath rank 6 (25012) 86 to 98 (Classic 99 to 113), Demoralizing Screech rank 4 (24579) 24 to 42 (Classic 26 to 46) on a 10 sec cooldown, taking 204 attack power off every enemy within 5 yd of the pet for 30 sec (198 at 56 and 1.6 a level, in Demoralizing Shout's slot; the sim had the target alone until 2026-10-23), and Scorpid Poison rank 4 (24587) 5 a tick (Classic 8). Every pet ability's global cooldown is 1.5 sec (the sim had 1.6).
- Under Forever a weapon holds a totem buff (Windfury Totem), the wielder's own imbue and an oil or stone together (classes/shaman.md). So Survival's main hand gets both Windfury Totem and its Dense Sharpening Stone, as the sim has it.

## Spellbook changes (trainer abilities)

45 of 63 trainer abilities confirmed from footage. Abilities not listed below are either verified unchanged or still Classic placeholders (unverified).

### New abilities

- **Assist** (pet)
  - Your pet will assist you.
  - Note: Pet stance that replaces Classic's Aggressive stance.
- **Mine!** (pet, 20 Focus, Melee Range, Instant, 1 min cooldown)
  - Grabs an enemy's weapon with its talons, causing 20 to 24 damage and disarming them for 4 sec.
  - Note: Bird of Prey ability, Rank 3 at level 38. A disarm, like the later Snatch.
- **Move To** (pet)
  - Orders your pet to move to a target location.
  - Note: New pet command.

### Changed abilities

- **Eyes of the Beast** (beast-mastery, Level 14, 20 Mana, Unlimited range, 2 sec cast)
  - Take direct control of your pet and see through its eyes for 2 min.
  - Classic: Take direct control of your pet and see through its eyes for 1 min.
  - Note: Lasts 2 min instead of 1 min.
- **Aspect of the Beast** (beast-mastery, Level 30, 50 Mana, Instant)
  - The hunter takes on the aspects of a beast, becoming untrackable and increasing Melee Attack Power by 50. Only one Aspect can be active at a time.
  - Classic: The hunter takes on the aspects of a beast, becoming untrackable. Only one Aspect can be active at a time.
  - Note: Now ranked (Rank 1 at level 38) and adds melee attack power on top of being untrackable.
- **Raptor Strike** (survival, Level 32, 55 Mana, Melee Range, Next melee, 6 sec cooldown)
  - A strong attack that deals melee weapon damage plus 35.
  - Classic: A strong attack that increases melee damage by 140.
  - Note: Now worded as weapon damage plus a bonus (rank 5: plus 35, where Classic rank 5 added 50).
- **Immolation Trap** (survival, Level 36, 135 Mana, Instant, 30 sec cooldown)
  - Place a Fire trap that will burn the first enemy to approach for 340 Fire damage over 15 sec. Trap will exist for 1 min. Only one Fire trap can be active at a time.
  - Classic: Place a fire trap that will burn the first enemy to approach for 690 Fire damage over 15 sec. Trap will exist for 1 min. Traps can only be placed when out of combat. Only one trap can be active at a time.
  - Note: Traps can now be placed in combat (the Classic out-of-combat clause is gone), one Fire trap and one Frost trap can be active at the same time, and the cooldown is 30 sec instead of 15.
- **Mongoose Bite** (survival, Level 30, 40 Mana, Melee Range, Instant, 5 sec cooldown)
  - Counterattack the enemy for melee weapon damage plus 22. Can only be performed after you dodge.
  - Classic: Counterattack the enemy for 115 damage. Can only be performed after you dodge.
  - Note: Now scales with weapon damage (Classic rank 2 was a flat 45 damage).
- **Freezing Trap** (survival, Level 20, 50 Mana, Instant, 30 sec cooldown)
  - Place a Frost trap that freezes the first enemy that approaches, preventing all action for up to 10 sec. Any damage caused will break the ice. Trap will exist for 1 min. Only one Frost trap can be active at a time.
  - Classic: Place a frost trap that freezes the first enemy that approaches, preventing all action for up to 20 sec. Any damage caused will break the ice. Trap will exist for 1 min. Traps can only be placed when out of combat. Only one trap can be active at a time.
  - Note: Traps can now be placed in combat (the Classic out-of-combat clause is gone), one Fire trap and one Frost trap can be active at the same time, and the cooldown is 30 sec instead of 15.
- **Frost Trap** (survival, Level 28, 60 Mana, Instant, 30 sec cooldown)
  - Place a Frost trap that creates an ice slick around itself for 30 sec when the first enemy approaches it. All enemies within 10 yards will be slowed by 60% while in the area of effect. Trap will exist for 1 min. Only one Frost trap can be active at a time.
  - Classic: Place a frost trap that creates an ice slick around itself for 30 sec when the first enemy approaches it. All enemies within 10 yards will be slowed by 60% while in the area of effect. Trap will exist for 1 min. Traps can only be placed when out of combat. Only one trap can be active at a time.
  - Note: Traps can now be placed in combat (the Classic out-of-combat clause is gone), one Fire trap and one Frost trap can be active at the same time, and the cooldown is 30 sec instead of 15.
- **Feign Death** (survival, Level 30, 80 Mana, Instant, 30 sec cooldown)
  - Feign death which may trick enemies into ignoring you. Lasts 6 min. If not cancelled, after 6 min you will actually die.
  - Classic: Feign death which may trick enemies into ignoring you. Lasts up to 6 min.
  - Note: The tooltip now spells out that you die if it is not cancelled within 6 min.
- **Explosive Trap** (survival, Level 34, 275 Mana, Instant, 30 sec cooldown)
  - Place a Fire trap that explodes when an enemy approaches, causing 103 to 134 Fire damage and 150 additional Fire damage over 20 sec to all within 10 yards. Trap will exist for 1 min. Only one Fire trap can be active at a time.
  - Classic: Place a fire trap that explodes when an enemy approaches, causing 208 to 264 Fire damage and 330 additional Fire damage over 20 sec to all within 10 yards. Trap will exist for 1 min. Traps can only be placed when out of combat. Only one trap can be active at a time.
  - Note: Traps can now be placed in combat (the Classic out-of-combat clause is gone), one Fire trap and one Frost trap can be active at the same time, and the cooldown is 30 sec instead of 15.
  - Sim (since 2026-10-23): under Forever the hit adds 10% of ranged attack power and each of the 10 ticks 1%, read when the trap goes off (wowsims/forever 3993d79540, their reading of the 15 October notes' "Fire traps now correctly scale with Attack Power"; Immolation Trap takes 2% a tick, report assumption hunter_trap_ap).
- **Serpent Sting** (marksmanship, Level 34, 115 Mana, 8-35 yd range, Instant)
  - Stings the target, causing 170 Nature damage over 15 sec. Only one Sting per Hunter can be active on any one target.
  - Classic: Stings the target, causing 555 Nature damage over 15 sec. Only one Sting per Hunter can be active on any one target.
  - Note: Rank 5 read 170 Nature damage over 15 sec on the level 38 hunter, where Classic rank 5 does 210, other ranks not seen.
- **Arcane Shot** (marksmanship, Level 36, 105 Mana, 8-35 yd range, Instant, 6 sec cooldown)
  - An instant shot that causes 94 Arcane damage.
  - Classic: An instant shot that causes 183 Arcane damage.
  - Note: Rank 5 read 94 Arcane damage on the level 38 hunter, where the Classic client gives 83 at that level, other ranks not seen.
- **Hunter's Mark** (marksmanship, Level 22, 30 Mana, 100 yd range, Instant)
  - Places the Hunter's Mark on the target, increasing the Ranged Attack Power of all attackers against that target by 59. In addition, the target of this ability can always be seen by the hunter whether it stealths or turns invisible. The target also appears on the mini-map. Lasts for 2 min.
  - Classic: Places the Hunter's Mark on the target, increasing the Ranged Attack Power of all attackers against that target by 110. In addition, the target of this ability can always be seen by the hunter whether it stealths or turns invisible. The target also appears on the mini-map. Lasts for 2 min.
  - Note: Rank 2 read 59 ranged attack power on the level 38 hunter, where Classic rank 2 gives 45, other ranks not seen.
- **Multi-Shot** (marksmanship, Level 18, 145 Mana, 8-35 yd range, 0.5 sec cast, 6 sec cooldown)
  - Fires several missiles, hitting 3 targets. Multi-Shot shares its cooldown with Aimed Shot.
  - Classic: Fires several missiles, hitting 3 targets for an additional 150 damage.
  - Note: Rank 1 is still the known rank at level 38 (Classic taught Rank 2 at 30). Cooldown is 6 sec instead of 10 and it now shares that cooldown with Aimed Shot.
- **Scorpid Sting** (marksmanship, Level 22, 94 Mana, 8-35 yd range, Instant)
  - Stings the target, reducing the target's chance to hit with all attacks by 2% for 20 sec. Only one Sting per Hunter can be active on any one target.
  - Classic: Stings the target, reducing Strength and Agility by 68 for 20 sec. Only one Sting per Hunter can be active on any one target.
  - Note: Redesigned: reduces the target's chance to hit by 2% instead of lowering Strength and Agility, and only Rank 1 is known at level 38 (Classic taught Rank 2 at 32).
- **Rapid Fire** (marksmanship, Level 26, 100 Mana, Instant, 5 min cooldown)
  - Increases ranged and melee attack speed by 40% for 15 sec.
  - Classic: Increases ranged attack speed by 40% for 15 sec.
  - Note: Now also speeds up melee attacks.
- **Aimed Shot** (marksmanship, Level 36, 160 Mana, 8-35 yd range, 2 sec cast, 6 sec cooldown)
  - An aimed shot that increases ranged damage by 55. Aimed Shot shares its cooldown with Multi-Shot.
  - Classic: An aimed shot that increases ranged damage by 600.
  - Note: Rank 3 on the level 38 hunter: 2 sec cast, plus 55 damage, and it now shares its cooldown with Multi-Shot (Classic rank 3: 3 sec cast, plus 200).
- **Viper Sting** (marksmanship, Level 36, 135 Mana, 8-35 yd range, Instant, 15 sec cooldown)
  - Stings the target, draining 616 mana over 8 sec. Only one Sting per Hunter can be active on any one target.
  - Classic: Stings the target, draining 1108 mana over 8 sec. Only one Sting per Hunter can be active on any one target.
  - Note: Gained a 15 sec cooldown, the drain itself is unchanged.

### Verified unchanged

Aspect of the Monkey, Aspect of the Hawk, Call Pet, Dismiss Pet, Feed Pet, Revive Pet, Tame Beast, Mend Pet, Eagle Eye, Scare Beast, Aspect of the Cheetah, Beast Lore, Track Beasts, Track Humanoids, Wing Clip, Track Undead, Disengage, Track Hidden, Track Elementals, Track Demons, Auto Shot, Concussive Shot, Distracting Shot, Flare, Passive

### Not yet verified (Classic text assumed)

Aspect of the Pack, Aspect of the Wild, Tranquilizing Shot, Track Giants, Counterattack, Track Dragonkin, Wyvern Sting, Volley, Attack, Defensive, Dive, Follow, Great Stamina, Growl, Natural Armor, Stay (Trueshot Aura and the pets' Claw and Bite were checked against the client and wowhead's Forever data on 2026-10-13, see above)

## Talents

### Beast Mastery

16 talents, 2 new. 31-point talent: Bestial Wrath.

#### Row 1 (0 points)

- **Deadly Aspects** (5 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: While Aspect of the Hawk is active, all normal ranged attacks have a 2% chance of increasing ranged attack speed by 30% for 12 sec. While Aspect of the Beast is active, all melee auto attacks have a 2% chance of increasing melee attack speed by 30% for 12 sec.
  - Rank 2: While Aspect of the Hawk is active, all normal ranged attacks have a 4% chance of increasing ranged attack speed by 60% for 24 sec. While Aspect of the Beast is active, all melee auto attacks have a 4% chance of increasing melee attack speed by 60% for 24 sec.
  - Rank 3: While Aspect of the Hawk is active, all normal ranged attacks have a 6% chance of increasing ranged attack speed by 90% for 36 sec. While Aspect of the Beast is active, all melee auto attacks have a 6% chance of increasing melee attack speed by 90% for 36 sec.
  - Rank 4: While Aspect of the Hawk is active, all normal ranged attacks have a 8% chance of increasing ranged attack speed by 120% for 48 sec. While Aspect of the Beast is active, all melee auto attacks have a 8% chance of increasing melee attack speed by 120% for 48 sec.
  - Rank 5: While Aspect of the Hawk is active, all normal ranged attacks have a 10% chance of increasing ranged attack speed by 150% for 60 sec. While Aspect of the Beast is active, all melee auto attacks have a 10% chance of increasing melee attack speed by 150% for 60 sec.
  - Classic (5 ranks):
    - Rank 1: While Aspect of the Hawk is active, all normal ranged attacks have a 1% chance of increasing ranged attack speed by 30% for 12 sec.
    - Rank 2: While Aspect of the Hawk is active, all normal ranged attacks have a 2% chance of increasing ranged attack speed by 30% for 12 sec.
    - Rank 3: While Aspect of the Hawk is active, all normal ranged attacks have a 3% chance of increasing ranged attack speed by 30% for 12 sec.
    - Rank 4: While Aspect of the Hawk is active, all normal ranged attacks have a 4% chance of increasing ranged attack speed by 30% for 12 sec.
    - Rank 5: While Aspect of the Hawk is active, all normal ranged attacks have a 5% chance of increasing ranged attack speed by 30% for 12 sec.
- **Endurance Training** (5 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the Health and Armor of your pets by 3%.
  - Rank 2: Increases the Health and Armor of your pets by 6%.
  - Rank 3: Increases the Health and Armor of your pets by 9%.
  - Rank 4: Increases the Health and Armor of your pets by 12%.
  - Rank 5: Increases the Health and Armor of your pets by 15%.
  - Classic (5 ranks):
    - Rank 1: Increases the Health of your pets by 3%.
    - Rank 2: Increases the Health of your pets by 6%.
    - Rank 3: Increases the Health of your pets by 9%.
    - Rank 4: Increases the Health of your pets by 12%.
    - Rank 5: Increases the Health of your pets by 15%.

#### Row 2 (5 points)

- **Focused Fire** (2 ranks, column 1) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases all damage you deal by 1% while your pet is active.
  - Rank 2: Increases all damage you deal by 2% while your pet is active.
- **Improved Aspect of the Monkey** (3 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the Dodge bonus of your Aspect of the Monkey by 2%. Additionally, your pet gains 50% of the effect of your Aspect of the Monkey ability.
  - Rank 2: Increases the Dodge bonus of your Aspect of the Monkey by 4%. Additionally, your pet gains 50% of the effect of your Aspect of the Monkey ability.
  - Rank 3: Increases the Dodge bonus of your Aspect of the Monkey by 6%. Additionally, your pet gains 50% of the effect of your Aspect of the Monkey ability.
  - Note: Higher-rank values taken from the nikftw dataset.
- **Improved Revive Pet** (2 ranks, column 3, column 4 before the 2026-10-30 hotfix) [unchanged]
  - Rank 1: Revive Pet's casting time is reduced by 3 sec, mana cost is reduced by 20%, and increases the health your pet returns with by an additional 15%.
  - Rank 2: Revive Pet's casting time is reduced by 6 sec, mana cost is reduced by 40%, and increases the health your pet returns with by an additional 30%.

#### Row 3 (10 points)

- **Pathfinding** (2 ranks, column 1, row 2 column 3 before the 2026-10-30 hotfix) [unchanged]
  - Rank 1: Increases the speed bonus of your Aspect of the Cheetah and Aspect of the Pack by 3%.
  - Rank 2: Increases the speed bonus of your Aspect of the Cheetah and Aspect of the Pack by 6%.
- **Bestial Swiftness** (1 rank, column 2) [CHANGED]
  - Increases the movement speed of your pets by 30%.
  - Classic: Increases the outdoor movement speed of your pets by 30%.
- **Unleashed Fury** (5 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the damage done by your pets and hawks by 3%.
  - Rank 2: Increases the damage done by your pets and hawks by 6%.
  - Rank 3: Increases the damage done by your pets and hawks by 9%.
  - Rank 4: Increases the damage done by your pets and hawks by 12%.
  - Rank 5: Increases the damage done by your pets and hawks by 15%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage done by your pets by 4%.
    - Rank 2: Increases the damage done by your pets by 8%.
    - Rank 3: Increases the damage done by your pets by 12%.
    - Rank 4: Increases the damage done by your pets by 16%.
    - Rank 5: Increases the damage done by your pets by 20%.

#### Row 4 (15 points)

- **Improved Mend Pet** (2 ranks, column 1) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Gives your Mend Pet spell a 15% chance of cleansing 1 Curse, Disease, Magic, or Poison effect from your pet each time it heals and reduces the Mana cost by 10%.
  - Rank 2: Gives your Mend Pet spell a 30% chance of cleansing 1 Curse, Disease, Magic, or Poison effect from your pet each time it heals and reduces the Mana cost by 20%.
  - Note: Higher-rank values taken from the nikftw dataset.
- **Ferocity** (5 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the critical strike chance of your pets and hawks by 2%.
  - Rank 2: Increases the critical strike chance of your pets and hawks by 4%.
  - Rank 3: Increases the critical strike chance of your pets and hawks by 6%.
  - Rank 4: Increases the critical strike chance of your pets and hawks by 8%.
  - Rank 5: Increases the critical strike chance of your pets and hawks by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases the critical strike chance of your pets by 3%.
    - Rank 2: Increases the critical strike chance of your pets by 6%.
    - Rank 3: Increases the critical strike chance of your pets by 9%.
    - Rank 4: Increases the critical strike chance of your pets by 12%.
    - Rank 5: Increases the critical strike chance of your pets by 15%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Summon Hawk** (1 rank, column 4) [NEW]
  - Cost: 80 Mana, 35 yd range, Instant, 6 sec cooldown
  - Command a hawk to dive-bomb your targeted enemy, dealing 53 Physical damage and continuing its assault for 18 sec. Only 2 hawks can be active at once. Summon Hawk shares its cooldown with Arcane Shot.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 5 (20 points)

- **Spirit Bond** (2 ranks, column 1) [unchanged]
  - Rank 1: While your pet is active, you and your pet will regenerate 1% of total health every 10 sec.
  - Rank 2: While your pet is active, you and your pet will regenerate 2% of total health every 10 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Intimidation** (1 rank, column 2) [CHANGED]
  - Requires: Bestial Swiftness (1/1)
  - Cost: 84 Mana, 100 yd range, Instant, 1 min cooldown
  - Command your pet to Stun the target for 3 sec on its next successful attack, which also gains 100% increased critical strike chance. Generates high threat.
  - Classic: Command your pet to intimidate the target on the next successful melee attack, causing a high amount of threat and stunning the target for 3 sec.
- **Bestial Discipline** (2 ranks, column 4) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the Focus regeneration of your pets by 10% and allows 25% of your Mana regeneration to continue while casting.
  - Rank 2: Increases the Focus regeneration of your pets by 20% and allows 50% of your Mana regeneration to continue while casting.
  - Classic (2 ranks):
    - Rank 1: Increases the Focus regeneration of your pets by 10%.
    - Rank 2: Increases the Focus regeneration of your pets by 20%.

#### Row 6 (25 points)

- **Frenzy** (5 ranks, column 3) [unchanged]
  - Requires: Ferocity (5/5)
  - Rank 1: Gives your pet a 20% chance to gain a 30% attack speed increase for 8 sec after dealing a critical strike.
  - Rank 2: Gives your pet a 40% chance to gain a 30% attack speed increase for 8 sec after dealing a critical strike.
  - Rank 3: Gives your pet a 60% chance to gain a 30% attack speed increase for 8 sec after dealing a critical strike.
  - Rank 4: Gives your pet a 80% chance to gain a 30% attack speed increase for 8 sec after dealing a critical strike.
  - Rank 5: Gives your pet a 100% chance to gain a 30% attack speed increase for 8 sec after dealing a critical strike.

#### Row 7 (30 points)

- **Bestial Wrath** (1 rank, column 2) [unchanged]
  - Requires: Intimidation (1/1)
  - Cost: 125 Mana, 100 yd range, Instant, 2 min cooldown
  - Send your pet into a rage causing 50% additional damage for 18 sec. While enraged, the beast does not feel pity or remorse or fear and it cannot be stopped unless killed.

### Marksmanship

16 talents, 5 new. 31-point talent: Sniper Shot.

#### Row 1 (0 points)

- **Hawk Eye** (3 ranks, column 1) [unchanged]
  - Rank 1: Increases the range of your ranged weapons by 2 yards.
  - Rank 2: Increases the range of your ranged weapons by 4 yards.
  - Rank 3: Increases the range of your ranged weapons by 6 yards.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Concussive Shot** (5 ranks, column 2) [unchanged]
  - Rank 1: Gives your Concussive Shot a 4% chance to stun the target for 3 sec.
  - Rank 2: Gives your Concussive Shot a 8% chance to stun the target for 3 sec.
  - Rank 3: Gives your Concussive Shot a 12% chance to stun the target for 3 sec.
  - Rank 4: Gives your Concussive Shot a 16% chance to stun the target for 3 sec.
  - Rank 5: Gives your Concussive Shot a 20% chance to stun the target for 3 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Lethal Attacks** (5 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your critical strike chance with all attacks by 1%.
  - Rank 2: Increases your critical strike chance with all attacks by 2%.
  - Rank 3: Increases your critical strike chance with all attacks by 3%.
  - Rank 4: Increases your critical strike chance with all attacks by 4%.
  - Rank 5: Increases your critical strike chance with all attacks by 5%.
  - Classic (5 ranks):
    - Rank 1: Increases your critical strike chance with ranged weapons by 1%.
    - Rank 2: Increases your critical strike chance with ranged weapons by 2%.
    - Rank 3: Increases your critical strike chance with ranged weapons by 3%.
    - Rank 4: Increases your critical strike chance with ranged weapons by 4%.
    - Rank 5: Increases your critical strike chance with ranged weapons by 5%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 2 (5 points)

- **Improved Stings** (3 ranks, column 1) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the damage of your Serpent Sting ability by 6%, reduces the cooldown of your Viper Sting ability by 2 sec, and increases the duration of your Scorpid Sting ability by 15 sec.
  - Rank 2: Increases the damage of your Serpent Sting ability by 12%, reduces the cooldown of your Viper Sting ability by 4 sec, and increases the duration of your Scorpid Sting ability by 30 sec.
  - Rank 3: Increases the damage of your Serpent Sting ability by 18%, reduces the cooldown of your Viper Sting ability by 6 sec, and increases the duration of your Scorpid Sting ability by 45 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Efficiency** (5 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the Mana cost of your Shots, Stings, and melee abilities by 3%.
  - Rank 2: Reduces the Mana cost of your Shots, Stings, and melee abilities by 6%.
  - Rank 3: Reduces the Mana cost of your Shots, Stings, and melee abilities by 9%.
  - Rank 4: Reduces the Mana cost of your Shots, Stings, and melee abilities by 12%.
  - Rank 5: Reduces the Mana cost of your Shots, Stings, and melee abilities by 15%.
  - Classic (5 ranks):
    - Rank 1: Reduces the Mana cost of your Shots and Stings by 2%.
    - Rank 2: Reduces the Mana cost of your Shots and Stings by 4%.
    - Rank 3: Reduces the Mana cost of your Shots and Stings by 6%.
    - Rank 4: Reduces the Mana cost of your Shots and Stings by 8%.
    - Rank 5: Reduces the Mana cost of your Shots and Stings by 10%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Careful Aim** (5 ranks, column 3) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your Attack Power by 20% of your Intellect.
  - Rank 2: Increases your Attack Power by 40% of your Intellect.
  - Rank 3: Increases your Attack Power by 60% of your Intellect.
  - Rank 4: Increases your Attack Power by 80% of your Intellect.
  - Rank 5: Increases your Attack Power by 100% of your Intellect.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 3 (10 points)

- **Rapid Killing** (2 ranks, column 1) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the cooldown on your Rapid Fire ability by 1 min. In addition, when you kill a non-trivial enemy or it dies while afflicted by your Serpent Sting, you gain Rapid Killing, increasing the damage of your next Shot ability within 20 sec by 10%.
  - Rank 2: Reduces the cooldown on your Rapid Fire ability by 2 min. In addition, when you kill a non-trivial enemy or it dies while afflicted by your Serpent Sting, you gain Rapid Killing, increasing the damage of your next Shot ability within 40 sec by 20%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Arcane Shot** (5 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the cooldown of your Arcane Shot by 0.3 sec. Does not affect the cooldown of abilities which share a cooldown with Arcane Shot.
  - Rank 2: Reduces the cooldown of your Arcane Shot by 0.6 sec. Does not affect the cooldown of abilities which share a cooldown with Arcane Shot.
  - Rank 3: Reduces the cooldown of your Arcane Shot by 0.9 sec. Does not affect the cooldown of abilities which share a cooldown with Arcane Shot.
  - Rank 4: Reduces the cooldown of your Arcane Shot by 1.2 sec. Does not affect the cooldown of abilities which share a cooldown with Arcane Shot.
  - Rank 5: Reduces the cooldown of your Arcane Shot by 1.5 sec. Does not affect the cooldown of abilities which share a cooldown with Arcane Shot.
  - Classic (5 ranks):
    - Rank 1: Reduces the cooldown of your Arcane Shot by 0.2 sec.
    - Rank 2: Reduces the cooldown of your Arcane Shot by 0.4 sec.
    - Rank 3: Reduces the cooldown of your Arcane Shot by 0.6 sec.
    - Rank 4: Reduces the cooldown of your Arcane Shot by 0.8 sec.
    - Rank 5: Reduces the cooldown of your Arcane Shot by 1 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Lone Wolf** (1 rank, column 4) [NEW]
  - You deal 20% increased damage with all attacks while you do not have an active pet.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 4 (15 points)

- **Trueshot Aura** (1 rank, column 2) [CHANGED]
  - Cost: 180 Mana, Instant
  - Increases the Ranged Attack Power of party members within 45 yards by 30. Lasts 30 min.
  - Classic: Increases the attack power of party members within 45 yards by 50. Lasts 30 min.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Mortal Shots** (5 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Requires: Careful Aim (5/5)
  - Rank 1: Increases the critical strike damage bonus on all ranged abilities by 6%.
  - Rank 2: Increases the critical strike damage bonus on all ranged abilities by 12%.
  - Rank 3: Increases the critical strike damage bonus on all ranged abilities by 18%.
  - Rank 4: Increases the critical strike damage bonus on all ranged abilities by 24%.
  - Rank 5: Increases the critical strike damage bonus on all ranged abilities by 30%.
  - Classic (5 ranks):
    - Rank 1: Increases your ranged weapon critical strike damage bonus by 6%.
    - Rank 2: Increases your ranged weapon critical strike damage bonus by 12%.
    - Rank 3: Increases your ranged weapon critical strike damage bonus by 18%.
    - Rank 4: Increases your ranged weapon critical strike damage bonus by 24%.
    - Rank 5: Increases your ranged weapon critical strike damage bonus by 30%.

#### Row 5 (20 points)

- **Rapid Recuperation** (2 ranks, column 1) [NEW] [ranks settled by the 70338 trait curves]
  - Requires: Rapid Killing (2/2)
  - Rank 1: Hitting a target with your Serpent Sting ability grants you 25% and consuming Rapid Killing grants you 50% of your Mana regeneration while casting for the next 15 sec.
  - Rank 2: Hitting a target with your Serpent Sting ability grants you 50% and consuming Rapid Killing grants you 100% of your Mana regeneration while casting for the next 30 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Barrage** (3 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the damage done by your Multi-Shot, Aimed Shot, and Volley abilities by 3%.
  - Rank 2: Increases the damage done by your Multi-Shot, Aimed Shot, and Volley abilities by 6%.
  - Rank 3: Increases the damage done by your Multi-Shot, Aimed Shot, and Volley abilities by 9%.
  - Classic (3 ranks):
    - Rank 1: Increases the damage done by your Multi-Shot and Volley spells by 5%.
    - Rank 2: Increases the damage done by your Multi-Shot and Volley spells by 10%.
    - Rank 3: Increases the damage done by your Multi-Shot and Volley spells by 15%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Scatter Shot** (1 rank, column 4) [unchanged]
  - Cost: 84 Mana, 15 yd range, Instant, 30 sec cooldown
  - A short-range shot that deals 50% weapon damage and disorients the target for 4 sec. Any damage caused will remove the effect. Turns off your attack when used.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 6 (25 points)

- **Ranged Weapon Specialization** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases the damage you deal with ranged weapons by 1%.
  - Rank 2: Increases the damage you deal with ranged weapons by 2%.
  - Rank 3: Increases the damage you deal with ranged weapons by 3%.
  - Rank 4: Increases the damage you deal with ranged weapons by 4%.
  - Rank 5: Increases the damage you deal with ranged weapons by 5%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 7 (30 points)

- **Sniper Shot** (1 rank, column 2) [CHANGED]
  - Requires: Trueshot Aura (1/1)
  - Cost: 365 Mana, 8-35 yd range, 4 sec cast, 15 sec cooldown
  - A steady snipe that increases ranged damage by 160.
  - Classic: An aimed shot that increases ranged damage by 70.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

### Survival

18 talents, 8 new. 31-point talent: Lacerating Strikes.

#### Row 1 (0 points)

- **Improved Tracking** (5 ranks, column 2) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: While tracking Beasts, Demons, Dragonkin, Elementals, Giants, Humanoids, or Undead, all damage you deal to the tracked creature type is increased by 1%.
  - Rank 2: While tracking Beasts, Demons, Dragonkin, Elementals, Giants, Humanoids, or Undead, all damage you deal to the tracked creature type is increased by 2%.
  - Rank 3: While tracking Beasts, Demons, Dragonkin, Elementals, Giants, Humanoids, or Undead, all damage you deal to the tracked creature type is increased by 3%.
  - Rank 4: While tracking Beasts, Demons, Dragonkin, Elementals, Giants, Humanoids, or Undead, all damage you deal to the tracked creature type is increased by 4%.
  - Rank 5: While tracking Beasts, Demons, Dragonkin, Elementals, Giants, Humanoids, or Undead, all damage you deal to the tracked creature type is increased by 5%.
- **Deflection** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases your Parry chance by 2%.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Increases your Parry chance by 3%.
  - Rank 4: Increases your Parry chance by 4%.
  - Rank 5: Increases your Parry chance by 5%.

#### Row 2 (5 points)

- **Entrapment** (5 ranks, column 1) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: When your traps are triggered, all affected targets are Entrapped, preventing them from moving for 1 sec.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Rank 4: Rank 4 values not yet captured from footage.
  - Rank 5: Rank 5 values not yet captured from footage.
  - Classic (5 ranks):
    - Rank 1: Gives your Immolation Trap, Frost Trap, and Explosive Trap a 5% chance to entrap the target, preventing them from moving for 5 sec.
    - Rank 2: Gives your Immolation Trap, Frost Trap, and Explosive Trap a 10% chance to entrap the target, preventing them from moving for 5 sec.
    - Rank 3: Gives your Immolation Trap, Frost Trap, and Explosive Trap a 15% chance to entrap the target, preventing them from moving for 5 sec.
    - Rank 4: Gives your Immolation Trap, Frost Trap, and Explosive Trap a 20% chance to entrap the target, preventing them from moving for 5 sec.
    - Rank 5: Gives your Immolation Trap, Frost Trap, and Explosive Trap a 25% chance to entrap the target, preventing them from moving for 5 sec.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Savage Strikes** (2 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases the critical strike chance of all your melee abilities by 2%.
  - Rank 2: Increases the critical strike chance of all your melee abilities by 4%.
  - Classic (2 ranks):
    - Rank 1: Increases the critical strike chance of Raptor Strike and Mongoose Bite by 10%.
    - Rank 2: Increases the critical strike chance of Raptor Strike and Mongoose Bite by 20%.
  - Note: Rank 1 from footage (2% crit on all melee abilities, replacing Classic's 10% on Raptor Strike and Mongoose Bite). Rank 2 not shown, scaled like Classic (linear, 2x at max rank) to 4%.
- **Survivalist** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases your total Health by 2%.
  - Rank 2: Increases total health by 4%.
  - Rank 3: Increases total health by 6%.
  - Rank 4: Increases total health by 8%.
  - Rank 5: Increases total health by 10%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Wing Clip** (3 ranks, column 4) [unchanged]
  - Rank 1: Gives your Wing Clip ability a 7% chance to immobilize the target for 5 sec.
  - Rank 2: Gives your Wing Clip ability a 8% chance to immobilize the target for 5 sec.
  - Rank 3: Gives your Wing Clip ability a 12% chance to immobilize the target for 5 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 3 (10 points)

- **Clever Traps** (2 ranks, column 1) [unchanged]
  - Rank 1: Increases the duration of Freezing and Frost trap effects by 15% and the damage of Immolation and Explosive trap effects by 15%.
  - Rank 2: Increases the duration of Freezing and Frost trap effects by 30% and the damage of Immolation and Explosive trap effects by 30%.
- **Surefooted** (3 ranks, column 2) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your hit chance by 1% and reduces the duration of movement impairing effects on you by 10%.
  - Rank 2: Increases your hit chance by 2% and reduces the duration of movement impairing effects on you by 20%.
  - Rank 3: Increases your hit chance by 3% and reduces the duration of movement impairing effects on you by 30%.
  - Classic (3 ranks):
    - Rank 1: Increases hit chance by 1% and increases the chance movement impairing effects will be resisted by an additional 5%.
    - Rank 2: Increases hit chance by 2% and increases the chance movement impairing effects will be resisted by an additional 10%.
    - Rank 3: Increases hit chance by 3% and increases the chance movement impairing effects will be resisted by an additional 15%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Deterrence** (1 rank, column 3) [unchanged]
  - Cost: Instant, 5 min cooldown
  - When activated, increases your Dodge and Parry chance by 25% for 10 sec.

#### Row 4 (15 points)

- **Survival Tactics** (2 ranks, column 1) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your chance to hit with your Trap and Feign Death abilities by 5%.
  - Rank 2: Increases your chance to hit with your Trap and Feign Death abilities by 10%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Predator's Edge** (5 ranks, column 2) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your melee critical strike damage by 6% and your offhand weapon damage by 10%.
  - Rank 2: Increases your melee critical strike damage by 12% and your offhand weapon damage by 20%.
  - Rank 3: Increases your melee critical strike damage by 18% and your offhand weapon damage by 30%.
  - Rank 4: Increases your melee critical strike damage by 24% and your offhand weapon damage by 40%.
  - Rank 5: Increases your melee critical strike damage by 30% and your offhand weapon damage by 50%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Counterattack** (1 rank, column 3) [unchanged]
  - Requires: Deterrence (1/1)
  - Cost: 30 Mana, Melee Range, Instant, 5 sec cooldown
  - A strike that becomes active after parrying an opponent's attack. This attack deals 50% weapon damage plus 13 and immobilizes the target for 5 sec. Counterattack cannot be blocked, dodged, or parried.

#### Row 5 (20 points)

- **Resourcefulness** (2 ranks, column 1) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the mana cost of your Trap abilities and melee abilities by 30%. In addition, your critical strikes have a 30% chance to allow 50% of your Mana regeneration to continue while casting for 30 sec.
  - Rank 2: Reduces the mana cost of your Trap abilities and melee abilities by 60%. In addition, your critical strikes have a 60% chance to allow 100% of your Mana regeneration to continue while casting for 60 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Expose Prey** (2 ranks, column 2) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Your attacks against targets with Hunter's Mark have a 5% chance to activate your Mongoose Bite for 5 sec.
  - Rank 2: Your attacks against targets with Hunter's Mark have a 10% chance to activate your Mongoose Bite for 10 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Survivalist's Discipline** (2 ranks, column 3) [NEW] [ranks settled by the 70338 trait curves]
  - Rank 1: Reduces the cooldown of your Trap and Deterrence abilities by 20%.
  - Rank 2: Reduces the cooldown of your Trap and Deterrence abilities by 40%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Strider Kick** (1 rank, column 4) [NEW]
  - Cost: 61 Mana, Melee Range, Instant, 8 sec cooldown
  - A powerful kick that deals 100% melee weapon damage.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 6 (25 points)

- **Lightning Reflexes** (5 ranks, column 3) [CHANGED] [ranks settled by the 70338 trait curves]
  - Rank 1: Increases your Agility by 2%.
  - Rank 2: Increases your Agility by 4%.
  - Rank 3: Increases your Agility by 6%.
  - Rank 4: Increases your Agility by 8%.
  - Rank 5: Increases your Agility by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases your Agility by 3%.
    - Rank 2: Increases your Agility by 6%.
    - Rank 3: Increases your Agility by 9%.
    - Rank 4: Increases your Agility by 12%.
    - Rank 5: Increases your Agility by 15%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 7 (30 points)

- **Lacerating Strikes** (1 rank, column 2) [NEW]
  - Requires: Expose Prey (2/2)
  - Your Mongoose Bite also causes the target to Bleed for damage over 21 sec equal to 40% of the damage done by Mongoose Bite.
