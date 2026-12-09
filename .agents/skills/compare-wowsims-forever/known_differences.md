# Known differences

A rerun should find these, so it can tell what is new. Keep the list current. Rows and gaps as of
ours 265b74b4a, theirs f0f0bb09d0 (2026-12-03, the report's 68 requests, 20,000 iterations, aligned:
attack power +21 and MP5 +4, the Greater Blessing rank row; Spirit -10 on the Balance and Destruction
builds, theirs' Grove Subjugator's Blade). Ranged hunters ran `--turret`. A size dated 2026-12-01 is a
one-rule flip from that day's sweep (ours b23e0fa55, six days behind origin; theirs 4222b2f9ff), on
rules no fix since has touched. A size with an older date, or none, wasn't remeasured since.

Gaps 2026-12-03 (theirs - ours) and the rows that make them. 56 of 68 builds are within 2%. The
fixes after the 2026-12-01 sweep (in the Settled list) moved every class closer but Feral and Arcane.

- **Warrior:** Fury +5.3 (duty +4.0, +5.0), Fury 2H -6.7 (-8.7, -9.0), Arms -13.5 (-16.1, -12.9),
  Dragonkin -10.0, not traced on 12-03. Arms was -82.5 on 12-01: the Suppress Caster Procs row
  (Warrior table) and the elixir rule moved it. On 12-01, every row flipped: Fury -3.6 (Ironfoe's extra
  attacks), Fury 2H +4.3 (Destiny, fixed since), Arms -8.1 (about 6 of it Bloodrage off the GCD),
  Dragonkin -2.3. The 2026-11-22 Fury Heroic Strike gap was raid damage, Unbridled Wrath on abilities
  and Flurry batching.
- **Hunter:** Survival -47.2 (wolf -47.7, Tallstrider -48.0), -10.8 against a Giant: Improved Tracking
  36.4, Lacerate 25.7, Quick Strikes about 12, Raptor Strike rank 8 5.2, the +246 second charge about 3
  and Blood Fury's weapon damage 1.7 for ours, the totem's strike 25.7 for theirs; about 11 for theirs is
  left (the unexplained row). Marksmanship -35.5 (wolf -36.2, Tallstrider -36.1) and Lone Wolf -45.0 are
  Improved Tracking (44.5 to 44.9, 53.2): against a Giant +8.4 to +9.4 and +8.2, the shot mix. Beast
  Mastery -1.9 (wolf -2.3, Tallstrider -2.1) adds up.
