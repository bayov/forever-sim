# Rogue

Source: wowforevertalents.com dataset (BlizzCon 2026 footage overlaid on Classic Era 1.15.9 client tables), data version 2026-09-13/14. See [../README.md](../README.md) for caveats. Numbers on new talents were read off level 38 demo characters, so absolute damage and mana values are not level 60 values.

Talents: 53 total, 10 new, 26 changed, 17 unchanged (verified).

Row N needs 5*(N-1) points spent in that tree. Row 1 is the top row. Rows 3, 4, 5 and 7 hold the 11, 16, 21 and 31 point talents.

Warning on multi-rank NEW and CHANGED talents: the footage showed rank 1 only. The dataset scaled the other ranks linearly from rank 1, which sometimes produces nonsense (for example Maelstrom Weapon rank 5 reading 'stacks up to 25 times'). Treat rank 1 as observed and the rest as a guess until the beta client is out. The [ranks 2+ unverified] tag marks every multi-rank new or changed talent. Read the Note line, it says when a higher rank was actually seen on a BlizzCon slide.

## Beta client 1.60.1.69876 (2026-09-16)

The beta client's rogue tree, read through [hyjal.cc](https://hyjal.cc/updates/1.60.1.69876), against the BlizzCon data below. Positions, rank counts and prerequisites all held. Ranks 2 and up are now real numbers instead of guesses, and `tools/forever_talents/data/rogue.json` in the sim repo is regenerated from the client tree (`client/rogue.json`), so the per-talent text below is superseded where it differs. The sim follows the client.

- Flawless Execution (Combat, row 4) replaces Restless Blades: reduces the Energy cost of Eviscerate by 10.
- Lethality is 4% per rank (4 / 8 / 12 / 16 / 20), not Classic's 6%.
- Improved Eviscerate is 7 / 13 / 20%.
- Improved Expose Armor rank 2 takes 10 Energy off and refunds 2 combo points at 5.
- Mutilate's flat bonus is 17.25 per weapon (13 in the level 38 footage). 60 Energy.
- Puncturing Wounds, Hack and Slash, Serrated Blades (3 / 6 / 9% armor), Cutthroat (3% per rank) scale linearly. Quietus stays at 35% health at every rank.
- Camouflage's cooldown cut is 2 / 3 / 4 / 5 / 6 sec, Setup and Initiative are 33 / 67 / 100%, Elusiveness rank 2 is 90 sec, Heightened Senses rank 2 is 3 levels, Improved Distract rank 2 is 5 yds.
- Precision reads "Improves your chance to hit by X%" (no poison wording).
- Prerequisites the client confirms: Riposte needs Deflection, Dual Wield Specialization needs Precision, Weapon Expertise needs Blade Flurry, Quietus needs Dirty Deeds, Aggression needs nothing.
- Level 60 costs and cooldowns: Blade Flurry 25 Energy, 2 min. Adrenaline Rush 5 min. Cold Blood 3 min. Ghostly Strike 40 Energy, 20 sec, 125% (180% with a dagger). Hemorrhage 35 Energy, 100% (145% with a dagger), 15% more Rupture damage for 15 sec. Riposte 10 Energy, 6 sec (the disarm duration is "?" in the client data). Premeditation 2 min, Preparation 10 min.

## Beta client 1.60.1.70338 (2026-10-12)

Checked against the client tables on wago.tools (build 1.60.1.70338, the newest on 2026-10-12: Talent, SpellEffect, SpellMisc, SpellCooldowns, SpellPower, SpellEquippedItems, SpellItemEnchantment, ItemSet, ItemSetSpell) and foreverchanges.pro (talents, spellbook and patch notes up to 70338). The tree has not moved since 69876, only Setup's tooltip changed wording ("after Dodging one of their attacks or fully resisting one of their spells"). The patch notes list two rogue changes since then, both from the 2026-10-08 build: a missed Expose Armor no longer costs the combo points, and Setup only adds points to the enemy whose attack was dodged.

What the client data says where the tooltips are vague, and what the sim does with it:

