# Known differences

A rerun should find these, so it can tell what is new. Keep the list current. Rows and gaps as of
ours 265b74b4a, theirs f0f0bb09d0 (2026-12-03, the report's 68 requests, 20,000 iterations, aligned:
attack power +21 and MP5 +4, the Greater Blessing rank row; Spirit -10 on the Balance and Destruction
builds, theirs' Grove Subjugator's Blade). Ranged hunters ran `--turret`. A size dated 2026-12-01 is a
one-rule flip from that day's sweep (ours b23e0fa55, six days behind origin; theirs 4222b2f9ff), on
rules no fix since has touched. A size with an older date, or none, wasn't remeasured since.

The 2026-12-22 comparison (ours 195ea3eb7, theirs 67af8b9e3b, 3,000 iterations) checked the rules of the
2026-12-21 Warcraft Logs findings and remeasured Hunter, Rogue, Feral and Shaman; the other classes' gaps
are still 2026-12-03.

Gaps (theirs - ours) and the rows that make them. On 2026-12-03, 56 of 68 builds were within 2%. The
fixes after the 2026-12-01 sweep (in the Settled list) moved every class closer but Feral and Arcane.

- **Warrior:** Fury +5.3 (duty +4.0, +5.0), Fury 2H -6.7 (-8.7, -9.0), Arms -13.5 (-16.1, -12.9),
  Dragonkin -10.0, not traced on 12-03. Arms was -82.5 on 12-01: the Suppress Caster Procs row
  (Warrior table) and the elixir rule moved it. On 12-01, every row flipped: Fury -3.6 (Ironfoe's extra
  attacks), Fury 2H +4.3 (Destiny, fixed since), Arms -8.1 (about 6 of it Bloodrage off the GCD),
  Dragonkin -2.3. The 2026-11-22 Fury Heroic Strike gap was raid damage, Unbridled Wrath on abilities
  and Flurry batching. Those two rows, the demon's melee crit and Rage from hits taken closed on
  2026-12-09 (9380ad279, Settled), so the warrior and warlock gaps above want a rerun. Stale since
  2026-12-27: theirs has since added Execute's second Weaponmaster roll (EV-0272) and Reckless Swings'
  1.5 s GCD (the Dec 22 hotfix), and ours now models both (Settled), moving ours Arms +4.1, Dragonkin
  -7.3, Fury -6.0, Fury 2H -4.5 (20,000 iterations), so the 12-03 gaps no longer describe either sim.
- **Hunter (2026-12-22, 3,000 iterations, ALIGN attack power +21, converter gaps since fixed):** Beast Mastery
  -31.0, all of it Cobra Reflexes (33.6 for ours; without it +2.4, the hawk's fit 2.8 of that for ours).
  Marksmanship -53.9, -6.2 against a Giant: Cobra Reflexes 18.6 for ours, Ranged Weapon Specialization on
  Serpent Sting 8.8 for theirs, the shot mix about 4 for theirs. Lone Wolf -40.4, +13.5 against a Giant: Ranged
  Weapon Specialization about 7.5 and the shot mix about 6 for theirs. Survival -131.2, -87.4 against a Giant:
  Lacerate 26.5, Cobra Reflexes 23.3, white swings 21.8 (main hand 13.2, off hand 8.6), Raptor Strike 13.9,
  Strider Kick 9.0 (22.0 casts to 19.9) and Mongoose Bite 3.8 for ours, the totem's strike 9.1 and Wing Clip 3.3
  for theirs; -10.8 on 12-03, so about 30 of it is new and not traced. The Cobra Reflexes numbers were measured
  before ours was fixed to keep the whole hit, attack power share included (2026-12-22; about +22 more on
  Beast Mastery, Cobra Reflexes row), so ours now sits that much further above theirs. Survival on
  2026-12-31 (20,000 iterations): ours 53.3 ± 0.9 above theirs, traced to about 2 (Hunter table, Unexplained row).
- **Rogue (2026-12-31, theirs at e8b256906e):** Subtlety -54.9, Combat Swords -37.3, Combat Daggers -23.6, Seal
  Fate Daggers -18.2, Mutilate -18.4, Seal Fate Swords -15.8 (ours higher). Boss dodge (4.6% vs 6.5%) is 11.6 to
  15.4 of each, Eviscerate's attack power about 1, Thistle Tea off the GCD (ours fires it the instant the
  condition holds, theirs at its next GCD check) Subtlety 25.2 and Combat Swords 21.8, the converter's Stealth
  after Vanish on Subtlety 10.2 (fixed since: `tools/wsf_compare/convert.py`), the rest 2 to 7 a preset.
  Rogue white hits agree within 0.3%. On 2026-12-22 (screening): Combat Swords -52.9, Combat Daggers -40.0, Seal Fate Swords -38.4, Seal Fate
  Daggers -45.9, Mutilate -41.6, Subtlety -100.6. Boss dodge (4.6% vs 6.5%) is 12 to 14 of each, the 12-21 poison
  and bleed shares 9 to 23, Eviscerate 0.7 to 9.5. Left after dodge and Eviscerate: -34, -21, -17, -23, -22, -87,
  not traced. Subtlety's Death Mark was 277 DPS in ours and 234 in theirs (Death Mark row); 250 in ours since 2026-12-25 (Coup de Grace once, no Windfury Totem strikes, live cap), with matched settings (20,000 iterations)
  Death Mark is 249.3 in ours and 235.4 in theirs (before ours stopped rolling poisons and weapon
  procs on the mark, 2026-12-27, about 3 for ours), and the rule now matches: about 6.4 is Thistle Tea (ours casts
  it once a fight, theirs never; Off-GCD items row), about 1.6 the boss's dodge, 4.6% against 6.5% (the logs
  favour ours; dodge row), and about 5.9 rotation timing (more 5 combo point Ruptures inside a mark window in
  ours), not traced. Eskhandar's Rake ticked about half as often in ours (3.6 a fight against 6.9);
  since 2026-12-26 ours matches theirs, 2 procs a minute and 21 every 1 sec for 5 sec (Forever's Warcraft
  Logs, user ruling), so Subtlety and Seal Fate Daggers here are measured before that. On 12-01, every row
  flipped: Combat Daggers -9.5 (Poised), Combat Swords -2.8, Mutilate +1.7, Seal Fate +0.3 and +1.8, Subtlety
  -22.6 (Shadowmeld's Ambush about 11, Death Mark's payouts 14.6 bigger in ours, Hemorrhage 4.7 for theirs).
- **Paladin:** Retribution +11.0 (duty +14.4, +12.2), Holy Shock Ret +14.8 (+14.1, +13.7), Sub Holy +10.5
  (+11.7, +12.0), Undead +6.5, not traced on 12-03. The 12-01 trace with our three paladin fixes applied
  (Seal of Command's totem roll, Judgement of Command's one weapon roll, Destiny) left Retribution +10.0
  and Holy Shock Ret +9.9: the totem's strike (about 10, 7.6), Judgement of the Crusader (5.3 to 6.8), the
  Judgement wake-up and the queue window for theirs, against the chili (2.5 to 3.6) for ours.
- **Shaman:** 2026-12-22 (3,000 iterations, ALIGN AP +21 and MP5 +4 on Enhancement, MP5 +4 on Elemental):
  Enhancement level60 1205.6 to 1174.9, -30.8 ±3.5; Elemental level60 1018.4 to 1026.2, +7.9 ±1.9 (pull sheets
  match, not traced; -0.2 on 12-03). The 12-20 binary (686b12c26) gives bit-identical DPS on both requests, so
  the 12-21 changes move neither build. 2026-12-20 (ours 686b12c, theirs 784897e108, 20,000 iterations; the converter
  now maps Windfury Weapon's cooldown 16362 to their 439431, 2.1 for theirs, which the 12-07 numbers lacked):
  Enhancement -29.6 (imp-gw -31.4, mana-tide -29.8, water-shield -29.5), all ±1.3; all four now wear the same
  Phase 1 gear (Wyr'raendor, Spiritcaller's Rage, Totem of the Maelstrom), so Brain Hacker's and The
  Blackrock Slicer's rows no longer apply. Level60, flips: the level 63 boss's dodge 23.8 (22.0 to 23.1 on the
  others), Stormstrike's speed 4.8 and Blood Fury's weapon damage 3.8 for ours; Totem of the Maelstrom 4.9
  for theirs (3.7 alone); -2.0 left with their queue window on (-3.5 to -4.0 on the others), mostly Windfury
  Weapon hits about 1% bigger in ours, not traced (bonus AP 333 and Elemental Weapons match). Was +12.1
  (imp-gw +12.3, mana-tide +6.3, water-shield +7.7) on 12-07.
- **Druid:** Feral -76.5 (duty -73.9) on 2026-12-22: the boss's dodge 11.6 (10.9), 65 not traced (nothing changed
  for the cat on 12-21). On 12-03 Feral -34.8 (duty -34.9): Shadowmeld into Ravage 19.3, Darkmoon Card: Maelstrom 6.7, and
  Ferocious Bite and Shred 14.6 (Energy after the Ravage, not split further) for ours, the totem bundle 4.7
  for theirs; adds up. Balance -3.5 (duty -1.7), Balance Wrath -8.5 (-6.5) with push 114344 in both; on
  12-01 the Wrath rank 8 ruling 3.1, Insect Swarm 3.3, Moonfire 1.2 and Starfire 1.1 were for ours.
- **Mage:** Arcane -19.9: Evocation (Arcane Wrath 13.4 casts to 11.8) and raid damage 6.5; the Arcane
  Blast fix removed a gap that offset it. Frost +23.9 is raid damage (-7.8 without it, the Frostbolt
  ruling). Fire +2.6, Frostfire +9.9 (raid damage 13.6 on 12-01).
- **Warlock:** Affliction -10.8 (duty -10.5, -10.8), Affliction Shadow Bolt +10.3, Demonology +15.5 (+14.2,
  +14.5), Destruction +10.7 (+10.9, +10.8), Destruction Fire +5.1 (+3.3, +2.9), not traced on 12-03. The
  12-01 rows still open: the Talisman 11 to 17 and the demon's crit 5 to 7 for theirs (Agony's ramp 13.6 settled 2026-12-23),
  raid damage and Conflagrate after Immolate for ours.
- **Priest:** Shadow +3.4, Shadow/Holy +1.7, Smite +2.1. Revelation's channel rule is fixed; on 12-01
  Revelation's chance (Shadow 4.4) and Mind Flay's tick crit (about 6) were for ours.

Status: **Ruling** (the user's; don't reverse without new evidence), **Assumption** (a report
assumption key), **Evidence** (ours on evidence), **Choice** (engine or fight, not a game fact),
**Open** (needs a log or data). DPS is what the row moves.