- **Rogue:** Combat Daggers +11.0, Combat Swords +11.1, Mutilate +12.8, Seal Fate Daggers -2.3, Seal Fate
  Swords +20.3 (all of it the totem's strike, 88.2 to 67.9), Subtlety -4.4; the rest not traced on 12-03.
  On 12-01, every row flipped: Combat Daggers -9.5 (Poised), Combat Swords -2.8, Mutilate +1.7, Seal Fate
  +0.3 and +1.8, Subtlety -22.6 (Shadowmeld's Ambush about 11, Death Mark's payouts 14.6 bigger in ours,
  Hemorrhage 4.7 for theirs).
- **Paladin:** Retribution +11.0 (duty +14.4, +12.2), Holy Shock Ret +14.8 (+14.1, +13.7), Sub Holy +10.5
  (+11.7, +12.0), Undead +6.5, not traced on 12-03. The 12-01 trace with our three paladin fixes applied
  (Seal of Command's totem roll, Judgement of Command's one weapon roll, Destiny) left Retribution +10.0
  and Holy Shock Ret +9.9: the totem's strike (about 10, 7.6), Judgement of the Crusader (5.3 to 6.8), the
  Judgement wake-up and the queue window for theirs, against the chili (2.5 to 3.6) for ours.
- **Shaman:** 2026-12-07 (ours 4c3d24eaf, theirs 97ea16a790, 20,000 iterations, the usual alignment):
  Enhancement +12.1 (imp-gw +12.3, mana-tide +6.3, water-shield +7.7), all ±1.2; was -6.4 to -7.6 on
  12-03. Level60, flips at 20,000: Brain Hacker's hit giving a Maelstrom stack in theirs 7.4, the queue
  window 6.0, the miss floor and Maelstrom's damage beside Concussion 8.6 together (about 4 and 3 at
  3,000) for theirs; Flurry from proc hits' crits 1.9 for ours; -8.0 left, the 12-01 rows (the totem's
  strike for theirs, Blood Fury's weapon damage, Stormstrike's speed, Crusader for ours). Imp-gw wields
  The Blackrock Slicer: its Wound giving a stack in theirs 17.5, Flurry 2.7 for ours, -16.2 left, the
  same rows plus 499 mana a fight from Judgement of Wisdom (about 4.5 of Fire Nova; not the avoided
  swings rule, which matches, likely Wound's hit rolling it in ours, not traced) and the chili
  from Wound. Elemental not rerun; on 12-03 -0.2 (Mana Tide +1.0), its rank 9 Lightning Bolts (3.7 casts
  to 2.4, mana) not traced.
- **Druid:** Feral -34.8 (duty -34.9): Shadowmeld into Ravage 19.3, Darkmoon Card: Maelstrom 6.7, and
  Ferocious Bite and Shred 14.6 (Energy after the Ravage, not split further) for ours, the totem bundle 4.7
  for theirs; adds up. Balance -3.5 (duty -1.7), Balance Wrath -8.5 (-6.5) with push 114344 in both; on
  12-01 the Wrath rank 8 ruling 3.1, Insect Swarm 3.3, Moonfire 1.2 and Starfire 1.1 were for ours.
- **Mage:** Arcane -19.9: Evocation (Arcane Wrath 13.4 casts to 11.8) and raid damage 6.5; the Arcane
  Blast fix removed a gap that offset it. Frost +23.9 is raid damage (-7.8 without it, the Frostbolt
  ruling). Fire +2.6, Frostfire +9.9 (raid damage 13.6 on 12-01).
- **Warlock:** Affliction -10.8 (duty -10.5, -10.8), Affliction Shadow Bolt +10.3, Demonology +15.5 (+14.2,
  +14.5), Destruction +10.7 (+10.9, +10.8), Destruction Fire +5.1 (+3.3, +2.9), not traced on 12-03. The
  12-01 rows still open: the Talisman 11 to 17 and the demon's crit 5 to 7 for theirs, Agony's ramp 13.6,
  raid damage and Conflagrate after Immolate for ours.
- **Priest:** Shadow +3.4, Shadow/Holy +1.7, Smite +2.1. Revelation's channel rule is fixed; on 12-01
  Revelation's chance (Shadow 4.4) and Mind Flay's tick crit (about 6) were for ours.

Status: **Ruling** (the user's; don't reverse without new evidence), **Assumption** (a report
assumption key), **Evidence** (ours on evidence), **Choice** (engine or fight, not a game fact),
**Open** (needs a log or data). DPS is what the row moves.

## Melee, every class

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Which hits roll Windfury Totem | Every landed main-hand melee hit, white or special, extra attacks too (since 22d2cf952), and Shank (`SpellFlagRollsWindfuryTotem`, 746cead3f; the totem's hit is a main-hand one, EV-0230); never off-hand strikes, Windfury Weapon's attacks (since c52117249) or spells flagged `SpellFlagNoWindfuryTotem` (`windfuryTotemRollsOnForever`, `sim/core/buffs.go`). The Seal of Command hit rolls it since e59cadba3 | The same set (EV-0008 after the Nov 13 hotfix: Seal of Command 0.89, Judgement of Command 1.01, Retaliation 0.95 of a white swing; Windfury Weapon 0 of 13,207; Shank once, EV-0155), landed hits with no damage too | Matched since 2026-12-02 but for the no-damage hits (`wf_totem_nodamage`). Windfury Weapon: the user's logs have its hits roll the totem through Nov 16 (47 of 162 on Nov 13) and 0 of 1,174 from Nov 17 (user ruling 2026-12-02). Before (2026-12-01): Enhancement 16.6 to 20.4 for ours; Seal of Command 10.2 to 22.8 and Shank 6.0 to 11.5 for theirs |
| Windfury Totem's attack, after the Nov 13-14 hotfixes | A white extra swing: glances, procs Unbridled Wrath, Reckless Swings and Omen of Clarity; since 2026-11-22 it spends no Flurry and opens no Bloodthrill (Settled) | A main-hand special: never glances, spends no Flurry, procs none of those but Unbridled Wrath (their 91aeeeebb3, push 114060; Unbridled Wrath hears it as a swing, EV-0136, `talents_fury.go:75-89`) | Glancing and the hit table matched since 2026-12-07: the user's logs (Nov 14 to Dec 1) have the strike never glance, so ours takes the special table (notes.md All classes). The procs stay white in ours, and the logs agree: Reckless Swings and Omen of Clarity follow it like a white swing's (settled 2026-12-07, ours right). Before (the whole bundle) for theirs: 2026-12-03 Survival 25.7, Seal Fate Swords 20.3, Feral 4.7 (the whole bundle: no glance, Flurry, Omen, +246); 2026-12-01 Fury 48.3, Fury 2H 28.8, Arms 20.0, Combat Swords 24.5, Subtlety 23.0, Seal Fate Daggers 17.6, Mutilate 17.5, Combat Daggers 16.3, Retribution about 10, Holy Shock Ret 7.6, Enhancement 6.4 |
| Windfury Totem's +246 attack power | A buff with 2 charges, so the next swing or ability after the extra attack takes it too (`sim/core/buffs.go:2112-2117`) | On the extra strike only (`sim/core/buffs/drivers.go:253-320`) | Ruling (2026-11-15, kept 2026-12-01), Open for a log. For ours (2026-12-01): Fury 3.8, Fury 2H 2.8, Arms 2.9, Dragonkin 2.7, rogues 1.6 to 2.6, Survival 3.0. With Blood Fury's weapon damage it is the "physical hits bigger in ours" of the 2026-11-22 gaps: flipped, Subtlety's white hits went from 0.66% bigger to 0.02%, Fury's and Arms' from 1.2% to 0.2% |
| Raid damage taken | 2 hits a minute of 1,500 (standards 24) | None | Choice. `--no-raid-damage`. Rage (2026-12-01): Fury 19.3, Fury 2H 23.0, Arms 16.5, Dragonkin 18.3. Casters and hunters in their tables |
| Off-GCD items (Thistle Tea, Cold Blood, Bloodrage) | Fire when the rotation says | Only at the next GCD check; Thistle Tea at energy <= 0 never fires | Choice. For ours (2026-12-01): Thistle Tea Feral 18.7, Seal Fate Daggers 15.9, Combat Swords 12.8, about 1 elsewhere; Bloodrage on Arms about 6 (2.7 casts to 2.1). Cold Blood's 1.0 a fight to 0.35 was the converter (fixed 2026-11-15, now 1.0 both) |
| Judgement of Wisdom on avoided white swings | Landed swings only under Forever since bd7029410 (2026-11-22, `sim/core/debuffs.go` newJudgementOfWisdomAura) | Landed swings only (their 9f254e8d87, a level 41 log) | Matched, settled 2026-12-07 by the user's logs (0 of 501 avoided swings paid, 1,277 of 2,604 landed; notes.md Paladin). The 499 mana a fight ours had over theirs on Enhancement imp-gw was The Blackrock Slicer's Wound hit rolling it in ours (1.6 DPS, not 4.5); matched since 2026-12-07 too: an item's strike pays nothing (`SpellFlagItemProcHit`; Brain Hacker logs, 0.07 a hit against 0.5) |
| Blood Fury's weapon damage | +10% of weapon average damage beside +10% AP (beta sheets, logs) | AP only | Evidence (their bug, not reported). For ours: 2026-12-01 Fury 3.7, Fury 2H 4.4, Arms 4.0, Dragonkin 4.2, Survival 1.7; 2026-11-24 Combat Swords 4.5, Enhancement 3.7, Beast Mastery 1.8. The user's live logs (2026-12-09, Nov 5 to Dec 1, 11 two-handers) can't tell: inside Blood Fury white hits rise by only 0.12 ± 0.02 of ours' +10% weapon average at equal logged attack power, but outside it the weapon's average barely shows in white hits either (its spread does), so the weapon term can't be isolated. Not flipped |

## Hunter

Run every build with points in the Survival tree (Survival, Marksmanship, Lone Wolf) with
`--their-mob-type MobTypeGiant` as well, or Improved Tracking hides the rest of the gap.

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Improved Tracking vs the generic boss | Counts the typeless boss as tracked (standards 19) | Only types a Track spell names; the generic boss has none (their e26d635da4) | Choice. `--their-mob-type MobTypeGiant` aligns it (the converter gives theirs Track Giants from the prepull). 2026-12-03: Lone Wolf 53.2, Marksmanship 44.9 (wolf 44.7, Tallstrider 44.5), Survival 36.4: Marksmanship and Lone Wolf spend 5 points in the Survival tree, and Improved Tracking 5/5 is the whole of their ranged hits 4.8 to 5.2% bigger in ours (Aimed and Sniper Shot's 7% is it times the ammo row below); Beast Mastery spends none and matches |
| Cobra Reflexes | Hits shrink with the speed (`hunter_pet_speed`) | Same speed normalization since 8223020463 | Ruling. No preset trains it; not remeasured |
| The pet's attack power after the summon | Fixed at the summon since fix-petap (`sim/hunter/pet.go`, keepSummonStats): the pet is summoned at the reset, so the owner's permanent buffs count; since 2026-11-23 the APL's prepull Aspect of the Hawk counts too (`summonedWithHawk`, the summon taken with the usual aspect up, a default), where theirs leaves it out | Fixed at the summon (`pets.go:144-155`, keepSummonStats, 8223020463, EV-0072: in the Nov 7 and 8 logs it holds through 20 Aspect of the Hawk toggles and a gear swap in one summon); health held too, armor follows the owner | Settled (fix-petap, after the user's 2026-11-22 ruling on log-confirmed rules). Ours inherits no health or armor, so only the attack power changes. Golden: Beast Mastery about -5, Marksmanship -2.5, Survival -2 |
| Raptor Strike rank 8 | +96 (`hunter_raptor_31plus`) | +70 | Ruling. Survival 5.2 for ours (2026-12-03) |
| AQ book ranks | Off under Forever | Top ranks only | `ours_aq_cli` aligns it. Worth 30 to 36 to ranged hunters |
| Quick Strikes on an avoided swing | Every main-hand white swing rolls it, misses and dodges too (`sim/hunter/aspects.go:~150`; 19.5 procs from 195 swings) | Landed swings only: their decode takes a landed hit for any mask that names no outcome (`sim/core/proc_types.go`, `ProcTrigger` in `sim/hunter/aspects.go:85-125`) | Open. The client rows (1.60.1.70938) are silent: Aspect of the Beast's SpellAuraOptions has ProcTypeMask_0 4 (deal melee swing) and nothing else, and the client data has no hit mask (that is server side). Survival 12.0 for ours, 3.0 of it the pet's (2026-12-01; the extra procs reach the pet, which swings at the hunter's melee haste) |
| Ranged Weapon Specialization on Serpent Sting | Left out (`sim/hunter/talents.go:103`, no comment or evidence) | Raises it (`talents_marksmanship.go:243`; their weapon-requirements.md: a per-weapon damage done mod of the mask's schools on ranged attacks) | Open: 19507 is A_MOD_DAMAGE_PERCENT_DONE, Misc 127 (every school), ranged weapons, so the school doesn't leave Nature out; whether a weapon-gated damage done mod reaches a DoT needs a Marksmanship log of Serpent Sting ticks. Serpent Sting 4.9% bigger a cast in theirs, about 6 to 10 on Marksmanship and Lone Wolf (2026-12-01) |
| Tallstrider's Dust Cloud | Cast only when no stronger armor cut is up (`sim/hunter/pet_forever.go:400-417`) | Only onto an enemy without it (EV-0187) | Open, no log. Tallstrider Beast Mastery 1.5 for ours (2026-11-22) |
| Raid damage taken | Pushes back shots | None | Choice. Survival 2.1 (2026-12-01), Marksmanship 1.9 (2026-11-22) |
| Marksmanship's mana | ManaRegen tag 2 is regen outside the five-second rule (Spirit regen at the full rate plus MP5; tag 1 is inside it, MP5 alone for a hunter; `sim/core/mana.go:67-68`, `settle`) | The same tags (`mana.go:82-83`, `creditManaRegen`), the same rates (235 Spirit gives 35.6 a second in both) and the same rule (mana paid at a cast's end starts it) | Traced 2026-11-25 (ours 3f51835d7, theirs 589c7a574b, the de1cbdff1 request, 20,000 iterations, `--turret`): out of mana 3.2 s a fight for ours, 15.7 for theirs, 31.4 DPS. (1) Elixir of Greater Intellect under Arcane Brilliance: 27 Intellect, 405 mana, 16.9 for ours. Our bug, fixed (the settled list). (2) Greater Blessing of Wisdom's rank (the converter's MP5 4, which `align.py` doesn't add for hunters): 4.3 for ours. (3) Tag 2: ours spends 6.7 s a fight outside the rule, theirs 1.6 s, so 355 mana against 82: more stretches of 5 s with no mana spent, as Aimed Shot and Sniper Shot wait on the Auto Shot timing lines and pay at the cast's end. The shot mix's family (the unexplained row), a choice; 273 mana, worth 7.6 for ours (as MP5 on theirs). After all three: out of mana 6.9 s and 10.8 s, 2.6 for ours left |
| Wind Blessed on Marksmanship | | Worth more through the Marksmanship shot mix | Choice, the shot mix's family. 6.3 for theirs (2026-11-24) |
| Hunter's Mark on trap ticks | Immolation Trap's tick reads ranged attack power with the target's Hunter's Mark (`sim/hunter/immolation_trap.go`) | Counts it differently (not traced in their code) | Open (notes.md:313: the traps' attack power share is server side). Survival 1.2 |
| Unexplained (2026-12-03, against a Giant) | Survival: Raptor Strike hits 11.8% bigger (111.8 DPS to 96.4, the rank 8 ruling about 5 of it), Mongoose Bite's 5.4% bigger; Aimed and Sniper Shot 2.2 to 2.4% bigger (ammo at the item's 2.8 speed to 2.5, `sim/hunter/aimed_shot.go:78`) | Wing Clip 4.8 more (61.6 casts to 53.1, the GCDs Lacerate leaves); Arcane Shot 37.6 casts to 35.6 on Lone Wolf (12.3); pet hits 1.5 to 4% bigger (2026-12-01: Beast Mastery 4.2, Marksmanship 3.2, Survival 4.6) | Survival about 11 for theirs, Marksmanship +8.4 to +9.4, Lone Wolf +8.2 (the shot mix against the ammo row). Chained Essence of Eranikus 0.9 to 1.3 higher in ours on every hunter (2026-12-01). Not traced |

Pet focus agrees: both regain 10 a second times the hunter's ranged haste auras (Settled).

## Rogue

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Poised after the prepull | The rogue starts the prepull at full Energy with Poised, so the opener gets it (`sim/rogue/poised.go:45`) | Not up at the pull | Choice (the fight's start). For ours: Combat Daggers 9.4 (2026-11-22, the whole prepull block; 9.5 left on 2026-12-01), Combat Swords 2.5 |
| Gnome Eureka!'s timing on Combat Swords | Shifted by the prepull's Poised (the row above) | | Choice (the fight's start), follows from Poised. Combat Swords 0.8 (2026-11-24) |
| Mutilate's strike order | Main hand first, then the off hand (`sim/rogue/mutilate.go:79-82`) | Off hand first | Open, not flipped. About 1.1 |
| Death Mark's attack power and crit | Read at the cast, capped once at the detonation (path not traced) | Read live at each store, clamped each time (`death_mark.go:44,59`) | Open. Payouts 14.6 bigger in ours on Subtlety after the store fix (2026-12-01), 3.7 of it the cap read at the cast; the rest not traced |
| Deadly Poison's damage multipliers | Snapshot at the application (`sim/rogue/poisons.go:~185-199`) | Read at each tick (not traced) | Open. Mutilate 1.4 for ours (2026-11-22) |
| Shank's weapon damage | Normalized (`OHNormalizedWeaponDamage`, `sim/rogue/shank.go:~40`, notes.md:360 an assumption) | Not normalized (`OHWeaponDamage`, `sim/rogue/shank.go:40`) | Open. Seal Fate 0.4 to 0.5 for ours (2026-11-22) |
| Unexplained (2026-12-03) | | | Not traced: Combat Daggers +11.0, Combat Swords +11.1, Mutilate +12.8, Subtlety -4.4, mostly the totem's strike. After every flip on 2026-12-01: Combat Daggers -9.5 (Poised), Combat Swords -2.8, Mutilate +1.7, Seal Fate +0.3 and +1.8, Subtlety -22.6 (Shadowmeld, Death Mark's payouts, Hemorrhage 4.7 for theirs) |

## Warrior

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Flurry charges | Two white swings within 500 ms spend one | Every white swing, and a missed Heroic Strike or Cleave | Assumption `flurry_batch`. Fury 11.7 (2026-12-01), Fury 2H 1.0. Their shaman Flurry (b30e3fb1d5, two logs) keeps 0.5 s for Windfury Weapon strikes. Push 114097 (2026-11-17) gave Flurry (SpellAuraOptions 126501) proc type 20, melee abilities too; both sims spend it on Heroic Strike and Cleave only of the abilities (their EV-0138). Windfury Totem's attack spends none in either since 2026-11-22 (Settled) |
| Unbridled Wrath on abilities | Every landed damaging melee ability but Whirlwind, since push 114097 (`applyUnbridledWrath`, `sim/warrior/talents.go:~213-262`, 2026-11-17; SpellAuraOptions 124699, proc type 4 to 20) | White swings, the totem's strike, Heroic Strike and Cleave only (their 91c37d72cf, 2026-11-18, EV-0148: Shield Slam 0 of 977, Revenge 0 of 601, Thunder Clap 0 of 2238, Whirlwind 2 of 425; no Bloodthirst or Arms ability log) | Open. For ours (2026-12-01): Fury 8.7, Fury 2H 7.1, Arms 4.1, Dragonkin 4.4 |
| Suppress Caster Procs hits and talent procs (Warblade of Caer Darrow's 1298499, Iceblade Hacker's 1298414) | Since 4ded70d27 (2026-12-01) a hit flagged `SpellFlagNoProcs` reaches none of the caster's raw `OnSpellHitDealt` or `OnPeriodicDamageDealt` listeners (`sim/core/aura.go`), so neither Weaponmaster nor Unbridled Wrath triggers off it (before, the flag stopped ProcTriggers only). Since b35c343b5 (user ruling 2026-12-01) the flag comes from the client rows' Suppress Caster Procs bit (Attributes[3] 0x10000) on every spell we model | The same rule, read from the client row (`resolve_spell.go:361`); EV-0165 (Warblade's crits never refresh Vengeance, 0 of 3,045) | Settled for Unbridled Wrath, supported for Weaponmaster. 4ded70d27 is 67.4 of Arms' report request (1,010.4 to 943.1; Dragonkin 65.0) and the elixir rule 6.8 more (8.0): the 7.3% Arms drop between b23e0fa55 and 4f9d0c887, no other commit moved it. 12-01 flip: Weaponmaster 57.9, Unbridled Wrath 7.3. Log check (2026-12-03, the user's logs of 2026-11-13 to 11-30, four warriors wearing Warblade or Iceblade): Unbridled Wrath (12964) energized after 0 of 1,013 lone weapon hits (no other melee of the wearer within 50 ms), against 1,380 of 2,301 lone white swings (60%). Weaponmaster's extra attack (SPELL_EXTRA_ATTACKS 1257049, the mapping not confirmed) after 0 of 573 lone weapon hits, against about 13.5% after swings: a small sample |
| A queued Heroic Strike and the totem's extra attack | The extra attack takes the queued Heroic Strike (`sim/core/attack.go:~397`, replaceSwing) | Not | Engine. Nets about 0 on Fury and Arms, moves DPS between rows (2026-11-22); Heroic Strike hits 1.4% bigger in ours (2026-12-01) |
| Anger Management | 1 rage every 3 s (tooltip) | 1.5 every 5 s (aura amount) | Open: a log of its rage ticks. Noise (2026-12-01); Arms 1.6 (2026-11-22) |
| Ironfoe's extra attacks | 9.3 a fight | 11.8 at the same chance (100 ms ICD, EV-0119) | Not traced. About 5 for theirs on Fury (2026-12-01) |
| Rage from hits taken: our damage taken modifiers | The stance's only: the attacker's hit times Defensive 0.9, Berserker 1.1, Battle 1; Shield Wall, Recklessness, Death Wish, talents and debuffs on us don't count, on a special's landed damage either (they're divided back out) (`ForeverDamageTakenRageModsStance`, `sim/core/rage.go`; since 2026-11-25, our logs: 0.878, 1.109 and 1.017 of the formula over 2,306 melee hits, `orchestration/rage_taken_by_stance.md`) | All of them: `PreArmorDamage` carries every damage taken multiplier, and a special's `PostOutcomeDamage` too (`sim/core/rage.go:105-131`) | Evidence: only the stance is measured, so ours stays stance-only. Same in Battle, Defensive and Berserker Stance with no other modifier up; differs under Shield Wall, Recklessness, Death Wish and debuffs on us |
| Rage from hits taken: the kind of hit | Twice a melee swing's for a non-Physical hit and any tick on the same damage, and for any other Physical direct hit on the landed damage before absorbs (`ForeverSpellDamageTakenRageMultiplier`, since 2026-11-25) | The same (`SpellDamageTakenRageMultiplier`, EV-0052, EV-0118) | Matched 2026-11-25. Raid hits (theirs has none): Fury +5.0, Fury 2H +5.1, Arms +2.9 at 3,000 iterations |
| Rage from a melee swing blocked in full | Its full Rage: a block cuts none (our logs: 373 blocked hits, all partial) | None (`BlockedInFull`, `sim/core/rage.go:113`), from a review fix, no log | Open, needs a log of full blocks. Tanks only |
| Rage from hits taken: the armor assumed by the attacker's level | 20% to 42, 30% at 44, 36% at 46, 38% at 50, 40% at 63 (`foreverDamageTakenRageArmorRows`) | 21.8% to 38, 23.9% at 42, 31% at 44, 36% at 46, 37.7% at 47, 38% at 50 to 59, 40% at 63 (EV-0048, EV-0034, EV-0035, EV-0050) | Open: theirs has more log rows. At a level 60 attacker ours 39.5%, theirs 38.5% (1.6% less Rage in ours); equal at 63, the raid boss |
| Rotation re-checks, Heroic Strike during a cast | Re-checks at once on Rage gain; queued Heroic Strike goes off on a swing during Slam's cast | Re-checks 200 ms after Rage gain or swing; drops it during a cast (`hardcastRuns`); holds major cooldowns during a sequence step | Choice. Moves casts, nets 0 |
| Explosives' hit | 1% miss at most (Era comment, `sim/core/consumes.go`) | Normal spell hit table | Open: client row 13241. Sapper +0.3 |
| Unexplained (2026-12-03) | | | Not traced: Fury +5.3, Fury 2H -6.7, Arms -13.5, Dragonkin -10.0. After every flip on 2026-12-01: Fury -3.6 (Ironfoe), Arms -8.1 (Bloodrage off the GCD about 6), Dragonkin -2.3 |
| Touch of the Grave's roll | On any ability cast (a guess, `racials_forever.go`) | On a landed damaging hit | Open. Undead Arms 0.4, Undead Retribution 1.1 |

## Shaman

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Flametongue Totem beside Windfury Weapon | Works (`sham_ftt_stack`) | Nothing while any Windfury Totem stands | Ours right (the user, 2026-12-07, with Blizzard's 2026-11-10 hotfix "Weapon imbues and Weapon totems can now be used at the same time"). Moot for the report: Flametongue Totem takes the weapon's totem slot from Windfury Totem (settled 2026-11-08), and groups need Windfury Totem, so no build uses it. Enhancement 16.2 back when ours carried it |
| Stormstrike's weapon speed | Normalized + 0.3 (3.6 two-hander), fitted to beta (shaman_audit.md 4.1) | Normalized | Evidence. Enhancement 4.6 (2026-11-22; hits 475.7 to 448.5 with Blood Fury, 2026-12-01); Holy Strike the same, Holy Shock Ret 2.8 (2026-11-22), Retribution 2.7. Live logs (2026-12-09, Nov 13 to 30, three two-handers): inconclusive, lean 3.3. Fitted against the logged attack power, Stormstrike implies 3.30 ± 0.05; as a ratio to the white swing's slope 3.36 ± 0.06 (Brain Hacker 3.58, Malicious Axe 3.35, Bonecrusher 3.15). But the white swings themselves imply about 3.15 whatever the weapon's real speed (3.0 to 3.5), so the logged attack power is not the server's and neither fit is trusted. The 150% era before Nov 12 fits 3.6. Not flipped |
| Warchief's Blessing | 15% melee and cast speed, so the spell GCD shortens to 1.304 s (`sim/core/buffs.go` ApplyWarchiefsBlessing) | Melee haste only (A_MOD_MELEE_HASTE_3, `spells_auto_gen.go:23600`) | Evidence: a beta log (Lightning Bolt 1.30 s with it, 1.505 s without, notes.md), so theirs is wrong. Outside a raid only: since 2026-11-25 ours gives no world buff in a raid fight (Settled, the user citing Blizzard: "No effect while in a raid instance", `sim/core/buffs.go` ForeverRaidInstance), as theirs, which ticks none. No report preset turns it on. Live logs agree (2026-12-09, Nov 12 to 30): Lightning Bolt 2.155 s with it (n=9) against 2.500 s without (n=31), and instant-cast GCD gaps at 1.30 s with it (125) against 1.5 s (27) |
| Greater Blessing of Might and Wisdom | Rank 2's 133 AP, 40 MP5 (standards 8a) | Rank 1's 112, 36 | Ruling. `align.py` closes it (the AP +21, MP5 +4 of most runs) |
| Crusader beside Windfury Weapon's strikes | Holy Strength lands at once, reaching both strikes | 10 ms later | Matched since 2026-12-07 (the user's go): ours lands Holy Strength 10 ms after the hit too. The user's logs (Nov 26 to 30) have the strikes show 0.38 of the bonus when the aura logs about 21 ms late (two thirds of cases) and all of it when it logs in the swing's ms; both sims now give none (notes.md "Server batch window"). Enhancement 0.6 for ours before |
| Maelstrom Weapon's damage beside Concussion | Added: 1 + 5% + 15% a stack, 1.80 at 5 stacks (`DamageMultiplierAdditive`, `sim/shaman/talents.go:707`; 6fa538cb2, 2026-12-05, "additive like Concussion") | Multiplied: 1.05 x 1.75 = 1.8375 (`SpellMod_DirectDamageDone_Pct`, their fef2bcaebd) | Matched since 2026-12-07 (the user's go): ours multiplies too, notes.md To Verify (no Maelstrom log yet; the Forever client multiplied two aura 108 rows on the beta's Fire Nova, shaman_audit.md 5.6). Ours keeps Concussion and Totem of Rage added. Enhancement about 3 for theirs (2.0% bigger Lightning Bolts) |
| A proc's hit giving a Maelstrom Weapon stack (Brain Hacker 17148, The Blackrock Slicer's Wound 17407) | None (user's logs Dec 1 to 6, settled 2026-12-06, `talents.go:~735`) | Gives one: the hit carries proc mask 16 (main-hand special) and the trigger takes ProcMaskMelee (`talents_enhancement.go:~316-327`) | Their bug (the user's logs), not reported. 2026-12-07: level60 (Brain Hacker) 7.4, imp-gw (Blackrock Slicer) 17.5 for theirs. Our code comment said theirs skipped it; corrected. Rechecked 2026-12-09 (Nov 26 to 30, 594 Brain Hacker hits, each beside another melee hit within 100 ms): 365 stacks in 422 Brain Hacker clusters against 364 for ours and about 586 for theirs; double stacks 0 of 212 (theirs about 57). Wound never appears in the logs |
| Flurry from a proc's hit's crit (Brain Hacker, Wound) | Gives Flurry (`talents.go:~460`, any melee crit) | None | Matched since 2026-12-07, theirs right: the user's Brain Hacker logs (Nov 26 to 30) give 0 of 65 clean Brain Hacker crits Flurry, against 1,429 of 1,431 swing and Stormstrike crits (notes.md); ours gives none since. Was the "Flurry's uptime" row (146.2 s to 143.5 s): flipped, procs match (41.8 to 41.7). For ours 2026-12-07: level60 1.9, imp-gw 2.7 |
| Spell queue window on cooldowns | None | A spell within 400 ms of its cooldown is queued, rotation idles (`spell_queueing.go` `CanQueue`; since their 5938d024e5 the rotation never looks past a running GCD's end, `apl.go:605-628`) | Choice. For theirs: Enhancement 6.0 (2026-12-07, level60; 2.9 on 12-01), Holy Shock Ret 3.5, Retribution 0.8 (12-01); Elemental 0 |
| Raid damage taken | Pushes back casts | None | Choice. Elemental 6.1 (2026-11-22) |
| Lightning Shield's orbs | Paced differently (not traced) | | Choice (pacing). Elemental 0.3 for theirs (2026-12-01) |
| Totem ranks | Trainer (Strength of Earth 42, Grace of Air 77) | AQ books' (53, 89) | No AQ books at launch (assumed) |

Gone since 2026-12-01: Windfury Weapon beside Windfury Totem (its hits roll no totem now, Melee table),
Revelation on the fire totems' attacks and on Lightning Overload's copies, and Magma Totem's last pulse
(theirs 20 pulses since b33fdebc26); all in the Settled list. Gone since 2026-11-12: Lightning Bolt rank 10
and Earth Shock rank 7 (our scale is 1 since the Nov 2 notes; Lightning Bolt equal per cast), Searing
Totem's rate (theirs 2.425 s, ours 2.5 s, equal hits). Since 2026-11-22 the Nov 10 tuning rows
(Stormstrike, Maelstrom Weapon's rate, Mental Dexterity) are Settled.

## Mage

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Frostbolt rank 10 | Base x1.04 (`mage_frostbolt10`) | Client's | Ruling. Frost 8.8 (2026-12-01); Frost -7.8 without raid damage (2026-12-03) |
| Evocation | Rotation line only; the Arcane rotation has none (`orchestration/apl_intent_audit.md:79`: loses at every length) | Autocast below 10% mana (`sim/mage/evocation.go:~31`), 0.7 casts | Choice. With the opener about 30 for ours (2026-12-01); 2026-12-03 Arcane Wrath 13.4 casts to 11.8 |
| Presence of Mind opener | Instant Arcane Wrath at 0 | The prepull Blast ends at 0, the GCD frees 1 ns later, Blast queued at 1 ns eats Presence of Mind; first Wrath at 7.45 s | Engine timing. Arcane about 8 for ours (2026-11-22) |
| Raid damage taken | Breaks Ice Barrier, pushes casts back | None | Choice. 2026-12-01: Frost 31.8, Frostfire 13.6, Fire 7.0, Arcane 6.7 |
| Spell miss floor | 1% (Classic) | None (no source) | Matched since 2026-12-07: the user's logs settle it, no floor (2 misses in 17,559 spells at mob levels up to 62 at 8.5 to 9.3% hit; notes.md All classes). Their table, flat 17% past +3, still differs from ours (+11% a level); untested, nothing in the logs is above 63. Before, for theirs: Smite 5.8 (2026-11-22); Enhancement about 4 at level60 and 7.6 at imp-gw (2026-12-07) |
| Read Leyline's Energized (aura 110, High Order) | Since 2026-11-24 half again of the Spirit regen and the MP5, but not Blessing of Wisdom's or Mana Spring's periodic energize share (EV-0114's Innervate rule, `racials_forever.go` registerReadLeyline); before, Spirit regen only | Half again of all the regen, the energize ticks included (`mana.go` manaRegenMultiplier) | Open: no log measures Energized. Frost (High Order) adds up without it (2026-12-01) |
| Fire Blast's range | 20 yd, +15 a point Improved Fire Blast, checked only in leveling | Checked in raids | Settled for presets by standards 33. Our raid sims let any spell land from any distance |

Both have Arcane Concentration's split across an Arcane Missiles channel (theirs 5ad9515c15).
Arcane's sheet at the pull shows spell crit 16.995 in ours to 19.995; crit per ability agrees (display
only). Theirs files Fireball's and Pyroblast's DoT as tag 1 of the spell, ours in tag 0: read the two
together.

## Warlock

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Talisman of Ascendance (22678) | The 5 stacks go at the 6th spell (the item's text, Classic; `sim/common/item_effects.go:4757`) | No expiry by spells: SpellAuraOptions 28200 has ProcCharges 0 (Forever 71139 and Era alike), so the stacks hold 20 s (18.5 s a use against ours' 11.5 s) | Open, theirs against the item's text; the 6-spell expiry is server side, so a log of Ascendance (28204) dropping at the 6th cast settles it. For theirs (2026-12-01, trinket removed in both): Destruction Fire 16.8, Destruction 16.5, Affliction Shadow Bolt 14.1, Affliction 12.6, Demonology 11.2. Every warlock build wears it |
| Raid damage taken | Pushes casts back (about 1.5 fewer Shadow Bolts or Incinerates) | None | Choice. 2026-12-01: Demonology 13.7, Destruction Fire 10.7, Affliction Shadow Bolt 10.6, Destruction 9.7, Affliction 2.0 |
| Bane of Agony's ramp under Wrack | Steps by tick number; ticks past the 12th stay at 150% (`sim/warlock/curses.go:~85`, the Nov 10 notes' "advances 2 seconds") | Steps by elapsed thirds of the duration (`sim/warlock/agony.go:91` `baneOfAgonyRamp`, TODO "tick number or time") | Open: an Agony-under-Wrack log. Affliction 13.6 for ours (2026-12-01, theirs flipped to tick number) |
| Haste and the GCD on Destruction | Spellstone's 2% cast speed (`sim/warlock/talents.go:152`) shortens the GCD; turning ours' hastedGCD off costs ours 5.6 | The same formula and 1 s floor, but turning it off costs theirs 0.3 | Open, driver not found: does theirs' Spellstone haste reach the GCD? Destruction: Conflagrate 14.4 casts to 13.4, 5.5 for ours (2026-12-01) |
| Conflagrate right after Immolate | Next GCD | With haste, theirs picks before Immolate lands, Conflagrate's check fails, Shadow Bolt goes first | Choice. Destruction Fire: Conflagrate 6.9 and Immolate 4.6 for ours (2026-12-01; 1.9 on 2026-11-22, grown, not traced; next, flip ours' hastedGCD and theirs' activeImmolate check). A rotation translation can't reach it |
| Revelation's chance | The class rates of theirs' EV-0149 counts (warlock 8.84%) | The enchant's 8% (TODO in `sim/common/forever/enchants.go:397`) | Open, small: under 1 on the Revelation warlocks (not flipped) |
| Amplify Curse on Agony | x1.5 on the base only (`curses.go:76-78`) | On the whole tick, spell power share included; spent on landing in both (EV-0200) | Open; no report build casts it |
| Bane of Doom's tick and 2 min cooldowns | Second Doom ticks about 121 s, after Blood Fury and trinket | Recast about 60.2 s, ticks before them | Engine timing. Destruction 3.4 (2026-11-22), others under 1% of Doom |
| The demon's start | Succubus starts in melee | Walks in, about 1.6 swings fewer | Choice. Pet about 0.5 to 0.7 for ours (2026-12-01, the crit row flipped) |
| Demonic Rune's health cost | Not a damage row | A player damage row left out of DPS | Display only. `breakdown.py` lists it as the item's tag 1 |

Both have hotfix 113766 (Wrack, Soul Siphon on three dots) and Wrack's half-point tick grid (Settled);
theirs also has DB push 114015 (2026-11-12), newer than ours. No report build casts the Imp's Firebolt,
Searing Pain (Demonic Brand, EV-0201) or Hellfire (EV-0229). The demon's crit is under Their bugs.

## Priest

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Revelation's chance and the racial | Priest 8.65% (theirs' EV-0149 counts); Undead's drain 1260201 rolls it | The enchant's 8%; a spell with no spell level rolls nothing (both TODO in `sim/common/forever/enchants.go:397-404`) | Open: theirs' own counts say ours; whether a racial's hit rolls it needs a log. Shadow 4.4, Smite 1.8 for ours (2026-12-01) |
| Mind Flay's tick crit | 17.9% with the Revelation rows flipped | 15.7% | Not traced (2026-12-01, before ours took Revelation's first-tick rule): Shadow about 6 for ours. Damage per non-crit tick equal |
| Raid damage taken | Pushes back Smite and Mind Flay (a channel loses 1.0, 0.8 ... s, `sim/core/cast.go:215-218`) | None; EV-0240 (13 druid logs) has a channel lose a quarter of its duration a hit | Choice for the damage; the channel step is ours against their log (small, not flipped). Shadow 3.8, Shadow/Holy 3.5, Smite 3.1 (2026-12-01) |
| Inner Focus after a DoT (Smite) | Goes off inside Shadow Word: Pain's GCD, so Devouring Plague after it is free | Next GCD check, Shadow Word: Pain takes it | Choice. 2.4 for ours (2026-11-15; mana keeps rank 8 Smite longer). Reordering on purpose gains nothing |
| Smite rank 8 | Base x1.09 (`priest_smite8_tuning`) | Client's | Ruling (2026-10-15). Smite 8.5 for ours (2026-12-01) |
| Chained Essence of Eranikus's cloud | 1,488 damage a fight | 1,291 | Not traced. 1.1 for ours on Shadow (one tick more in ours, 2026-12-01) |

The miss floor is in the Mage table.

## Druid and paladin

| Difference | Ours | Theirs | Status, DPS |
|---|---|---|---|
| Nov 2 bleed scale | Rake, Rip, Ferocious Bite, Pounce base and AP x1.25 (`nov2BleedScale`, `sim/druid/tuning_70753.go:20`) | Client values | Ruling (Nov 2 notes, "about 25%"; user ruling 2026-11-15: hold the x1.25 until a level 60 log). The tick attack power shares are equal since be773f5eb (Rip 0.0114, Rake 0.065, EV-0036 and EV-0210; Rip 258.2 to 258.9). Ferocious Bite's 0.03 x 1.25 = 0.0375 against their 0.037 (not a bug); the x1.25 on the base is 1.4 for ours (2026-12-01) |
| Eclipse charges | Granted when Wrath lands; a Starfire begun before keeps them (`sim/druid/talents.go:278-315`, notes.md:276, proc flag is a magic damage hit) | Granted at Wrath's cast; every Starfire spends one (`talents_balance.go:~165`, 7c70ac16e3) | Open: a log with a Wrath in flight. For theirs (2026-11-22): Balance 2.3, Balance Wrath 0 |
| Raid damage taken | Pushes back Starfire and Wrath | None | Choice. Balance 5.0, Balance Wrath 3.6 (2026-11-22); Feral, Retribution 0 |
| Shadowmeld into Ravage | Night Elf Shadowmeld in combat opens Ravage | Ravage and Pounce need Prowl (no source) | Closed 2026-12-05: the sim now follows Blizzard's 2026-11-10 hotfix ("Fixed a bug granting Shadowmelded Druids access to Ravage and Pounce") and wowsims/forever, and Shadowmeld no longer opens the rogue's Ambush or Garrote either (client 71309: they need the Stealth form). Still "confirm in game" in notes.md. The earlier Feral 19.3 and Subtlety about 11 gaps from this are gone |
| Darkmoon Card: Maelstrom on Feral | Cat specials roll it at the item's 3.9 speed: 5.5 hits a fight | At the 1.0 paw: 3.0 | Open (EV-0122 is about a weapon). Feral 6.7 for ours (2026-12-03) |
| Wrath rank 8 | Base x1.085 (`druid_wrath8_tuning`) | Client's | Ruling. Balance Wrath 3.1 (2026-12-01) |
| Insect Swarm on Balance Wrath | 3.3 more | 1.2 misses in 13.3 casts | Not traced (2026-12-01) |
| Innervate | Autocast at low mana | Only a rotation line | Choice. Balance about 0.6 for ours (2026-11-22) |
| Judgement of the Crusader on weapon strikes | 161 Holy taken through the coefficient (Holy Strike via weapon percent 0.429 x 50%, Seal of Righteousness inside its base) | Full coefficient, added before the done multipliers (unit tests only) | Open, notes.md To Verify. For theirs (2026-12-01): Retribution 6.8, Sub Holy 6.8, Holy Shock Ret 5.3; Smite 5.3 (2026-11-15) |
| Dragonbreath Chili from Seal of Righteousness | Any landed melee hit rolls it | Seal hits are procs; 15852 lacks Can Proc From Procs | Open for the seals, notes.md To Verify (Retribution 3.6, Sub Holy 2.5 for ours, 2026-12-01). An item's strike: matched since 2026-12-07 by a user ruling (none from it, by the pattern of Maelstrom Weapon, Flurry and Judgement of Wisdom; the logs had no chili wearer with such a weapon). Enhancement imp-gw 2.0 for ours before |
| Omen of Clarity on Windfury Totem's attack | Procs (a white swing, the 2026-11-15 totem ruling) | None, though their EV-0136 counts it | Ours right, settled 2026-12-07 by the user's logs (28 procs in 859 clean strikes against 29.7 at the white rate, 96 druids; notes.md All classes). Their bug, not reported. Part of Feral's totem bundle, 4.7 for theirs (2026-12-03) |
| Judgement's cooldown and the rotation | Judgement is off the GCD; the rotation sees it ready only at the next GCD or swing, drifting about 0.02 s a cycle and later behind Consecration | Wakes the rotation at Judgement's cooldown end (`sim/paladin/judgement.go:50-56`) | Engine, a candidate fix in ours (any off-GCD spell wakes the rotation at its cooldown end). Judgement of Command 16.2 casts to 17.2 on Retribution, 22.3 to 23.0 on Holy Shock Ret (2026-12-01); Holy Shock Ret 6.6 for theirs (2026-11-22) |
| Hammer of Wrath's 0.4 s cast | A swing due during the cast waits | The cast resets the swing | Engine. About 4 for ours on Holy Shock Ret (2026-11-22; 5.39 casts to 4.96) |
| Shadow Oil's procs | 8.7 a fight | 7.8 | Not traced. About 1 for ours (2026-12-01; 2026-11-22 had it the other way) |
| Vengeance after the seal hit of its crit | The stack is up when that swing's seal and totem hits are priced (Vengeance registers before the seals, `sim/paladin/talents.go:373-380`) | After them (EV-0224, 1,246 streams) | Open, small: stacks sit at 5 almost always, under 0.3 |

## Their bugs

Theirs differs from its own evidence or data here; ours follows the evidence. Not reported (their
checkout is read-only to us).

| Difference | Ours | Theirs | DPS |
|---|---|---|---|
| Lacerate | Registered and cast by Survival | Never registered (`spell_data_auto_gen.go:363`) | Survival 25.7 for ours (2026-12-03, 8.7 casts) |
| The demon's melee crit | EV-0081: the demon's own 0.7% plus the warlock's "+X% crit" gear (22d2cf952, the user's 2026-11-25 ruling adopting their log) | The warlock's spell crit, a change their own EV-0081 says is not live (`sim/warlock/pets.go:164-167`, TODO) | Pet, for theirs (2026-12-01): Demonology 6.8, Destruction 5.6, Affliction Shadow Bolt about 5.4 |
| Grove Subjugator's Blade's Spirit (287034) | -10 Spirit: our client cache's statShares [6, -6666] (`assets/db_inputs/forever_client_cache.json`) and the in-game tooltip (`forever_seen_in_game.json`, 2026-11-24) | No Spirit (their db.json, as Wowhead's record) | About 1 for theirs on the Balance and Destruction builds that wield it; `align.py` closes it with Spirit -10 (2026-12-03) |

Unbridled Wrath on Whirlwind left this table on 2026-11-22: theirs no longer procs it (91c37d72cf),
and the difference is now ours procing it on every other ability (Warrior table).

## Settled: both sims agree

A gap on one of these is a regression.

- Arcane Intellect and Divine Spirit overwrite the elixirs of their stat under Forever: the higher counts, so at 60 Elixir of Greater Intellect, the Owl's and Cunning's Intellect, and Sages' and Greater Spirit's Spirit add nothing under them (their EV-0185, an in-game sheet check, 0941a3031a; ours since 2026-11-25, `elixirStatsOverwritten` in `sim/core/consumes.go`). Before, 16.9 for ours on Marksmanship; the 50 report builds that drink them lost 3 to 25 (3,000 iterations).
- Two elixirs of one stat count the stronger only (their R-0054): Ferocity's Agility under the Mongoose, Greater Agility or Cunning adds nothing (its Strength still counts), Cunning's Intellect beside an Intellect elixir, Phalanx's Health beside a Health elixir. Ours since 98574786e (2026-12-01, user ruling); before, the ALIGN Agility +17 to +18 on every warrior, rogue, hunter and Feral, and 6 to 14 for ours on 42 report builds. Still apart, To Verify in notes.md: Fortitude over the Stamina elixirs, and the Zanza-type consumables, which ours stacks.
- Pet swing damage: (creature DPS - pet AP / 14) x 2 per 2.0 s swing. Level 60 unmeasured
  (notes.md To Verify).
- Pet focus: 10 a second, times the hunter's ranged haste auras (Quick Shots x1.3, Rapid Fire x1.4,
  Berserking x1.1; gear and quiver haste don't count). Ours since a8e5b4610 (2026-12-01, their EV-0072,
  490 pets); before, 10.0 on the Beast Mastery pet for theirs.