- Hemorrhage (16511) deals normalized weapon damage (effect 121, like Sinister Strike and Mutilate), 100% or 145% with a dagger, 35 Energy, and the target takes 15% more Rupture damage from the rogue for 15 sec. Since the Dec 7 tuning (below) 145% or 210% with a dagger, and 40% more Rupture and Garrote damage.
- Premeditation (14183) no longer needs Stealth: the client spell drops the stealth only attribute that Ambush and Garrote keep. 2 combo points that last 20 sec, 2 min cooldown, off the GCD.
- Preparation (14185) is a dummy effect, so which cooldowns it resets is the server's. The tooltip says "your other Rogue abilities", which in Classic was every rogue cooldown (Adrenaline Rush, Blade Flurry, Cold Blood, Premeditation, Ghostly Strike, Vanish, Evasion, Sprint). 10 min cooldown.
- Mutilate (1310707) asks for a dagger on the cast and on both strikes, every rank (SpellEquippedItems subclass mask 32768 on 1310705 to 1310707, 399961, 1241588, 1241590), so both hands need a dagger, as the class deep dive says ("both must be daggers"). Until 2026-10-23 the sim let any off hand strike, from a misreading of the same table. Each strike adds 23 (talent rank), 33, 48 and 67 (trainer ranks at 40, 50 and 60) to the weapon damage before the 75%, so 17.25, 24.75, 36 and 50.25. 60 Energy.
- Backstab rank 9 (25300) has the same effect data as Era (150% weapon damage plus 150 added before the 150%, so 225), but Forever's tooltip says "plus 150" where Era's says "plus 225". The sim keeps 225: settled 2026-10-16 (assumptions audit). Forever's "plus N" tooltips print the flat part before the percent; Shred, on the same weapon damage and weapon percent effects, was measured with the flat part inside (forever-bugs #208, "a tooltip bug for the flat damage"), and Forever's Mutilate tooltip multiplies its flat part by the 75%.
- Venom (1310703) is 25 Energy and the combo points, raises poison damage 30% (direct and periodic) and the chance to apply poisons by 10 points.
- Talent damage bonuses are percent modifiers on the spell (aura 108): Improved Eviscerate, Aggression (Sinister Strike, Backstab, Eviscerate), Opportunity (Backstab, Ambush, Mutilate, and Garrote's ticks), Vile Poisons, Serrated Blades' Rupture part. The sim multiplies them, like Call of Flame and Improved Fire Nova on the shaman beta test.
- Seal Fate and Ruthlessness have a 500 ms internal cooldown, Hack and Slash's extra attack 200 ms. A Mutilate rolls Seal Fate exactly once if either or both hands crit (class deep dive), and Cold Blood covers both halves and is spent once. Thousand Cuts procs off Rupture ticks with a 1.9 sec cooldown and stacks a 3 Energy discount on Backstab and Hemorrhage 5 times for 10 sec.
- Poisons are class imbues: Forever's poisons (Instant Poison 11340, Deadly Poison 11356 and 25351, Wound Poison 13227) apply through SpellEffect 360, where Era's used 54, the effect the sharpening stones and oils still use (Dense Sharpening Stone 16138, Elemental Sharpening Stone 25122). So a poison and a stone sit on the same weapon. The sim takes the rogue's poisons from its own options (a poison picker on each hand) and leaves the consumes' weapon slots to stones and oils.
- Eviscerate adds 4% of attack power a combo point (Era 3%), wowsims/forever's in-game estimate, which the sim takes since 2026-10-30 until a test settles it (notes.md, Rogue).
- Extra attacks (Hack and Slash, Windfury Totem, Hand of Justice and the rest) swing at once and leave the swing timer alone: the next swing comes when it was due before the proc, as wowsims/forever has it. The sim takes it since 2026-10-30 until a log settles it (notes.md, Shaman); Era restarted the swing.
- A sharpening stone goes on an edged weapon only and a weightstone on a blunt one (the stones' SpellEquippedItems), so the Combat builds' off-hand mace takes a Dense Weightstone (the same +8 damage). Until 2026-10-30 the sim let a sharpening stone work on a mace.
- Every rogue finisher (Eviscerate, Rupture, Expose Armor, Kidney Shot, Slice and Dice, Venom) carries ATTR_EX_1_DISCOUNT_POWER_ON_MISS, as the builders do, so a miss gives back 80% of the Energy and keeps the combo points. The sim refunds Eviscerate, Rupture and Expose Armor since 2026-10-23 (it refunded nothing before); Slice and Dice and Venom never miss in the sim.
- Blade Flurry copies each melee hit to a second target: the hit without the first target's armor, less the share for its level (`core.LevelPayoutShare`), on the second target's armor and with no damage multiplier of its own (Forever's Warcraft Logs, user ruling 2027-01-02, as wowsims/forever; the proc spell 22482 isn't in the client). From 2026-10-23 to then it copied the final damage past the second target's armor. Until 2026-10-23 the sim took the first target's armor back out and ran the copy through armor and the multipliers again.
- Spell ids the sim and its rotations use: Hemorrhage 16511 (one rank), the Cutthroat buff 462707 (talent 462708), the Thousand Cuts buff 1310723 (talent 1310721), Venom 1310703, Mutilate 1310707 (the client cast; the off hand strike is tag 2 in the sim). Until 2026-10-23 they were 17348 (Classic's rank 3), placeholders 460534 and 460535, Envenom's 32645 and TBC's Mutilate 1329.
- Rupture and Garrote tick on live stats: each tick reads attack power, the damage modifiers and, for Rupture, Hemorrhage's bonus (40% since Dec 7, 15% before) when it lands, and only Rupture's combo points come from the cast (wowsims/forever 36cfc58328, "Periodic damage does not snapshot in Forever", and their Rend log 1172f1c745, where cancelling Battle Shout mid-Rend lowers the next ticks). Until 2026-10-23 the sim snapshotted all of it at the cast.
- Ambush needs the rogue behind the target, whether from Stealth or through Cutthroat (wowsims/forever's ambush.go). Until 2026-10-23 the sim let it go out in front.
- Rogues can wield axes (Hack and Slash reads "Axe/Sword"). No racial depends on the weapon since client 70425, so the type is picked on its own merits: Combat Swords carries axes for their speed (see [../sim-status.md](../sim-status.md#rogue)).
- Poisons: Instant Poison VI 76 to 100 at 20%, Deadly Poison V 23 a tick (92 over 12 sec, 5 stacks) at 30%, Wound Poison 30%. Instant Poison also adds 0.5% of attack power a hit, and each Deadly Poison stack 0.45% over the 12 sec, read at each tick (wowsims/forever 16d879ae28 and a8f1e0b5d2, "Confirmed by Zirene"; the client has no coefficient). The sim has both since 2026-10-23. Deadly Poison V and Backstab and Eviscerate rank 9 are Ahn'Qiraj books in Era and in the client, with no source or trainer, so the sim leaves them out under Forever (`env.IncludeAQRanks()`): ranks 4, 8 and 8 at 60. These are the values before the Dec 7 tuning; its client values are below.

Grimstitch Armor (item set 2099) is Forever's crafted level 60 rogue set (Leatherworking, Grimstitch Mask, Spaulders, Chestpiece, Gloves, Pants and Boots, item level 65, named "Tier 1" in the client): 2 pieces 1% hit, 3 Kidney Shot 3 sec shorter, 4 +36 attack power against Humanoids, 5 Eviscerate (and Envenom) 5 Energy cheaper. The pieces carry only armor so far. They carry the set ID and no set name, so since 2026-10-23 the sim counts them toward set 2099 by ID (Grimstitch Armor, `items_sets_pve.go`) with the same bonuses as the synthetic Phase 1 sets.

The Level 60 builds (Combat Daggers, Combat Swords, Mutilate, Subtlety and two variants, each also as a "(vs Humanoid)" build with Murder), their gear, rotations and races are in [../sim-status.md](../sim-status.md#rogue). Since the 2026-10-27 race re-pick (orchestration/standards.md items 29 and 16) Combat Daggers and Seal Fate Daggers are Gnome, with Eureka! on cooldown in their rotation (770.5 and 730.6 at 180 sec, 4.9 and 5.3 ahead of the Windshaper and the Orc), and Mutilate and Seal Fate Swords are Undead (717.3 and 726.1, 2.5 and 4.2 ahead); Combat Swords stays Windshaper and Subtlety Night Elf. Since the second re-pick that day (after dev notes post 8: Orc Blood Fury 2 min, Troll Berserking 15 sec, Undead Touch of the Grave 15 sec) every Level 60 rogue is Undead: Combat Daggers 773.3 and Seal Fate Daggers 734.9 (2.8 and 4.4 ahead of the Gnome; their rotation keeps Eureka! on cooldown, a no-op for the Undead), Combat Swords 765.4 (6.3 ahead of the Windshaper) and Subtlety 717.2 (2.4 ahead of the Night Elf).

Rotation re-search (2026-11-02): an extra attack keeps the swing timer under Forever (since 2026-10-30), so a builder timed right after a main hand swing no longer turns a proc into a whole free swing; it only waits. Every Level 60 builder (Sinister Strike, Backstab, Mutilate, Subtlety's Hemorrhage) now goes out whenever it is affordable: at 120 / 180 / 300 sec Combat Swords +6.2 / +5.1 / +5.3, Seal Fate Swords +4.0 / +3.9 / +4.0, Combat Daggers +2.1 / +1.9 / +1.9 (with its 100 Energy pool off, no Vanish and a Slice and Dice refresh at 1 sec left), Seal Fate Daggers +1.7 / +1.5 / +1.7 (now its own rotation, keeping the Vanish), Mutilate +1.0 / +1.1 / +1.1, Subtlety +0.4 / +0.8 / +1.1 (20000 iterations, seeds 1 and 1000003; tools/rotopt/rogue_presets.sh). Subtlety keeps the Hemorrhage before Rupture, a tie either way since Rupture's ticks read Hemorrhage as they land. Every build stays Undead.

## Development notes of 2026-11-02 (client 1.60.1.70753)

Blizzard's November 2 development notes rework the rogue, but client 1.60.1.70753 carries none of it: its tree is the old one, with no Shank, Blood Splatter, Composure, Flash of Steel, Quick Getaway or Boot Knife, and the changed talents keep their old values (Wowhead Forever too). Under the user's ruling of 2026-11-03 (standards 37) the sim takes the notes' values until a client build or hotfix carries them. Since 2026-11-04 the tree is read from server hotfix push 113483 (logged 2026-11-03, region 91, build 70707; imported as 1.60.1.70707+hf), which carries the whole rework: every talent, column, arrow and tooltip, so nothing comes from the notes any more. Against the notes tree it moved nine columns (Weapon Expertise before Aggression; Dirty Deeds, Camouflage, Improved Ambush, Dirty Tricks reordered in Subtlety row 2) and changed the arrows (Precision to Weapon Expertise, Venom to Mutilate, Blade Flurry to Adrenaline Rush, Preparation to Death Mark, Dirty Tricks to Quick Getaway), and the talent strings were remapped to keep the same talents. The ledger is `orchestration/round_70753/rogue.md`.

- New baseline abilities: **Poised** (level 18, in the client: 1328825 and the buff 1328826) takes 10 Energy off the first ability when the fight opens at full Energy. **Shank** (level 24, rank 2 at 44; notes only, the sim's spell ID 1399248) is 5 Energy with a 10 sec cooldown: an off-hand strike for 50% weapon damage that can't miss and gives back 15 Energy (25 at rank 2). Since Blizzard's November 19 hotfix (push 114268) it procs poisons, weapon enchants and chance on hit effects like any strike.
- Deadly Poison now gets 0.9% of attack power and Instant Poison 1% (both doubled).
- Assassination: Murder is removed. Lethality is 2 ranks at 10 / 20%. Vigor moves to row 3. Blood Splatter (row 3) makes Rupture last 6 sec longer and Garrote 9 sec longer, at the same damage a tick. Relentless Strikes moves to row 5 and is 5 ranks at 4% a combo point. Venom (row 5) is now a passive: a Shank gives 30% more poison damage and 20% more poison chance for 6 sec. Seal Fate is 3 ranks at 33 / 66 / 100%. Mutilate moves to row 7 at 90% weapon damage; the client adds its flat bonus to the weapon damage before the percent, so the bonus rises with it (60.3 at 60).
- Combat: Improved Eviscerate becomes Coup de Grace, which also raises Death Mark. Improved Sinister Strike becomes Efficient Strikes and covers Hemorrhage too. Composure (row 3) adds 5 / 10 to Poised. Flawless Execution takes 15 off Eviscerate. Aggression (row 4) gives 5 / 10 / 15% to Sinister Strike and Eviscerate, and no longer covers Backstab. Weapon Expertise moves to row 4 and no longer needs Blade Flurry. Dual Wield Specialization (row 5) is 2 ranks at 25 / 50%. Flash of Steel (row 6) adds 3 Energy a rank to Shank and takes 0.4 sec a rank off its cooldown.
- Subtlety: Hemorrhage and Ghostly Strike were hitting too hard with a dagger; the notes give no numbers, and the sim keeps the tooltip's 145% and 180%. Opportunity is 5 ranks at 4%. Ghostly Strike lets the next Ambush or Garrote within 7 sec go without Stealth. Hemorrhage raises Garrote by 15% too. Quietus, Cutthroat, Thousand Cuts and Improved Distract are removed. Boot Knife (row 6) gives Shank a 20% chance a rank to add 2 combo points. **Death Mark** (row 7) is a 25 Energy finisher with a 10 sec cooldown, in the client since 70425 (rank 4 1325758): it stores 12% a combo point of the rogue's damage to the target (Rupture and Garrote twice) and deals it after 6 sec, up to 156 + 245 a point + 4% of attack power a point, and it can crit. Coup de Grace raises the storage rate and the damage.

Blizzard's class tuning of 2026-12-04 (t/2438971, Kaivax), live Monday Dec 7, is in the sim under Forever since 2026-12-05
(sim/rogue/class_tuning_1207.go), with the client values of server hotfix push 114623 (over 1.60.1.71309) since 2026-12-06:
- Eviscerate +11%, Deadly Poison +35%, Instant Poison +20%, Garrote +18%, Rupture +18% are edits of each rank's base values
  (SpellEffect EffectBasePointsF and EffectPointsPerResource), not a final damage multiplier. At 60 under Forever (no AQ ranks):
  Eviscerate 11300 107 (53.5 to 160.5) + 168 a point (was 96 + 151); Instant Poison VI 11337 106 (91.3 to 120.7, was 88);
  Deadly Poison IV 11354 24 a tick and stack (was 18); Garrote 11290 109 a tick (was 92); Rupture 11275 41 + 5.58 a point a
  tick (was 35 + 4.73; 551 at 5 points over 8 ticks, was 469). Every lower rank moved alike. The attack power shares are server side.
  Level 60 Warcraft Logs (2026-12-21) show the poisons', Garrote's and Rupture's rose by the same percent, and the sim has them
  since then: Instant Poison 1.2% a hit, Deadly Poison 1.215% a stack and tick, Garrote 3.54% a tick, Rupture 2.36% a tick at 2
  points and 3.54% at 3 to 5. Eviscerate reads 3.33% a point; the sim keeps 4% until the user rules (notes.md). Every talent
  modifier (Coup de Grace, Aggression, Vile Poisons, Venom, Serrated Blades, Opportunity, Hemorrhage) multiplies on top.
- Mutilate: 100% weapon damage (was 90%; the halves' effect 31 90 -> 100), the flat bonus still inside the percent, and x1.5 on a
  target with the rogue's Deadly or Wound Poison (was x1.2; the casts' poison dummy 20 -> 50).
- Aggression: Sinister Strike and Eviscerate +10 / 20 / 30% (was 5 / 10 / 15%). From the post: the client's 18427 still reads 2.
- Hemorrhage (16511): 145% weapon damage, 210% with a dagger (was 100% / 145%); the rogue's Rupture and Garrote +40% on its target
  (was 15%; aura 271 on the Rupture and Garrote mask).
- Boot Knife: when it adds its 2 combo points it casts 1329285, the next finisher (Eviscerate, Rupture, Slice and Dice, Expose
  Armor, Kidney Shot, Death Mark) 10 Energy cheaper, one charge, 10 sec, a second trigger only refreshing it.
- Death Mark: the cap on stored damage x1.5 on the whole cap, base, per point and attack power part times the crit factor (the
  tooltip's $coup, SpellDescriptionVariables 1021, is 1.5, or 1.5 x Coup de Grace).
What the data leaves open is in notes.md, Need to Verify, Rogue.

The builds were re-tuned for it on 2026-12-05 (rotopt knob search at 120 / 180 / 300 sec combined, each kept change
confirmed at 20000 iterations; talent moves into Aggression, Vile Poisons, Improved Poisons and Serrated Blades; every
poison pair; the weapon lists re-ranked):
- Subtlety: Garrote instead of Ambush out of Vanish and Shadowmeld when Garrote isn't ticking (the new vanishGarrote
  knob, +20), Rupture at 3+ points (was 1+), Slice and Dice first at 4+ points, Hemorrhage and Eviscerate in the last
  0.25 sec before a main hand swing, Instant Poison on the main hand.
- Seal Fate Daggers: no Vanish, Eviscerate at 3+ points, Thistle Tea at 20 Energy, Instant Poison on the main hand.
  Alcor's Sunrazor (about 300g) adds 5.1 over Glacial Blade, 59g per DPS, over the 30g line: Glacial Blade stays.
- Seal Fate Swords: Instant Poison on the main hand. Felstriker (2353g) adds 5.5 over Distracting Dagger, about 400g
  per DPS, over the 30g line: Distracting Dagger stays (Alcor's Sunrazor +0.4 and Bonescraper +0.1 over it, no better
  per gold).
- Mutilate: no Vanish. Combat Daggers: Aggression 3/3 (a point from Weapon Expertise). Combat Swords: unchanged.
- A Combat / Subtlety Hemorrhage dagger build (Hemorrhage as the builder) sims 842 against Combat Daggers' 897: no new build.
At 180 sec (20000 iterations), before the tuning -> after the re-tune: Subtlety 794.9 -> 1026.3 (Night Elf), Seal Fate
Swords 875.3 -> 989.2, Mutilate 817.2 -> 957.0, Seal Fate Daggers 846.7 -> 950.3, Combat Swords 858.0 -> 945.1, Combat
Daggers 845.2 -> 899.6, each Undead but Subtlety; every preset race still leads its race sweep.

The Level 60 builds after the round (180 sec, 20000 iterations): Combat Swords 963.5 (the class default until 2026-11-12, when Combat Daggers, the best at 180 sec in the deployed report, took it back by the user's ruling, and Combat Swords again later that day, once Windfury Totem rolled on Sinister Strike: 946.4 against 936.3 at 180 sec, standards 17), Seal Fate Swords 957.0, Combat Daggers 946.7, Seal Fate Daggers 920.7, Subtlety 881.7 (Death Mark and Boot Knife, Night Elf) and Mutilate 866.1, each Undead but Subtlety; before it 731.8 to 789.6. Every build takes Shank on cooldown at 75 Energy or less. The talents, searches and races are in `orchestration/round_70753/rogue.md`.

## Spellbook changes (trainer abilities)

0 of 33 trainer abilities confirmed from footage. Abilities not listed below are either verified unchanged or still Classic placeholders (unverified).

### Not yet verified (Classic text assumed)

Sinister Strike, Backstab, Gouge, Evasion, Sprint, Kick, Feint, Pick Lock, Stealth, Pick Pocket, Sap, Distract, Vanish, Detect Traps, Disarm Trap, Blind, Safe Fall, Hemorrhage, Crippling Poison, Instant Poison, Poisons, Mind-numbing Poison, Deadly Poison, Wound Poison, Blinding Powder, Eviscerate, Slice and Dice, Expose Armor, Garrote, Ambush, Rupture, Cheap Shot, Kidney Shot

## Talents

### Assassination

17 talents, 2 new. 31-point talent: Venom.

#### Row 1 (0 points)

- **Improved Gouge** (3 ranks, column 1) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Increases the duration of your Gouge ability by 0.5 sec.
  - Rank 2: Increases the effect duration of your Gouge ability by 1 sec.
  - Rank 3: Increases the effect duration of your Gouge ability by 1.5 sec.
  - Classic (3 ranks):
    - Rank 1: Increases the effect duration of your Gouge ability by 0.5 sec.
    - Rank 2: Increases the effect duration of your Gouge ability by 1 sec.
    - Rank 3: Increases the effect duration of your Gouge ability by 1.5 sec.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Remorseless Attacks** (2 ranks, column 2) [CHANGED] [ranks 2+ unverified]
  - Rank 1: After killing a non-trivial enemy, gives you a 20% increased critical strike chance on your next Sinister Strike, Backstab, Ambush, Mutilate, or Ghostly Strike. Lasts 20 sec.
  - Rank 2: After killing a non-trivial enemy, gives you a 40% increased critical strike chance on your next Sinister Strike, Backstab, Ambush, Mutilate, or Ghostly Strike. Lasts 20 sec.
  - Classic (2 ranks):
    - Rank 1: After killing an opponent that yields experience or honor, gives you a 20% increased critical strike chance on your next Sinister Strike, Backstab, Ambush, or Ghostly Strike. Lasts 20 sec.
    - Rank 2: After killing an opponent that yields experience or honor, gives you a 40% increased critical strike chance on your next Sinister Strike, Backstab, Ambush, or Ghostly Strike. Lasts 20 sec.
  - Note: Now also triggers on Mutilate. Rank 2 extrapolated.
- **Malice** (5 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Increases your critical strike chance with all attacks and Poisons by 1%.
  - Rank 2: Increases your critical strike chance with all attacks and Poisons by 2%.
  - Rank 3: Increases your critical strike chance with all attacks and Poisons by 3%.
  - Rank 4: Increases your critical strike chance with all attacks and Poisons by 4%.
  - Rank 5: Increases your critical strike chance with all attacks and Poisons by 5%.
  - Classic (5 ranks):
    - Rank 1: Increases your critical strike chance by 1%.
    - Rank 2: Increases your critical strike chance by 2%.
    - Rank 3: Increases your critical strike chance by 3%.
    - Rank 4: Increases your critical strike chance by 4%.
    - Rank 5: Increases your critical strike chance by 5%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 2 (5 points)

- **Ruthlessness** (3 ranks, column 1) [unchanged]
  - Rank 1: Gives your finishing moves a 20% chance to add a Combo Point to your target.
  - Rank 2: Gives your finishing moves a 40% chance to add a combo point to your target.
  - Rank 3: Gives your finishing moves a 60% chance to add a combo point to your target.
- **Murder** (2 ranks, column 2) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Increases all damage dealt by 2% against Humanoid and Giant targets.
  - Rank 2: Increases all damage dealt by 4% against Humanoid and Giant targets.
  - Classic (2 ranks):
    - Rank 1: Increases all damage caused against Humanoid, Giant, Beast and Dragonkin targets by 1%.
    - Rank 2: Increases all damage caused against Humanoid, Giant, Beast and Dragonkin targets by 2%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Improved Slice and Dice** (3 ranks, column 4) [unchanged]
  - Rank 1: Increases the duration of your Slice and Dice ability by 15%.
  - Rank 2: Increases the duration of your Slice and Dice ability by 30%.
  - Rank 3: Increases the duration of your Slice and Dice ability by 45%.

#### Row 3 (10 points)

- **Relentless Strikes** (1 rank, column 1) [unchanged]
  - Your finishing moves have a 20% chance per Combo Point to restore 25 Energy.
- **Improved Expose Armor** (2 ranks, column 2) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Reduces the Energy cost of your Expose Armor ability by 5, and refunds 1 Combo Point when cast with 5 Combo Points.
  - Rank 2: Reduces the Energy cost of your Expose Armor ability by 10, and refunds 2 Combo Points when cast with 5 Combo Points.
  - Classic (2 ranks):
    - Rank 1: Increases the armor reduced by your Expose Armor ability by 25%.
    - Rank 2: Increases the armor reduced by your Expose Armor ability by 50%.
  - Note: Reworked: Energy cost and Combo Point refund instead of extra armor reduction. Rank 2 extrapolated.
- **Lethality** (5 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Requires: Malice (5/5)
  - Rank 1: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Mutilate, Ghostly Strike, and Hemorrhage abilities by 6%.
  - Rank 2: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Mutilate, Ghostly Strike, and Hemorrhage abilities by 12%.
  - Rank 3: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Mutilate, Ghostly Strike, and Hemorrhage abilities by 18%.
  - Rank 4: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Mutilate, Ghostly Strike, and Hemorrhage abilities by 24%.
  - Rank 5: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Mutilate, Ghostly Strike, and Hemorrhage abilities by 30%.
  - Classic (5 ranks):
    - Rank 1: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Ghostly Strike, and Hemorrhage abilities by 6%.
    - Rank 2: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Ghostly Strike, and Hemorrhage abilities by 12%.
    - Rank 3: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Ghostly Strike, and Hemorrhage abilities by 18%.
    - Rank 4: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Ghostly Strike, and Hemorrhage abilities by 24%.
    - Rank 5: Increases the critical strike damage bonus of your Sinister Strike, Gouge, Backstab, Ghostly Strike, and Hemorrhage abilities by 30%.
  - Note: Now also covers Mutilate and Hemorrhage. Requires Malice.

#### Row 4 (15 points)

- **Vile Poisons** (5 ranks, column 1) [unchanged]
  - Rank 1: Increases the damage dealt by your poisons by 4% and gives your poisons an additional 8% chance to resist dispel effects.
  - Rank 2: Increases the damage dealt by your poisons by 8% and gives your poisons an additional 16% chance to resist dispel effects.
  - Rank 3: Increases the damage dealt by your poisons by 12% and gives your poisons an additional 24% chance to resist dispel effects.
  - Rank 4: Increases the damage dealt by your poisons by 16% and gives your poisons an additional 32% chance to resist dispel effects.
  - Rank 5: Increases the damage dealt by your poisons by 20% and gives your poisons an additional 40% chance to resist dispel effects.
- **Cold Blood** (1 rank, column 2) [unchanged]
  - Cost: Instant, 3 min cooldown
  - When activated, increases the critical strike chance of your next Sinister Strike, Backstab, Ambush, Eviscerate, or Mutilate by 100%.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Improved Poisons** (5 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Increases the chance to apply Poisons to your target by 2%, and gives Poison applications a 10% chance to not consume a charge.
  - Rank 2: Increases the chance to apply Poisons to your target by 4%, and gives Poison applications a 20% chance to not consume a charge.
  - Rank 3: Increases the chance to apply Poisons to your target by 6%, and gives Poison applications a 30% chance to not consume a charge.
  - Rank 4: Increases the chance to apply Poisons to your target by 8%, and gives Poison applications a 40% chance to not consume a charge.
  - Rank 5: Increases the chance to apply Poisons to your target by 10%, and gives Poison applications a 50% chance to not consume a charge.
  - Classic (5 ranks):
    - Rank 1: Increases the chance to apply poisons to your target by 2%.
    - Rank 2: Increases the chance to apply poisons to your target by 4%.
    - Rank 3: Increases the chance to apply poisons to your target by 6%.
    - Rank 4: Increases the chance to apply poisons to your target by 8%.
    - Rank 5: Increases the chance to apply poisons to your target by 10%.
  - Note: Now also lets Poison applications skip consuming a charge. Ranks 2 to 5 extrapolated.

#### Row 5 (20 points)

- **Vigor** (2 ranks, column 1) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Increases your maximum Energy by 5.
  - Rank 2: Increases your maximum Energy by 10.
  - Classic: Increases your maximum Energy by 10.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Mutilate** (1 rank, column 2) [NEW]
  - Cost: 60 Energy, Melee Range, Instant
  - Instantly attacks with both weapons for 75% weapon damage plus an additional 13 with each weapon. Damage increased by 20% against Poisoned targets. Awards 2 Combo Points.
  - Note: 60 Energy, melee range, instant.
- **Improved Kidney Shot** (2 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Enemies Stunned by your Kidney Shot ability take 5% increased damage from your poisons and attacks.
  - Rank 2: Enemies Stunned by your Kidney Shot ability take 10% increased damage from your poisons and attacks.
  - Classic (3 ranks):
    - Rank 1: While affected by your Kidney Shot ability, the target receives an additional 3% damage from all sources.
    - Rank 2: While affected by your Kidney Shot ability, the target receives an additional 6% damage from all sources.
    - Rank 3: While affected by your Kidney Shot ability, the target receives an additional 9% damage from all sources.
  - Note: Two ranks now, rank 2 extrapolated.

#### Row 6 (25 points)

- **Seal Fate** (5 ranks, column 3) [unchanged]
  - Rank 1: Your critical strikes from abilities that add combo points  have a 20% chance to add an additional combo point.
  - Rank 2: Your critical strikes from abilities that add combo points  have a 40% chance to add an additional combo point.
  - Rank 3: Your critical strikes from abilities that add combo points  have a 60% chance to add an additional combo point.
  - Rank 4: Your critical strikes from abilities that add combo points  have a 80% chance to add an additional combo point.
  - Rank 5: Your critical strikes from abilities that add combo points  have a 100% chance to add an additional combo point.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.

#### Row 7 (30 points)

- **Venom** (1 rank, column 2) [NEW]
  - Requires: Mutilate (1/1)
  - Cost: 25 Energy, 1 to 5 Combo Points, Instant
  - Finishing move that increases the damage of your Poisons by 30% and your chance to apply Poisons by 10%. Lasts longer per combo point:
   1 point: 9 seconds
   2 points: 12 seconds
   3 points: 15 seconds
   4 points: 18 seconds
   5 points: 21 seconds
  - Note: 25 Energy, 1 to 5 Combo Points, instant. Requires Mutilate.

### Combat

17 talents, 3 new. 31-point talent: Adrenaline Rush.

#### Row 1 (0 points)

- **Improved Eviscerate** (3 ranks, column 1) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Increases the damage done by your Eviscerate ability by 7%.
  - Rank 2: Increases the damage done by your Eviscerate ability by 10%.
  - Rank 3: Increases the damage done by your Eviscerate ability by 15%.
  - Classic (3 ranks):
    - Rank 1: Increases the damage done by your Eviscerate ability by 5%.
    - Rank 2: Increases the damage done by your Eviscerate ability by 10%.
    - Rank 3: Increases the damage done by your Eviscerate ability by 15%.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Improved Sinister Strike** (2 ranks, column 2) [unchanged]
  - Rank 1: Reduces the Energy cost of your Sinister Strike ability by 3.
  - Rank 2: Reduces the Energy cost of your Sinister Strike ability by 5.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Lightning Reflexes** (5 ranks, column 3) [unchanged]
  - Rank 1: Increases your Dodge chance by 1%.
  - Rank 2: Increases your Dodge chance by 2%.
  - Rank 3: Increases your Dodge chance by 3%.
  - Rank 4: Increases your Dodge chance by 4%.
  - Rank 5: Increases your Dodge chance by 5%.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.

#### Row 2 (5 points)

- **Puncturing Wounds** (3 ranks, column 1) [NEW] [ranks 2+ unverified]
  - Rank 1: Increases the critical strike chance of your Backstab by 10% and your Mutilate by 5%, and gives Backstab a 15% chance to add an additional Combo Point.
  - Rank 2: Increases the critical strike chance of your Backstab by 20% and your Mutilate by 10%, and gives Backstab a 30% chance to add an additional Combo Point.
  - Rank 3: Increases the critical strike chance of your Backstab by 30% and your Mutilate by 15%, and gives Backstab a 45% chance to add an additional Combo Point.
  - Note: Replaces Improved Backstab. Ranks 2 and 3 extrapolated.
- **Deflection** (3 ranks, column 2) [CHANGED] [ranks 2+ unverified]
  - Requires: Improved Sinister Strike (2/2)
  - Rank 1: Increases your Parry chance by 2%.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Increases your Parry chance by 3%.
  - Classic (5 ranks):
    - Rank 1: Increases your Parry chance by 1%.
    - Rank 2: Increases your Parry chance by 2%.
    - Rank 3: Increases your Parry chance by 3%.
    - Rank 4: Increases your Parry chance by 4%.
    - Rank 5: Increases your Parry chance by 5%.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Precision** (3 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Increases your chance to hit with all attacks and Poisons by 1%.
  - Rank 2: Increases your chance to hit with all attacks and Poisons by 2%.
  - Rank 3: Increases your chance to hit with all attacks and Poisons by 3%.
  - Classic (5 ranks):
    - Rank 1: Increases your chance to hit with melee weapons by 1%.
    - Rank 2: Increases your chance to hit with melee weapons by 2%.
    - Rank 3: Increases your chance to hit with melee weapons by 3%.
    - Rank 4: Increases your chance to hit with melee weapons by 4%.
    - Rank 5: Increases your chance to hit with melee weapons by 5%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 3 (10 points)

- **Endurance** (2 ranks, column 1) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Reduces the cooldown of your Sprint and Evasion abilities by 30%.
  - Rank 2: Reduces the cooldown of your Sprint and Evasion abilities by 60%.
  - Classic (2 ranks):
    - Rank 1: Reduces the cooldown of your Sprint and Evasion abilities by 45 sec.
    - Rank 2: Reduces the cooldown of your Sprint and Evasion abilities by 1.5 min.
  - Note: Percentage cooldown reduction now. Rank 2 extrapolated.
- **Riposte** (1 rank, column 2) [unchanged]
  - Requires: Deflection (3/3)
  - Cost: 10 Energy, Melee Range, Instant, 6 sec cooldown
  - A strike that becomes active after parrying an opponent's attack.  This attack deals 150% weapon damage and disarms the target for 6 sec.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Improved Sprint** (2 ranks, column 4) [unchanged]
  - Rank 1: Gives a 50% chance to remove all movement impairing effects when you activate your Sprint ability.
  - Rank 2: Gives a 100% chance to remove all movement impairing effects when you activate your Sprint ability.

#### Row 4 (15 points)

- **Improved Kick** (2 ranks, column 1) [unchanged]
  - Rank 1: Gives your Kick ability a 50% chance to silence the target for 2 sec.
  - Rank 2: Gives your Kick ability a 100% chance to silence the target for 2 sec.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Restless Blades** (1 rank, column 2) [NEW]
  - Your damaging finishing moves reduce the remaining cooldown of your Adrenaline Rush, Blade Flurry, Evasion, Sprint, and Vanish abilities by 2 sec per combo point.
  - Note: Placed from the third-party dataset, not yet verified in footage by us.
- **Dual Wield Specialization** (5 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Since the November 2 rework 2 ranks: 25/50% in client 71309, 50/100% after hotfix push 114623 (live Dec 7, not in Blizzard's post; trait curve 128136). The rank lines below are the older tooltip.
  - Requires: Precision (5/3)
  - Rank 1: Increases the damage done by your off-hand weapon by 5%.
  - Rank 2: Increases the damage done by your off-hand weapon by 10%.
  - Rank 3: Increases the damage done by your off-hand weapon by 15%.
  - Rank 4: Increases the damage done by your off-hand weapon by 20%.
  - Rank 5: Increases the damage done by your off-hand weapon by 25%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage done by your offhand weapon by 10%.
    - Rank 2: Increases the damage done by your offhand weapon by 20%.
    - Rank 3: Increases the damage done by your offhand weapon by 30%.
    - Rank 4: Increases the damage done by your offhand weapon by 40%.
    - Rank 5: Increases the damage done by your offhand weapon by 50%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 5 (20 points)

- **Blade Flurry** (1 rank, column 2) [unchanged]
  - Requires: Restless Blades (1/1)
  - Cost: 25 Energy, Instant, 2 min cooldown
  - Increases your melee attack speed by 20% and your melee attacks strike an additional nearby opponent. Lasts 15 sec.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Hack and Slash** (5 ranks, column 3) [NEW] [ranks 2+ unverified]
  - Rank 1: Gives your melee weapon attacks a benefit depending on the weapon. Axe/Sword: Your successful melee attacks have a 1% chance to trigger an extra attack on the target. Dagger/Fist: Increases your critical strike chance by 1%. Mace: Your attacks ignore 3% of your target's armor.
  - Rank 2: Gives your melee weapon attacks a benefit depending on the weapon. Axe/Sword: Your successful melee attacks have a 2% chance to trigger an extra attack on the target. Dagger/Fist: Increases your critical strike chance by 2%. Mace: Your attacks ignore 6% of your target's armor.
  - Rank 3: Gives your melee weapon attacks a benefit depending on the weapon. Axe/Sword: Your successful melee attacks have a 3% chance to trigger an extra attack on the target. Dagger/Fist: Increases your critical strike chance by 3%. Mace: Your attacks ignore 9% of your target's armor.
  - Rank 4: Gives your melee weapon attacks a benefit depending on the weapon. Axe/Sword: Your successful melee attacks have a 4% chance to trigger an extra attack on the target. Dagger/Fist: Increases your critical strike chance by 4%. Mace: Your attacks ignore 12% of your target's armor.
  - Rank 5: Gives your melee weapon attacks a benefit depending on the weapon. Axe/Sword: Your successful melee attacks have a 5% chance to trigger an extra attack on the target. Dagger/Fist: Increases your critical strike chance by 5%. Mace: Your attacks ignore 15% of your target's armor.
  - Note: Replaces the weapon specialization talents. Ranks 2 to 5 extrapolated.

#### Row 6 (25 points)

- **Weapon Expertise** (2 ranks, column 2) [CHANGED] [ranks 2+ unverified]
  - Requires: Blade Flurry (1/1)
  - Rank 1: Reduces the chance for your attacks to be Dodged or Parried by 1%.
  - Rank 2: Reduces the chance for your attacks to be Dodged or Parried by 2%.
  - Classic (2 ranks):
    - Rank 1: Increases your skill with Sword, Fist and Dagger weapons by 3.
    - Rank 2: Increases your skill with Sword, Fist and Dagger weapons by 5.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Aggression** (3 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Requires: Hack and Slash (5/5)
  - Rank 1: Increases the damage of your Sinister Strike, Backstab, and Eviscerate abilities by 2%.
  - Rank 2: Increases the damage of your Sinister Strike, Backstab, and Eviscerate abilities by 4%.
  - Rank 3: Increases the damage of your Sinister Strike, Backstab, and Eviscerate abilities by 6%.
  - Classic (3 ranks):
    - Rank 1: Increases the damage of your Sinister Strike and Eviscerate abilities by 2%.
    - Rank 2: Increases the damage of your Sinister Strike and Eviscerate abilities by 4%.
    - Rank 3: Increases the damage of your Sinister Strike and Eviscerate abilities by 6%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 7 (30 points)

- **Adrenaline Rush** (1 rank, column 2) [unchanged]
  - Cost: Instant, 5 min cooldown
  - Increases your Energy regeneration rate by 100% for 15 sec.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.

### Subtlety

19 talents, 5 new. 31-point talent: Thousand Cuts.

#### Row 1 (0 points)

- **Camouflage** (5 ranks, column 1) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Reduces your speed penalty from your Stealth ability by 3% and reduces its cooldown by 2 sec.
  - Rank 2: Reduces your speed penalty from your Stealth ability by 6% and reduces its cooldown by 4 sec.
  - Rank 3: Reduces your speed penalty from your Stealth ability by 9% and reduces its cooldown by 6 sec.
  - Rank 4: Reduces your speed penalty from your Stealth ability by 12% and reduces its cooldown by 8 sec.
  - Rank 5: Reduces your speed penalty from your Stealth ability by 15% and reduces its cooldown by 10 sec.
  - Classic (5 ranks):
    - Rank 1: Increases your speed while stealthed by 3% and reduces the cooldown of your Stealth ability by 1 sec.
    - Rank 2: Increases your speed while stealthed by 6% and reduces the cooldown of your Stealth ability by 2 sec.
    - Rank 3: Increases your speed while stealthed by 9% and reduces the cooldown of your Stealth ability by 3 sec.
    - Rank 4: Increases your speed while stealthed by 12% and reduces the cooldown of your Stealth ability by 4 sec.
    - Rank 5: Increases your speed while stealthed by 15% and reduces the cooldown of your Stealth ability by 5 sec.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Master of Deception** (3 ranks, column 2) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Reduces the chance enemies have to detect you while in Stealth mode as if you were 1 level higher.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Classic (5 ranks):
    - Rank 1: Reduces the chance enemies have to detect you while in Stealth mode.
    - Rank 2: Reduces the chance enemies have to detect you while in Stealth mode. More effective than Master of Deception (Rank 1).
    - Rank 3: Reduces the chance enemies have to detect you while in Stealth mode. More effective than Master of Deception (Rank 2).
    - Rank 4: Reduces the chance enemies have to detect you while in Stealth mode. More effective than Master of Deception (Rank 3).
    - Rank 5: Reduces the chance enemies have to detect you while in Stealth mode. More effective than Master of Deception (Rank 4).
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Opportunity** (2 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Increases the damage dealt by your Backstab, Garrote, Ambush, and Mutilate abilities by 5%.
  - Rank 2: Increases the damage dealt by your Backstab, Garrote, Ambush, and Mutilate abilities by 10%.
  - Classic (5 ranks):
    - Rank 1: Increases the damage dealt when striking from behind with your Backstab, Garrote, or Ambush abilities by 4%.
    - Rank 2: Increases the damage dealt when striking from behind with your Backstab, Garrote, or Ambush abilities by 8%.
    - Rank 3: Increases the damage dealt when striking from behind with your Backstab, Garrote, or Ambush abilities by 12%.
    - Rank 4: Increases the damage dealt when striking from behind with your Backstab, Garrote, or Ambush abilities by 16%.
    - Rank 5: Increases the damage dealt when striking from behind with your Backstab, Garrote, or Ambush abilities by 20%.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 2 (5 points)

- **Setup** (3 ranks, column 1) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Gives you a 33% chance to add a Combo Point to your target after Dodging an attack or fully resisting a spell.
  - Rank 2: Gives you a 66% chance to add a Combo Point to your target after Dodging an attack or fully resisting a spell.
  - Rank 3: Gives you a 100% chance to add a Combo Point to your target after Dodging an attack or fully resisting a spell.
  - Classic (3 ranks):
    - Rank 1: Gives you a 15% chance to add a combo point to your target after dodging their attack or fully resisting one of their spells.
    - Rank 2: Gives you a 30% chance to add a combo point to your target after dodging their attack or fully resisting one of their spells.
    - Rank 3: Gives you a 45% chance to add a combo point to your target after dodging their attack or fully resisting one of their spells.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Elusiveness** (2 ranks, column 2) [unchanged]
  - Rank 1: Reduces the cooldown of your Vanish and Blind abilities by 45 sec.
  - Rank 2: Reduces the cooldown of your Vanish and Blind abilities by 1.5 min.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.
- **Dirty Tricks** (2 ranks, column 3) [NEW] [ranks 2+ unverified]
  - Rank 1: Reduces the Energy cost of your Sap and Blind abilities by 25%.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Note: Placed from the third-party dataset (rank 1 text only), not yet verified in footage by us.
- **Improved Ambush** (3 ranks, column 4) [unchanged]
  - Rank 1: Increases the critical strike chance of your Ambush ability by 15%.
  - Rank 2: Increases the critical strike chance of your Ambush ability by 30%.
  - Rank 3: Increases the critical strike chance of your Ambush ability by 45%.
  - Note: Text and slot from the third-party dataset, not yet verified in footage by us.

#### Row 3 (10 points)

- **Initiative** (3 ranks, column 1) [CHANGED] [ranks 2+ unverified]
  - Rank 1: Gives you a 33% chance to add an additional combo point to your target when using your Ambush, Garrote, or Cheap Shot ability.
  - Rank 2: Gives you a 66% chance to add an additional combo point to your target when using your Ambush, Garrote, or Cheap Shot ability.
  - Rank 3: Gives you a 100% chance to add an additional combo point to your target when using your Ambush, Garrote, or Cheap Shot ability.
  - Classic (3 ranks):
    - Rank 1: Gives you a 25% chance to add an additional combo point to your target when using your Ambush, Garrote, or Cheap Shot ability.
    - Rank 2: Gives you a 50% chance to add an additional combo point to your target when using your Ambush, Garrote, or Cheap Shot ability.
    - Rank 3: Gives you a 75% chance to add an additional combo point to your target when using your Ambush, Garrote, or Cheap Shot ability.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.
- **Ghostly Strike** (1 rank, column 2) [CHANGED]
  - Cost: 40 Energy, Melee Range, Instant, 20 sec cooldown
  - A strike that deals 125% (180% if a Dagger is equipped in your Main Hand) weapon damage and increases your chance to dodge by 15% for 7 sec. Awards 1 combo point.
  - Classic: A strike that deals 125% weapon damage and increases your chance to dodge by 15% for 7 sec. Awards 1 combo point.
  - Note: 40 Energy, melee range, instant, 20 sec cooldown. Dagger bonus is new.
- **Improved Distract** (2 ranks, column 3) [NEW] [ranks 2+ unverified]
  - Rank 1: Increases the radius of your Distract ability by 3 yds, and further reduces the Stealth detection of distracted enemies as though they were an additional 1 level lower.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Note: Placed from the third-party dataset (rank 1 text only), not yet verified in footage by us.

#### Row 4 (15 points)

- **Heightened Senses** (2 ranks, column 1) [unchanged]
  - Rank 1: Increases your Stealth detection as if you were 1 level higher and reduces your chance to be hit by spells and ranged attacks by 2%.
  - Rank 2: Increases your Stealth detection as if you were 2 levels higher and reduces your chance to be hit by spells and ranged attacks by 4%.
  - Note: Moved up one row.
- **Premeditation** (1 rank, column 2) [CHANGED]
  - Cost: 20 yd range, Instant, 2 min cooldown
  - Adds 2 Combo Points to your target. You must add to or use those combo points within 20 sec or the combo points are lost.
  - Classic: When used, adds 2 combo points to your target. You must add to or use those combo points within 10 sec or the combo points are lost.
  - Note: 20 yd range, instant, 2 min cooldown. No longer the capstone, combo points now last 20 sec.
- **Serrated Blades** (3 ranks, column 3) [CHANGED] [ranks 2+ unverified]
  - Requires: Improved Distract (2/2)
  - Rank 1: Causes your attacks to ignore 3% of your target's Armor and increases the damage dealt by your Rupture ability by 10%.
  - Rank 2: Causes your attacks to ignore 6% of your target's Armor and increases the damage dealt by your Rupture ability by 20%.
  - Rank 3: Causes your attacks to ignore 9% of your target's Armor and increases the damage dealt by your Rupture ability by 30%.
  - Classic (3 ranks):
    - Rank 1: Causes your attacks to ignore 100 of your target's Armor and increases the damage dealt by your Rupture ability by 10%. The amount of Armor reduced increases with your level.
    - Rank 2: Causes your attacks to ignore 200 of your target's Armor and increases the damage dealt by your Rupture ability by 20%. The amount of Armor reduced increases with your level.
    - Rank 3: Causes your attacks to ignore 300 of your target's Armor and increases the damage dealt by your Rupture ability by 30%. The amount of Armor reduced increases with your level.
  - Note: Rank 1 from footage. Ranks 2+ were still Classic text, rewritten from rank 1 with linear scaling. Rank 2+ values not yet seen on camera.

#### Row 5 (20 points)

- **Dirty Deeds** (2 ranks, column 1) [CHANGED] [ranks 2+ unverified]
  - Requires: Heightened Senses (2/2)
  - Rank 1: Reduces the Energy cost of your Cheap Shot and Garrote abilities by 10, and your Garrote ability no longer requires you to be behind your target.
  - Rank 2: Reduces the Energy cost of your Cheap Shot and Garrote abilities by 20, and your Garrote ability no longer requires you to be behind your target.
  - Classic (2 ranks):
    - Rank 1: Reduces the Energy cost of your Cheap Shot and Garrote abilities by 10.
    - Rank 2: Reduces the Energy cost of your Cheap Shot and Garrote abilities by 20.
  - Note: Garrote no longer needs you behind the target. Rank 2 extrapolated.
- **Preparation** (1 rank, column 2) [unchanged]
  - Requires: Premeditation (1/1)
  - Cost: Instant, 10 min cooldown
  - When activated, this ability immediately finishes the cooldown on your other Rogue abilities.
  - Note: Instant, 10 min cooldown.
- **Hemorrhage** (1 rank, column 3) [CHANGED]
  - Requires: Serrated Blades (3/3)
  - Cost: 35 Energy, Melee Range, Instant
  - An instant strike that deals 100% weapon damage (145% if a Dagger is equipped) and causes the target to take 15% increased Rupture damage from the Rogue. Lasts 15 sec. Awards 1 Combo Point.
  - Classic: An instant strike that damages the opponent and causes the target to hemorrhage, increasing any Physical damage dealt to the target by up to 3. Lasts 30 charges or 15 sec. Awards 1 combo point.
  - Note: 35 Energy, melee range, instant. Reworked around Rupture.

#### Row 6 (25 points)

- **Quietus** (5 ranks, column 1) [NEW] [ranks 2+ unverified]
  - Requires: Dirty Deeds (2/2)
  - Rank 1: Your Sinister Strike, Ghostly Strike, and Hemorrhage abilities cause 2% more damage against targets below 35% health.
  - Rank 2: Your Sinister Strike, Ghostly Strike, and Hemorrhage abilities cause 4% more damage against targets below 35% health.
  - Rank 3: Your Sinister Strike, Ghostly Strike, and Hemorrhage abilities cause 6% more damage against targets below 35% health.
  - Rank 4: Your Sinister Strike, Ghostly Strike, and Hemorrhage abilities cause 8% more damage against targets below 35% health.
  - Rank 5: Your Sinister Strike, Ghostly Strike, and Hemorrhage abilities cause 10% more damage against targets below 35% health.
  - Note: Footage shows an arrow from Dirty Deeds into Quietus.
- **Cutthroat** (5 ranks, column 3) [NEW] [ranks 2+ unverified]
  - Requires: Hemorrhage (1/1)
  - Rank 1: Your Backstab has a 3% chance to cause your next Ambush within 10 sec to not require Stealth.
  - Rank 2: Rank 2 values not yet captured from footage.
  - Rank 3: Rank 3 values not yet captured from footage.
  - Rank 4: Rank 4 values not yet captured from footage.
  - Rank 5: Rank 5 values not yet captured from footage.
  - Note: Placed from the third-party dataset (rank 1 text only), not yet verified in footage by us.

#### Row 7 (30 points)

- **Thousand Cuts** (1 rank, column 2) [NEW]
  - Requires: Preparation (1/1)
  - When your Rupture ability deals periodic damage, the Energy cost of your next Hemorrhage or Backstab ability within 10 sec is reduced by 3, stacking up to 5 times.