## Melee, every class

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Which hits roll Windfury Totem | Every landed main-hand melee hit, white or special, extra attacks too (since 22d2cf952), and Shank (`SpellFlagRollsWindfuryTotem`, 746cead3f; the totem's hit is a main-hand one, EV-0230); never off-hand strikes, Windfury Weapon's attacks (since c52117249) or spells flagged `SpellFlagNoWindfuryTotem` (`windfuryTotemRollsOnForever`, `sim/core/buffs.go`). The Seal of Command hit rolls it since e59cadba3 | The same set (EV-0008 after the Nov 13 hotfix: Seal of Command 0.89, Judgement of Command 1.01, Retaliation 0.95 of a white swing; Windfury Weapon 0 of 13,207; Shank once, EV-0155), landed hits with no damage too (at 67af8b9e3b, `sim/core/buffs/drivers.go:302`) | Matched since 2026-12-02, no-damage hits included: Warcraft Logs, 2026-12-22, has Rupture, Garrote, Rend and Sunder Armor roll it (13 to 19%, controls under 1%). Windfury Weapon: the user's logs have its hits roll the totem through Nov 16 (47 of 162 on Nov 13) and 0 of 1,174 from Nov 17 (user ruling 2026-12-02). Before (2026-12-01): Enhancement 16.6 to 20.4 for ours; Seal of Command 10.2 to 22.8 and Shank 6.0 to 11.5 for theirs |
| Windfury Totem's attack, after the Nov 13-14 hotfixes | A white extra swing: glances, procs Unbridled Wrath, Reckless Swings and Omen of Clarity; since 2026-11-22 it spends no Flurry and opens no Bloodthrill (Settled) | A main-hand special: never glances, spends no Flurry, procs none of those but Unbridled Wrath (their 91aeeeebb3, push 114060; Unbridled Wrath hears it as a swing, EV-0136, `talents_fury.go:75-89`) | Glancing and the hit table matched since 2026-12-07: the user's logs (Nov 14 to Dec 1) have the strike never glance, so ours takes the special table (notes.md All classes). The procs stay white in ours, and the logs agree: Reckless Swings and Omen of Clarity follow it like a white swing's (settled 2026-12-07, ours right). Before (the whole bundle) for theirs: 2026-12-03 Survival 25.7, Seal Fate Swords 20.3, Feral 4.7 (the whole bundle: no glance, Flurry, Omen, +246); 2026-12-01 Fury 48.3, Fury 2H 28.8, Arms 20.0, Combat Swords 24.5, Subtlety 23.0, Seal Fate Daggers 17.6, Mutilate 17.5, Combat Daggers 16.3, Retribution about 10, Holy Shock Ret 7.6, Enhancement 6.4 |
| Raid damage taken | 2 hits a minute of 2,400 (standards 24; 1,500 before 2027-01-01, Forever's Warcraft Logs) | None | Choice. `--no-raid-damage`. For ours 2026-12-22: Fury 23.5, Fury 2H 23.5, Arms 28.3, Dragonkin 21.4 (much above 2026-12-01's Fury 19.3, Fury 2H 23.0, Arms 16.5, Dragonkin 18.3; cause of the rise not traced), all at 1,500; the 2,400 adds 5.5, 3.7 and 3.3 to Fury, Fury 2H and Arms (2027-01-01). Casters and hunters in their tables |
| A level 63 boss's dodge at full weapon skill | 4.6% (6a3431b8, 2026-12-13, Warcraft Logs: 47 parses, 17,798 attacks; 2026-12-21: 4.46%, 88 players, 12,479 swings) | Classic's 6.5% (`sim/core/target.go:589`), no evidence of their own | Their bug (the logs), not reported. Expertise stays 1% a point in ours (logs 0.79, 0.65 to 0.97, 2026-12-22). 2026-12-22, patched into theirs (+ for theirs): Fury 29.3, Fury 2H 32.6, Arms 8.1, Dragonkin 13.4. 2026-12-20: Enhancement 22.0 to 23.8 for ours |
| Off-GCD items (Thistle Tea, Cold Blood, Bloodrage) | Fire when the rotation says | Only at the next GCD check; Thistle Tea at energy <= 0 never fires | Choice. For ours (2026-12-01): Thistle Tea Feral 18.7, Seal Fate Daggers 15.9, Combat Swords 12.8, about 1 elsewhere; Bloodrage on Arms about 6 (2.7 casts to 2.1). Cold Blood's 1.0 a fight to 0.35 was the converter (fixed 2026-11-15, now 1.0 both) |
| Judgement of Wisdom on avoided white swings | Landed swings only under Forever since bd7029410 (2026-11-22, `sim/core/debuffs.go` newJudgementOfWisdomAura) | Landed swings only (their 9f254e8d87, a level 41 log) | Matched, settled 2026-12-07 by the user's logs (0 of 501 avoided swings paid, 1,277 of 2,604 landed; notes.md Paladin). The 499 mana a fight ours had over theirs on Enhancement imp-gw was The Blackrock Slicer's Wound hit rolling it in ours (1.6 DPS, not 4.5); matched since 2026-12-07 too: an item's strike pays nothing (`SpellFlagItemProcHit`; Brain Hacker logs, 0.07 a hit against 0.5) |
| Blood Fury's weapon damage | +10% of weapon average damage beside +10% AP (beta sheets, logs) | AP only | Settled 2026-12-09 on the user's live logs (notes.md All classes): white swings 1.0970 ± 0.0020 under it (ours 1.100, theirs 1.059), weapon part 1.00 ± 0.02 of ours. Their bug, not reported. For ours: 2026-12-01 Fury 3.7, Fury 2H 4.4, Arms 4.0, Dragonkin 4.2, Survival 1.7; 2026-11-24 Combat Swords 4.5, Enhancement 3.7, Beast Mastery 1.8 |

## Hunter

Run every build with points in the Survival tree (Survival, Marksmanship, Lone Wolf) with
`--their-mob-type MobTypeGiant` as well, or Improved Tracking hides the rest of the gap.

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Improved Tracking vs the generic boss | Counts the typeless boss as tracked (standards 19) | Only types a Track spell names; the generic boss has none (their e26d635da4) | Choice. `--their-mob-type MobTypeGiant` aligns it (the converter gives theirs Track Giants from the prepull). 2026-12-03: Lone Wolf 53.2, Marksmanship 44.9 (wolf 44.7, Tallstrider 44.5), Survival 36.4: Marksmanship and Lone Wolf spend 5 points in the Survival tree, and Improved Tracking 5/5 is the whole of their ranged hits 4.8 to 5.2% bigger in ours (Aimed and Sniper Shot's 7% is it times the ammo row below); Beast Mastery spends none and matches |
| Cobra Reflexes | Hits shrink with the speed again since 2026-12-22 (user ruling; `sim/hunter/pet.go`), as theirs. From 2026-12-21 to 22 ours kept the whole hit, from four Cats a re-check found to be plain 1.0 sec Cats under their owners' Quick Strikes | A faster swing deals less a swing, the damage a second unchanged: the whole hit / 1.3 (`sim/hunter/pets.go:208-221`, `applyAttackSpeed`, "its 'reduces damage' is the normalization"; no log cited) | **Settled 2026-12-22: ours reverted to match theirs.** The logs show no Cobra pet and can't tell the cut (a cut Cobra pet looks like a plain 1.0 sec pet). Earlier: 2026-12-22, before the revert, Beast Mastery 33.6, Marksmanship 18.6, Survival 23.3 for ours, plus the +22.5 BM of the whole-hit fix |
| The pet's own attack power | 0.3 x 14 x 72.54 = 304.7 since 2026-12-23 (`sim/hunter/pet.go` `creatureAutoAttackDps60`, push 114504; user ruling), + 10% of ranged attack power; was 253.9 on the client's 60.45. The logs step about +55 past the hunter's share on Dec 2 (+51 predicted) | 0.3 x 14 x 72.54 = 305, + 10% of the higher of melee and ranged attack power (`pets.go:41`, `makeStatInheritance`); it rose 51 with 4f9dcac2b1; their EV-0134 (before it) read 258.9 | The base agrees since 2026-12-23; the share's base (ranged vs the higher) is the open part. Before, with ours at 253.9: Their normal hits 3.2% bigger (114.6 to 111.0), offset by their pet's 2% less crit and more dodges (not traced): 0 DPS net |
| Summon Hawk's swing after the 2026-12-04 tuning | 18.2 + 0.0254 x hawk attack power as logged: 0.121 of 60.45 over 2.5 sec, 20% either side, 98.4 attack power a point (`sim/hunter/summon_hawk.go:35-64`; 1,715 swings, 16 Hyjal fights, 2026-12-21) | 22.7 + 0.0223 x it: 0.125 of 72.54, 22% either side, 112 a point (`sim/hunter/summon_hawk.go:46-56`, f0bc8b8ac3 and 287ab0a85d; EV-0073 §Count of the 2026-12-04 reports, 1,421 hits; its free fit is 17.5 + 0.0256) | Agree in substance: their free fit is ours. Their constrained line runs 0.97 to 1.00 of ours at 1,500 to 2,300 hawk attack power: 2.8 for ours on Beast Mastery (2026-12-22, their binary on our line) |
| Lacerating Strikes against a target above the hunter's level | 0.40 of the landed bite less the level share, 0.367 at 63 (`laceratingStrikesShare`, `sim/hunter/mongoose_bite.go`; `core.LevelPayoutShare`), since 2027-01-02 (user ruling, Forever's Warcraft Logs); a fit of 0.367 at 63 alone before | The same (`talents_survival.go:167`, EV-0355) | Matched since 2027-01-02; Survival -1.6 for the cut (2026-12-27) |
| Pets' crit | The swings of the tamed pet, the hawk and the warlock's demons have 5% of their own over the owner's crit (and Ferocity) and take the whole level cut; the tamed pet's abilities take no cut, since 2027-01-02 (`core.PetSwingBaseCritRating`, `AbilitiesSkipLevelCritCut`) | Swings have none of their own, and abilities take the cut | Ours right (user ruling 2027-01-02, two checks of Forever's Warcraft Logs, 53 hunters: at level 63 swings -0.25 points off our rule [-1.5, +0.9], hawks' -0.3 [-1.1, +0.8], specials -0.5 [-1.2, +0.3]; demons' swings -0.1 [-0.9, +0.7] off the warlock's crit where the rule gives +0.2, 18 warlocks, the second of two sets). Their bug, not reported. For ours, by our own before and after (20,000 iterations, 170 s): Beast Mastery 10.8 to 13.1, Marksmanship 4.7 to 6.1, Survival 5.9 to 7.3, Lone Wolf 0, Demonology 3.5, Destruction 3.1, Affliction Shadow Bolt 3.0 |
| Lacerate | No longer cast (2026-12-22, user ruling: no log shows it and Wowhead lists no trainer; the spell stays registered, no rotation uses it) | Never registered (`spell_data_auto_gen.go:363`) | **Settled 2026-12-22: ours changed to match.** Ours likely wrong: no hunter casts it in 211 report ability tables (300 hunter entries, ours 2026-12-21) nor in their counts (EV-0194: "in no report"), and Wowhead's Forever class spells (`assets/db_inputs/forever_wowhead_class_spells.json`, 2026-11-21) give its four ranks no trainer source or cost, unlike every trained rank. Survival 26.5 for ours (2026-12-22; 25.7 on 12-03). Their row meets a tenth of armor (`spell_data_armor_test.go:31`), ours none |
| The pet's attack power after the summon | Fixed at the summon since fix-petap (`sim/hunter/pet.go`, keepSummonStats): the pet is summoned at the reset, so the owner's permanent buffs count; since 2026-11-23 the APL's prepull Aspect of the Hawk counts too (`summonedWithHawk`, the summon taken with the usual aspect up, a default), where theirs leaves it out | Fixed at the summon (`pets.go:144-155`, keepSummonStats, 8223020463, EV-0072: in the Nov 7 and 8 logs it holds through 20 Aspect of the Hawk toggles and a gear swap in one summon); health held too, armor follows the owner | Settled (fix-petap, after the user's 2026-11-22 ruling on log-confirmed rules). Ours inherits no health or armor, so only the attack power changes. Golden: Beast Mastery about -5, Marksmanship -2.5, Survival -2 |
| Raptor Strike rank 8 | Client's +70 since 2026-12-23 (user ruling, Forever's Warcraft Logs; `sim/hunter/raptor_strike.go`); +96 before (`hunter_raptor_31plus`, ruling 2026-10-15) | +70 | **Settled 2026-12-23: ours changed to match.** Each hit less the same player's white swings at the same logged attack power reads 75 [72, 78] median, 78 [76, 81] hit-weighted (88 player-reports, 2,906 hits); the method reads Heroic Strike rank 8 at 138.8 against the client's 138. Before, Survival 5.2 for ours (2026-12-03) |
| Ranged Weapon Specialization on Volley | Left out under Forever (`sim/hunter/talents.go`; user ruling 2026-12-23, Forever's Warcraft Logs: 5/5 hunters' ticks read 0.996 to 1.000 of base + 0.03 x ranged attack power without it) | Raises it, as it raises Serpent Sting (the per-weapon damage done mod of all schools on ranged attacks; read from their code, not run) | Settled, ours right. Single-target presets don't cast Volley, so no build moves. Volley's 0.03 x ranged attack power itself matches theirs since 2026-12-23 |
| Volley and cast speed | Unhasted, 6 waves 1 s apart over 6 s, since 2026-12-30 (`sim/hunter/volley.go:~83`, user ruling, two audits of Forever's Warcraft Logs since the Dec 17 hotfix: waves 999.9 to 1000.5 ms apart under Warchief's Blessing's 15%, 6 a channel, and wave size doesn't scale with haste, 0.989 [0.965, 1.008]). From 2026-12-22 to 30 the waves shortened with cast speed and the channel kept 6 s (our logs before the hotfix: 0.87 s); before, as theirs | Hasted: the 6 waves shorten with cast speed and the channel ends sooner, 4.998 s at 20% (`volley.go:42-43`, HasteReducesDuration) | Ours right since the Dec 17 hotfix. Single-target presets don't cast Volley |
| AQ book ranks | Off under Forever | Top ranks only | `ours_aq_cli` aligns it. Worth 30 to 36 to ranged hunters |
| Quick Strikes on an avoided swing | Every main-hand white swing rolls it, misses and dodges too (`sim/hunter/aspects.go`) | Landed swings only (`sim/hunter/aspects.go:105-112` names no outcome; Quick Shots beside it sets `OutcomeEmpty`) | Their bug, settled 2026-12-21 on Warcraft Logs (46 of 528 avoided main-hand swings proc, 8.7%, against 11.2% landed; none would read 0.4%), not reported. 2026-12-22, patched into theirs: Survival +10.8 (12.0 on 2026-12-01, 3.0 of it the pet's) |
| Wildstalker 5-piece on Strider Kick | Its 1 sec reaches Strider Kick's 8 sec category cooldown: 7 sec (`sim/hunter/item_sets_pve.go`, the 5-piece; `sim/hunter/strider_kick.go`) | 8 sec: the 5-piece (`sim/hunter/item_sets.go:32`) shortens the spell's own cooldown, not the category cooldown `castConfig` puts on it (`sim/core/spelldata/resolve_spell.go:428-429`) | Their bug, **settled 2026-12-31 for ours (Forever's Warcraft Logs, two audits)**: the one hunter with the 5-piece and Strider Kick kicked 389 times, intervals from 6.98 s and 60% under 7.9 s (59% at 6.9 to 7.8 s on the second audit); hunters without it none under 7.8 s (5th percentile about 8.0). Only one such hunter exists. Survival 8.1 for ours (2026-12-31) |
| Elemental Sharpening Stone's crit on the pet and hawk | Inherited with the hunter's crit (`sim/hunter/pet.go`, makeStatInheritance) | Not inherited: `inheritedCrit` reads the owner's PhysicalCritPercent and RangedCritPercent (`sim/hunter/pets.go:169-174`), and the stone's crit is a weapon crit on the hunter's melee attacks alone (EV-0310) | Their bug, **settled 2026-12-31 for ours (Forever's Warcraft Logs, two audits)**: one hunter who swapped stones, wolf and hawk +3.64 points [1.56, 6.08] (4 expected); 5 hunters, 93 fights, pet and hawk +1.49 points a stone [0.89, 2.14], the pet's abilities and hawk +2.70 [1.77, 3.44] (the pet's white swings alone +0.20 [-0.79, +1.35], open); theirs' 0 is excluded. Survival 5.8 for ours (2026-12-31) |
| Ranged Weapon Specialization on Serpent Sting | Left out (`sim/hunter/talents.go`) | Raises it (`talents_marksmanship.go:243`; their weapon-requirements.md: a per-weapon damage done mod of the mask's schools on ranged attacks) | Settled, ours right (2026-12-21, Warcraft Logs): sting tick over the same hunter's Arcane Shot is 0.953 as large with 5/5 as without (15 and 10 hunters), 1/1.05, so the talent raises the shot and not the DoT. Serpent Sting 4.9% bigger a cast in theirs, about 6 to 10 on Marksmanship and Lone Wolf (2026-12-01). 2026-12-22: Marksmanship 8.8, Lone Wolf about 7.5 for theirs (sting 4.9 to 5.2% bigger a cast) |
| Tallstrider's Dust Cloud | Cast onto an enemy whose last Dust Cloud from the pet landed over 30 s ago, or never, whatever armor cut is up, since 2026-12-31 (user ruling, Forever's Warcraft Logs; `sim/hunter/pet_forever.go` newForeverDustCloud); before, only when no armor cut as strong was up, so never beside Faerie Fire or Curse of Recklessness | Only onto an enemy without the pet's own (EV-0187) | **Settled 2026-12-31: ours changed to match.** 5 Tallstrider reports, 2,554 casts: 50 onto enemies with Faerie Fire or Curse of Recklessness up and no Dust Cloud of the pet's own, 47 of 52 landing with those up (2,291 of 2,554 overall). Beside an equal cut our debuff stays down (one slot) where theirs shows it, no armor either way. About 0 DPS; Tallstrider Beast Mastery was 1.5 for ours (2026-11-22) |
| Furious Howl on other pets | The wolf itself and the raid's players, not other hunters' pets or warlock demons (`sim/hunter/pet_forever.go`, `newForeverFuriousHowl`) | Every ally but guardians, other hunters' pets and demons too (`sim/hunter/pets.go:512-528`, `registerFuriousHowl`) | **Settled 2026-12-26, ours right** (Forever's Warcraft Logs): it lands on other pets (257) and demons (17) but is removed within 0.1 s, and their logged attack power never moves (0 in 9 usable samples, +31 to +83 on the howler's own pet). Raid sim only; no DPS measured |
| Raid damage taken | Pushes back shots | None | Choice. Survival 2.1 (2026-12-01), Marksmanship 1.9 (2026-11-22) |
| Marksmanship's mana | ManaRegen tag 2 is regen outside the five-second rule (Spirit regen at the full rate plus MP5; tag 1 is inside it, MP5 alone for a hunter; `sim/core/mana.go:67-68`, `settle`) | The same tags (`mana.go:82-83`, `creditManaRegen`), the same rates (235 Spirit gives 35.6 a second in both) and the same rule (mana paid at a cast's end starts it) | Traced 2026-11-25 (ours 3f51835d7, theirs 589c7a574b, the de1cbdff1 request, 20,000 iterations, `--turret`): out of mana 3.2 s a fight for ours, 15.7 for theirs, 31.4 DPS. (1) Elixir of Greater Intellect under Arcane Brilliance: 27 Intellect, 405 mana, 16.9 for ours. Our bug, fixed (the settled list). (2) Greater Blessing of Wisdom's rank (the converter's MP5 4, which `align.py` doesn't add for hunters): 4.3 for ours. (3) Tag 2: ours spends 6.7 s a fight outside the rule, theirs 1.6 s, so 355 mana against 82: more stretches of 5 s with no mana spent, as Aimed Shot and Sniper Shot wait on the Auto Shot timing lines and pay at the cast's end. The shot mix's family (the unexplained row), a choice; 273 mana, worth 7.6 for ours (as MP5 on theirs). After all three: out of mana 6.9 s and 10.8 s, 2.6 for ours left |
| Wind Blessed on Marksmanship | | Worth more through the Marksmanship shot mix | Choice, the shot mix's family. 6.3 for theirs (2026-11-24) |
| Hunter's Mark on trap ticks | Immolation Trap's tick reads ranged attack power with the target's Hunter's Mark (`sim/hunter/immolation_trap.go`) | The same: `RangedAttackPower(target)` has the target's mark in it (`sim/hunter/traps.go:82`, `sim/core/spell_result.go:204`) | Matched (read 2027-01-01). Immolation Trap's DPS agrees on Survival (Settled list) |
| Ammo on normalized shots (Aimed Shot, Multi-Shot) | Ammo dps x 2.8 (`NormalizedAmmoDamageBonus`, `sim/hunter/hunter.go`) | Ammo dps x the weapon's own speed: added to the weapon's damage (`sim/core/attack.go` `newWeaponFromItem`, `sim/hunter/hunter.go` `BonusRangedDps`) | Open: logs can't tell (2026-12-25: ammo isn't logged, and the gap is only about 4 to 5 damage) |
| Unexplained (2026-12-03, against a Giant; Survival traced 2026-12-31) | Marksmanship and Lone Wolf: Aimed and Sniper Shot 2.2 to 2.4% bigger (ammo at the item's 2.8 speed to 2.5, `sim/hunter/aimed_shot.go:78`) | Arcane Shot 37.6 casts to 35.6 on Lone Wolf (12.3); pet hits 1.5 to 4% bigger (2026-12-01: Beast Mastery 4.2, Marksmanship 3.2, Survival 4.6) | Marksmanship +8.4 to +9.4, Lone Wolf +8.2 (the shot mix against the ammo row). Chained Essence of Eranikus 0.9 to 1.3 higher in ours on every hunter (2026-12-01). Not traced. **Hit sizes resolved 2026-12-31:** ours against theirs within about 1% a hit, with the same formulas (Raptor Strike 1.0064, Mongoose Bite 1.0074, white swings 1.0087 and 1.0067, the cat 1.0004 to 1.0103); the hunter's own melee hits 0.6 to 0.9% bigger in ours are Blood Fury's weapon damage. **Survival traced 2026-12-31** (20,000 iterations): ours 53.3 ± 0.9 above theirs, the boss's dodge 23.8, Quick Strikes on avoided swings 10.1, Wildstalker 5-piece Strider Kick on 7 s against theirs' 8 s 8.1 (theirs' category cooldown isn't cut), the pet and hawk taking Elemental Sharpening Stone's crit 5.8, Blood Fury's +10% weapon damage 4.0 (the 0.6 to 0.9% hit gap), about 2 left (small hit sizes, Immolation Trap, Lacerating Strikes' tick at a re-bite). Each has its row, and the logs favour ours on all five. Beast Mastery 7.2 higher in theirs (the 2026-12-31 hit size run), untraced |

Pet focus agrees: both regain 10 a second times the hunter's ranged haste auras (Settled).