- Ranged haste: gear haste counts once (ours counted it twice, `RangedSwingSpeed`), Iron Counterweight
  (enchant effect 34, aura 319 alone) hastes melee only, and a thrown weapon shoots nothing for a hunter
  (Auto Shot and the shots take mask 262156). Ours since 01cf2cc92 and fd709dfe1 (2026-12-01); before,
  for ours Lone Wolf 35.5 and 18.8, Marksmanship 29.9 and 17.0, Beast Mastery 23.1 and 13.2. Gear spell
  haste counts once too (179fa0c93, no report build wears any).
- Summon Hawk crits as the tamed pet (the owner's crit plus Ferocity), takes no expertise, and the owner's
  hit takes misses, dodges and parries off alike. Ours since 0ad046879 (their EV-0074).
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
  on Elemental, 8.8 and 2.3 to ours on Balance and Balance Wrath; Destruction differs (Warlock table).
- Flame Shock's GCD shortens with spell haste like any spell's. Ours since 2026-11-22 (56e5f070d:
  its `IgnoreHaste` was a Season of Discovery carryover, kept for Classic); before, Elemental 1.0 for
  theirs.
- Explosive reach 10 yd.
- Windfury Totem ICD 100 ms, extra attacks don't reset the swing, Eviscerate 4% AP a combo point
  (on notes.md's To Verify list).
- Mutilate rolls Windfury Totem once, as the user's 2026-11-15 ruling had ours (Blizzard's Nov 13
  note). Theirs since bd717cfa80 (2026-11-21, EV-0155, push 114313: the cast's mask is
  ProcMaskEmpty); before, 8.4 on Mutilate for theirs.
- Seal of Command's hit, Judgement of Command and Holy Strike roll Windfury Totem (EV-0008, 53 paladins:
  the seal 0.89 of a white swing). The seal hit in ours since e59cadba3 (2026-12-01); Judgement of Command
  since 2026-11-15, Holy Strike since 2026-11-15 (their 58 of 277).
