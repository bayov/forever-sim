# Warlock

Source: wowforevertalents.com dataset (BlizzCon 2026 footage overlaid on Classic Era 1.15.9 client tables), data version 2026-09-13/14. See [../README.md](../README.md) for caveats. Numbers on new talents were read off level 38 demo characters, so absolute damage and mana values are not level 60 values.

Talents: 52 total, 23 new, 26 changed, 3 unchanged (verified).

Row N needs 5*(N-1) points spent in that tree. Row 1 is the top row. Rows 3, 4, 5 and 7 hold the 11, 16, 21 and 31 point talents.

Warning on multi-rank NEW and CHANGED talents: the footage showed rank 1 only. The dataset scaled the other ranks linearly from rank 1, which sometimes produces nonsense (for example Maelstrom Weapon rank 5 reading 'stacks up to 25 times'). Treat rank 1 as observed and the rest as a guess until the beta client is out. The [ranks settled: 70338 trait curves] tag marks every multi-rank new or changed talent. Read the Note line, it says when a higher rank was actually seen on a BlizzCon slide.

## Blizzard hotfixes of December 1, 2026

- "Fixed an issue where succubus and incubus were not getting the correct spell critical strike chance." No number. The sim gives the demons the warlock's spell crit and none of their own (EV-0081), which is what Blizzard said they should have, so it stays (user ruling 2026-12-03, orchestration/standards.md 45; notes.md Need to Verify).
- "Stamina now provides 15 health per point" names players: the sim gives demons 10 a point of their own Stamina still (same ruling, Need to Verify). The demons' health from the warlock's Stamina (2 a point) is unchanged.

## Hotfix 113766 (November 10, build 1.60.1.70888)

- Wrack: 30% less damage. Server hotfix 113766, SpellEffect 1349556: 25.2 a second plus 1.75 a level above 40 (60.2 at 60, was 86) and a 0.2002 coefficient (was 0.286).
- Wrack no longer makes Corruption and Bane of Agony deal 10% more. While it is channelled, the warlock's Corruption, Siphon Life and Bane of Agony on the target tick 100% faster (SpellEffect 1349557, aura 4 value 100) and still last their full duration, so they get extra ticks. How the sim times it, from the developers' note ("the time it skips is kept after Wrack's channel ends or is interrupted"): the tick timer runs at double speed exactly while the channel is up, and keeps its progress when the channel ends, early or not; a spell cast or refreshed mid-channel starts at the fast speed; progress towards a tick the spell doesn't reach before it runs out is lost (no partial tick); Wrack's own ticks are unchanged. Bane of Agony still steps up every 4 ticks and stays at 150% past its 12th. These are our reading until a combat log shows them.
- Soul Siphon: 4 / 8 / 12% for each of Corruption, Siphon Life and Bane of Agony on the target, up to 36% (it counted the curse and any bane before).
- Imp Firebolt rank 1: 6 to 8 at level 5 (SpellEffect 681913: base 6, variance 0.333, 0.3 a level). The notes raise ranks 2 to 4 too, with no numbers and no server row: they keep the client's.
- Affliction keeps its talents and Undead, and its rotation swaps Bane of Doom for Bane of Agony, recasts Corruption 2.5 sec early and channels Wrack whenever nothing else is due: 1075.5 / 1076.9 / 1064.0 at 120 / 180 / 300 sec (was 1004.7 / 1034.4 / 1032.2; 956.2 at 180 on the old rotation). It passes Destruction (1062.8) at 180 sec.

## Development notes of November 2 (client 1.60.1.70753, round 70753)

The Warlock lines of Blizzard's notes of 2026-11-02 (post 9) and how the sim takes them (orchestration/round_70753/warlock.md has the ledger):