## Rogue

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Poised after the prepull | The rogue starts the prepull at full Energy with Poised, so the opener gets it (`sim/rogue/poised.go:45`) | Not up at the pull | **Stale 2026-12-31:** theirs has Poised now (`sim/rogue/poised.go`, at e8b256906e) and both open with a 20 Energy Sinister Strike at 0 s. The old row: Choice (the fight's start). For ours: Combat Daggers 9.4 (2026-11-22, the whole prepull block; 9.5 left on 2026-12-01), Combat Swords 2.5 |
| Gnome Eureka!'s timing on Combat Swords | Shifted by the prepull's Poised (the row above) | | **Stale 2026-12-31** with the Poised row. The old row: Choice (the fight's start), follows from Poised. Combat Swords 0.8 (2026-11-24) |
| Eviscerate's attack power a combo point | 3.33% since 2026-12-22 (`sim/rogue/eviscerate.go`, user ruling 2026-12-22, Forever's Warcraft Logs 3.34%); 4% before (ruling 2026-10-30) | 2.9% x 1.113 = 3.23% (`sim/rogue/eviscerate.go:16,31`, EV-0086, their db5d422b97 of 2026-12-05) | **Settled 2026-12-22: ours changed to the logs' 3.33%; theirs 3.23% is about 1 DPS lower.** Both log counts (ours 3.34%, 95% 3.25 to 3.45; theirs after Dec 7 3.33%, 3.22 to 3.45). Against the old 4%, 3.23% was Combat -5.9 to -6.4, Seal Fate -9.0 to -9.5, Mutilate -7.4, Subtlety -0.7; 3.34% about 1 less of a drop |
| Poison, Garrote and Rupture shares | 1.2 / 1.215 / 3.54 / 3.54% (2.36, 1.18 at 2, 1 points), since 48de4da6f | 1.205 / 1.187 / 3.45 / 3.525% (`poisons.go:99-107,143`, `garrote.go:10-14`, `rupture.go:9-11`) | Settled 2027-01-01, ours right (Forever's Warcraft Logs, two audits, 24,233 ticks of 34 rogues fitted to whole numbers: Deadly Poison 2,509 ticks exact against 1,071 at theirs, Garrote 2,191 against 562, Rupture 2,025 against 1,667). Theirs' shares are their bug, not reported; about 1 DPS. The change itself raised ours: Combat 9.2, 9.3, Seal Fate 14.1, 14.8, Mutilate 15.7, Subtlety 22.8 |
| Mutilate's poisoned check | Each strike reads it (EV-0223); under Forever any Poison debuff on the target from anyone counts since 2026-12-23 (`core.PoisonDebuffTag`, `sim/rogue/mutilate.go` isPoisoned): another rogue's poison, a hunter's Serpent Sting (cast, or `Debuffs.serpent_sting`) or Scorpid Sting (cast, or the given `Debuffs.scorpid_sting`, user ruling 2026-12-23), a poison weapon's proc | Read once at the cast; the rogue's own Deadly or Wound Poison only, with a TODO for any poison (`talents_assassination.go:213-218`) | When it is read: open, under 0.05%. Which poisons: **ours changed 2026-12-23 (user ruling, Forever's Warcraft Logs)**: with the rogue's own Deadly Poison down, Mutilates hit poisoned 123 times and clean none under a hunter's Serpent Sting alone (within single players too, 311 clean without, 79 poisoned with), 7 and none under another rogue's poison, 20 and none under both, 5 and 378 under neither. The presets carry the given Scorpid Sting, so Mutilate is always poisoned there: TestAssassinationMutilate 694.48 -> 697.34 |
| Death Mark's attack power and crit | Read live at each store, clamped each time, since 2026-12-25 (`sim/rogue/death_mark.go` currentCap); read at the cast, capped once at the detonation, before | Read live at each store, clamped each time (`death_mark.go:44,59`) | **Matched 2026-12-25: ours changed to match (user ruling, Forever's Warcraft Logs).** Where attack power changed or Leader of the Pack dropped inside the mark, the payout fit the later value (2 of the logs' marks separate clamping at each store from a cap recomputed at the payout). The same change stores Coup de Grace's 1.2 once (ours had it twice; 205 of 249 Warcraft Logs marks exactly 1.200, none 1.44) and stores no Windfury Totem strike (0 of 467 marks fit with them), both as theirs has it. Subtlety 1270 -> 1242, Death Mark 277.6 -> 250.1 DPS (theirs 234 on 2026-12-22) |
| Deadly Poison's damage multipliers | Read at each tick under Forever since 2026-12-27 (`registerDeadlyPoisonSpell` OnTick, `sim/rogue/poisons.go`); snapshot at the last application before | Read at each tick (`poisons.go:110-115`, CalcAndDealPeriodicDamage) | **Matched 2026-12-27: ours changed to match (user ruling, Forever's Warcraft Logs).** Ticks 3 to 9 sec after Venom faded read 0.770 of the Venom-up ticks (66 ticks, 8 rogues; 6 of 190 above 0.9). The logs tested Venom only; the rest of the attacker multiplier goes live with it. Assassination -2.6, -5.2, -5.5 (the sweep); Mutilate 1.4 for ours on 2026-11-22 |
| Shank's weapon damage | Not normalized since 2026-12-23 (`OHWeaponDamage`, `sim/rogue/shank.go`); normalized before | Not normalized (`OHWeaponDamage`, `sim/rogue/shank.go:40`) | **Settled 2026-12-23: ours changed to match (user ruling, Forever's Warcraft Logs).** 13 players' ~360 non-crit Shanks read a median 0.96 of the real-speed damage (0.87 to 1.02) against 0.64 to 1.01 normalized; a 1.3 dagger reads an implied speed of 1.31, a 1.8 sword 1.79. Seal Fate Daggers -5.6, Combat Swords +3.6, Seal Fate Swords -3.0, Subtlety -2.9, Combat Daggers +2.2, Mutilate -1.4 |
| Unexplained (2026-12-22; traced 2026-12-31) | | | **Traced 2026-12-31** (theirs at e8b256906e): Subtlety -54.9, Combat Swords -37.3, Combat Daggers -23.6, Seal Fate Daggers -18.2, Mutilate -18.4, Seal Fate Swords -15.8, the boss's dodge 11.6 to 15.4 of each, Eviscerate about 1, Thistle Tea's off-GCD timing (Off-GCD items row) Subtlety 25.2 and Combat Swords 21.8, the converter's Stealth after Vanish 10.2 on Subtlety (fixed: Ambush 0.61 casts a fight in theirs to 1.00), the rest 2 to 7. The old row: not traced, after dodge and Eviscerate: Combat Swords -34, Combat Daggers -21, Seal Fate Swords -17, Seal Fate Daggers -23, Mutilate -22, Subtlety -87. On 12-03: Combat Daggers +11.0, Combat Swords +11.1, Mutilate +12.8, Subtlety -4.4, mostly the totem's strike. After every flip on 2026-12-01: Combat Daggers -9.5 (Poised), Combat Swords -2.8, Mutilate +1.7, Seal Fate +0.3 and +1.8, Subtlety -22.6 (Shadowmeld, Death Mark's payouts, Hemorrhage 4.7 for theirs) |

## Warrior

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Suppress Caster Procs hits and talent procs (Warblade of Caer Darrow's 1298499, Iceblade Hacker's 1298414) | Since 4ded70d27 (2026-12-01) a hit flagged `SpellFlagNoProcs` reaches none of the caster's raw `OnSpellHitDealt` or `OnPeriodicDamageDealt` listeners (`sim/core/aura.go`), so neither Weaponmaster nor Unbridled Wrath triggers off it (before, the flag stopped ProcTriggers only). Since b35c343b5 (user ruling 2026-12-01) the flag comes from the client rows' Suppress Caster Procs bit (Attributes[3] 0x10000) on every spell we model | The same rule, read from the client row (`resolve_spell.go:361`); EV-0165 (Warblade's crits never refresh Vengeance, 0 of 3,045) | Settled for Unbridled Wrath, supported for Weaponmaster. 4ded70d27 is 67.4 of Arms' report request (1,010.4 to 943.1; Dragonkin 65.0) and the elixir rule 6.8 more (8.0): the 7.3% Arms drop between b23e0fa55 and 4f9d0c887, no other commit moved it. 12-01 flip: Weaponmaster 57.9, Unbridled Wrath 7.3. Log check (2026-12-03, the user's logs of 2026-11-13 to 11-30, four warriors wearing Warblade or Iceblade): Unbridled Wrath (12964) energized after 0 of 1,013 lone weapon hits (no other melee of the wearer within 50 ms), against 1,380 of 2,301 lone white swings (60%). Weaponmaster's extra attack (SPELL_EXTRA_ATTACKS 1257049, the mapping not confirmed) after 0 of 573 lone weapon hits, against about 13.5% after swings: a small sample |
| Dual Wield Specialization's off-hand Rage | None: off hand 0.5 x 3.46 x speed at any rank (user ruling 2026-12-23) | +10% a point, x1.5 at 5/5 (`sim/warrior/talents_fury.go:74-85`, dummy effect) | Logs: 0/5 and 5/5 read the same (74 of 74 at 0/5, 99% of 16,477 at 5/5), still none at x1.5 on Dec 28 to 31 (0 of 242). Theirs about +2.4% on dual-wield Fury |
| Anger Management | 0.15 Rage every 0.5 sec (since 2026-12-21; 1.5 per 5 sec) | 1.5 in one gain every 5 sec (`sim/warrior/talents_arms.go:81-102`) | Same rate. Delivery: our Warcraft Logs see no 3 or 5 sec tick (read 0.26 to 0.27 a sec, both sims give 0.30). Noise: theirs patched to 0.5 sec moves Arms 0.8, Dragonkin 2.5 (2026-12-22) |
| Ironfoe's extra attacks | 9.3 a fight | 11.8 at the same chance (100 ms ICD, EV-0119) | Not traced. About 5 for theirs on Fury (2026-12-01) |
| Rage from hits taken: the kind of hit | Twice a melee swing's for a non-Physical hit and any tick on the same damage, and for any other Physical direct hit on the landed damage before absorbs (`ForeverSpellDamageTakenRageMultiplier`, since 2026-11-25) | The same (`SpellDamageTakenRageMultiplier`, EV-0052, EV-0118) | Matched 2026-11-25. Raid hits (theirs has none): Fury +5.0, Fury 2H +5.1, Arms +2.9 at 3,000 iterations |
| Rage from a melee swing blocked in full | Its full Rage: a block cuts none (our logs: 373 blocked hits, all partial) | None (`BlockedInFull`, `sim/core/rage.go:113`), from a review fix, no log | Open, needs a log of full blocks. Tanks only |
| Berserker Rage's Rage from hits taken | No double; +0.4 Rage a landed Physical melee hit taken, white or special, blocked and crushing too; none on spells or ticks (user ruling 2026-12-26, Forever's Warcraft Logs: buffed swings 1.008 of unbuffed, the extra gain median 0.4 over 93 hits; `sim/warrior/berserker_rage.go`) | Doubles the Rage of every hit and tick taken while it is up (`sim/warrior/berserker_rage.go:8-23`, a TODO) | Ours follows the logs. Only with raid hits; less Rage in ours. Not measured |
| Two-Handed Weapon Specialization on Rend | Rend's ticks don't get it (user ruling 2026-12-26, Forever's Warcraft Logs: 849 rank 7 ticks of 29 two-handed Arms warriors at 3/3 read 1.0007 of the tick without it; `sim/warrior/rend.go`) | Every Physical hit, Rend's ticks included (`talents_arms.go:177-184`) | Ours follows the logs. Two-handed Arms: Rend 6% bigger in theirs. Not measured |
| Rage from hits taken: the armor assumed by the attacker's level | 20% to 42, 30% at 44, 36% at 46, 38% at 50, 40% at 63 (`foreverDamageTakenRageArmorRows`) | 21.8% to 38, 23.9% at 42, 31% at 44, 36% at 46, 37.7% at 47, 38% at 50 to 59, 40% at 63 (EV-0048, EV-0034, EV-0035, EV-0050) | Open: theirs has more log rows. At a level 60 attacker ours 39.5%, theirs 38.5% (1.6% less Rage in ours); equal at 63, the raid boss |
| Rotation re-checks, Heroic Strike during a cast | Re-checks at once on Rage gain; queued Heroic Strike goes off on a swing during Slam's cast | Re-checks 200 ms after Rage gain or swing; drops it during a cast (`hardcastRuns`); holds major cooldowns during a sequence step | Choice. Moves casts, nets 0 |
| Explosives' hit | Our spell hit under Forever since 2026-12-13 (`newBasicExplosiveSpellConfig`, `sim/core/consumes.go`); 1% miss at most before, as in Classic | Normal spell hit table | Matched 2026-12-13 (Warcraft Logs: the Sapper missed 98 of 1,410 hits on bosses, 7.0%) |
| Sweeping Strikes off an Execute | The normalized strike 26654 only if the SECOND target is above 20% health, else a copy of the Execute (`sim/warrior/sweeping_strikes.go:~113`) | Checks the FIRST target (`result.Target.IsExecutePhase20()`, `sim/warrior/talents_arms.go:494`), which is always true when Execute is usable, so every Execute brings 26654 | Their bug (our Warcraft Logs 2026-12-21: 9 of 9 second targets above 20% got 26654, 5 of 5 below copied the Execute), not reported. Small sample. No preset has two targets |
| Sweeping Strikes off a dual-wield Whirlwind | One 26654, then one 462890 per off-hand strike, landed or not, each using a charge while any are left (since 2026-12-22, user ruling; Warcraft Logs, 8 dual-wield streams: one 26654 on 60 of 61 casts, the count fits 54 of 61; refetched with the avoided strikes, 2026-12-25: one 26654 on 61 of 63, the count fits 57 of 63) (`sim/warrior/sweeping_strikes.go`) | One charge a cast, the main-hand strike only (`talents_arms.go:485-491`, `warrior.go:207-217`), with a TODO citing their EV-0216 | Ours follows their EV-0216's best model. Theirs short by the 462890s (0.75% of a dual wielder's damage in EV-0216's fights). Two-handers agree (their EV-0054: one hit and one charge in 43 casts). No preset has two targets |
| Enrage's proc on a non-Physical spell hit taken | 30%, as on a swing (`sim/warrior/talents.go` applyEnrage; the game files) | 25% (EV-0050: 268 of 1,087, 24.7%; `talents_fury.go:178-184`) | Their bug (settled 2026-12-27 on Forever's Warcraft Logs: 876 of 3,083, 28.4% [26.9, 30.3], against 29.4% for Physical melee; some spells never proc it: Thorns, Haunt, Fire Shield, Frost Aura, Lightning Aura and more), not reported. Size not measured: only non-Physical hits taken |
| Rage from damage done to oneself (Goblin Sapper Charge, Conflagration) | None, warriors and bears, since 2027-01-01 (`ForeverDamageTakenRage`, `sim/core/rage.go`; user ruling, Forever's Warcraft Logs: 25 clean Sapper self-hits of 14 players and 68 of Conflagration gave 0, NPCs' hits by the same method about 1.0 of the rule) | Gives it (`sim/core/rage.go:102-131` doesn't ask who hit) | Their bug, not reported. 0.3 or less for theirs on Fury, Fury 2H and Arms (20,000 iterations); more on a tank that opens on the Sapper's Rage (our max survival bear's SafeDPS 1,545 to 1,332). Neither sim's Enrage procs on it (theirs EV-0345; ours since 2027-01-01) |
| Unexplained (2026-12-03, stale) | | | Not traced: Fury +5.3, Fury 2H -6.7, Arms -13.5, Dragonkin -10.0. After every flip on 2026-12-01: Fury -3.6 (Ironfoe), Arms -8.1 (Bloodrage off the GCD about 6), Dragonkin -2.3. Stale since 2026-12-27: ours now models Execute's second Weaponmaster roll and Reckless Swings' 1.5 s GCD, which theirs added after 12-03 (Settled); want a rerun |

## Shaman

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Flametongue Totem beside Windfury Weapon | Works (`sham_ftt_stack`) | Nothing while any Windfury Totem stands | Ours right (the user, 2026-12-07, with Blizzard's 2026-11-10 hotfix "Weapon imbues and Weapon totems can now be used at the same time"). Moot for the report: Flametongue Totem takes the weapon's totem slot from Windfury Totem (settled 2026-11-08), and groups need Windfury Totem, so no build uses it. Enhancement 16.2 back when ours carried it |
| Flametongue Weapon rank 6 damage | 2810/25/4 x speed - 6.8 + 10% spell power, x Elemental Weapons (`FlametongueWeaponCut`, `sim/shaman/flametongue_weapon.go`; 5.5 before 2026-12-22) | No cut: 16344's 2810/100 x speed + 10% spell power (`sim/shaman/weapon_imbues.go:168-182`), no evidence file | **Logs favour ours, cut 6.8 since 2026-12-22 (user ruling):** Warcraft Logs re-check of 2026-12-22, spell power from each hit's cast event, 11 shamans and 488 hits, cut 6.8 (95% 6.45 to 7.5), 0 ruled out, flat across 1.5 to 3.8 speed. Earlier: Logs favour ours (our Nov 12/13 logs; Warcraft Logs 2026-12-21 median cut 5.1, 98.8% -0.6 to 7.5, spell power from set bonuses left out; 0 not firmly excluded by Warcraft Logs alone). No report preset uses it; Enhancement level60 with the imbue swapped to Flametongue about 4 for theirs (1,000 iterations: 195 to 202 a landed hit) |
| Warchief's Blessing | 15% melee and cast speed, so the spell GCD shortens to 1.304 s (`sim/core/buffs.go` ApplyWarchiefsBlessing) | Melee haste only (A_MOD_MELEE_HASTE_3, `spells_auto_gen.go:23600`) | Evidence: a beta log (Lightning Bolt 1.30 s with it, 1.505 s without, notes.md), so theirs is wrong. Outside a raid only: since 2026-11-25 ours gives no world buff in a raid fight (Settled, the user citing Blizzard: "No effect while in a raid instance", `sim/core/buffs.go` ForeverRaidInstance), as theirs, which ticks none. No report preset turns it on. Live logs agree (2026-12-09, Nov 12 to 30): Lightning Bolt 2.155 s with it (n=9) against 2.500 s without (n=31), and instant-cast GCD gaps at 1.30 s with it (125) against 1.5 s (27) |
| Greater Blessing of Might and Wisdom | Rank 2's 133 AP, 40 MP5 (standards 8a) | Rank 1's 112, 36 | Ruling. `align.py` closes it (the AP +21, MP5 +4 of most runs) |
| Crusader beside Windfury Weapon's strikes | Holy Strength lands at once, reaching both strikes | 10 ms later | Matched since 2026-12-07 (the user's go): ours lands Holy Strength 10 ms after the hit too. The user's logs (Nov 26 to 30) have the strikes show 0.38 of the bonus when the aura logs about 21 ms late (two thirds of cases) and all of it when it logs in the swing's ms; both sims now give none (notes.md "Server batch window"). Enhancement 0.6 for ours before |
| Maelstrom Weapon's damage beside Concussion | Added: 1 + 5% + 15% a stack, 1.80 at 5 stacks (`DamageMultiplierAdditive`, `sim/shaman/talents.go:707`; 6fa538cb2, 2026-12-05, "additive like Concussion") | Multiplied: 1.05 x 1.75 = 1.8375 (`SpellMod_DirectDamageDone_Pct`, their fef2bcaebd) | Matched since 2026-12-07 (the user's go): ours multiplies too, and Forever's Warcraft Logs confirm it (2026-12-23: median 1.837, 10 players; the Forever client multiplied two aura 108 rows on the beta's Fire Nova, shaman_audit.md 5.6). Ours keeps Concussion and Totem of Rage added. Enhancement about 3 for theirs (2.0% bigger Lightning Bolts) |
| A proc's hit giving a Maelstrom Weapon stack (Brain Hacker 17148, The Blackrock Slicer's Wound 17407) | None (user's logs Dec 1 to 6, settled 2026-12-06, `talents.go:~735`) | Gives one: the hit carries proc mask 16 (main-hand special) and the trigger takes ProcMaskMelee (`talents_enhancement.go:~316-327`) | Their bug (the user's logs), not reported. 2026-12-07: level60 (Brain Hacker) 7.4, imp-gw (Blackrock Slicer) 17.5 for theirs. Our code comment said theirs skipped it; corrected. Rechecked 2026-12-09 (Nov 26 to 30, 594 Brain Hacker hits, each beside another melee hit within 100 ms): 365 stacks in 422 Brain Hacker clusters against 364 for ours and about 586 for theirs; double stacks 0 of 212 (theirs about 57). Wound never appears in the logs |
| Flurry from a proc's hit's crit (Brain Hacker, Wound) | Gives Flurry (`talents.go:~460`, any melee crit) | None | Matched since 2026-12-07, theirs right: the user's Brain Hacker logs (Nov 26 to 30) give 0 of 65 clean Brain Hacker crits Flurry, against 1,429 of 1,431 swing and Stormstrike crits (notes.md); ours gives none since. Was the "Flurry's uptime" row (146.2 s to 143.5 s): flipped, procs match (41.8 to 41.7). For ours 2026-12-07: level60 1.9, imp-gw 2.7 |
| Spell queue window on cooldowns | None | A spell within 400 ms of its cooldown is queued, rotation idles (`spell_queueing.go` `CanQueue`; since their 5938d024e5 the rotation never looks past a running GCD's end, `apl.go:605-628`) | Choice. For theirs: Enhancement 6.0 (2026-12-07, level60; 2.9 on 12-01), Holy Shock Ret 3.5, Retribution 0.8 (12-01); Elemental 0 |
| Raid damage taken | Pushes back casts | None | Choice. Elemental 6.1 (2026-11-22) |
| Lightning Shield's orbs | Paced differently (not traced) | | Choice (pacing). Elemental 0.3 for theirs (2026-12-01). Forever's Warcraft Logs (2026-12-23): orbs at least 3.5 s apart (221 gaps), not 1.6 |
| Totem ranks | Trainer (Strength of Earth 42, Grace of Air 77) | AQ books' (53, 89) | No AQ books at launch (assumed) |
| Totem of the Maelstrom's Maelstrom Weapon stacks | A stack on 12.5% of landed Lightning Bolts (`sim/shaman/talents.go:680-704`, Warcraft Logs 248 of 1,998, 2026-12-19) | Half the talent's PPM priced on the main hand's speed, about 31% on a 3.7 s weapon (`sim/shaman/item_totems.go:85-94`), no evidence file | Their bug (the logs), not reported. 2026-12-20: Enhancement 3.7 to 4.9 for theirs |

Gone since 2026-12-23: Stormstrike's weapon speed (ours the standard normalized speed now, as theirs: Settled list).
Gone since 2026-12-01: Windfury Weapon beside Windfury Totem (its hits roll no totem now, Melee table),
Revelation on the fire totems' attacks and on Lightning Overload's copies, and Magma Totem's last pulse
(theirs 20 pulses since b33fdebc26); all in the Settled list. Gone since 2026-11-12: Lightning Bolt rank 10
and Earth Shock rank 7 (our scale is 1 since the Nov 2 notes; Lightning Bolt equal per cast), Searing
Totem's rate (theirs 2.425 s, ours 2.5 s, equal hits). Since 2026-11-22 the Nov 10 tuning rows
(Stormstrike, Maelstrom Weapon's rate, Mental Dexterity) are Settled.

## Mage

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Frostbolt rank 10 | Client's since 2026-12-23 (user ruling, Forever's Warcraft Logs; `sim/mage/frostbolt.go`); x1.04 before (`mage_frostbolt10`, ruling 2026-10-15) | Client's | **Settled 2026-12-23: ours changed to match.** 2,951 level 60 hits from 20 players read x0.998 [0.997, 1.001] of the client's base. Before, for ours: Frost 8.8 (2026-12-01); Frost -7.8 without raid damage (2026-12-03); the fix moved our Frost request -9.0 (829.5 to 820.5) |
| Arcane Power and Power Infusion | Under Forever Arcane Power removes the mage's Power Infusion when it activates (`registerArcanePowerCD`, `sim/mage/talents.go`), and an external PI waits while AP is up (`registerPowerInfusionCD` `Hold`, `sim/core/buffs.go`; an assumption), since 2026-12-25 (user ruling) | No rule: both stack, and PI goes out on cooldown (`sim/mage/arcane_power.go`; `sim/core/buffs/buffs_auto_gen.go:986-992`, `drivers.go:156`, at 67af8b9e3b) | Settled for the removal, ours right (2026-12-25, Forever's Warcraft Logs: 7 AP casts under PI in 5 reports, PI gone on the same millisecond in all 7; PI ran full on AP mages 44 times, every early end on an AP cast). The wait is assumed: no PI cast under AP in the logs. Not reported. Report presets give no PI, so no build moves; an Arcane mage with one PI (the report's request, ours) 931.97 to 924.82 (-0.77%) |
| Evocation | Rotation line only; the Arcane rotation has none (`orchestration/apl_intent_audit.md:79`: loses at every length) | Autocast below 10% mana (`sim/mage/evocation.go:~31`), 0.7 casts | Choice. With the opener about 30 for ours (2026-12-01); 2026-12-03 Arcane Wrath 13.4 casts to 11.8 |
| Evocation's regen | 16 times the Spirit regen and the MP5 of gear and flat auras, not the periodic energizes, since 2027-01-01 (`sim/mage/evocation.go`; user ruling, Forever's Warcraft Logs: 15.99 [15.98, 16.02] over 65 channels of 32 mages, 544 energize ticks unchanged); Spirit regen only before | Spirit regen only (`sim/mage/evocation.go`) | Their bug, not reported. Arcane 1.7 for ours (2027-01-01) |
| Revelation after Fireball or Pyroblast | The charge goes at the end of the moment, so an instant in the same ms crits by it too; after any other cast it goes at once (`sim/common/enchant_effects.go` `revelationLingers`; user ruling 2026-12-27) | Every cast takes it at once (`AttachChargeSpender` on cast complete, `sim/common/forever/enchants.go:358`) | Ours from Forever's Warcraft Logs: the same ms instant crit 8 of 8 after Fireball and 13 of 15 after Pyroblast, at the normal rate after Scorch (13 of 42), Arcane Blast (5 of 31), Arcane Wrath (3 of 13) and Frostbolt (10 of 18). A game quirk; Fire, small (the spend fix as a whole moved our Fire report build -1.7) |
| Channel clip delay | 115 ms after a channel's end or a cut, fixed (a cut since 2026-12-30, `sim/core/dot.go` TickOnce and `sim/core/apl.go` DoNextAction; user ruling, a second audit of Forever's Warcraft Logs: 286 cut Wracks a median 344 ms after their last tick, 296 after the later of it and the GCD, 2.4% within 25 ms of it; from 2026-12-28 to 30 none after a cut, from a logged cut sharing its ms with the cutting cast, which ends the channel) (`ui/mage/presets.ts`, the report requests, `tools/rotopt/mksettings`; user ruling 2026-12-27, Forever's Warcraft Logs: 19 top mages a median 146 ms [117, 183] after a full Arcane Missiles, 0 after a hard cast); 50 ms before | Drawn 100-250 ms per channel (EV-0255), at a cut too (`dot.go:409`) | Choice, ours from the logs; the means are close. No mage report build cuts a channel. Against 50 ms (ours, 5,000 iterations): Arcane -5.7, Frost -3.2, Fire -1.4, Frostfire -0.4 |
| Presence of Mind opener | Instant Arcane Wrath at 0 | The prepull Blast ends at 0, the GCD frees 1 ns later, Blast queued at 1 ns eats Presence of Mind; first Wrath at 7.45 s | Engine timing. Arcane about 8 for ours (2026-11-22) |
| Raid damage taken | Breaks Ice Barrier, pushes casts back | None | Choice. 2026-12-01: Frost 31.8, Frostfire 13.6, Fire 7.0, Arcane 6.7 |
| Spell crit against a target above the caster's level | 0.3 points less at +2 and 2.1 at +3 for every damaging spell, DoT tick, item proc, and poison, since 2027-01-01 (`SpellCritSuppression`, `sim/core/target.go`; `SpellCritChance`, `sim/core/spell_result.go`); heals and, since 2027-01-02, demons' spells lose none | No cut (`SpellCritChance`, `sim/core/spell_result.go:350`) | Ours right (user ruling 2027-01-01, two checks of Forever's Warcraft Logs: 441,000 hits 2.3 points less at level 63 [1.9, 2.7], about 1,000 player-reports 1.9 [1.5, 2.3]; 0, 1 and 3 points ruled out; a third on 2027-01-02 with the same buffs on both sides: 2.4 [1.9, 2.9] over 502,000 hits). Their bug, not reported. For theirs, by our own before and after (20,000 iterations, 170 s): casters 6 (Smite) to 20 (Frostfire), 0.8 to 2.0%; Enhancement 4 to 7; paladins, rogues and Survival 1 to 3; the rest under 1 |
| Spell miss floor | 1% (Classic) | None (no source) | Matched since 2026-12-07: the user's logs settle it, no floor (2 misses in 17,559 spells at mob levels up to 62 at 8.5 to 9.3% hit; notes.md All classes). Their table, flat 17% past +3, still differs from ours (+11% a level); untested, nothing in the logs is above 63. Before, for theirs: Smite 5.8 (2026-11-22); Enhancement about 4 at level60 and 7.6 at imp-gw (2026-12-07) |
| Read Leyline's Energized (aura 110, High Order) | Since 2026-11-24 half again of the Spirit regen and the MP5, but not Blessing of Wisdom's or Mana Spring's periodic energize share (EV-0114's Innervate rule, `racials_forever.go` registerReadLeyline); before, Spirit regen only | Half again of all the regen, the energize ticks included (`mana.go` manaRegenMultiplier) | Their bug, settled 2027-01-01 on Forever's Warcraft Logs (198 Blessing of Wisdom ticks of 14 players under it read 0.999 of those outside it), not reported. No preset casts it. Frost (High Order) adds up without it (2026-12-01) |
| Fire Blast's range | 20 yd, +15 a point Improved Fire Blast, checked only in leveling | Checked in raids | Settled for presets by standards 33. Our raid sims let any spell land from any distance |
| Ignite on a target above the mage's level | A level 60 creature's health over one of the target's level, 0.916 at 63 (`core.LevelPayoutShare`, `sim/core/target.go`), since 2027-01-02; 1/36 a level before, the same at 63 | The same (`LevelBasedDamageMultiplier`, `sim/core/health.go:198`, EV-0355), since 36b17dba4a | Matched since 2026-12-30 at 63, since 2027-01-02 at 61 and 62 (2026-12-21, Warcraft Logs: tick x2 / crit 0.3666 on 2,846 level 63 Ignites). Before, for theirs: Fire 10.2, Frostfire 12.0, Arcane about 1.4 |
| Blizzard and cast speed | Unhasted, 8 waves at 1 s, since 2026-12-30 (`sim/mage/blizzard.go:~102`, AffectedByCastSpeed false; user ruling, a second audit: Dec 19 and 24 Warcraft Logs, 13 channels by 2 mages with hasted casts all wave about 0.98 s apart, where our logs up to Dec 10 had 49 of 49 at about 0.852 s; likely Blizzard's Dec 17 hotfix of Rain of Fire's haste, which doesn't name Blizzard). From 2026-12-22 to 30 the waves shortened with cast speed | Unhasted, 8 waves at 1 s | Settled, both agree (only 2 mages since the hotfix). Presets cast no Blizzard |
| Fire Power on Flamestrike's burn | None (`sim/mage/talents.go:~600`); its DoT is no effect | The DoT is no effect either (`talents_fire.go:282`), but the burn's tick hits take the bonus: the attack table rule reads every Fire spell-damage hit (`:291-292`, `flamestrike.go:19`) | Settled, ours right (2026-12-21: -0.09 ± 0.03% an effect on 1279990). Their bug (code read, not run), not reported. No report build casts Flamestrike |
| Ancient Cornerstone Grimoire's skeleton (17067, 17490) | A guardian for 60 s on a 15 min cooldown, off the GCD, for Book of the Dead too (`sim/common/guardians/summoned_skeleton.go`, `sim/common/item_effects.go` skeletonSummoner): a 2.0 s swing of 72.5435 x 2.0 = 145 ± 14%, no owner stats, our creature table on the level 63 boss. Since 2026-12-30 (user ruling, Forever's Warcraft Logs, two audits of about 1,000 swings each at level 63: 1.74% [0.96, 2.74] and 2.16% [1.6, 2.9] crits; median cast to first swing 1.35 s [1.0, 1.6] over 14 owners, by distance) it has 5% base melee crit, which the boss cuts to 2% (the 1.8% aura crit suppression left off), and swings first 1.5 s after the summon, a fixed walk | A guardian, 60 s (`sim/common/forever/item_guardians.go:43`, `item_guardians_auto_gen.go:13,18`, swing from EV-0217) | Matched since 2026-12-30 (user ruling, Forever's Warcraft Logs, 6 fights: melee only, median swing 2.004 s, normal hits 125 to 165 before armor, mean 142; 64 glances, 10 misses, 9 dodges and 2 crits of 162 swings; about 2,500 to 2,900 a summon). Before, ours had none: Arcane about 15 for theirs. Since 2026-12-30 they differ: theirs never crits, where ours crits 2% on the boss, and both delay the first swing, theirs by distance (it walks from the caster at 7 yd/s to 4 yd, `item_guardians.go:146,171,175`), ours a fixed 1.5 s. Negligible DPS |

Both have Arcane Concentration's split across an Arcane Missiles channel (theirs 5ad9515c15), and since 2026-12-25 both roll it once an area cast however many targets it hits (ours `talents.go` applyArcaneConcentration; theirs `talents_arcane.go:127-143`). Both give Robe of the Archmage no shared cooldown with the mana gems and runes (ours since 2026-12-25). Both have the Dec 22 hotfix's direct damage (client 1.60.1.71542) for every rank of Fireball, Pyroblast, Scorch, Fire Blast, Arcane Blast, Arcane Missiles and Arcane Wrath (theirs fc562e6d15; ours since 2026-12-27, user ruling, Forever's Warcraft Logs: 36 reports fit the old values before it and the new after). Before, ours had the 70338 values, 9 to 19% lower than theirs on those spells.
Arcane's sheet at the pull shows spell crit 16.995 in ours to 19.995; crit per ability agrees (display
only). Theirs files Fireball's and Pyroblast's DoT as tag 1 of the spell, ours in tag 0: read the two
together.

## Warlock

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Talisman of Ascendance (22678) | The 5 stacks go at the 6th spell (the item's text, Classic; `sim/common/item_effects.go:4954`) | No expiry by spells: SpellAuraOptions 28200 has ProcCharges 0 (Forever 71139 and Era alike), so the stacks hold 20 s (18.5 s a use against ours' 11.5 s; `stat_bonus_cds_auto_gen.go:279-291`) | Open, theirs against the item's text; the 6-spell expiry is server side, so a log of Ascendance (28204) dropping at the 6th cast settles it. For theirs (2026-12-01, trinket removed in both): Destruction Fire 16.8, Destruction 16.5, Affliction Shadow Bolt 14.1, Affliction 12.6, Demonology 11.2. Since then (checked 2026-12-25) no preset or gear set in `ui/` uses it, and none of 50,519 Warcraft Logs combatantinfo wore it, so it can't be verified until someone has it |
| Raid damage taken | Pushes casts back (about 1.5 fewer Shadow Bolts or Incinerates) | None | Choice. 2026-12-01: Demonology 13.7, Destruction Fire 10.7, Affliction Shadow Bolt 10.6, Destruction 9.7, Affliction 2.0 |
| Bane of Agony's spell power and multipliers | Kept from the cast (`sim/warlock/curses.go`, `KeepsSnapshot`; user ruling 2026-12-22) | Read at each tick (`sim/warlock/agony.go:47-64`, `setTick`) | Ours from the user's logs, Nov 5 to Dec 13: with a buff gained or lost between two ticks Corruption's next tick changes in 90 to 97% of pairs (Blood Fury gained 140, faded 179, Prayer of Spirit removed 62, Master Demonologist lost 40), the bane's in 3 to 10% (4.8% from its ramp steps alone). Every report build with Bane of Agony: +0.2 to +0.5 for ours on the warlock goldens (2026-12-22) |
| Bane of Agony's ramp under Wrack | Steps by elapsed thirds of the duration since it landed, a recast starting it over, since 2026-12-23 (user ruling, Forever's Warcraft Logs; `sim/warlock/curses.go` `baneOfAgonyRamp`); by tick number before, so Wrack's ticks moved it twice as fast and ticks past the 12th stayed at 150% | Steps by elapsed thirds of the duration (`sim/warlock/agony.go:98-107` `baneOfAgonyRamp`) | **Settled 2026-12-23: ours changed to match.** 9,181 ticks over 547 full Banes from 12 warlocks (5 Hyjal reports): a tick at 8 s still low and at 9 s mid, the second step at 16/17 s; on the 2,698 ticks where the rules differ time fits all and tick count none; replaying the logged tick times the count rule dealt about +5.1% Agony damage. Before, Affliction 13.6 for ours (2026-12-01); the fix moved our Affliction golden -14.6 (1038.7 to 1024.2) |
| Channel clip delay | 115 ms after a channel's end or a cut, fixed (a cut since 2026-12-30, `sim/core/dot.go` TickOnce and `sim/core/apl.go` DoNextAction; user ruling, a second audit of Forever's Warcraft Logs: 286 cut Wracks a median 344 ms after their last tick, 296 after the later of it and the GCD, 2.4% within 25 ms of it; from 2026-12-28 to 30 none after a cut, from a logged cut sharing its ms with the cutting cast, which ends the channel) (`ui/warlock/presets.ts`, the 13 report requests, `tools/rotopt/mksettings`; user ruling 2026-12-27, Forever's Warcraft Logs: 34 top Affliction warlocks a median 128 ms [105, 150] after a full Wrack, 0 after a hard cast); 50 ms before | Drawn 100-250 ms per channel (EV-0255), at a cut too (`dot.go:409`) | Choice, ours from the logs. Against 50 ms: Affliction -7.5 (999.8 to 992.4, 5,000 iterations); the other builds channel nothing. The delay after a cut again: Affliction -4.5 (1046.9 to 1042.4, duty curse -4.7, duty recklessness -4.3; Shadow -1.0, Shadow/Holy -0.9; 5,000 iterations, 2026-12-30) |
| Affliction rotation | Nightfall 2/2 and, since 2026-12-30, Improved Shadow Bolt 5 with Bane 2 (05500021035201351-0050003201-052; Forever's Warcraft Logs: the top three Affliction parses take Improved Shadow Bolt 5), Shadow Bolt while Shadow Trance (17941) is up above Wrack, Wrack cut once Corruption or Bane of Agony is down (`ui/warlock/apls/level60_affliction.apl.json` and the duty rotations, since 2026-12-28; user ruling, Forever's Warcraft Logs of 34 top Affliction warlocks: 32 show Shadow Trance, every mid-Wrack Shadow Bolt instant, Wrack cut 55% / 65% of the ticks where Corruption / Agony is due against 6%) | `aff_wrack.build.json`: Improved Shadow Bolt 5 and Nightfall too, but Improved Life Tap 2 and Amplify Curse 1 where ours has Fel Concentration 1 and Bane 2 (25500020135201351-0050203001-05, 1049.1 against our 1050.2 at 170 sec), the same Shadow Bolt line, the cut only from Wrack's 2nd tick | Choice, close: on our request theirs' 2-tick gate gives 1043.4 (ours 1043.4) with a delay after a cut and 1047.4 (ours 1046.7) without (20,000 iterations). Before, ours took no Nightfall and never cut Wrack: 994.1 to 1043.4 |
| Conflagrate right after Immolate | Next GCD | With haste, theirs picks before Immolate lands, Conflagrate's check fails, Shadow Bolt goes first | Choice. Destruction Fire: Conflagrate 6.9 and Immolate 4.6 for ours (2026-12-01; 1.9 on 2026-11-22, grown, not traced; next, flip ours' hastedGCD and theirs' activeImmolate check). A rotation translation can't reach it |
| Revelation's chance | The enchant's 8% for every class that gains it (`sim/common/enchant_effects.go` RevelationClassChance) | The enchant's 8% (`sim/common/forever/enchants.go:428`) | Matched since 2026-12-30 (user ruling, Forever's Warcraft Logs after the Dec 22 reset: mage 7.49% [6.66, 8.39] of 10,888 rolls, warlock 8.49%, priest 8.99%, all classes 7.63% [6.97, 8.31]; EV-0149's 312k mage rolls at 8.94% conflict). Before, ours took the class rates of theirs' EV-0149 counts (warlock 8.84%): under 1 on the Revelation warlocks |
| Inferno's Infernal (1122) | Modelled since 2026-12-30, off unless a request asks (`WarlockOptions.infernal`, `sim/warlock/inferno.go`): out before the pull for 5 min, first swing 1.4 to 3.7 s in, melee 324 to 429 every 2.86 s at level 60 with 1.9% crits, Immolation (20153) a flat 55 Fire every 2 s, no owner scaling; the raid's Blessing of Might and Kings and Mark of the Wild on it (`core.Pet.TakesSingleTargetBuffs`). Only the `warlock__<spec>-cd-inferno` long-cooldown variants take it | Not modelled | Ours from Forever's Warcraft Logs, two independent audits (Hyjal, Ancient of Decay, top Affliction parses KNhXLmHdwpYtqyZF fight 10 and A3FznWQ1JdYTvVcL fight 9; the second found the crits and the first swing delay), and a third read of KNhXLmHdwpYtqyZF for its buffs (Kings, Might and Mark of the Wild on the Infernal between pulls, about 43 more a hit; ours gives 34). Main presets don't move; the variants gain 116 (Affliction 1050.0 to 1166.3 at 170 s, 7.6 of it the buffs) |
| Improved Sayaad on Lash of Pain | 10% a point of the base 50 only, since 2027-01-01 (`sim/warlock/succubus.go`, BaseDamageMultiplierAdditive) | The whole hit, spell power share included (`applyImprovedSayaad`, `sim/warlock/talents_demonology.go:119`) | Ours right (user ruling 2027-01-01, two checks of Forever's Warcraft Logs, 21 warlocks: at rank 3 the whole-hit rule is 8.8% too high for 12 of 12, the base one 0.1% too low). Their bug, not reported. Demonology 2.6 for theirs (20,000 iterations, 170 s) |
| Amplify Curse on Agony | x1.5 on the base only (`curses.go:76-78`) | On the whole tick, spell power share included; spent on landing in both (EV-0200) | Open; no report build casts it |
| Bane of Doom's tick and 2 min cooldowns | Second Doom ticks about 121 s, after Blood Fury and trinket | Recast about 60.2 s, ticks before them | Engine timing. Destruction 3.4 (2026-11-22), others under 1% of Doom |
| A demon's own attack power and swing | Under Forever 283 at level 60 for the Succubus, Voidwalker and Felhunter (none from the Felhunter's Strength; below 60 (3 x level + 6) x 1.2), the weapon x 1.2 for push 114504's ExpectedStat 72.5435 (Succubus 79.5 to 123.1, Voidwalker 52.7 to 90.6, Felhunter 84 to 116) and the swing x 0.83 (`sim/warlock/pet.go` `foreverDemonAttackPower`, `ForeverCreatureAutoAttackDpsHotfix`, `ForeverDemonAutoAttackMultiplier`; user ruling 2026-12-23) | 186 (the October level 20 and 30 sheets' 3 x level + 6, `sim/warlock/pets.go:82,98`), the Felhunter 2 a point of Strength (`pets.go:229`); the same weapons on 72.54 (`pets.go:49-56`, the Felhunter's 0.691 x it, 16.2% either side, 84.0 to 116.5) and the swing x 0.83 from Warlock Pet Scaling's aura 344 row (`pets.go:245`) | The weapons and the 0.83 agree since the second fix of 2026-12-23; the attack power is the gap. Ours from our 151 advanced combat logs: each demon's own attack power, past the 0.17 share, 236 to Dec 1 and 283 from Dec 2 (the Imp 185 to 222), the same x1.2 as push 114504; the Succubi from Dec 9 hit 1.002 (0.985 to 1.025) of the weapon-only x1.2 swing, 5 owners, 804 hits. The first fix of 2026-12-23 put x1.2 on the whole swing (Demonology +20.3); the second moved it to the weapon (Demonology -5.9, Destruction -5.0, Affliction Shadow Bolt -5.0) |
| The demon's start | Succubus starts in melee | Walks in, about 1.6 swings fewer | Choice. Pet about 0.5 to 0.7 for ours (2026-12-01, the crit row flipped) |
| Demonic Rune's health cost | Not a damage row | A player damage row left out of DPS | Display only. `breakdown.py` lists it as the item's tag 1 |

Both have hotfix 113766 (Wrack, Soul Siphon on three dots) and Wrack's half-point tick grid (Settled);
theirs also has DB push 114015 (2026-11-12), newer than ours. No report build casts the Imp's Firebolt,
Searing Pain (Demonic Brand, EV-0201) or Hellfire (EV-0229). The demon's crit is under Their bugs.

## Priest

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Revelation's chance and the racial | The enchant's 8% since 2026-12-30; Undead's drain rolls nothing since 2026-12-27 (`revelationNoShare`; it rolled the full chance before) | The enchant's 8%; a spell with no spell level rolls nothing (TODO in `sim/common/forever/enchants.go:397-404`) | **The chance matches since 2026-12-30** (user ruling, Forever's Warcraft Logs after the Dec 22 reset: priest 8.99%, all classes 7.63% [6.97, 8.31]); before, ours took 8.65% from theirs' EV-0149 counts. **The racial settled 2026-12-27: ours changed to match** (user ruling, Forever's Warcraft Logs: 2 of 552 drains gave it, about 50 at the full chance). Shadow 4.4, Smite 1.8 for ours (2026-12-01, both together) |
| Mind Flay's tick crit | 17.9% with the Revelation rows flipped | 15.7% | Not a rule difference (2026-12-31, Forever's Warcraft Logs): the ticks crit like Mind Blast, 12.9% against 13.6% (difference -0.7 [-3.0, +1.6], 20 priests), and both sims let them crit. The 2026-12-01 gap (Shadow about 6 for ours, before ours took Revelation's first-tick rule) was sim output, not rerun. Damage per non-crit tick equal |
| Raid damage taken | Pushes back Smite and Mind Flay; under Forever a channel loses a quarter of its full duration a hit since 2026-12-31 (`sim/core/cast.go`, applySpellPushback; 1.0, 0.8 ... s before) | None; EV-0240 has a channel lose a quarter of its duration a hit (`sim/core/dot.go:351-363`, pushBackChannel) | Choice for the damage. **The channel step matches since 2026-12-31** (user ruling, our raw logs, 73 players: of 310 channels one hit cut short, 71.6% [64, 80] lost the quarter, 1.3% the old 1.0 s; with two hits 65.9% of 82 lost half). Left: theirs ends a channel at once when no tick is left before the new end, ours runs to it. Shadow 3.8, Shadow/Holy 3.5, Smite 3.1 (2026-12-01); the step itself Shadow -0.8, Affliction -3.6 to -4.4 for ours on the report presets |
| Inner Focus after a DoT (Smite) | Goes off inside Shadow Word: Pain's GCD, so Devouring Plague after it is free | Next GCD check, Shadow Word: Pain takes it | Choice. 2.4 for ours (2026-11-15; mana keeps rank 8 Smite longer). Reordering on purpose gains nothing |
| Smite rank 8 | Client's since 2026-12-23 (user ruling, Forever's Warcraft Logs; `sim/priest/smite.go`); x1.09 before (`priest_smite8_tuning`, ruling 2026-10-15) | Client's | **Settled 2026-12-23: ours changed to match.** 15 level 60 priests read a median x1.02 [0.97, 1.05] once Spiritual Guidance, which the log's spell power leaves out, is added back. Before, Smite 8.5 for ours (2026-12-01); the fix moved our Smite request -8.6 (721.4 to 712.8) |
| Chained Essence of Eranikus's cloud | 1,488 damage a fight | 1,291 | Not traced. 1.1 for ours on Shadow (one tick more in ours, 2026-12-01) |
| Chained Essence of Eranikus's reach | 6 yd since 2027-01-01 (user ruling, Forever's Warcraft Logs; `sim/common/item_effects.go`, `chainedEssenceRadius`), so a ranged player's use hits nothing and isn't pressed | No range check (`sim/common/forever/items_trinkets.go`, 10455: every active enemy) | **Ours changed.** At range theirs has the whole cloud, 1,291 damage a use; take the trinket off both sides to compare a caster or hunter |
| Improved Power Word: Shield | Raises only the shield's base, since 2027-01-02 (`sim/priest/healing.go`) | Raises the whole shield, healing power's part too | Ours right (user ruling 2027-01-02, two checks of Forever's Warcraft Logs: 157 of 177 pairs of absorbs with and without Insight fit only the base; healing power's part 1.01 [0.95, 1.06] times its coefficient, 1.20 for theirs). Their bug, not reported. Healing bench: Discipline's raid healing 0.5% less, its tank healing and carries within the noise; 0 DPS |

The miss floor is in the Mage table.

## Druid and paladin

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Eclipse charges | Granted at Wrath's cast, from its hit roll, since 2026-12-23 (user ruling, Forever's Warcraft Logs; `sim/druid/wrath.go` ApplyEffects); before, when Wrath landed, and a Starfire begun before kept them (`sim/druid/talents.go` applyEclipse, the proc flag a magic damage hit) | Granted at Wrath's cast; every Starfire spends one (`talents_balance.go:~165`, 7c70ac16e3) | **Settled 2026-12-23: ours changed to match.** 95 of 95 landed Wraths with over 150 ms of travel put the buff up within 60 ms of the cast, 8 of 8 misses gave none, raw logs 339 at the cast only and 0 at the impact only. Ours still lets a Starfire keep the charges if it began before them, which under Forever no Wrath can do. Before, Balance 2.3, Balance Wrath 0 for theirs (2026-11-22); the fix moved our Balance golden's Average-Default +1.9 (957.7 to 959.7) |
| Raid damage taken | Pushes back Starfire and Wrath | None | Choice. Balance 5.0, Balance Wrath 3.6 (2026-11-22); Feral, Retribution 0 |
| Shadowmeld into Ravage | Night Elf Shadowmeld in combat opens Ravage | Ravage and Pounce need Prowl (no source) | Closed 2026-12-05: the sim now follows Blizzard's 2026-11-10 hotfix ("Fixed a bug granting Shadowmelded Druids access to Ravage and Pounce") and wowsims/forever, and Shadowmeld no longer opens the rogue's Ambush or Garrote either (client 71309: they need the Stealth form). Still "confirm in game" in notes.md. The earlier Feral 19.3 and Subtlety about 11 gaps from this are gone |
| Darkmoon Card: Maelstrom on Feral | Cat specials roll it on the main-hand auto attack's speed, the 1.0 paw, since 2026-12-27 (user ruling, Forever's Warcraft Logs; `sim/core/attack.go` PPMManager `druidSpecialsOnSwing`); before, at the item's 3.9 speed: 5.5 hits a fight | At the 1.0 paw: 3.0 | **Settled 2026-12-27: ours changed to match** (Settled list: equip procs on form specials). Before, Feral 6.7 for ours (2026-12-03) |
| Darkmoon Card: Heroism on Lacerate's hit | Lacerate's direct hit never rolls it under Forever, since 2026-12-28 (user ruling, Forever's Warcraft Logs: 0 of 186 hits; `sim/common/item_effects.go` DarkmoonCardHeroism, `foreverLacerateSpellIDs`); both now roll only hits that deal damage (0 of 666 Sunder Armors, 0 of 47 fully absorbed swings) | Rolls it: `RequireDamageDealt` only, with a TODO for Thunder Clap and Lacerate (`sim/common/forever/items_trinkets.go:247-276`, EV-0291) | Ours right on the logs. Not measured; no preset wears the card. Ours doesn't roll Thunder Clap either. Both keep about 2 PPM (theirs 2.2); our logs read about 4 PPM on Dec 12-13 (3 wearers, Hyjal) and about 2 on Dec 23: open |
| Wrath rank 8 | Client's since 2026-12-23 (user ruling, Forever's Warcraft Logs; `sim/druid/wrath.go`); x1.085 before (`druid_wrath8_tuning`, ruling 2026-10-15) | Client's | **Settled 2026-12-23: ours changed to match.** 4,728 level 60 hits from 50 players read x0.996 [0.989, 1.012], in and out of Moonkin Form. Before, Balance Wrath 3.1 for ours (2026-12-01); the fix moved our Wrath request -8.2 (920.1 to 911.9), Balance -2.2 |
| Insect Swarm on Balance Wrath | 3.3 more | 1.2 misses in 13.3 casts | Not traced (2026-12-01) |
| Innervate | Autocast at low mana | Only a rotation line | Choice. Balance about 0.6 for ours (2026-11-22) |
| Omen of Clarity on Windfury Totem's attack | Procs (a white swing, the 2026-11-15 totem ruling) | None, though their EV-0136 counts it | Ours right, settled 2026-12-07 by the user's logs (28 procs in 859 clean strikes against 29.7 at the white rate, 96 druids; notes.md All classes). Their bug, not reported. Part of Feral's totem bundle, 4.7 for theirs (2026-12-03) |
| Judgement's cooldown and the rotation | Judgement is off the GCD; the rotation sees it ready only at the next GCD or swing, drifting about 0.02 s a cycle and later behind Consecration | Wakes the rotation at Judgement's cooldown end (`sim/paladin/judgement.go:50-56`) | Engine, a candidate fix in ours (any off-GCD spell wakes the rotation at its cooldown end). Judgement of Command 16.2 casts to 17.2 on Retribution, 22.3 to 23.0 on Holy Shock Ret (2026-12-01); Holy Shock Ret 6.6 for theirs (2026-11-22) |
| Hammer of Wrath's 0.4 s cast | A swing due during the cast waits | The cast resets the swing | Engine. About 4 for ours on Holy Shock Ret (2026-11-22; 5.39 casts to 4.96) |
| Shadow Oil's procs | 8.7 a fight | 7.8 | Not traced. About 1 for ours (2026-12-01; 2026-11-22 had it the other way) |
| Vengeance after the seal hit of its crit | The stack is up when that swing's seal and totem hits are priced (Vengeance registers before the seals, `sim/paladin/talents.go:373-380`) | After them (EV-0224, 1,246 streams) | Open, small: stacks sit at 5 almost always, under 0.3 |
| Unsealed Wrath's Echo on extra swings | Every landed white swing stores and spends, extra attacks included, with no proc cooldown: a Hand of Justice swing right after a swing stores its own copy (`sim/paladin/unsealed_wrath.go`). Windfury Totem's swings neither store nor spend since 2026-12-31 (user ruling, Forever's Warcraft Logs); before, they spent the other seals' copies | The talent's 100 ms proc cooldown (spell 1310735) turns away an extra swing dealt within 100 ms of a swing, which then neither stores nor spends (`sim/paladin/talents_retribution.go:357-394`); totem hits neither store nor spend (`HearsCountedSwings` false, EV-0136) | Ours right on the logs for extra swings (user ruling 2026-12-31): 30/30 and 48/49 Hand of Justice pairs over 12 players stored a second copy, 23 to 393 ms after the swing's. The totem part agrees since 2026-12-31 (totem swings stored 0 of 759, 86 players, and spent 0 of 135, 38 players); the fix moved ours +0.5 to +0.9 on the twisting Retribution presets. The extra swing part is not measured, small |

## Items

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Hurricane and cast speed | Unhasted, 10 waves 1 s apart over 10 s, since 2026-12-30 (`sim/druid/hurricane.go:~73`, user ruling, two audits of Forever's Warcraft Logs of Dec 18 to 29: 26 druids, about 900 channels, waves 1000.0 ms [999.3, 1000.4] apart, 10 to a full channel; 1000.4 ms at 15% cast speed, where hasted would be about 870 ms and 11 waves; wave size doesn't scale with haste, 0.9999 [0.9997, 1.0003]). From 2026-11-18 to 2026-12-30 hasted, as theirs (our logs of Nov 7 to Dec 12: 0.85 to 0.87 s, 11 waves) | Hasted: ticks shorten with cast speed and Hurricane keeps its 10 s, gaining the ticks that fit (`hurricane.go:42`, AffectedByCastSpeed; `dot.go` CalcTickPeriod) | Ours right since the Dec 17 hotfix. No preset casts Hurricane |
| Soulrip Staff on Hurricane's cast | Rolls nothing: Hurricane has no cast landing in ours (`sim/druid/hurricane.go`); Blizzard's and Rain of Fire's cast roll it once an enemy on 1 s since 2026-12-23 (`sim/common/forever_phase1_items.go` RollsOnAreaCast, `core.AreaChannelCastHits`), and no wave rolls it | Hurricane's cast rolls it like Blizzard's (`spelldata.RegisterAreaCastLanding` in `sim/druid/hurricane.go:37`, `castTimePPM` in `sim/common/forever/items_weapons.go:~1384`) | Open: Blizzard and Rain of Fire match since 2026-12-23 (user ruling, Forever's Warcraft Logs: 54 channels on 222 enemies). No druid build wears the staff, so no DPS |
| When the rotation uses Oil of Immolation | Under Forever, in melee and with Autocast Other Cooldowns, right after a main-hand swing once Fire Shield is down, since its use restarts the swing (`registerOilOfImmolationCD`, `sim/core/consumes.go`, 2026-12-27) | An on-use consumable the rotation casts when its APL says (`consumable_potion.go:17-23`, `consumables_potions_auto_gen.go:116`); their APLs' timing not checked | Choice. No preset uses the Oil; a use mid-swing costs the main hand the part of the swing gone by (half a swing on average), and waiting for the swing costs the Oil up to about 10% of its uses |
| Bolt's Charged Eyeball's share on the wearer | 25% since 2026-12-22 (`sim/common/item_effects.go`, user ruling 2026-12-22); 30% before (36 of the user's 117) | 25% (`sim/common/forever/items_trinkets.go:466`, EV-0202: 26.3% [25.3, 27.4] of 6,831) | **Settled 2026-12-22: ours changed to match.** Open, theirs' evidence is far stronger and excludes 30%; our 2026-12-21 logs (25.7%, 20.6 to 31.6) agree with theirs. About 0.45 on Enhancement wearing it (from notes.md's 0.9 per 10 points); no caster build wears it |
| Cannonball Runner's Cannon Fire crits | 0.5% crit for double since 2026-12-22 (`sim/common/item_effects.go`, user ruling; 4.8%, 7/146, before) | None: crits deal a normal hit (`sim/common/forever/items_cannonball_runner.go:35`, EV-0288) | Re-check 2026-12-22: every crit reads amount = 2.0 x unmitigatedAmount (about 2,600 hits); crit rate 12/2,597 in dungeons (0.46%), 4/131 in raids, which their 11/2,243 matches, so ours dropped to 0.5%. Settled for the bonus, ours right: EV-0288 reads `unmitigatedAmount`, which leaves the crit bonus out. 2 crits on Hyjal bosses (2026-12-21) read `amount`/`unmitigated` 2.20 and 1.91 against 1.10 and 0.95 on normal hits on the same targets. Their bug, not reported. The rate is open (theirs counts 11 of 2,243, 0.5%; ours 4.8%). About 0.1 DPS |
| Right Tusk of Umbrinoth's rate and damage | 1 PPM, a usual Classic proc's, on landed melee and ranged hits against Demons, 368 to 416 (the Wowhead Forever tooltip; `sim/common/forever_phase1_items.go`, `rightTuskPPM`) | 1.75 PPM, Demons only, and hits that deal no damage roll it (EV-0337); damage from the spell row 1309323, 392 with variance 0.25 (343 to 441) | Open (2026-12-27, user ruling to keep ours): EV-0337 is one rogue, 1.76 [1.42, 2.18] from 87 procs. No build wears it against Demons, so no DPS |
| Necropile Drain (1299735) | Rolls the wearer's general spell hit and crit, for 1.5 times, and heals if it lands, since 2027-01-02 (`sim/common/item_sets/item_sets_pve.go`) | Always hits, never crits (`sim/common/forever/items_sets.go:1099`) | Ours right (user ruling 2027-01-02, two checks of Forever's Warcraft Logs: 11 of 90 missed at level 63, 89 of 1,301 crit where general spell crit predicts 85.6). 0.1 to 0.2 for theirs on a wearer; no report build wears the set |
| Flames of Shahram (16596) | Shahram's own roll: 17% miss at level 63, 2% at 60 to 62, 5% crit for 1.5 times, 90 to 160 damage, since 2027-01-02 (`shahramOutcome`, `sim/common/item_effects.go`) | The wearer's hit and crit (`sim/common/forever/items_blackblade_of_shahram.go`) | Ours right (user ruling 2027-01-02, two checks of Forever's Warcraft Logs, 47 wearers: 221 of 1,307 missed at 63 whatever the wearer's hit). About 0.1 on a wearer |
| Curse of Shahram (16597) | Every active enemy, each with the same roll as the Flames, 17% miss at level 63 and 2% at 60 to 62, since 2027-01-02 (`shahramOutcome`); the proc's target alone, always landing, before | Every enemy, on the wearer's hit (`sim/common/forever/items_blackblade_of_shahram.go`) | Ours right (user ruling 2027-01-02, two checks of Forever's Warcraft Logs: 46 of 222 missed at 63, 9 of 391 at 60 to 62, whatever the wearer's hit; 2.35 targets a cast). About 0 |

## Target

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Level 63 boss armor by class | 3731 for every boss | Presets also 3731, but `core.CreatureArmor(level, class)` gives a Paladin-class (mana) creature x0.81 = 3022 (`sim/core/target_ai.go:85-103`, EV-0303); only Umbrinoth uses it (Warrior, 3731) | Their rule explains the 8 bosses reading 3022 in Warcraft Logs (2026-12-21): floor(3731 x 0.81) = 3022. Whether those 8 have mana is not yet checked. An encounter option is the user's call |

## Their bugs

Theirs differs from its own evidence or data here; ours follows the evidence. Not reported (their
checkout is read-only to us).

| Difference | Ours | Theirs | DPS |
|---|---|---|---|
| Grove Subjugator's Blade's Spirit (287034) | -10 Spirit: our client cache's statShares [6, -6666] (`assets/db_inputs/forever_client_cache.json`) and the in-game tooltip (`forever_seen_in_game.json`, 2026-11-24) | No Spirit (their db.json, as Wowhead's record) | About 1 for theirs on the Balance and Destruction builds that wield it; `align.py` closes it with Spirit -10 (2026-12-03) |