- Judgement of Command rolls the main hand's weapon and equip procs once since push 114399 (EV-0155, 0.91
  rolls, 45 wearers). Ours since e59cadba3; before, twice, 3.2 to 4.7 for ours on the paladins.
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
- Revelation under the 2026-11-25 hotfix (EV-0149): an area spell rolls once a wave, a channel's first tick
  spends the charge (Mind Flay, Wrack, the drains), an Arcane Missile spends it by its launch, the fire
  totems' attacks neither roll nor spend it, Lightning Overload's copies roll it (Fire Nova stays out, the
  user's log). Ours since 9c69e1c64 and b8a4afd7e; before, Shadow 7.5 and Elemental 14.5 for ours,
  Elemental 5.1 for theirs (2026-12-01).
- castSpell Shoot (wand) fires the same in both (2026-12-01: Fire 12.4 and 12.7, Shadow 24.1 and 24.0, Smite
  7.5 and 7.4); the 2026-11-22 row is gone.
- Hardcast pushback steps 1.0, 0.8, 0.6, 0.4, 0.2 s, capped at the cast done (EV-0240); the channel part
  differs (Priest table).
- Lightning Overload's copies proc, but Judgement of Wisdom, Elemental Devastation and Water
  Shield don't hear them.
- Magma Totem: 20 pulses per 40 s totem, theirs since b33fdebc26; before, about 19 (Enhancement 2.7 to 5.8).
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
- The hunter pet's white swing takes none of the hunter's crit; its abilities take it. Ours since
  2026-11-17 (their 7e0e0c2e46, EV-0134).
- Predator's Edge counts twice, compounded, on Raptor Strike (x2.69 at 5/5), once on Mongoose Bite
  and Strider Kick (x2.30). Ours since 2026-11-17 (their 258ef0d164, EV-0134: 2.690 over 497 crits).
- A queued Raptor Strike keeps the dual-wield off-hand miss penalty. Ours since 2026-11-17 (their
  engine has no queued-swing exception for it; EV-0134's off-hand misses).
- Immolation and Explosive Trap roll with the hunter's spell hit, Survival Tactics on top. Ours since
  2026-11-17 (their `sim/hunter/traps.go`).
- Death Mark always hits (Attributes_3 0x40000); its cap is (156 + 245 a combo point + 0.04 AP a
  combo point) x (1 + sheet melee crit/100) x Coup de Grace, and the payout never crits. Ours since
  2026-11-17 (their e370277695, f64fef4df4). When it reads attack power and crit is a row (Rogue
  table).
- Rake's direct hit: 6.5% AP at every rank, read at the hit. Ours since 2026-11-12, outside the Nov 2 scale (their 0384d8f98c, 70862 log).
- Dragonfire and Caustic Smog Potions: neither hit nor ticks crit.
- Venom's +20% proc chance on Instant, Deadly and Wound Poison (ours since 2026-11-12).
- Arcane Concentration split across an Arcane Missiles channel; Wrack and Soul Siphon (hotfix
  113766).
- Searing Totem's damage per hit and rate within 3%.
- Judgement of Command is a melee special on the main hand's table, never dodged, parried or
  blocked; Righteousness and Fury are ranged since the Nov 11 hotfix. Ours since 2026-11-15 (their
  `seal_of_command.go:36`, client SpellCategories; their post-hotfix log, 1.062 n=109 under Two-Handed
  Weapon Specialization).
- Two-Handed Weapon Specialization raises all Holy damage with a two-hander, through the Holy school
  (Blizzard's Nov 19 hotfix, "now correctly increases all Holy damage", t/2403040 post 13). Ours
  since 2026-11-22 (`sim/paladin/talents.go` `applyWeaponSpecialization`), theirs since 3c82b227b2
  (2026-11-20). Hits are equal per hit, and theirs' 1.7 to 3.9% bigger Holy hits (Consecration,
  10333, 20286) are gone.
- DoT and channel ticks and haste: cast speed shortens the ticks of Hurricane and Volley only,
  rounded to the ms and read at the cast (a channel through ApplyCastSpeedForSpell). Hurricane keeps
  its 10 s and gains the ticks that fit; Volley keeps its 6 waves and ends sooner, and Auto Shot waits
  out the shorter channel. Every other DoT and channel ticks at its base length in both. Ours since
  2026-11-18, to verify against a log (user ruling; their `dot.go` CalcTickPeriod, `hurricane.go:41`,
  `volley.go:38-39`, b83fe9df5f).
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