- Wrack: 0.286 spell damage a tick (was 0.143) and base damage 36 + 2.5 a level above 40, 86 a second at 60 (was 36). The 70753 client still has 36 and 0.143, so these are the notes' values (standards 37).
- Shadow and Flame: 4 / 8 / 12 / 16 / 20% Shadow or Fire damage (was 2 to 10%). The client's trait curves still read 2 to 10; notes' values. Destruction +66 DPS at 180 sec, Destruction fire +19.
- Demons get 2 health a point of the warlock's Stamina (was 7.5). No DPS effect.
- Already in the sim: Spellstone gives Shadow damage only (client 70630), Bane of Agony's ticks read spell damage as they land (every Forever damage over time spell does), Improved Drains covers Drain Mana and not Wrack (the 10-30 hotfix), and Amplify Curse adds 50% to Bane of Agony's base (now confirmed by the notes).
- Drain Soul's lower shard chance: the sim counts no Soul Shards.
- Affliction is a Wrack build now (05500021035001351-0050003201-005004): deep Affliction with Siphon Life, Soul Siphon and Wrack as the main spell, and the Imp sacrificed for 15% Shadow damage with no demon out. Undead (the Orc's Command has no demon). 1004.9 / 1034.1 / 1032.2 at 120 / 180 / 300 sec against 997.4 / 1015.6 / 996.8 for the Shadow Bolt Affliction build, which stays as its own preset (Affliction Shadow Bolt). The same Wrack build with the Succubus out is 33 behind at 180 sec, Shadow Bolt Affliction with the Imp sacrificed 82 behind, Destruction with the Imp sacrificed 30 behind Destruction, and Amplify Curse and Shadowburn are even with the builds they'd join (searched 2026-11-03).
- Races: Orc for Destruction, Demonology and Shadow Bolt Affliction, Undead for Affliction and Destruction fire; the Human is the best Alliance race for each. Destruction (1063.4 at 180 sec) passes Demonology (1053.9) and was the class default until 2026-11-12, when Affliction, the best at 180 sec after hotfix 113766 (1070.8 against 1062.8 in the deployed report), took it by the user's ruling.

## Level 60 presets: Affliction is an Orc (2026-11-02)

- Affliction and its two curse duty builds move from the Human to the Orc (fairness-20261101-2). At 30 yd (standards 33), 180 +- 20 sec, 20000 iterations, seed 1, each race with its own setup: Orc 1013.6, Human 1012.7, Undead 1010.8, Gnome 1009.9, Troll 1006.6. The Human stays the best Alliance race. At 120 / 180 / 300 sec Affliction goes from 1015.2 / 1012.6 / 996.2 to 1015.0 / 1013.6 / 996.3, the Curse of the Elements duty from 999.9 / 1003.7 / 989.5 to 999.4 / 1005.2 / 990.2, the Curse of Recklessness duty from 998.3 / 997.4 / 983.1 to 998.2 / 999.6 / 984.2.

## Level 60 presets: Demonology's own gear set (2026-11-02)

- Demonology wears a synthetic set of its own (standards 34, user ruling on fairness-20261031-1), like the Arcane mage: the shared set's slots, budget, enchants, wand and trinkets in Demonology's own Season of Discovery mix (`orchestration/gear_targets.md`), with more crit and less spell power and Intellect (130 crit rating against 96, 396 spell power against 412, 136 Intellect against 148, the same 100 hit rating). Orc at 120 / 180 / 300 sec: +6.9 / +7.2 / +7.6 (1052.7 at 180), the duty builds +6.4 to +8.0. The rotation knobs and the Orc stay. [sim-status.md](../sim-status.md) has the numbers.

## Level 60 presets: Suppression on Demonology and the explosives (2026-10-24)

- Demonology takes Suppression 5/5 (standards 26: a threat talent every warlock build must take, the other builds already did). The talent search with it pinned (`tools/rotopt -require suppression`) on the shared set, which it caps at 16% spell hit, gives `051-0305003131221001351-0550004` for Demonology and its curse duty build: Agonizing Flames' three points and one of Ruin went to Suppression, and one to Improved Corruption. Keeping Agonizing Flames by dropping Demonic Pact is 90 behind, and the old Demonology hit set would put it 4% over the cap (13 behind). Suppression costs 67.1 / 68.1 / 66.2 at 120 / 180 / 300 sec (Demonology 1081.4 / 1065.1 / 1035.4, curse duty 1063.8 / 1053.7 / 1026.5); Demonology is still the best warlock build.
- Explosives only when they gain (standards 11): the Goblin Sapper alone stays on every build (2.7 to 7.6 ahead of none at 120 / 180 / 300 sec on both seed sets); every other explosive costs 1.2 to 6.7 on top of it, its 1 sec cast taking a Shadow Bolt's place. Since the 10 yd explosive reach (2026-11-01) the warlocks stand outside it, so they carry no explosives.

## Level 60 presets after the wowsims/forever alignment (2026-10-23)

The demons now take wowsims/forever's measured stat shares and melee (about 4% less on every build), so the sim's Level 60 presets were searched again (talents, rotation knobs, demon and sacrifice choices, races, consumes); [sim-status.md](../sim-status.md) has the numbers.

- Destruction fire sacrifices the Succubus before the pull (Demonic Sacrifice, 15% Fire damage) and keeps no demon out: `252-0050003201-0050345003101351`, 986.1 against 981.0 for the best build with the Succubus out at 180 sec. The three Shadow builds keep their talents and the Succubus out; sacrificing the Imp with no demon out loses 31 on Destruction and 84 on Affliction.
- Every build casts a new Immolate only with more than 15 sec of the fight left, Demonology and the fire build a new Corruption too, and the fire build recasts both 1.5 sec early (was 2): +0.3 to +2.2 at 120 / 180 / 300 sec on both seed sets.
- The Human stays first on every build (the fire build ties the Orc). The spell hit cap is unchanged at 16%, and the consumes are unchanged (Major Spellblasting Potion, Caustic Smog Potion and the Flask of Natural Aggression all lose).
- Race re-pick (2026-10-27, orchestration/standards.md items 29 and 16, after dev notes post 8: Orc Blood Fury 2 min, Troll Berserking 15 sec, Undead Touch of the Grave 15 sec): Demonology and Destruction are Orc (1051.8 and 1001.5 at 180 sec, 1.6 and 1.4 ahead of the Human), Destruction fire is Undead (986.4, 4.5 ahead of the Human); Affliction stays Human (a tie with the Orc). The curse duty builds follow their base.

## Beta client 1.60.1.70425 (2026-10-16)

The sim is on 70425 for the warlock since 2026-10-16 (wago.tools DB2 tables of builds 1.60.1.70338 and 1.60.1.70425 diffed: TraitNode, TraitNodeEntry, TraitDefinition, TraitDefinitionEffectPoints, CurvePoint, TraitCond, TraitEdge, SpellEffect, SpellMisc, SpellCooldowns, SpellPower, SpellLevels, SpellAuraOptions, SpellClassOptions).

- Talents: Malediction (1225177) is gone. Its node (105923, row 2 column 1) is Grim Reach now (18218, 2 ranks, 10 / 20% range on the Affliction spells, nothing for damage). Shadow Mastery is 2% a rank (2 / 4 / 6 / 8 / 10%) on both its effects, the direct damage of Shadow Bolt, Shadowburn and Death Coil and the Affliction damage over time spells; it was 1% a rank. No other warlock talent curve, gate or prerequisite changed.
- Curse of Recklessness, every rank: the dummy effect (aura 4, 20 / 45 / 65 / 90, the old target attack power) is gone. Its slot holds the fear prevention (aura 92) that was effect 2. The armor (aura 674, 175 / 285 / 395 / 505) is unchanged, so the raid's Curse of Recklessness in the sim (505 armor, no attack power, the minor armor slot shared with Faerie Fire) holds.
- Demon Skin and Demon Armor take their armor through aura 674 in place of 22 with the same values. 70425 moved about 280 armor effects (Frost and Ice Armor, Mark of the Wild, Devotion Aura, item armor) to aura 674, the client's armor aura, so nothing changes for the sim.
- Siphon Life's ticks can crit by the client now (SPELL_ATTR8_PERIODIC_CAN_CRIT), which the sim already did (forever-bugs #303).
- No damage change: Bane of Doom, Shadow Bolt, Immolate, Corruption, Bane of Agony, Conflagrate, Incinerate and Death Coil are byte-identical. The rest is crowd control flags, Destructive Reach and Amplify Curse masks and Ritual / Portal of Summoning.

## Beta client 1.60.1.70338 (2026-10-12)

The beta client's warlock tree (hyjal.cc's bundle of build 1.60.1.69876, `tools/forever_talents/client/warlock.json` in the sim repo) and spells (wago.tools DB2 tables of build 1.60.1.70338, ForeverChanges' talent calculator and spellbook for the same build), against the BlizzCon data below. The sim follows the client since 2026-10-12, and `tools/forever_talents/data/warlock.json` is generated from the client tree. The per-talent text further down is superseded where it differs.

Tree:

- Positions, rank counts and prerequisites held, except that Drain Hope became Wrack before the beta opened (build 1.60.1.69893): a 6 sec channel of 36 Shadow damage a second (14.3% coefficient a tick, 200 mana) that makes the warlock's Corruption and Bane of Agony deal 10% more while it lasts. Soul Harvesting is Soul Harvest since 1.60.1.70338.
- Ranks 2 and up are real numbers now, and every talent the sim models was checked against its per-rank curve in TraitDefinitionEffectPoints (build 1.60.1.70338, through TraitDefinition and CurvePoint), which overrides the rank 1 spell's SpellEffect points: all match (2026-10-12). The one curve the sim does not use is Fire and Brimstone's first effect (3 / 7 / 10%, a dummy aura the tooltip does not show). Improved Drains is 7 / 13 / 20% on Drain Life, Drain Soul and Wrack (no per-effect bonus any more, that moved to Soul Siphon: 4 / 8 / 12% for each other Affliction effect on the target, up to 3). Fel Concentration and Intensity are 23 / 47 / 70%. Pandemic is 33 / 67 / 100% more critical strike bonus. Nightfall is 2 / 4%. Soul Harvest is 50 / 100% for 10 sec at both ranks. Improved Bane of Agony is 5 / 10%. Shadow Mastery is 1% a rank.
- Demonology: Unholy Power is 2% a rank on all pet damage, Fel Vitality 5% a rank (pet health and mana, and the warlock's mana), Demonic Energies 8 / 15% and 50 / 100%, Master Summoner 2 / 4 sec and 20 / 40%, Decimation 45 / 90% off Soul Fire's cooldown and 20 / 40% off its cast (10 sec at both ranks, below 35% health at both ranks, granted by a Shadow Bolt or Searing Pain that lands) and 3 / 6% on their hits, Demonic Brand 2 / 4 / 6 pet attacks of 65 to 68 plus 7.8% of the warlock's spell power of the school, which never miss (ATTR_EX_3_ALWAYS_HIT on 1293697 and 1293698) (10 sec at every rank, 17 / 33 / 50% less threat), Improved Felhunter 2 / 4 / 6 sec, Demonic Knowledge 33 / 67 / 100% of the level as spell damage for the warlock and the demon, Master Demonologist 2% a rank.
- Destruction: Improved Shadow Bolt is 4% a rank for 12 sec at every rank, from the warlock's own attacks only and with no charges (Shadow Vulnerability, 17794, "damage taken from caster"). Cataclysm is 3 / 6 / 10%, Aftermath 10% a rank on Immolate's direct damage, Ruin 20% a rank, Agonizing Flames 3 / 7 / 10% (each percent row multiplies the others: Immolate's hit at Aftermath 5/5 and Agonizing Flames 3/3 is 1.5 × 1.1), Fire and Brimstone 8 / 17 / 25%, Shadow and Flame 2% a rank and 20% a rank, 20 sec at every rank.

Spells at level 60 (client SpellEffect, SpellLevels, SpellPower, SpellMisc; most damage is about half of 1.12, the damage over time coefficients went up):

- Shadow Bolt rank 10 253 to 283 (1.12 482 to 538), 85.7%. Rank 9 237 to 265. Rank 10, Immolate rank 8 and Corruption rank 7 come from Ahn'Qiraj books, which the client has with no source and no trainer, so the sim's Forever ruleset stops at Shadow Bolt IX, Immolate VII and Corruption VI.
- Immolate rank 8 158 and 5 ticks of 55 (1.12 279 and 510), 20% and 13% a tick.
- Corruption rank 7 6 ticks of 73 (1.12 822 in all), 20% a tick (1.12 16.7%). Ranks 1 and 2 last 12 and 15 sec. Rank 7 is an Ahn'Qiraj book, so the sim's Forever top rank is 6, 6 ticks of 57.
- Bane of Agony (was Curse of Agony) rank 6 552 over 24 sec (1.12 1044), 13.3% a tick (1.12 8.3%).
- Bane of Doom (was Curse of Doom) 1742 after 1 min (1.12 3200), 400% (1.12 100%).
- Siphon Life is a talent with trainer ranks behind it, 11 / 19 / 29 / 41 every 3 sec at 30 / 38 / 48 / 58, 5% a tick.
- Drain Life rank 6 51 a second, Drain Soul rank 4 84 every 3 sec (1.12 91), both 10% a tick.
- Searing Pain rank 6 107 to 126 (1.12 208 to 244), Soul Fire rank 2 389 to 488 (1.12 715 to 894), Death Coil rank 3 460 for 600 mana.
- Shadowburn is a talent with trainer ranks from 20 (rank 6 258 to 288, 1.12 462 to 514), 8 sec shard window.
- Conflagrate is a row 4 talent with trainer ranks from 25 (rank 6 251 to 313, 1.12 447 to 557), 10 sec cooldown.
- Incinerate is the Destruction capstone with trainer ranks at 40, 50 and 60 (rank 3 201 to 233, 71.4%, 2.5 sec, 325 mana), 25% more with the warlock's Immolate on the target.
- Life Tap converts its points plus one health a point of Spirit, times Improved Life Tap ($m1 + $SPI), 424 at rank 6 and level 60, and no longer scales with spell power.
- Banes and curses are two slots: one bane (Agony, Doom, Havoc) and one curse per warlock on a target. Curse of Recklessness takes the same 505 armor as Faerie Fire and shares its minor armor slot, so the two don't stack: with a Faerie Fire up a warlock's Curse of Recklessness can't land. The sim's Level 60 presets leave the raid's curses to other players and have one Curse duty preset each, casting Curse of the Elements (standards 23, see sim-status). Curse of Shadow is gone. Curse of the Elements is a trainer spell from 20 with 4 ranks, 30 / 45 / 60 / 75 resistance and 4 / 6 / 8 / 10% more damage taken from every magic school. Curse of Recklessness takes 505 armor and gives no attack power.
- Firestone and Spellstone are weapon imbues now (the same enchant effect as the shaman imbues, so they stack with an oil): Major Firestone gives Fire damage up to 21 and 2% spell crit, Major Spellstone Shadow damage up to 21 and 2% spell haste (its damage row was Misc 36, Fire and Shadow, until client 1.60.1.70630 made it 32, Shadow only).
- Rain of Fire is an 8 sec channel firing a wave every 2 sec, 221.2 at 60 for rank 4 (8.3%), each wave rolling hit and crit on each target.
- The demons hit for about half too: Firebolt rank 7 43 to 48, Lash of Pain rank 6 50. Firebolt flies at Speed 16 and the Imp casts it back to back.
- Summoning a demon with one out: the old demon stays until the cast ends, stunned for its first 6 sec (Summoning Disorientation, 1249755, read from its name and the development notes; the row's effects are dummies). Master Summoner's and Fel Domination's cost cuts multiply (30% of the mana at 2/2 under Fel Domination).
- Demonic Sacrifice swapped its schools and lasts 2 hours: the Imp gives 15% Shadow damage, the Succubus 15% Fire damage, the Voidwalker 2% of maximum mana every 4 sec, the Felhunter 3% of maximum health every 4 sec.
- Demonheart Raiment (item set 2100) is Forever's warlock Tier 1: 2 pieces 1% hit, 3 pieces Banish 1.5 sec faster, 4 pieces up to 21 spell damage against Demons, 5 pieces 20% more mana from Life Tap at no extra health. Its pieces carry no stats in the client yet.
- 2026-10-01 build (70170, development notes post 4): Hellfire can crit and Drain Soul stops when another spell is cast. 2026-10-08 build (70291, post 5): Soul Harvest really gives its regeneration, the current demon is stunned while a new one is summoned, Demonic Brand's bonus damage is high threat only as Shadow, and Shadow Bolt ranks 2 to 4 were retuned (rank 4 58 to 66). 2026-09-24: Eureka! (Gnome) costs 10% less for every class, and the Voidwalker's Sacrifice scales with 10% of the warlock's spell healing.

## Forever sources check (2026-10-13)

Every warlock mechanic the sim models was checked again against Blizzard's Rogue and Warlock deep dive (https://worldofwarcraft.blizzard.com/en-us/news/24310968, 2026-10-07), the beta development notes (https://us.forums.blizzard.com/en/wow/t/2360696, posts of 2026-09-24, 10-01 and 10-08), foreverchanges.pro (class, spellbook, talents and patch notes pages, build 70338), wowhead's Forever spell pages (https://www.wowhead.com/forever/spell=ID, which show tooltips at the spell's maximum level, not 60) and the wago.tools SpellEffect and SpellLevels tables of 1.60.1.70338, the newest build (wago.tools/builds: 70338 on 2026-10-10, after 70334 and 70291; foreverchanges lists the next build for 2026-10-15). Everything above matches: banes and curses, Bane of Agony and Bane of Doom (1742, 4.0), the Shadow Bolt, Corruption, Immolate and Incinerate ranks, every coefficient (Immolate 20% and 13% a tick, Conflagrate 42.9%, Shadowburn and Searing Pain 42.9%, Soul Fire 100%, Death Coil 21.4%, the drains 10% a tick, Siphon Life 5% a tick), Life Tap (424 + Spirit), the demon spells, no player buffs on demons, Demonic Sacrifice and Pact, the imbues, Demonheart Raiment and the talent values. Which ranks come from Ahn'Qiraj books no source states; the sim keeps standards 8a.

New since the client audit, from the community bug tracker (https://github.com/ClassicWoWCommunity/forever-bugs):
- #303 (fixed for the next build, 2026-10-13): Siphon Life's ticks could not crit. The sim already lets every Forever damage over time tick crit (`Dot.canCrit`), Siphon Life included, so nothing changes.
- #311 (fixed for the next build): Malediction raised Hellfire's damage to the warlock and not to enemies. No preset casts Hellfire.
- #302 (fixed for the next build): Soul Link learned below 30 through the Talented perk gave no buff. No effect at 60.
- #331 (open, 2026-10-13): pets show the warlock's crit on their sheet (4.58% melee and spell crit on both), measured Lash of Pain crit about 6.3% but Succubus melee crit only 0.7%. AidanZMoon (Blizzard, 13 to 14 October): demons "should be getting their master's spell crit as their own melee AND spell crit chance", and the scaling stays off on the beta until the demons' baseline crit is removed. The sim models that intent since 2026-10-16 (user ruling), and the user's logs confirm it after the 2026-11-24 hotfix (Succubus melee crit 10.28%, Voidwalker 7.82%, Felhunter 7.60%): a demon's melee and spell crit are the warlock's spell crit, with no base crit and none from the demon's Agility or Intellect.
- Soul shards: Drain Soul has a growing chance a tick to give one and always gives one on a kill; Soul Fire and Shadowburn still need one, Decimation makes Soul Fire free for 10 sec, Shadow and Flame gives Shadowburn's back 20% a rank, and Shadowburn's window is 8 sec. The sim still doesn't count shards (no preset spends one).
- Warlock Pet Scaling (416189) has 20 effects, all with 0 points in the client: health, attack power, damage done, six resistances, melee and spell hit, haste and crit, Intellect, mana regeneration and healing. The server's amounts are unpublished. Since 2026-10-23 the sim takes wowsims/forever's, read off beta pet sheets and logs (notes.md): 0.17 attack power and 0.10 spell damage a point of the warlock's spell damage, its spell hit and 8/17 of it as melee hit, 7.5 health a point of its Stamina, 35% of its armor, and MP5 of 0.30 (Imp) or 0.10 (the others) a point of its Intellect, with no regen from the demon's Spirit. The demons' own melee is a share of the level's creature damage: the Sayaad 66 to 103 at 60 on 186 attack power, the Voidwalker 44 to 76 halved, the Felhunter 70 to 97 at × 0.8.

## Spellbook changes (trainer abilities)

0 of 65 trainer abilities confirmed from footage. Abilities not listed below are either verified unchanged or still Classic placeholders (unverified).

### Not yet verified (Classic text assumed)

Demon Skin, Summon Imp, Create Healthstone (Minor), Summon Voidwalker, Health Funnel, Unending Breath, Create Soulstone (Minor), Demon Armor, Ritual of Summoning, Summon Incubus, Summon Succubus, Create Healthstone (Lesser), Eye of Kilrogg, Sense Demons, Detect Lesser Invisibility, Banish, Create Firestone (Lesser), Create Soulstone (Lesser), Subjugate Demon, Summon Felhunter, Shadow Ward, Create Healthstone, Create Firestone, Create Spellstone, Detect Invisibility, Create Soulstone, Summon Felsteed, Create Firestone (Greater), Create Healthstone (Greater), Create Spellstone (Greater), Create Soulstone (Greater), Detect Greater Invisibility, Inferno, Create Firestone (Major), Create Healthstone (Major), Create Soulstone (Major), Create Spellstone (Major), Ritual of Doom, Summon Dreadsteed, Corruption, Curse of Weakness, Life Tap, Curse of Agony, Fear, Drain Soul, Curse of Recklessness, Drain Life, Drain Mana, Curse of Tongues, Curse of the Elements, Curse of Idiocy, Siphon Life, Howl of Terror, Death Coil, Curse of Shadow, Dark Pact, Curse of Doom, Immolate, Shadow Bolt, Searing Pain, Rain of Fire, Shadowburn, Hellfire, Conflagrate, Soul Fire

## Talents

### Affliction

17 talents, 8 new. 31-point talent: Drain Hope.

#### Row 1 (0 points)

- **Improved Life Tap** (2 ranks, column 1) [unchanged]
  - Rank 1: Increases the amount of Mana awarded by your Life Tap spell by 10%.
  - Rank 2: Increases the amount of Mana awarded by your Life Tap spell by 20%.
- **Suppression** (5 ranks, column 2) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Increases your chance to hit with all spells and attacks by 1% and reduces all threat you generate by 4%.
  - Rank 2: Increases your chance to hit with all spells and attacks by 2% and reduces all threat you generate by 8%.
  - Rank 3: Increases your chance to hit with all spells and attacks by 3% and reduces all threat you generate by 12%.
  - Rank 4: Increases your chance to hit with all spells and attacks by 4% and reduces all threat you generate by 16%.
  - Rank 5: Increases your chance to hit with all spells and attacks by 5% and reduces all threat you generate by 20%.
  - Classic (5 ranks):
    - Rank 1: Reduces the chance for enemies to resist your Affliction spells by 2%.
    - Rank 2: Reduces the chance for enemies to resist your Affliction spells by 4%.
    - Rank 3: Reduces the chance for enemies to resist your Affliction spells by 6%.
    - Rank 4: Reduces the chance for enemies to resist your Affliction spells by 8%.
    - Rank 5: Reduces the chance for enemies to resist your Affliction spells by 10%.
- **Improved Corruption** (5 ranks, column 3) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Reduces the casting time of your Corruption spell by 0.4 sec and increases the damage it deals by 2%.
  - Rank 2: Reduces the casting time of your Corruption spell by 0.8 sec and increases the damage it deals by 4%.
  - Rank 3: Reduces the casting time of your Corruption spell by 1.2 sec and increases the damage it deals by 6%.
  - Rank 4: Reduces the casting time of your Corruption spell by 1.6 sec and increases the damage it deals by 8%.
  - Rank 5: Reduces the casting time of your Corruption spell by 2 sec and increases the damage it deals by 10%.
  - Classic (5 ranks):
    - Rank 1: Reduces the casting time of your Corruption spell by 0.4 sec.
    - Rank 2: Reduces the casting time of your Corruption spell by 0.8 sec.
    - Rank 3: Reduces the casting time of your Corruption spell by 1.2 sec.
    - Rank 4: Reduces the casting time of your Corruption spell by 1.6 sec.
    - Rank 5: Reduces the casting time of your Corruption spell by 2 sec.

#### Row 2 (5 points)

- **Grim Reach** (2 ranks, column 1) [client 1.60.1.70425: replaces Malediction]
  - Rank 1: Increases the range of your Affliction spells by 10%.
  - Rank 2: Increases the range of your Affliction spells by 20%.
  - Note: Malediction (5 ranks, 1% a rank to all periodic damage done by your Warlock spells) held this slot up to 1.60.1.70338.
- **Soul Harvesting** (2 ranks, column 2) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: You gain Soul Harvest for 10 sec if a victim is killed while afflicted with your Drain Soul. Soul Harvest allows your Mana to regenerate at 50% of normal speed while you are casting spells, and grants a 50% increase to your Mana regeneration.
  - Rank 2: You gain Soul Harvest for 20 sec if a victim is killed while afflicted with your Drain Soul. Soul Harvest allows your Mana to regenerate at 100% of normal speed while you are casting spells, and grants a 100% increase to your Mana regeneration.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Drains** (3 ranks, column 3) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the damage done or health drained by your Drain Life and Drain Soul spells by 2% per each of your other Affliction effects active on the target, up to a maximum increase of 6%. When your Drain Soul damages targets below 20% health, this bonus is tripled. Additionally, your Drain Life range is extended by 3 yards.
  - Rank 2: Increases the damage done or health drained by your Drain Life and Drain Soul spells by 4% per each of your other Affliction effects active on the target, up to a maximum increase of 12%. When your Drain Soul damages targets below 40% health, this bonus is tripled. Additionally, your Drain Life range is extended by 6 yards.
  - Rank 3: Increases the damage done or health drained by your Drain Life and Drain Soul spells by 6% per each of your other Affliction effects active on the target, up to a maximum increase of 18%. When your Drain Soul damages targets below 60% health, this bonus is tripled. Additionally, your Drain Life range is extended by 9 yards.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 3 (10 points)

- **Improved Bane of Agony** (2 ranks, column 1) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the damage done by your Bane of Agony by 5%.
  - Rank 2: Increases the damage done by your Bane of Agony by 10%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Fel Concentration** (3 ranks, column 2) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Gives you a 23% chance to avoid interruption caused by damage while channeling or casting your Drain Life, Drain Mana, or Drain Soul spells.
  - Rank 2: Gives you a 46% chance to avoid interruption caused by damage while channeling or casting your Drain Life, Drain Mana, or Drain Soul spells.
  - Rank 3: Gives you a 69% chance to avoid interruption caused by damage while channeling or casting your Drain Life, Drain Mana, or Drain Soul spells.
  - Classic (5 ranks):
    - Rank 1: Gives you a 14% chance to avoid interruption caused by damage while channeling the Drain Life, Drain Mana, or Drain Soul spell.
    - Rank 2: Gives you a 28% chance to avoid interruption caused by damage while channeling the Drain Life, Drain Mana, or Drain Soul spell.
    - Rank 3: Gives you a 42% chance to avoid interruption caused by damage while channeling the Drain Life, Drain Mana, or Drain Soul spell.
    - Rank 4: Gives you a 56% chance to avoid interruption caused by damage while channeling the Drain Life, Drain Mana, or Drain Soul spell.
    - Rank 5: Gives you a 70% chance to avoid interruption caused by damage while channeling the Drain Life, Drain Mana, or Drain Soul spell.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Amplify Curse** (1 rank, column 3) [CHANGED]
  - Cost: Instant, 3 min cooldown
  - Increases the effect of your next Curse of Weakness or Bane of Agony by 50%, or your next Curse of Exhaustion by 20%. Lasts 30 sec.
  - Classic: Increases the effect of your next Curse of Weakness or Curse of Agony by 50%, or your next Curse of Exhaustion by 20%. Lasts 30 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Pandemic** (3 ranks, column 4) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the critical strike damage bonus of your Corruption, Bane of Agony, Bane of Doom, Drain Soul, Drain Life, Siphon Life, and Drain Hope spells by 33%.
  - Rank 2: Increases the critical strike damage bonus of your Corruption, Bane of Agony, Bane of Doom, Drain Soul, Drain Life, Siphon Life, and Drain Hope spells by 67%.
  - Rank 3: Increases the critical strike damage bonus of your Corruption, Bane of Agony, Bane of Doom, Drain Soul, Drain Life, Siphon Life, and Drain Hope spells by 100%.
  - Note: Slot from the third-party dataset, not yet verified in footage by us.

#### Row 4 (15 points)

- **Malevolence** (5 ranks, column 1) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the critical effect chance of your Shadow spells by 1%.
  - Rank 2: Increases the critical effect chance of your Shadow spells by 2%.
  - Rank 3: Increases the critical effect chance of your Shadow spells by 3%.
  - Rank 4: Increases the critical effect chance of your Shadow spells by 4%.
  - Rank 5: Increases the critical effect chance of your Shadow spells by 5%.
- **Nightfall** (2 ranks, column 2) [CHANGED] [ranks settled: 70338 trait curves]
  - Requires: Fel Concentration (3/3)
  - Rank 1: Gives your Corruption, Drain Soul, and Drain Life spells a 2% chance to cause you to enter a Shadow Trance after damaging the opponent. The Shadow Trance reduces the casting time of your next Shadow Bolt spell by 100%.
  - Rank 2: Gives your Corruption, Drain Soul, and Drain Life spells a 4% chance to cause you to enter a Shadow Trance after damaging the opponent. The Shadow Trance reduces the casting time of your next Shadow Bolt spell by 200%.
  - Classic (2 ranks):
    - Rank 1: Gives your Corruption and Drain Life spells a 2% chance to cause you to enter a Shadow Trance state after damaging the opponent. The Shadow Trance state reduces the casting time of your next Shadow Bolt spell by 100%.
    - Rank 2: Gives your Corruption and Drain Life spells a 4% chance to cause you to enter a Shadow Trance state after damaging the opponent. The Shadow Trance state reduces the casting time of your next Shadow Bolt spell by 100%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Curse of Exhaustion** (1 rank, column 3) [CHANGED]
  - Requires: Amplify Curse (1/1)
  - Cost: 69 Mana, 30 yd range, Instant
  - Reduces the target's movement speed by 30% for 12 sec. Only one Curse per Warlock can be active on any one target.
  - Classic: Reduces the target's movement speed by 10% for 12 sec. Only one Curse per Warlock can be active on any one target.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 5 (20 points)

- **Siphon Life** (1 rank, column 2) [unchanged]
  - Requires: Nightfall (2/2)
  - Cost: 150 Mana, 30 yd range, Instant
  - Transfers 15 health from the target to the caster every 3 sec. Lasts 30 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Soul Siphon** (3 ranks, column 3) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the rate at which your Drain Life and Drain Soul deal damage by 17%, but reduces your healing from Drain Life by 10%.
  - Rank 2: Increases the rate at which your Drain Life and Drain Soul deal damage by 34%, but reduces your healing from Drain Life by 20%.
  - Rank 3: Increases the rate at which your Drain Life and Drain Soul deal damage by 51%, but reduces your healing from Drain Life by 30%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 6 (25 points)

- **Shadow Mastery** (5 ranks, column 3) [CHANGED] [ranks settled: 70425 trait curves, 1% a rank up to 70338]
  - Rank 1: Increases the damage dealt or life drained by your Shadow spells by 2%.
  - Rank 2: Increases the damage dealt or life drained by your Shadow spells by 4%.
  - Rank 3: Increases the damage dealt or life drained by your Shadow spells by 6%.
  - Rank 4: Increases the damage dealt or life drained by your Shadow spells by 8%.
  - Rank 5: Increases the damage dealt or life drained by your Shadow spells by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage dealt or life drained by your Shadow spells by 2%.
    - Rank 2: Increases the damage dealt or life drained by your Shadow spells by 4%.
    - Rank 3: Increases the damage dealt or life drained by your Shadow spells by 6%.
    - Rank 4: Increases the damage dealt or life drained by your Shadow spells by 8%.
    - Rank 5: Increases the damage dealt or life drained by your Shadow spells by 10%.

#### Row 7 (30 points)

- **Drain Hope** (1 rank, column 2) [NEW]
  - Requires: Siphon Life (1/1)
  - Cost: 200 Mana, 30 yd range, Channeled
  - Drains all hope from the target, dealing 52 Shadow damage every 1 sec and increasing all other Shadow damage over time you deal to that target by 10%. Lasts 6 sec.

### Demonology

19 talents, 9 new. 31-point talent: Demonic Pact.

#### Row 1 (0 points)

- **Improved Health Funnel** (2 ranks, column 1) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the amount of health transferred by your Health Funnel spell by 20%, reduces its health cost by 15%, and reduces all threat your Health Funnel generates by 50%. Allows Health Funnel to be used regardless of your demon's health.
  - Rank 2: Increases the amount of health transferred by your Health Funnel spell by 40%, reduces its health cost by 30%, and reduces all threat your Health Funnel generates by 100%. Allows Health Funnel to be used regardless of your demon's health.
  - Classic (2 ranks):
    - Rank 1: Increases the amount of Health transferred by your Health Funnel spell by 10%.
    - Rank 2: Increases the amount of Health transferred by your Health Funnel spell by 20%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Imp** (3 ranks, column 2) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the damage of your Imp's Firebolt spell by 10% and the effect of its Fire Shield spell by 10%.
  - Rank 2: Increases the damage of your Imp's Firebolt spell by 20% and the effect of its Fire Shield spell by 20%.
  - Rank 3: Increases the damage of your Imp's Firebolt spell by 30% and the effect of its Fire Shield spell by 30%.
  - Classic (3 ranks):
    - Rank 1: Increases the effect of your Imp's Firebolt, Fire Shield, and Blood Pact spells by 10%.
    - Rank 2: Increases the effect of your Imp's Firebolt, Fire Shield, and Blood Pact spells by 20%.
    - Rank 3: Increases the effect of your Imp's Firebolt, Fire Shield, and Blood Pact spells by 30%.
- **Demonic Embrace** (5 ranks, column 3) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Increases your total Stamina by 3%.
  - Rank 2: Increases your total Stamina by 6%.
  - Rank 3: Increases your total Stamina by 9%.
  - Rank 4: Increases your total Stamina by 12%.
  - Rank 5: Increases your total Stamina by 15%.
  - Classic (5 ranks):
    - Rank 1: Increases your total Stamina by 3% but reduces your total Spirit by 1%.
    - Rank 2: Increases your total Stamina by 6% but reduces your total Spirit by 2%.
    - Rank 3: Increases your total Stamina by 9% but reduces your total Spirit by 3%.
    - Rank 4: Increases your total Stamina by 12% but reduces your total Spirit by 4%.
    - Rank 5: Increases your total Stamina by 15% but reduces your total Spirit by 5%.
- **Unholy Power** (5 ranks, column 4) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Increases all damage done by your Imp, Voidwalker, Succubus, Incubus, and Felhunter pets by 2%.
  - Rank 2: Increases all damage done by your Imp, Voidwalker, Succubus, Incubus, and Felhunter pets by 4%.
  - Rank 3: Increases all damage done by your Imp, Voidwalker, Succubus, Incubus, and Felhunter pets by 6%.
  - Rank 4: Increases all damage done by your Imp, Voidwalker, Succubus, Incubus, and Felhunter pets by 8%.
  - Rank 5: Increases all damage done by your Imp, Voidwalker, Succubus, Incubus, and Felhunter pets by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage done by your Voidwalker, Succubus, Incubus, and Felhunter's melee attacks by 4%.
    - Rank 2: Increases the damage done by your Voidwalker, Succubus, Incubus, and Felhunter's melee attacks by 8%.
    - Rank 3: Increases the damage done by your Voidwalker, Succubus, Incubus, and Felhunter's melee attacks by 12%.
    - Rank 4: Increases the damage done by your Voidwalker, Succubus, Incubus, and Felhunter's melee attacks by 16%.
    - Rank 5: Increases the damage done by your Voidwalker, Succubus, Incubus, and Felhunter's melee attacks by 20%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 2 (5 points)

- **Demonic Aegis** (2 ranks, column 1) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the effectiveness of your Demon Skin and Demon Armor spells by 15%.
  - Rank 2: Increases the effectiveness of your Demon Skin and Demon Armor spells by 30%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Improved Voidwalker** (3 ranks, column 2) [unchanged]
  - Rank 1: Increases the effectiveness of your Voidwalker's Torment, Consume Shadows, Sacrifice and Suffering spells by 10%.
  - Rank 2: Increases the effectiveness of your Voidwalker's Torment, Consume Shadows, Sacrifice and Suffering spells by 20%.
  - Rank 3: Increases the effectiveness of your Voidwalker's Torment, Consume Shadows, Sacrifice and Suffering spells by 30%.
- **Fel Vitality** (3 ranks, column 3) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the maximum health and Mana of your Imp, Voidwalker, Succubus, Incubus, and Felhunter by 5%, and increases your maximum Mana by 5%.
  - Rank 2: Increases the maximum health and Mana of your Imp, Voidwalker, Succubus, Incubus, and Felhunter by 10%, and increases your maximum Mana by 10%.
  - Rank 3: Increases the maximum health and Mana of your Imp, Voidwalker, Succubus, Incubus, and Felhunter by 15%, and increases your maximum Mana by 15%.
- **Demonic Energies** (2 ranks, column 4) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: You heal your pet for 8% of all spell damage you deal. When you gain Mana from Life Tap, your summoned demon gains 50% of the Mana you gain.
  - Rank 2: You heal your pet for 16% of all spell damage you deal. When you gain Mana from Life Tap, your summoned demon gains 100% of the Mana you gain.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 3 (10 points)

- **Improved Sayaad** (3 ranks, column 1) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the effect of your Succubus' and Incubus' Lash of Pain and Soothing Kiss spells by 10%, and increases the duration of your Succubus' and Incubus' Seduction and Lesser Invisibility spells by 10%.
  - Rank 2: Increases the effect of your Succubus' and Incubus' Lash of Pain and Soothing Kiss spells by 20%, and increases the duration of your Succubus' and Incubus' Seduction and Lesser Invisibility spells by 20%.
  - Rank 3: Increases the effect of your Succubus' and Incubus' Lash of Pain and Soothing Kiss spells by 30%, and increases the duration of your Succubus' and Incubus' Seduction and Lesser Invisibility spells by 30%.
- **Demonic Sacrifice** (1 rank, column 2) [CHANGED]
  - Cost: 100 yd range, Instant
  - When activated, sacrifices your summoned Demon to enhance the opposing aspect of your power, granting you an effect that lasts 2 hrs. The effect is canceled if any Demon is summoned. Imp: Increases your Shadow damage by 15%. Voidwalker: Restores 2% of your total Mana every 4 sec. Succubus/Incubus: Increases your Fire damage by 15%. Felhunter: Restores 3% of your total Health every 4 sec.
  - Classic: When activated, sacrifices your summoned demon to grant you an effect that lasts 30 min. The effect is canceled if any Demon is summoned.

Imp: Increases your Fire damage by 15%.

Voidwalker: Restores 3% of total Health every 4 sec.

Succubus/Incubus: Increases your Shadow damage by 15%.

Felhunter: Restores 2% of total Mana every 4 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Master Summoner** (2 ranks, column 3) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Reduces the casting time of your Imp, Voidwalker, Succubus, Incubus, and Felhunter Summoning spells by 2 sec and the Mana cost by 20%.
  - Rank 2: Reduces the casting time of your Imp, Voidwalker, Succubus, Incubus, and Felhunter Summoning spells by 4 sec and the Mana cost by 40%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 4 (15 points)

- **Decimation** (2 ranks, column 1) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Reduces the cooldown of your Soul Fire spell by 45%. When you cast Shadow Bolt or Searing Pain on an enemy below 35% health, they deal 3% increased damage, and for the next 10 sec your Soul Fire spell has its cast time reduced by 20% and costs no Soul Shards.
  - Rank 2: Reduces the cooldown of your Soul Fire spell by 90%. When you cast Shadow Bolt or Searing Pain on an enemy below 35% health, they deal 6% increased damage, and for the next 10 sec your Soul Fire spell has its cast time reduced by 40% and costs no Soul Shards.
  - Note: the rank 2 tooltip scaled from rank 1 reads "below 70% health" and "20 sec"; the 70338 trait curves keep both at rank 1's values ({35, 35} and 10 sec at both ranks), corrected 2026-10-23.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Fel Domination** (1 rank, column 3) [CHANGED]
  - Requires: Master Summoner (2/2)
  - Cost: Instant, 5 min cooldown
  - Your next Imp, Voidwalker, Succubus, Incubus, or Felhunter Summon spell has its casting time reduced by 5.5 sec and its Mana cost reduced by 50%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Demonic Brand** (3 ranks, column 4) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Your Searing Pain generates 17% less threat and brands the target for 10 sec. Your pet's next 2 attacks against the target generate high threat and deal 39 to 42 Fire or Shadow damage based on the pet.
  - Rank 2: Your Searing Pain generates 34% less threat and brands the target for 20 sec. Your pet's next 4 attacks against the target generate high threat and deal 78 to 84 Fire or Shadow damage based on the pet.
  - Rank 3: Your Searing Pain generates 51% less threat and brands the target for 30 sec. Your pet's next 6 attacks against the target generate high threat and deal 117 to 126 Fire or Shadow damage based on the pet.
  - Note: ranks 2 and 3 above are rank 1 scaled. The trait curves keep the brand at 10 sec at every rank, and each attack deals 65 to 68 at 60 plus 7.8% of the warlock's spell power of the school, never missing (1293697, 1293698; see notes.md).
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 5 (20 points)

- **Improved Felhunter** (3 ranks, column 1) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the Attack Power reduction of your Felhunter's Tainted Blood, the healing of its Devour Magic, and the detection level of its Paranoia by 10%, and reduces the cooldown of its Spell Lock by 2 sec.
  - Rank 2: Increases the Attack Power reduction of your Felhunter's Tainted Blood, the healing of its Devour Magic, and the detection level of its Paranoia by 20%, and reduces the cooldown of its Spell Lock by 4 sec.
  - Rank 3: Increases the Attack Power reduction of your Felhunter's Tainted Blood, the healing of its Devour Magic, and the detection level of its Paranoia by 30%, and reduces the cooldown of its Spell Lock by 6 sec.
- **Soul Link** (1 rank, column 2) [CHANGED]
  - Requires: Demonic Sacrifice (1/1)
  - Cost: 173 Mana, 100 yd range, Instant
  - When active, 30% of all damage taken by the caster is taken by your Imp, Voidwalker, Succubus, Incubus, or Felhunter Demon instead. In addition, both the Demon and the master will inflict 3% more damage. Lasts as long as the Demon is active.
  - Classic: When active, 30% of all damage taken by the caster is taken by your Imp, Voidwalker, Succubus, Incubus, or Felhunter demon instead. In addition, both the demon and master will inflict 3% more damage. Lasts as long as the demon is active.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Demonic Knowledge** (3 ranks, column 3) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases your spell damage and healing by up to 33% of your level while you have a summoned Demon pet active.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Note: Rank 1 reads 33% of your level in the footage, the earlier 3% came from a screenshot misread. Ranks 2-3 not yet seen.

#### Row 6 (25 points)

- **Master Demonologist** (5 ranks, column 3) [CHANGED] [ranks settled: 70338 trait curves]
  - Requires: Fel Domination (1/1)
  - Rank 1: Grants both the Warlock and the summoned demon an effect as long as that demon is active. Imp - Increases Fire damage done by 2%. Voidwalker - Reduces Physical damage taken by 2%. Succubus/Incubus - Increases Shadow damage done by 2%. Felhunter - Reduces Magic damage taken by 2%.
  - Rank 2: Grants both the Warlock and the summoned demon an effect as long as that demon is active. Imp - Increases Fire damage done by 4%. Voidwalker - Reduces Physical damage taken by 4%. Succubus/Incubus - Increases Shadow damage done by 4%. Felhunter - Reduces Magic damage taken by 4%.
  - Rank 3: Grants both the Warlock and the summoned demon an effect as long as that demon is active. Imp - Increases Fire damage done by 6%. Voidwalker - Reduces Physical damage taken by 6%. Succubus/Incubus - Increases Shadow damage done by 6%. Felhunter - Reduces Magic damage taken by 6%.
  - Rank 4: Grants both the Warlock and the summoned demon an effect as long as that demon is active. Imp - Increases Fire damage done by 8%. Voidwalker - Reduces Physical damage taken by 8%. Succubus/Incubus - Increases Shadow damage done by 8%. Felhunter - Reduces Magic damage taken by 8%.
  - Rank 5: Grants both the Warlock and the summoned demon an effect as long as that demon is active. Imp - Increases Fire damage done by 10%. Voidwalker - Reduces Physical damage taken by 10%. Succubus/Incubus - Increases Shadow damage done by 10%. Felhunter - Reduces Magic damage taken by 10%.
  - Classic (5 ranks):
    - Rank 1: Grants both the Warlock and the summoned demon an effect as long as that demon is active.

Imp - Reduces threat caused by 4%.

Voidwalker - Reduces physical damage taken by 2%.

Succubus/Incubus - Increases all damage caused by 2%.

Felhunter - Increases all resistances by .2 per level.
    - Rank 2: Grants both the Warlock and the summoned demon an effect as long as that demon is active.

Imp - Reduces threat caused by 8%.

Voidwalker - Reduces physical damage taken by 4%.

Succubus/Incubus - Increases all damage caused by 4%.

Felhunter - Increases all resistances by .4 per level.
    - Rank 3: Grants both the Warlock and the summoned demon an effect as long as that demon is active.

Imp - Reduces threat caused by 12%.

Voidwalker - Reduces physical damage taken by 6%.

Succubus/Incubus - Increases all damage caused by 6%.

Felhunter - Increases all resistances by .6 per level.
    - Rank 4: Grants both the Warlock and the summoned demon an effect as long as that demon is active.

Imp - Reduces threat caused by 16%.

Voidwalker - Reduces physical damage taken by 8%.

Succubus/Incubus - Increases all damage caused by 8%.

Felhunter - Increases all resistances by .8 per level.
    - Rank 5: Grants both the Warlock and the summoned demon an effect as long as that demon is active.

Imp - Reduces threat caused by 20%.

Voidwalker - Reduces physical damage taken by 10%.

Succubus/Incubus - Increases all damage caused by 10%.

Felhunter - Increases all resistances by 1 per level.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 7 (30 points)

- **Demonic Pact** (1 rank, column 2) [NEW]
  - Requires: Soul Link (1/1)
  - Your Demonic Sacrifice effect is no longer cancelled by summoning a different Demon pet. Resummoning the sacrificed pet will still cancel the effect.
  - Note: Capstone slot per the third-party dataset.

### Destruction

16 talents, 6 new. 31-point talent: Incinerate.

#### Row 1 (0 points)

- **Destructive Reach** (2 ranks, column 1) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the range of your damaging spells by 10%.
  - Rank 2: Increases the range of your damaging spells by 20%.
  - Classic (2 ranks):
    - Rank 1: Increases the range of your Destruction spells by 10%.
    - Rank 2: Increases the range of your Destruction spells by 20%.
- **Improved Shadow Bolt** (5 ranks, column 2) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Your Shadow Bolt critical strikes increase Shadow damage taken by the target from your attacks by 4% for 12 sec.
  - Rank 2: Your Shadow Bolt critical strikes increase Shadow damage taken by the target from your attacks by 8% for 24 sec.
  - Rank 3: Your Shadow Bolt critical strikes increase Shadow damage taken by the target from your attacks by 12% for 36 sec.
  - Rank 4: Your Shadow Bolt critical strikes increase Shadow damage taken by the target from your attacks by 16% for 48 sec.
  - Rank 5: Your Shadow Bolt critical strikes increase Shadow damage taken by the target from your attacks by 20% for 60 sec.
  - Classic (5 ranks):
    - Rank 1: Your Shadow Bolt critical strikes increase Shadow damage dealt to the target by 4% until 4 non-periodic damage sources are applied. Effect lasts a maximum of 12 sec.
    - Rank 2: Your Shadow Bolt critical strikes increase Shadow damage dealt to the target by 8% until 4 non-periodic damage sources are applied. Effect lasts a maximum of 12 sec.
    - Rank 3: Your Shadow Bolt critical strikes increase Shadow damage dealt to the target by 12% until 4 non-periodic damage sources are applied. Effect lasts a maximum of 12 sec.
    - Rank 4: Your Shadow Bolt critical strikes increase Shadow damage dealt to the target by 16% until 4 non-periodic damage sources are applied. Effect lasts a maximum of 12 sec.
    - Rank 5: Your Shadow Bolt critical strikes increase Shadow damage dealt to the target by 20% until 4 non-periodic damage sources are applied. Effect lasts a maximum of 12 sec.
- **Bane** (5 ranks, column 3) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Reduces the casting time of your Shadow Bolt, Immolate, and Incinerate spells by 0.1 sec and your Soul Fire spell by 0.4 sec.
  - Rank 2: Reduces the casting time of your Shadow Bolt, Immolate, and Incinerate spells by 0.2 sec and your Soul Fire spell by 0.8 sec.
  - Rank 3: Reduces the casting time of your Shadow Bolt, Immolate, and Incinerate spells by 0.3 sec and your Soul Fire spell by 1.2 sec.
  - Rank 4: Reduces the casting time of your Shadow Bolt, Immolate, and Incinerate spells by 0.4 sec and your Soul Fire spell by 1.6 sec.
  - Rank 5: Reduces the casting time of your Shadow Bolt, Immolate, and Incinerate spells by 0.5 sec and your Soul Fire spell by 2 sec.
  - Classic (5 ranks):
    - Rank 1: Reduces the casting time of your Shadow Bolt and Immolate spells by 0.1 sec and your Soul Fire spell by 0.4 sec.
    - Rank 2: Reduces the casting time of your Shadow Bolt and Immolate spells by 0.2 sec and your Soul Fire spell by 0.8 sec.
    - Rank 3: Reduces the casting time of your Shadow Bolt and Immolate spells by 0.3 sec and your Soul Fire spell by 1.2 sec.
    - Rank 4: Reduces the casting time of your Shadow Bolt and Immolate spells by 0.4 sec and your Soul Fire spell by 1.6 sec.
    - Rank 5: Reduces the casting time of your Shadow Bolt and Immolate spells by 0.5 sec and your Soul Fire spell by 2 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 2 (5 points)

- **Molten Skin** (5 ranks, column 1) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Reduces all damage taken by 2%.
  - Rank 2: Reduces all damage taken by 4%.
  - Rank 3: Reduces all damage taken by 6%.
  - Rank 4: Reduces all damage taken by 8%.
  - Rank 5: Reduces all damage taken by 10%.
  - Note: Rank 1 (2%) and rank 5 (10%) seen on screen, 2% per rank.
- **Cataclysm** (3 ranks, column 2) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Reduces the Mana cost of your Destruction spells by 3%.
  - Rank 2: Reduces the Mana cost of your Destruction spells by 6%.
  - Rank 3: Reduces the Mana cost of your Destruction spells by 9%.
  - Classic (5 ranks):
    - Rank 1: Reduces the Mana cost of your Destruction spells by 1%.
    - Rank 2: Reduces the Mana cost of your Destruction spells by 2%.
    - Rank 3: Reduces the Mana cost of your Destruction spells by 3%.
    - Rank 4: Reduces the Mana cost of your Destruction spells by 4%.
    - Rank 5: Reduces the Mana cost of your Destruction spells by 5%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Aftermath** (5 ranks, column 3) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the initial damage of your Immolate spell by 10% and your Conflagrate spell has a 20% chance to Daze the target, reducing the target's movement speed by 50% for 5 sec.
  - Rank 2: Increases the initial damage of your Immolate spell by 20% and your Conflagrate spell has a 40% chance to Daze the target, reducing the target's movement speed by 100% for 10 sec.
  - Rank 3: Increases the initial damage of your Immolate spell by 30% and your Conflagrate spell has a 60% chance to Daze the target, reducing the target's movement speed by 150% for 15 sec.
  - Rank 4: Increases the initial damage of your Immolate spell by 40% and your Conflagrate spell has a 80% chance to Daze the target, reducing the target's movement speed by 200% for 20 sec.
  - Rank 5: Increases the initial damage of your Immolate spell by 50% and your Conflagrate spell has a 100% chance to Daze the target, reducing the target's movement speed by 250% for 25 sec.
  - Classic (5 ranks):
    - Rank 1: Gives your Destruction spells a 2% chance to daze the target for 5 sec.
    - Rank 2: Gives your Destruction spells a 4% chance to daze the target for 5 sec.
    - Rank 3: Gives your Destruction spells a 6% chance to daze the target for 5 sec.
    - Rank 4: Gives your Destruction spells a 8% chance to daze the target for 5 sec.
    - Rank 5: Gives your Destruction spells a 10% chance to daze the target for 5 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 3 (10 points)

- **Ruin** (5 ranks, column 2) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the critical strike damage bonus of your Destruction spells by 20%.
  - Rank 2: Increases the critical strike damage bonus of your Destruction spells by 40%.
  - Rank 3: Increases the critical strike damage bonus of your Destruction spells by 60%.
  - Rank 4: Increases the critical strike damage bonus of your Destruction spells by 80%.
  - Rank 5: Increases the critical strike damage bonus of your Destruction spells by 100%.
  - Classic: Increases the critical strike damage bonus of your Destruction spells by 100%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Shadowburn** (1 rank, column 3) [CHANGED]
  - Cost: 105 Mana, 30 yd range, Instant, 15 sec cooldown, Reagents: Soul Shard
  - Instantly blasts the target for 102 to 111 Shadow damage. If a non-trivial target dies within 8 sec of being hit with Shadowburn, the caster gains a Soul Shard.
  - Classic: Instantly blasts the target for 92 to 104 Shadow damage. If the target dies within 5 sec of Shadowburn, and yields experience or honor, the caster gains a Soul Shard.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 4 (15 points)

- **Intensity** (3 ranks, column 1) [CHANGED] [ranks settled: 70338 trait curves]
  - Rank 1: Gives you a 23% chance to resist interruption caused by damage while casting or channeling any Destruction spell.
  - Rank 2: Gives you a 46% chance to resist interruption caused by damage while casting or channeling any Destruction spell.
  - Rank 3: Gives you a 69% chance to resist interruption caused by damage while casting or channeling any Destruction spell.
  - Classic (2 ranks):
    - Rank 1: Gives you a 35% chance to resist interruption caused by damage while channeling the Rain of Fire, Hellfire or Soul Fire spell.
    - Rank 2: Gives you a 70% chance to resist interruption caused by damage while channeling the Rain of Fire, Hellfire or Soul Fire spell.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Agonizing Flames** (3 ranks, column 2) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Increases the critical strike chance of your Searing Pain spell by 3% and the damage done by all your Destruction spells by 3%.
  - Rank 2: Increases the critical strike chance of your Searing Pain spell by 6% and the damage done by all your Destruction spells by 6%.
  - Rank 3: Increases the critical strike chance of your Searing Pain spell by 9% and the damage done by all your Destruction spells by 9%.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Conflagrate** (1 rank, column 3) [CHANGED]
  - Requires: Shadowburn (1/1)
  - Cost: 100 Mana, 30 yd range, Instant, 10 sec cooldown
  - Ignites a target that is already afflicted by your Immolate spell, dealing 109 to 132 Fire damage and consuming your Immolate effect.
  - Classic: Ignites a target that is already afflicted by Immolate, dealing 250 to 316 Fire damage and consuming the Immolate spell.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.

#### Row 5 (20 points)

- **Pyroclasm** (2 ranks, column 1) [CHANGED] [ranks settled: 70338 trait curves]
  - Requires: Intensity (3/3)
  - Rank 1: Gives your Soul Fire spell a 13% chance to Stun the target for 3 sec, and your Rain of Fire and Hellfire spells a 13% chance over their duration to Stun targets they damage for 3 sec.
  - Rank 2: Gives your Soul Fire spell a 26% chance to Stun the target for 6 sec, and your Rain of Fire and Hellfire spells a 26% chance over their duration to Stun targets they damage for 6 sec.
  - Classic (2 ranks):
    - Rank 1: Gives your Rain of Fire, Hellfire, and Soul Fire spells a 13% chance to stun the target for 3 sec.
    - Rank 2: Gives your Rain of Fire, Hellfire, and Soul Fire spells a 26% chance to stun the target for 3 sec.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
- **Bane of Havoc** (1 rank, column 2) [NEW]
  - Cost: 43 Mana, 30 yd range, Instant
  - Afflicts the target for 5 min, causing 15% of all damage done by the Warlock to other targets to also be dealt to the cursed target. Bane of Havoc is limited to 1 target, and only one Bane per Warlock can be active on any one target.
  - Note: 43 Mana, 30 yd range, instant. Slot per the third-party dataset.
- **Fire and Brimstone** (3 ranks, column 3) [NEW] [ranks settled: 70338 trait curves]
  - Requires: Conflagrate (1/1)
  - Rank 1: Increases the critical strike chance of your Conflagrate spell by 8%.
  - Rank 2: Increases the critical strike chance of your Conflagrate spell by 17%.
  - Rank 3: Increases the critical strike chance of your Conflagrate spell by 25%.
  - Note: Rank 1 (8%) and rank 3 (25%) seen on screen, rank 2 interpolated.

#### Row 6 (25 points)

- **Shadow and Flame** (5 ranks, column 3) [NEW] [ranks settled: 70338 trait curves]
  - Rank 1: Hitting an enemy with Conflagrate increases all Shadow damage you deal by 2% for 20 sec, and hitting an enemy with Shadowburn increases all Fire damage you deal by 2% for 20 sec. In addition, Conflagrate has a 20% chance not to consume Immolate, and Shadowburn has a 20% chance to instantly refund a Soul Shard.
  - Rank 2: Hitting an enemy with Conflagrate increases all Shadow damage you deal by 4% for 20 sec, and hitting an enemy with Shadowburn increases all Fire damage you deal by 4% for 20 sec. In addition, Conflagrate has a 40% chance not to consume Immolate, and Shadowburn has a 40% chance to instantly refund a Soul Shard.
  - Rank 3: Hitting an enemy with Conflagrate increases all Shadow damage you deal by 6% for 20 sec, and hitting an enemy with Shadowburn increases all Fire damage you deal by 6% for 20 sec. In addition, Conflagrate has a 60% chance not to consume Immolate, and Shadowburn has a 60% chance to instantly refund a Soul Shard.
  - Rank 4: Hitting an enemy with Conflagrate increases all Shadow damage you deal by 8% for 20 sec, and hitting an enemy with Shadowburn increases all Fire damage you deal by 8% for 20 sec. In addition, Conflagrate has a 80% chance not to consume Immolate, and Shadowburn has a 80% chance to instantly refund a Soul Shard.
  - Rank 5: Hitting an enemy with Conflagrate increases all Shadow damage you deal by 10% for 20 sec, and hitting an enemy with Shadowburn increases all Fire damage you deal by 10% for 20 sec. In addition, Conflagrate has a 100% chance not to consume Immolate, and Shadowburn has a 100% chance to instantly refund a Soul Shard.
  - Note: Rank 4 and 5 confirmed on screen, ranks 2 and 3 follow the same 2% / 20% steps. Duration is 20 sec at every rank.

#### Row 7 (30 points)

- **Incinerate** (1 rank, column 2) [NEW]
  - Requires: Bane of Havoc (1/1)
  - Cost: 205 Mana, 30 yd range, 2.5 sec cast
  - Deals 125 to 140 Fire damage to your target and an additional 25% damage if the target is afflicted by Immolate.
  - Note: Slot corrected from the third-party dataset, not yet verified in footage by us.