Unbridled Wrath on Whirlwind left this table on 2026-11-22: theirs no longer procs it (91c37d72cf).
The demon's melee crit left it on 2026-12-09: our logs show theirs is live since 2026-11-24 (Settled).

## Settled: both sims agree

A gap on one of these is a regression.

- Minor Haste (931) and Arcanum of Rapidity (2543) give 1% casting speed besides their attack speed, through aura 65, which multiplies with every other casting speed under Forever despite its name: ours since 2026-12-28 (`Unit.MultiplyCastSpeed`; from Forever's Warcraft Logs, two Arcanums 1.01^2 and both with Minor Haste 1.01^3, notes.md, Mage; 2026-12-27 only the largest aura-65 effect counted), theirs from their spell data (`spells_auto_gen.go` 13928 and 22841, aura 342 and aura 65). Match if theirs multiplies too (not traced).
- Gnome Eureka! covers Arcane Wrath's cost and damage since hotfix push 115188: ours since client 71619 (`sim/core/racials_forever_eureka.go`, generated by `tools/sources/eureka.py`, 1799a38f6), theirs since 2d4b96fd2d (racials.go:355). The SoD Arcane Barrage the push also covers is in neither preset.
- A warlock's demon swings at the owner's melee speed and casts at its cast speed (EV-0302): ours since 2026-12-27 (user ruling, Forever's Warcraft Logs; `sim/warlock/pet.go` Initialize, core `FollowsOwnerCastSpeed`), theirs `sim/warlock/pets.go:230-232`. Ours applies a change at once, theirs at the next pet update. About 0 on the presets.
- Arcane Intellect and Divine Spirit overwrite the elixirs of their stat under Forever: the higher counts, so at 60 Elixir of Greater Intellect, the Owl's and Cunning's Intellect, and Sages' and Greater Spirit's Spirit add nothing under them (their EV-0185, an in-game sheet check, 0941a3031a; ours since 2026-11-25, `elixirStatsOverwritten` in `sim/core/consumes.go`). Before, 16.9 for ours on Marksmanship; the 50 report builds that drink them lost 3 to 25 (3,000 iterations).
- Two elixirs of one stat count the stronger only (their R-0054): Ferocity's Agility under the Mongoose, Greater Agility or Cunning adds nothing (its Strength still counts), Cunning's Intellect beside an Intellect elixir, Phalanx's Health beside a Health elixir. Ours since 98574786e (2026-12-01, user ruling); before, the ALIGN Agility +17 to +18 on every warrior, rogue, hunter and Feral, and 6 to 14 for ours on 42 report builds. Still apart, To Verify in notes.md: Fortitude over the Stamina elixirs, and the Zanza-type consumables, which ours stacks.
- The pet's swing at 60: 101.6 a 2.0 s swing before attack power, 0.7 x 72.54 x 2 in both, push 114504's
  ExpectedStat, 20% above the client (ours `sim/hunter/pet.go` `creatureAutoAttackDps60` since 2026-12-23,
  theirs `sim/hunter/pets.go:41-50`, 4f9dcac2b1). From 2026-12-21 ours took the client's 60.45 x a log-fitted
  1.20 (`foreverPetSwingLogScale`, Forever's Warcraft Logs), which was that rise. Without Cobra Reflexes the pet's white DPS matches (Beast Mastery 185.8 to 185.7, 2026-12-22).
- Arcane Shot 10.5% of ranged attack power, Serpent Sting 5% a tick, Immolation Trap 2% a tick (theirs 10% over
  its 5 ticks), Explosive Trap 10% on the hit and none on the ticks: both sims (theirs since 19a4e63cc9,
  2026-12-05, EV-0068: four hunters across the 2026-12-04 hotfix at 0.692 of their old shot; ours since
  2026-12-21). Arcane Shot's damage a cast matches within 0.2% on Marksmanship and Lone Wolf, Immolation Trap's
  DPS exactly on Survival.
- The logged attackPower is the sheet's ranged attack power plus 14 a point of the main hand's dps in both sims'
  fits: theirs subtracts it in EV-0068 (Arcane Shot), EV-0073 (the hawk takes 0.8 of the logged value) and
  EV-0134 (the pet's 10% is of the logged value less it); ours does the same since 2026-12-21. No hunter
  coefficient of either sim is fitted on the raw logged value.
- Pet focus: 10 a second, times the hunter's ranged haste auras (Quick Shots x1.3, Rapid Fire x1.4,
  Berserking x1.1; gear and quiver haste don't count). Ours since a8e5b4610 (2026-12-01, their EV-0072,
  490 pets); before, 10.0 on the Beast Mastery pet for theirs.
- Ranged haste: gear haste counts once (ours counted it twice, `RangedSwingSpeed`), Iron Counterweight
  (enchant effect 34, aura 319 alone) hastes melee only, and a thrown weapon shoots nothing for a hunter
  (Auto Shot and the shots take mask 262156). Ours since 01cf2cc92 and fd709dfe1 (2026-12-01); before,
  for ours Lone Wolf 35.5 and 18.8, Marksmanship 29.9 and 17.0, Beast Mastery 23.1 and 13.2. Gear spell
  haste counts once too (179fa0c93, no report build wears any).
- Aimed Shot and Multi-Shot add 9 to their base damage, inside the multipliers: theirs `normalizedShotBonus`
  (`sim/hunter/hunter.go:19`, their EV-0068), ours `foreverShotBonus` (`sim/hunter/aimed_shot.go`) since 2026-12-30
  (user ruling, Forever's Warcraft Logs: Multi-Shot +8.0 [3.2, 12.8] over the same player's Auto Shots, 32
  players; Aimed and Multi-Shot paired +8.8 [4.7, 13.3]). Before, ours had none: Marksmanship 1.5, Beast
  Mastery 1.6, Lone Wolf 2.0 for theirs. Open in both: Aimed Shot alone reads +18 [15, 22].
- Summon Hawk's dive takes Ferocity as 2 damage a rank on its base and no crit (client 19598, aura 107 op 3 on
  effect 1; theirs `talents_beast_mastery.go:72` with op 3 as SpellMod_BaseDamage_Flat). Ours since 2026-12-30
  (user ruling, Forever's Warcraft Logs: at Ferocity 5 the dive crits as the hunter's shots, +1.1 [-1.8, +4.0],
  11 players, 1,357 dives); before, ours gave the dive 2% crit a rank (Beast Mastery about 0.8 for ours).
- Forever's Multi-Shot PvP gloves (272495, 272536, 272715, 272772) give Multi-Shot 4% more damage (spell 28539;
  theirs `sim/hunter/item_armor.go`, ours `sim/hunter/items.go` since 2026-12-30, user ruling: two wearers read
  +26, the 9 plus 4%). Before, ours gave them nothing (their hunter-mm report's bug 8).
- Summon Hawk crits as the tamed pet (the owner's crit plus Ferocity), and takes the owner's hit and expertise
  as the tamed pet does: hit takes off only misses, expertise only dodges (their EV-0074 recount of the
  2026-12-08 to 24 reports). Ours since 2026-12-27 (user ruling, our logs: hawk miss 0.22%, dodge 4.80% of
  13,104 swings); from 0ad046879 to then ours took no expertise and hit took misses, dodges and parries off
  alike. Neither sim parries pets, which the logs show (tamed pet 0.73%, hawk 1.25%): open.
- The hunter's ranged-only hit (Biznick's Accurascope, Trueaim Gauntlets, Marksman Bands, Stoneshatter, Sash of
  the Grand Hunt, Infernal Trickster Leggings) reaches the tamed pet and the hawk as the rest of the hunter's hit
  (theirs `sim/hunter/pets.go:179` inheritedHit, used at `pets.go:149` and `summon_hawk.go:81`). Ours since
  2026-12-28 (user ruling, Forever's Warcraft Logs: pets' base miss fits 8.1% [7.95, 8.2] only with it counted;
  `sim/hunter/pet.go` makeStatInheritance, `summon_hawk.go` hawkStatInheritance, `Unit.BonusRangedHitRating`);
  before, it stayed off both. No preset with a pet wears any.
- Trueaim Gauntlets (13255) +3% and Infernal Trickster Leggings (17754) +1% hit with ranged weapons (client
  71619 spells 1301127 and 1294769, EquipSubclass 262156), and no weapon skill: theirs from the spell rows. Ours
  since 2026-12-28 (user ruling, `sim/common/item_effects.go`, `foreverWeaponSkills` in
  tools/database/forever_wowhead.go); before, no hit and their Classic bow, crossbow and gun skill.
- Pet melee haste: the pet swings at its owner's melee and attack speed (Rapid Fire, Quick Strikes,
  Wind Blessed), times its own (Frenzy, Cobra Reflexes); ranged haste (Quick Shots) doesn't reach
  it. Ours since 2026-11-12 (their d729b13992, Nov 8 log).
- Pet autocast: an ability short of focus passes to the next one on the bar. Ours since 2026-11-12
  (their 8223020463, Nov 12, logs).
- Pet Aggression: dropped (no trainer teaches it).
- Haste and the GCD: spell haste shortens a spell's GCD down to 1 s, and physical abilities keep
  1.5 s, Nature's Grace composing to 1.227 s. Warchief's Blessing's cast speed is a separate row (Shaman
  table). Both floor every hasted GCD at 1 s, a base GCD under 1 s included (user ruling 2026-11-18,
  unverified in a log). Ours since 2026-11-18 (`sim/core/cast.go` hastedGCD, a combat log with Warchief's Blessing,
  notes.md). Before, ours kept 1.5 s (`haste_gcd`): Elemental 5.6, Enhancement 0.9, Affliction 0.3,
  Balance 4.0, Balance Wrath 4.4 for theirs. On 2026-11-22 it's worth 4.0 to ours and 4.8 to theirs
  on Elemental, 8.8 and 2.3 to ours on Balance and Balance Wrath. Destruction settled 2026-12-28 (Forever's
  Warcraft Logs: casting speed shortens an instant's GCD, 1.4706 s with 2%, so Spellstone's 2% reaches it):
  ours' hasted GCD is worth 5.2 and theirs' 6.9 there, and Spellstone as a whole 14.0 in ours; theirs' 0.3
  of 2026-12-01 is gone and ours is right (the Warlock table's open row closed).
  Since 2026-12-23 ours also hastes the buffs the client makes magic spells, which it gave no school
  (`SpellFlagMagicGCD`: Water Shield, Lightning Shield, Holy Shield, Totemic Recall and Call, the
  aspects, Hunter's Mark, Innervate, Barkskin, Shadowform, Soul Link, Evocation; user ruling, Forever's
  Warcraft Logs: 1.25 to 1.30 s with Warchief's Blessing). Theirs hastes Hunter's Mark's and Barkskin's
  too (no `IgnoreHaste`, `hastedGCD` takes no school); the others weren't checked.
- Flame Shock's GCD shortens with spell haste like any spell's. Ours since 2026-11-22 (56e5f070d:
  its `IgnoreHaste` was a Season of Discovery carryover, kept for Classic); before, Elemental 1.0 for
  theirs.
- Explosive reach 10 yd.
- Elemental Sharpening Stone's 2% crit reaches both hands' attacks whichever weapon it is on, two stones
  4%, no ranged or spell crit (their EV-0310, a sheet test, `consumable_imbues.go:19-22`). Ours since
  2026-12-27 (user ruling, Forever's Warcraft Logs: main-hand-only minus off-hand-only stone +0.4 points
  [-2.9, +3.3] against -5.6 for own hand only; `addForeverWeaponCrit` in `sim/core/consumes.go`); before,
  ours gave each stone to its own hand only (their older 90a276c26a): the DPS warrior golden with an
  off-hand stone 913.6 to 928.5 for ours, no preset.
- Which instants restart the melee swing timer (their EV-0334, which keeps EV-0088's throws): Oil of
  Immolation and the healing potions do, the main hand a full swing and the off hand half of one
  (theirs `InstantResetsCombatTimers`, `restartMeleeSwings`); mana and rage potions, Healthstones and
  explosives don't. Ours since 2026-12-27 (user ruling, Forever's Warcraft Logs: healing potions about
  130 of 131, the Oil 13 of 13; `restartMeleeSwings` in `sim/core/attack.go`); before, ours kept the
  swing for both. Ours' other Forever instants with `SpellFlagResetAttackSwing` leave the off hand half
  a swing too (none on a dual wielder). No preset. Since 2026-12-28 (user ruling, Forever's Warcraft
  Logs), Forever only: Barkskin restarts it too, as in theirs (our logs 47 of 47; `sim/druid/barkskin.go`;
  the tank bench's bear 753.7 to 748.9 DPS); a completed hard cast that resets the swing leaves the off
  hand half a swing, as theirs `cast.go:131-132` (our logs' 5 dual-wield Slams all half, their Slam 114
  to 2; ours gave a full one before); and a restart before the pull delays the first swings (ours skipped
  it before the auto attacks were on). Before the pull the two still differ a little on the off hand:
  ours moves each hand's first swing to at least the cast plus a full swing (main hand) or half a swing
  (off hand), keeping the later of that and the pull's own desync; theirs moves the main hand to the
  cast plus a full swing and keeps the off hand at its opening half a swing into the pull
  (`attack.go:1150-1170`). No preset uses a restarting instant before the pull.
- Windfury Totem ICD 100 ms, extra attacks don't reset the swing.
- Windfury Totem's extra attack never takes a queued Heroic Strike, Cleave or Raptor Strike (their strike is
  its own spell 10610). Ours since 2026-12-30 (user ruling, Forever's Warcraft Logs: a lone Heroic Strike or
  Cleave follows 64 of 9,712 warrior specials, chance level); before, it took the queue, which netted about 0
  on Fury and Arms (2026-11-22). Other extra attacks take the queue in both.
- Windfury Totem's +246 attack power reaches the totem's hit alone (Forever's Warcraft Logs: since the Nov
  13-14 hotfixes the sheet attack power never rises with the strike, 2 of about 14,300 events, while the
  strike's damage fits +230 to +300 in most of 29 warrior-logs). Ours since 2026-12-23 (user ruling,
  `SetExtraAttackBonusAP`); before, a 1 s buff whose second charge, after an ability's proc, reached the
  next white swing too: 2026-12-01, Fury 3.8, Fury 2H 2.8, Arms 2.9, Dragonkin 2.7, rogues 1.6 to 2.6,
  Survival 3.0 for ours.
- Mutilate rolls Windfury Totem once, as the user's 2026-11-15 ruling had ours (Blizzard's Nov 13
  note). Theirs since bd717cfa80 (2026-11-21, EV-0155, push 114313: the cast's mask is
  ProcMaskEmpty); before, 8.4 on Mutilate for theirs.
- Seal of Command's hit, Judgement of Command and Holy Strike roll Windfury Totem (EV-0008, 53 paladins:
  the seal 0.89 of a white swing). The seal hit in ours since e59cadba3 (2026-12-01); Judgement of Command
  since 2026-11-15, Holy Strike since 2026-11-15 (their 58 of 277).
- Judgement of Command rolls the main hand's weapon and equip procs once since push 114399 (EV-0155, 0.91
  rolls, 45 wearers). Ours since e59cadba3; before, twice, 3.2 to 4.7 for ours on the paladins.
- Judgement of the Crusader's 161 Holy taken: Holy Strike adds it at the whole 0.429 (69) after the done
  multipliers, its own spell power through the weapon percent; the Seal of Righteousness proc has it inside
  its base at 0.12 / 0.1, scaled by the done multipliers (Forever's Warcraft Logs, 328 of 391 Holy Strikes
  within 1.6 of 69). Ours since 2026-12-23 (user ruling); before, Holy Strike 0.429 x 50% and the proc 0.12 x
  161 after the done multipliers, about 5 to 8 for theirs on the level 60 paladins.
- Seal of Righteousness procs roll no Dragonbreath Chili; Seal of Command's hit, Holy Strike and Judgement of
  Command do (Forever's Warcraft Logs: 0 of 319 against 10 of 337). Ours since 2026-12-23 (user ruling,
  `SpellFlagNoDragonbreathChili`); before, 2.4 to 5.0 for ours on the presets that twist into Righteousness.
  Seal of Fury's proc rolls none either (0 of 2,931 hits, 48 paladins, 45 to 90 due); ours since
  2026-12-23 (user ruling). An item's strike: none in either since 2026-12-07 (user ruling, assumed; the
  logs lean to it since 2026-12-23, 32 chilis with a strike against 28.9 due if it doesn't roll).
- Holy Strike's normalized speed is the standard 3.3 / 2.4 / 1.7 (Forever's Warcraft Logs: one-handers 2.48
  [2.44, 2.51], 18 players; two-handers by consistency). Ours since 2026-12-23 (user ruling); before, 0.3
  higher, about 3.4 to 3.7 for ours.
- Windfury Weapon's attacks roll no Windfury Totem (EV-0008: 0 of 13,207; the user's logs 0 of 1,174 from
  Nov 17). Ours since c52117249 (2026-12-02, user ruling); before, Enhancement 16.6 to 20.4 for ours.
- Shank rolls Windfury Totem once, and the totem's hit is a main-hand one (EV-0155, EV-0230). Ours since
  746cead3f (2026-12-01, `SpellFlagRollsWindfuryTotem`); before, 6.0 to 11.5 for theirs on the rogues.
- A hit whose client row has Suppress Caster Procs reaches none of the caster's procs, raw talent listeners
  included (EV-0165). Ours since 4ded70d27 and, read from the client rows, b35c343b5 (Warrior table).
- Execute rolls Windfury Totem twice under Forever: the cast on its own, whatever the damage does,
  then the landed damage (`RollWindfuryTotemOnCast`, sim/warrior/execute.go; report assumption
  `warr_exec_wf2`, Low once). Ours since 2026-11-22 (their 0e8c4a7699; EV-0155 after push 114313,
  1.68 and 2.09 on 89 warriors where two rolls give 1.81; EV-0002 31.6% of landed Executes). It
  flips with pushes: one roll on 2026-11-20 before 114313 (1.01 to 1.05 on 112 warriors). Before,
  for theirs Arms 25.2, Fury 12.7, Fury 2H 24.
- Execute's cast strike rolls Weaponmaster's sword extra attack, landed or not, and a landed Execute's
  damage rolls it again (`rollWeaponmasterOnCast`, sim/warrior/talents.go; theirs `execute.go:35-47`,
  `talents_arms.go:322-354`, EV-0272: 758 extras on 9,076 landed, 26 on 597 avoided). Ours since
  2026-12-27 (user ruling, Forever's Warcraft Logs: 2.38 times one roll [1.71, 3.45], 38 players, 978
  landed Executes); ours keeps its 200 ms cooldown, which theirs lacks (settled 2026-12-31, two checks of Forever's Warcraft Logs, ours right). Before, one roll on a landed
  Execute: for ours Arms +7.9, Dragonkin +6.0 (20,000 iterations).
- Reckless Swings' GCD is 1.5 s since the Dec 22 hotfix (theirs `spells_auto_gen.go:40301`). Ours since
  2026-12-27 (user ruling, Forever's Warcraft Logs: the gap to the next GCD ability, minimum 977 ms
  before Dec 21, 1281 from Dec 23); before, 1 s: for ours Fury -6.0, Fury 2H -4.5, Arms -3.8,
  Dragonkin -13.3 (20,000 iterations).
- Windfury Totem's attack opens no Bloodthrill. Ours since 2026-11-22, though ours still swings it
  white (their `talents_arms.go:~268-273`; EV-0056, EV-0136: 10 of 1,633 totem hits, 0.61%, no more
  than the 0.74% the ability before gives alone, against 3.5% a white swing). Before, Arms 16.3 for
  ours.
- Windfury Totem's attack spends no warrior Flurry charge; its crit applies or refreshes Flurry.
  Ours since 2026-11-22 (their 20093d47de; EV-0138 and EV-0140, build 70938 to push 114115: 68 of
  74 totem hits with Flurry up removed none, the other 6 explained; 22 of 22 crits gave Flurry).
- Two-hand white crit rage: twice the whole swing.
- Destiny's Strength lasts 12 s under Forever (SpellMisc 17152, DurationIndex 29). Ours since 8d1ed0568
  (2026-12-01); before, 10 s: 6.3 to 9.0 for theirs on the paladins, Fury 2H 8.2.
- Weapon proc rates from their counts (EV-0003, 0136, 0175, 0177, 0183, 0209, 0221, 0234): Hand of Edward
  the Odd 1.15, Alcor's Sunrazor and Ebon Hilt of Marduk 1.95, Soul Breaker 1.85, Shell Launcher Shotgun
  3.75, Seeping Willow 2.1, Witchfury 1, Electrified Dagger 1.35, Sword of Zeal 2, Shimmering Platinum
  Warhammer 2.05, Felstriker 0.5 (8d1ed0568), and The Chief's Enforcer 1 (0df86fdb9, user ruling
  2026-12-01, over the 1.14 of the user's Nov 10 log). Frightskull Shaft keeps ours (the user's log).
  Since 2026-12-27 (user ruling, our counts on Forever's Warcraft Logs): Deathbringer 2 (EV-0292),
  Destiny 1, Teebu's Blazing Longsword 1.95, Doombringer 0.95 (EV-0318), and the procs ours had none
  of: Yjn'raathma 2 (its Fire in Snowy areas only), Amalgamation Splitter 2.25 (ticks crit, 3 times
  from the front, EV-0299), Buriza-Do Kyanon 3 (spell miss less ranged hit, ranged crit for 1.5,
  chain A, B, A or A, B, C, EV-0314) and Featherstorm Longbow 1.95.
- Crusader's Wrath and The Furious Storm: 1 PPM, rolled by a landed white swing or a mana-costing cast, never
  by a Windfury Totem hit or a cast the client marks an ability (Templar's Bulwark, Attributes[0] 0x10;
  EV-0144, 0 of 1,031). Ours since c3500b402 and e90ebb4b8 (2026-12-02, user ruling); before, 0.9 PPM.
- Devilsaur Armor's 2 piece gives 2% melee and 2% spell hit (spell 460230). Ours since c3500b402.
- Shaman base attributes at 60: the class row Str 88, Agi 52, Int 87 (Sta 95, Spi 100), a level 60
  Dwarf shaman's sheet less the Dwarf offset (their 23ebe1f5a6, EV-0181, builds 70888 to 71037), so an
  Orc shaman 91, 49, 97, 84, 103. Ours since 2026-11-24; before, 1.12's 85, 55, 90. Undead 79 Str,
  128 Agi, priest Spirit 130.
- Skyborne race offsets against the Human: High Order Str -3, Agi +4, Sta -1, Int +4, Spi -3,
  Windshaper Str -4, Agi +3, Sta 0, Int -1, Spi +3 (their 577c857e05, EV-0093, level 1 naked sheets
  of 2026-11-06). Ours since 2026-11-24; before, both shared -1, +1, -1, +1, 0.
- Blood Fury's 10% reaches the SpellDamage stat (Greater Arcane Elixir, Lobster Stew, the
  Spellblasting potions) as well as spell power and healing (their `racials.go:87`). Ours since
  2026-11-24. It reaches each school's spell damage too (EV-0238): ours since be5ece4a3 (2026-12-01).
- Innervate multiplies the Spirit regen and MP5 by 5 but leaves periodic energize auras (Blessing of
  Wisdom, Mana Spring) unscaled (their 64aea076aa, EV-0114, a 1.60.1.70938 ledger). Ours since
  2026-11-24; before, Spirit regen only.
- Ice Lance: every rank 8 s on category 19, shared with Fire Blast (`mage_ice_lance_cd`). Both
  key Fingers of Frost by the buff's id, 400669.
- Ice Lance's spell power coefficient 0.11 on every rank (`mage_ice_lance_coef`). Ours since
  2026-11-22 (user ruling: log-confirmed rules from theirs override ours; their 543cc309aa, EV-0171,
  one level 60 mage's logs on 70959 and 71037: 28 hits at 0 spell power, 255 geared, 0.115 ± 0.007);
  before, ours 0.429 (SoD's server value, the 2026-10-15 ruling): Frost 111.1, Frostfire 58.5 for ours.
  The same logs show Draconic Infused Emblem's +35 spell damage not raising Ice Lance; neither sim
  models that. Their EV-0237 has ranks 1 and 2 lower (leveling only).
- Arcane Blast's charge comes before its damage; the cost reads the charges held before the cast (EV-0190,
  203 of 212 hits). Ours since fd9f5cb1a (2026-12-01); before, 8.1 for theirs on Arcane.
- Frostfire Bolt's ticks take Spell Piercing (EV-0092). Ours since f3c57e33d.
- Spell Piercing beyond the target's resistance takes 1/6% a point off a binary spell's miss (EV-0301). Ours
  since 2026-12-25 (user ruling, Warcraft Logs: 58 mages' 1,322 binary casts on level 63 bosses missed 2.9%,
  theirs 2.7%, our old rule 6.6%); before, ours left the miss at 17% - hit.
- Revelation under the 2026-11-25 hotfix (EV-0149): an area spell rolls once a wave, a channel's first tick
  spends the charge (Mind Flay, Wrack, the drains), an Arcane Missile spends it by its launch, the fire
  totems' attacks neither roll nor spend it, Lightning Overload's copies roll it, and Fire Nova rolls and
  spends it (ours since 2026-12-23, user ruling: Warcraft Logs 13 of 157 waves gave it, 8 of 8 spent it;
  ours kept it out before, from the user's pre-hotfix sighting). Ours since 9c69e1c64 and b8a4afd7e; before, Shadow 7.5 and Elemental 14.5 for ours,
  Elemental 5.1 for theirs (2026-12-01). Since 2026-12-27 (user ruling, Forever's Warcraft Logs) ours also
  puts the crit on a cast's direct hits only, not on dot ticks (14.73% tick crit with it up, 14.96% down),
  and spends it at once as theirs does (3,428 of 3,553 at the cast's ms; Fireball and Pyroblast apart, under
  Mage); before, ours' ticks crit under it and every same ms instant crit by it: Balance -6, Destruction Fire
  -9.6, Fire -3.6, Elemental -3 on our report builds.
- castSpell Shoot (wand) fires the same in both (2026-12-01: Fire 12.4 and 12.7, Shadow 24.1 and 24.0, Smite
  7.5 and 7.4); the 2026-11-22 row is gone.
- Hardcast pushback steps 1.0, 0.8, 0.6, 0.4, 0.2 s, capped at the cast done (EV-0240), and a channel loses
  a quarter of its full duration a hit (ours since 2026-12-31; Priest table). Volley too, measured from
  the cast (settled 2026-12-31: its channel aura is logged 0.1 to 0.7 s after the cast, which read as
  1.8 s in batch 17; our raw logs 87.5% [82, 93] of 120 one-hit Volleys within 0.1 s of the quarter).
- Lightning Overload's copies proc, but Judgement of Wisdom, Elemental Devastation and Water
  Shield don't hear them.
- Magma Totem: 20 pulses per 40 s totem, theirs since b33fdebc26; before, about 19 (Enhancement 2.7 to 5.8).
- Stormstrike's weapon speed: the standard normalized speed (3.3 / 2.4 / 1.7). Ours since 2026-12-23 (user
  ruling, Forever's Warcraft Logs): the game's standard speeds were 3.6 / 2.6 / 1.8 until Dec 3-4, so the 3.6
  ours fitted on Nov 5 to Dec 2 logs (Settled 2026-12-09) was that, not a Stormstrike rule. Two-handers read
  3.31 since Dec 4 (2,709 hits, 9 players; Warcraft Logs Dec 21-22 3.28 ± 0.04). Before, Enhancement 4.6
  (2026-11-22) and about 0.5% on the goldens for ours.
- Stormstrike 100% weapon damage on an 8 s cooldown, and Maelstrom Weapon at 6 to 10 PPM by rank:
  client 1.60.1.70959 carries both (theirs reads it, `talents_enhancement.go:244`; ours cites it
  since 2026-11-17, 30a645072). Mental Dexterity: no gap on the 2026-11-22 sheets (the aligned
  attack power is the Blessing rank's 21 alone); ours keeps the Nov 10 notes' 33/66/100%, theirs
  reads client 415140, whose value isn't traced. These three rows were Enhancement 119, 45 and 29
  for theirs before.
- Maelstrom Weapon: Windfury Totem's strike gives no stack, while white swings, Stormstrike and
  Windfury Weapon's strikes do. Ours since 2026-11-22 under Forever (`applyMaelstromWeapon` in
  `sim/shaman/talents.go` skips a main-hand swing that `IsWindfuryTotemAttack`), from their
  434723c516 (EV-0009: 0 of 140 landed totem strikes at ranks 1 and 2, 0 of 121 at rank 3,
  2026-11-13 and 14 after push 114060, against 0.59 a landed white swing; a Warcraft Logs census
  after the Nov 14 hotfix agrees). Our notes.md 2026-11-09 audit (428 of 430 Windfury extra swings
  gave a stack) predates the strike rework. Before, Enhancement 9.0 for ours.
- The Balance rework of hotfix push 114344: Starlight Wrath (Wrath and Starfire cast time), Moon and Stars
  (Starfire's pushback), Improved Starfire 2 ranks (a stun), Eclipse's Wrath crit 7/13/20%, Dreamstate, and
  Moonkin Form's 10% Arcane and Nature damage. Ours since 8d1932fb5 (2026-12-01, user ruling; the 114344
  rows from wago.tools, client 71139), theirs since b57a61d659; before, the Eclipse crit alone was Balance
  20.1 and Balance Wrath 65.9 for theirs. Both Balance presets take `5532220115001301--555203` since
  780bf73c3.
- Faerie Fire in Cat Form: 1.0 s GCD, 6 s cooldown.
- Ferocious Bite on a miss, dodge or parry: 80% of its 35 Energy back, extra Energy and combo
  points kept. Ours since 2026-11-15 (their 0384d8f98c, 70862 log).
- Sharpened Claws: 3% a point to melee and spell crit in the feral forms (aura 290). Ours since
  2026-11-15 (about 0 DPS).
- In Cat, Bear and Dire Bear Form only the paw's white swing rolls weapon procs and combat enchants: no
  form special and no Windfury Totem hit does (their R-0064, EV-0311: Crusader 0 of 18,132 lone specials
  where 392 were due; a game bug, forever-bugs #562). Ours since 2026-12-27 (user ruling, reversing
  that of 2026-11-27; `sim/druid/druid.go` RegisterSpell, `castExtraAttack` in `sim/core/attack.go`);
  before, Feral about 8.9 (duty 7.7) for ours, plus 4.4 (4.0) on the totem's hits.
- An equip proc's PPM on a Cat or Bear Form special goes by the main-hand auto attack's speed, the paw's
  1.0 or 2.5 s, as on the white swing (theirs `procs.go:372`, EV-0291, EV-0340). Ours since 2026-12-27
  (user ruling; Heart of Wyrmthalak, 3 Feral wearers: lone specials 2.11 PPM on the paw against 0.86 on
  the weapon's speed, the proc's 1.95), following form swaps (`sim/core/attack.go` PPMManager); before,
  the equipped weapon's speed. Feral cat -5.4, the Faerie Fire duty -5.8 with Heart of Wyrmthalak.
- Shifting Power's casts: 21.6 and 21.7 a fight (2026-12-01).
- Seal Fate: 500 ms ICD in both.
- Shank is an off-hand special: poisons, Dual Wield Specialization and procs reach it. Ours since
  6de6861c5 (`sim/rogue/shank.go:58`), theirs since bbf77b70d3 (ProcMaskMeleeOHSpecial); worth 13.2
  on Combat Daggers, Combat Swords 7.7 and Seal Fate 4.5 for ours before.
- Venom goes up before its Shank's damage (EV-0222). Ours since 8ef812566.
- Deadly Poison takes 0.9% of attack power a tick and stack (EV-0086, 955 ticks). Ours since 325ca0a56
  (2026-12-01); before, a quarter of it: 16.5 to 26.7 for theirs on the rogues.
- Death Mark stores physical damage only, Garrote and Rupture twice, no poison or item proc (EV-0192,
  67 marks). Ours since dd3d7f0d3; before, Subtlety 7.9 for ours.
- Death Mark rolls no weapon proc, combat enchant or poison (Suppress Weapon Procs, Attributes[4]
  0x800000, on all four ranks). Ours since 2026-12-27 (user ruling, Forever's Warcraft Logs: Instant
  Poison 0 of 508 marks, Deadly Poison 0 of 507, Crusader 0 of 183); before, Subtlety 3.0 for ours.
- Hand of Justice, Heart of Wyrmthalak and Dragonbreath Chili roll only on a hit that deals damage, so
  not on Sunder Armor, a bleed's landing or Death Mark (their RequireDamageDealt, EV-0195, EV-0133);
  weapon procs, enchants and poisons still roll there. Ours since 2026-12-27 (user ruling, Forever's
  Warcraft Logs: Hand of Justice 0 of 971 lone Sunders against 13.8 due; the chili a lean); before,
  Arms 1.2 and Subtlety 1.7 for ours.
- An avoided Execute keeps its extra Rage and refunds none of its base cost. Ours since 2026-11-22
  (aa394d3be; their 7025f28b98: 36 avoided Executes in 1.60.1.70862 logs, 46.9 Rage to 37.9 after a
  parry and a Bloodrage tick at a base cost of 10). From 2026-11-17 ours refunded 80% (Arms 0.7).
- Deep Wounds sizes its bleed from the critting hand's average weapon damage (the off hand without
  its penalty), no attacker damage bonus (Death Wish, Enrage) scales the ticks, and a Thunder Clap
  crit starts none. Ours since 2026-11-22 (990cade4e; their 3af55b0ab8, EV-0139, a level 60 Fury
  log). Before, ours followed their older 3281b13bbe and 36cfc58328: for ours Fury 2H 7.7 to 8.5,
  Arms 4.6, Fury 3.5 (2.9 the bonuses, 0.6 the off hand).
- Reckless Swings: of the abilities only Heroic Strike and Cleave spend a charge, once a cast however
  many targets Cleave hits (push 114097, 249144). Ours since 2026-11-17 (their EV-0138; the push's CooldownSetLinkedSpell rows 23196 and 23197 only put Reckless Swings in the warrior's
  Cooldown Manager, UI with nothing to sim).
  Since 2026-12-09 (9380ad279) ours spends one only when the cast lands on at least one target: our
  logs from 2026-11-19 show 0 of 19 clean full misses spending one. Their code spends once a cast and
  their EV-0138 has no missed Heroic Strike or Cleave, so a gap on a full miss isn't a regression.
- Flurry: a warrior's white swings each spend a charge, with no 500 ms window. The shaman's Flurry
  keeps it (16257). Ours since 2026-12-09 (9380ad279; our logs: 345 of 353 warrior swing pairs inside
  500 ms spent two). Before, ours batched the warrior too: Fury 11.7, Fury 2H 1.0 (2026-12-01).
- Unbridled Wrath rolls on white swings, the totem's strike, Heroic Strike and each target Cleave
  lands on, nothing else. Ours since 2026-12-09 (9380ad279; our logs: Bloodthirst 0 of 1,698, Execute
  0 of 939, their EV-0148). Before, ours procced it on every landed ability: Fury 8.7, Fury 2H 7.1, Arms
  4.1, Dragonkin 4.4 for ours (2026-12-01).
- Rage from hits taken counts every damage taken multiplier on us (Shield Wall, Death Wish,
  Recklessness, stance), not armor or block. Ours since 2026-12-09 (9380ad279, the All mode; our logs:
  Shield Wall 0.411 of the same mob's rate on 58 hits, blocks 1.000 on 289). Neither sim gives a mana
  user's hits the 0.57 our logs show: ours does since 9380ad279 (`Target.uses_mana`), theirs doesn't,
  but no report boss uses mana.
- The demon's melee crit is the warlock's spell crit (its swing's own 5% is in the Hunter table, Pets' crit). Ours since 2026-12-09 (9380ad279; our logs:
  about 1% before the 2026-11-24 hotfix, Succubus 10.3% of 2,888 after). Their `sim/warlock/pets.go`
  TODO calling it not live is stale. Before, ours used 0.7% plus gear: Demonology 6.8, Destruction
  5.6, Affliction Shadow Bolt about 5.4 for theirs (2026-12-01).
- The hunter pet's white swing takes the hunter's crit again since the 2026-11-24 hotfix, as its abilities
  do (EV-0134; ours since 2026-11-25). The swing's own 5% is in the Hunter table.
- What is made of a hit's damage loses a share for the target's level (their `LevelBasedDamageMultiplier`,
  EV-0355): Ignite, Lacerating Strikes, Seal of Fury's shield, Sweeping Strikes' and Blade Flurry's copies,
  Touch of the Grave and the other leeches. Ours since 2027-01-02 (`core.LevelPayoutShare`; user ruling,
  Forever's Warcraft Logs: Siphon Life heals 0.9126 of its tick at 63). Before, only Ignite, Touch of the
  Grave and Lacerating Strikes lost it. Blade Flurry's copy also trades the first target's armor for the
  second's in both now. 0 DPS on the report's one target.
- Smokey's Lighter rolls spell hit, and a chance-on-hit proc with the ranged defense type rolls ranged hit and
  crit. Ours since 2027-01-02 (user ruling, Forever's Warcraft Logs: the Lighter missed 26 of 300 at 63).
- Predator's Edge counts twice, compounded, on Raptor Strike (x2.69 at 5/5), once on Mongoose Bite
  and Strider Kick (x2.30). Ours since 2026-11-17 (their 258ef0d164, EV-0134: 2.690 over 497 crits).
- A dodge never shortens an open Expose Prey window, and a bite closes both windows (theirs: two auras,
  EV-0206). Ours since 2026-12-31 (user ruling, Forever's Warcraft Logs, 17 hunters: 5 of 6 windows
  with a later dodge and no bite ran the full 10.0 s; one aura, a dodge skips it with 5 s or more left).
  Before, ours reset the window to 5 s on a dodge: 0 DPS on the presets.
- A queued Raptor Strike keeps the dual-wield off-hand miss penalty. Ours since 2026-11-17 (their
  engine has no queued-swing exception for it; EV-0134's off-hand misses).
- Immolation and Explosive Trap roll with the hunter's spell hit, Survival Tactics on top. Ours since
  2026-11-17 (their `sim/hunter/traps.go`).
- Death Mark always hits (Attributes_3 0x40000); its cap is (156 + 245 a combo point + 0.04 AP a
  combo point) x (1 + sheet melee crit/100) x 1.5 (2026-12-07) x Coup de Grace, and the payout never crits. Ours since
  2026-11-17 (their e370277695, f64fef4df4). When it reads attack power and crit is a row (Rogue
  table).
- Rake's direct hit: 6.5% AP at every rank, read at the hit. Ours since 2026-11-12, outside the Nov 2 scale (their 0384d8f98c, 70862 log).
- Dragonfire and Caustic Smog Potions: neither hit nor ticks crit.
- Venom's +20% proc chance on Instant, Deadly and Wound Poison (ours since 2026-11-12).
- Arcane Concentration split across an Arcane Missiles channel; Wrack and Soul Siphon (hotfix
  113766).
- Searing Totem's damage per hit within 3%, and its timing: the first bolt 2.2 s after the drop, then every 2.425 s
  (ours since 2026-12-31, user ruling, our raw logs: 2.429 s [2.428, 2.432] over 23,996 gaps of 287
  shamans; every 2.5 s from the drop before; theirs `searingTotemPeriod`, EV-0011).
- Judgement of Command is a melee special on the main hand's table, never dodged, parried or
  blocked; Righteousness and Fury are ranged since the Nov 11 hotfix. Ours since 2026-11-15 (their
  `seal_of_command.go:36`, client SpellCategories; their post-hotfix log, 1.062 n=109 under Two-Handed
  Weapon Specialization).
- Two-Handed Weapon Specialization raises all Holy damage with a two-hander, through the Holy school
  (Blizzard's Nov 19 hotfix, "now correctly increases all Holy damage", t/2403040 post 13). Ours
  since 2026-11-22 (`sim/paladin/talents.go` `applyWeaponSpecialization`), theirs since 3c82b227b2
  (2026-11-20). Hits are equal per hit, and theirs' 1.7 to 3.9% bigger Holy hits (Consecration,
  10333, 20286) are gone.
- DoT and channel ticks and haste: every DoT and channel but Volley and Hurricane ticks at its base
  length in both, Blizzard too since 2026-12-30. Volley and Hurricane differ since 2026-12-30 (their
  rows in the Hunter and Druid tables): ours leaves them unhasted, theirs hastes them.
- Decimation's 3% a point on Shadow Bolt and Searing Pain at any target health; the Soul Fire buff stays
  under 35% (EV-0232, 31 logs). Ours since f53ec9230 (2026-12-01); before, Demonology 22.4 for theirs.
- Soul Siphon recounts the target's afflictions at each tick of Wrack, Drain Life and Drain Soul (EV-0205).
  Ours since b050cd0e4 (2026-12-01); before, Affliction 9.7 for ours.
- Wrack's tick timing: while Wrack is channelled, Corruption, Siphon Life and Bane of Agony tick the
  half points of their own grid (set by when they landed) as well as their normal ticks, from the
  channel's start to its end, both included; the channel moves no tick, and the dot ends on a full
  tick at its expiry with nothing dropped or cut short. Ours since 2026-11-22 (`sim/core/dot.go`
  SetTickPeriod, `sim/warlock/talents.go` applyWrack; their 6de4dee7b9, dc66ebf6f3, 999c93cb77 from
  EV-0085's logs). Before, ours scaled the time to the next tick and dropped the last tick: Affliction
  +1.8 to +24 (mean +10.4) on its golden file. Still unmeasured in both: a channel ending on a half
  point, and a dot applied mid-channel.

Sheets before alignment (`layers.py`): theirs' +21 AP at the gear layer is alignment's own
`bonusStats` (layers.py keeps them from the gear layer on, and warns when they're there); the 136 AP
for ours after buffs is Battle Shout on their pull (align.py adds it) and the Greater Blessing of Might
rank row; the paladin's 6 crit at talents is Conviction, gated on a weapon in theirs (no DPS). Theirs'
Spirit +10 at the gear layer on Balance and Destruction is Grove Subjugator's Blade (Their bugs). The
Agility +17 to +18 of the 2026-12-01 runs was the elixir rule (Settled).
- Sinister Strike is 1.3 (Aggression 3) x (weapon at 2.4 + 68) at 60 (theirs spell 11294 and
  `sinister_strike.go`, 2026-12-22). The "logs read 13% high" reading was the attack power estimate: against the
  same player's main-hand normal white hits the logs read 0.98 to 1.02 of the formula (5 players, 190 hits, 65
  crits).
- Mutilate x1.5 on a poisoned target, flat bonus inside it and not halved off hand; Coup de Grace and Aggression
  multiply; Hemorrhage 145% / 210% with a dagger.
- Feral: Shred, Ferocious Bite (3.1 a point of extra Energy), Rip (rank 6: theirs' 19 + 31.9 is our
  (15 + 25.5) x 1.25; 0.0114, fifth point as fourth), Rake (76 / 42, 0.065), the paw (table DPS, +-20%, enchant and
  stone whole).
- Feral's Nov 2 bleed scale (ours x1.25, the ruling held until a level 60 log): the level 60 logs are in
  (2026-12-21). Shred (weapon + 80) x 2.0, Ferocious Bite 3.69% a point (ours 3.75, theirs 3.7), Rip and Rake
  match both.
- Shaman, checked 2026-12-22: Lightning Mastery (15 s, ProcCharges 1 in the data but nothing spends it,
  Lightning Bolt -0.5 s, Chain Lightning no cooldown, 2 min; EV-0137), Lightning Overload half damage, Elemental
  Devastation 9% at 3/3, Windfury Weapon 1.5 s cooldown, Magma Totem 20 pulses (EV-0181), The Spiritcaller's
  Storm bonuses, Natural flasks (30 Stamina, 2% in the three zones, both from the dummy; no log evidence on either
  side).
- Touch of the Grave's roll (matched since 2026-12-21, theirs' rule was right for abilities): ours rolls on each
  landed direct hit, once a target, and on a DoT cast that lands, not on ticks (`sim/core/racials_forever.go:616`,
  6ecfe4d08), as theirs (`sim/core/racials.go:448-500`). Drain DPS equal on the Undead builds (Affliction 11.7 and
  11.7, Destruction Fire 16.0 and 16.2, Shadow 12.4 and 12.4, Smite 11.6 and 11.6). Both use the client's 30% for
  casters; our raw logs read casters 30.7% and melee 19.6% right after the cooldown is ready (2026-12-25), the client's rates. Apart: theirs also rolls on the Arcane Missiles channel cast (`sim/mage/arcane_missiles.go:45`), ours only on the waves; the channel cast drains 1 of 1,625 times, so ours is right.
  Since 2027-01-01 ours too rolls nothing on Seal of Fury's and Seal of Righteousness's hits, and heals 1.25 times
  the drain, less the target level's share (theirs `racials.go:403`, `health.go:176-204`, EV-0355); before, the two
  seals rolled and the heal was 1.0 times.
- On-hit magic equips can miss (Storm, Force Imbued and Fiery Plate Gauntlets and Blazefury Medallion by spell hit,
  Hurricane by ranged hit with crits for 2 times): ours since 2027-01-01 (user ruling, Forever's Warcraft Logs: 349 of
  4,297 missed at level 63, 0 of 2,935 at 61 and 62; `registerForeverOnHitDamage`, `sim/common/forever_item_procs.go`),
  theirs from their spell data (`NewSpellDataDamageProc`). Before, ours always landed them. No DPS Report build wears
  one; three phase 0 tank sets wear Storm Gauntlets.
- The druid's percent damage rows multiply under Forever: Moonfire's ticks with Moon and Stars 2 and Genesis 5
  are 1.1 x 1.1 = 1.21, and Rake's bleed with Savage Fury 2 and Genesis 5 too (theirs `core/spell_mod.go:1217-1223`,
  fef2bcaebd and 810101380a). Ours since 2026-12-27 (user ruling, `sim/druid/talents.go` addPercentMod); before,
  they added (1.20): Balance 0.9 and Feral 1.0 for theirs.
- An avoided Ghostly Strike gives neither its dodge buff nor its Ambush and Garrote opener; one that lands gives
  both. Ours since 2026-12-27 (user ruling, `sim/rogue/ghostly_strike.go`); before, every strike gave both
  (Subtlety 0.5 for ours).
- Lightning Bolt overloads only when it lands, rolled and launched at its impact (theirs
  `sim/shaman/lightning_bolt.go:21-35`, EV-0137: the overload hits a median 0.64 s after its bolt). Ours since
  2026-12-27 (user ruling, `sim/shaman/lightning_bolt.go`); before, every cast rolled at the cast (our Elemental
  goldens: level 60 966.7 to 966.2, Phase 1 678.6 to 672.9).
- Weakness Analyzer's charge stays through a Searing Totem crit (theirs: the totem's attack has no proc mask the
  charge hears). Ours since 2026-12-27 (user ruling, `sim/common/item_effects.go`, SpellFlagCastFromTotem); before,
  the totem's crit spent it (Elemental about 0.3 for ours). Both give the totem's bolt the 5% crit.
- Eventide Blade (278221): 26 spell damage against Undead beside its 98 (the foreverchanges.pro tooltip of 71542).
  Ours since 2026-12-27 (user ruling, `sim/common/forever_phase1_items.go`). Theirs takes it from its item rows.
- Wildstalker Armor's 4-piece: the 36 against Beasts is melee and ranged attack power since client 71542 (spell
  1380440; theirs 0f81cfdca6). Ours since 2026-12-27 (`sim/hunter/item_sets_pve.go`, from the client 71619 work,
  870d6bafb; this comparison's ruling found the same); before, melee alone. The other five Tier 1 sets with a
  creature type 4-piece gained the same ranged half in 71542 (their 0f81cfdca6); ours already loop over every
  attack table.
- Idol of the Wild Court (278460): every Wrath crit adds 1 s to Insect Swarm on its target (3 s on a Beast), up to
  the Swarm's full duration left, and a Swarm that then ends between two ticks deals a whole tick at its end
  (theirs `sim/druid/item_idols.go:110-151`, EV-0306). Ours since 2026-12-27 (user ruling, `sim/druid/items.go`);
  before, no effect. Not worn by the presets. Theirs also stretches the Swarm's hit debuff with the dot, as ours
  does (the debuff follows the dot).
- Idol of Primal Attraction (278969): every Shred that deals damage adds 1 s to Rake on its target (3 s on a
  Demon), up to Rake's full 9 s left, and a Rake that then ends between two ticks deals a whole tick at its end
  (theirs `sim/druid/item_idols.go:153-173`, EV-0331). Ours since 2026-12-28 (user ruling, `sim/druid/items.go`);
  before, no effect.
- Totem of Elders (278963): every Fire Nova hit that deals damage adds 1 s to Flame Shock on its target (3 s on
  a Beast), to at most 12 s left (the spell's own duration, Call of Flame's ticks left out), which shortens a
  21 s shock hit early, and a shock that then ends between two ticks deals a whole tick at its end (theirs
  `sim/shaman/item_totems.go:152-183`, `Dot.ExtendExpiry`, EV-0306). Ours since 2026-12-28 (user ruling, Forever's
  Warcraft Logs: 25 of 84 applications ended exactly at the last hit + 12, 63 of 64 short ends ticked whole;
  `sim/shaman/items.go`, `core.DotExtender`, which the two idols now share); before, any landed hit pushed the
  end with no cap and no end tick. Not worn by the presets.
