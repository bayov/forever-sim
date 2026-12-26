# Feral tank (bear)

The Forever bear as the tank sim runs it: the rules audit of every tank ability and talent, what was fixed
and built, the tests, the rotation template, the synthetic set, the three presets and their numbers, and the
calls for the user. Part of the tank workers' brief (`orchestration/brief_tanks.md`, T1); the tank sim itself
is [tank_sim.md](tank_sim.md).

Code: `sim/druid/bear.go`, `bear_attacks.go`, `barkskin.go`, `swipe.go` and the talents in `talents.go`;
the spec `sim/druid/tank`; tests `sim/druid/tank/bear_rules_test.go` (a test per ability and talent) and
`tank_test.go` (the bench's bear as a whole); the template `tools/rotopt/druid_tank.go`; the set
`tools/database/forever_synthetic_items_druid_tank.go`; the requests `tools/tankbench/req/druid_bear*.json`;
the UI `ui/feral_tank_druid`.

## The shipped presets now (TB8 re-search, 2026-12-21)

**How the shipped presets play (2026-12-22).** Ideal play, every raid buff, each boss at its logs' median kill, the
stand-in healer and no dispels ([What the shipped presets assume](tank_sim.md#what-the-shipped-presets-assume-2026-12-22)).
Barkskin is pressed in the survival replay under 80% health (Balanced, Max survival) or 70% (Max threat). A bear
can't be a Dwarf, so it has no Stoneform button.

Re-searched on Classic's boss crit, the emergency buttons and the measured boss armor
([Re-searched on Classic's boss crit](#re-searched-on-classics-boss-crit-tb8-2026-12-21), below). Where the sections
below disagree with this list, this list wins (`tools/tankbench/req/druid_bear_*.json`; the UI's APLs and talents in
`ui/feral_tank_druid` are unchanged). Talents `-5022233202310212551-055` at Max threat and Balanced and
`-5023133202310212551-055` at Max survival, Night Elf, all unchanged. The rotations are the 2026-12-14 ones below but for
Max survival's Frenzied Regeneration; what is new is Barkskin, which the survival replay now presses
(`tankScoring.barkskinBelow`) instead of the timer, and a few gear picks:

| Preset | New | Score at its own weight, four bosses, 10,000 fights (seed 1 / 2) | Gain |
|---|---|---|---|
| Max threat | Barkskin pressed under 70% health; Cannonball Runner for Chained Essence of Eranikus (a tie) | 2,800.0 → 2,813.5 / 2,799.5 → 2,812.8 | +13.5 ± 0.9 / +13.1 ± 0.9 |
| Balanced (default) | Barkskin pressed under 80% health; Arcanum of Protection on the head for Lesser Arcanum of Tenacity (a tie) | 2,274.5 → 2,311.8 / 2,276.0 → 2,309.0 | +37.0 ± 2.1 / +32.9 ± 1.9 |
| Max survival | Barkskin pressed under 80% health; Frenzied Regeneration from 90 Rage (was 80); Nordrassil's Ward for Myrmidon's Signet; Strength on the neck for Agility | 1,033.8 → 1,120.0 / 1,023.5 → 1,115.5 | +86.4 ± 7.7 / +92.0 ± 6.9 |

The sheets now (tankbench, 1,000 fights): Defense 408 / 400 / 411 and crit left on the table 1.3% / 1.6% / 1.2%
(Max threat / Balanced / Max survival). In the Balanced ranking (four bosses, 1,000 fights, seed 1) Balanced scores
2,314.8, Max survival 2,289.5 and Max threat 2,276.8 at w = 1.

## Re-searched on Classic's boss crit (TB8, 2026-12-21)

Since 2026-12-21 a level 63 boss's white swing crits at Classic's rate, 5.6% less 0.04% a Defense point past 300
([Forever's boss crit](tank_sim.md#forevers-boss-crit)), so Defense to 440 counts in the score again, and a bear can't
push crits off the table any other way. The survival replay presses Barkskin when health falls under
`tankScoring.barkskinBelow` ([Emergency buttons](tank_sim.md#emergency-buttons-2026-12-21)), and the four bosses carry
their measured armor. Each preset was searched again in the order gear, talents, knobs, on the four Hyjal bosses at its
own weight (orchestration/tankheal_logs_plan/tank_behavior.md, TB8); a change was taken only above two errors on both
seeds at 10,000 fights (`abtest`, paired), as on 2026-12-14.

**Gear** (`PHASE=1 SPEC=druid_bear_<preset> tools/rotopt/bis_phase0.sh`, its shortlist measured again under the new
rule; Max threat at `-iters 500 -gear-screen-iters 200 -gear-rank-confirm-iters 2000 -gear-rank-enchant-iters 1000`, its
score being the least noisy). The sheets were at 400 (Balanced), 403 (Max survival) and 408 (Max threat) Defense, with
1.6%, 1.5% and 1.3% crit left on the table. **Defense to 440 doesn't pay for the bear**: the search's capped sets, the
best set it could build on the other side of 440 Defense, lose at every weight, because the Defense pieces give up hit,
expertise, Agility and dodge for it (the shortlist's weights below 440 Defense, Balanced: dodge 6.4 a percent, Defense
1.3 a point):

| Preset | Best set by the weights below 440 Defense | Best by the weights above it | Crossing 440 |
|---|---|---|---|
| Max threat | −60.1 ± 3.9 (434 Defense) | −63.7 ± 4.0 (377) | |
| Balanced | −96.1 ± 8.1 (430) | −76.3 ± 8.0 (427) | |
| Max survival | | −171.7 ± 26.1 (411) | −85.6 ± 27.2 (441) |

What the searches changed, paired at 10,000 on seeds 1 / 2:

- Max survival: **Nordrassil's Ward** (8 Defense, 18 Stamina, 8 Strength, 80 armor) for Myrmidon's Signet, and the
  neck's Strength enchant for Agility: **+33.2 ± 5.3 / +35.5 ± 4.9**. The only Defense piece any search took.
- Balanced: Arcanum of Protection (1% dodge) on the head for Lesser Arcanum of Tenacity (125 armor): +0.4 ± 1.5 /
  +2.0 ± 1.3, a tie the list's own ranking settled; kept as the list has it.
- Max threat: Cannonball Runner for Chained Essence of Eranikus: +0.4 ± 0.9 / −0.8 ± 0.9, a tie; kept as the list has it.

The lists (`ui/feral_tank_druid/bis/level60_phase1_druid_bear_*`) and the gear sets were written by the runs; the
requests took the sets with `tools/dps_report/phase_gear.py --phase 1`.

**Talents** (`rotopt -talent-search -require feralSwiftness`, 500 a candidate, 2,000 to confirm): all three strings
kept.

**Knobs** (`rotopt -template druid_tank`, 1,000 a candidate and 3,000 to confirm, from the shipped knobs with the
button at 70%): every knob kept but Max survival's Frenzied Regeneration. Demoralizing Roar stays where it was: its
line off costs Balanced −31.4 (noise 7.2) and Max survival −86.5 (22.4), and Max threat keeps it off (on: −15.6, 3.4).
Real bears never cast it in the logs (tank_sim.md); the score values it and the presets play ideally, so it stays.
Frenzied Regeneration: Balanced none (every Rage from 10 to 100 loses 21 to 56), Max survival **from 90 Rage, not 80**
(the search's +30.0 with noise 16.9; paired at 10,000 **+25.9 ± 5.4 / +24.5 ± 4.8**, 100 Rage +28.5 ± 6.6 /
+21.4 ± 6.0), Max threat none.

**Barkskin as a button.** The replay's Barkskin, against the 1 min timer, four-boss mean gap (3,000 fights, seed 1):

| Preset | Under 50% | 60% | 70% | 80% | 90% |
|---|---|---|---|---|---|
| Max threat | +10.6 ± 1.5 | +12.2 ± 1.5 | **+13.1 ± 1.5** | +12.6 ± 1.4 | +12.1 ± 1.5 |
| Balanced | +33.3 ± 3.9 | +37.5 ± 3.8 | +39.5 ± 3.7 | **+41.1 ± 3.9** | +40.7 ± 3.9 |
| Max survival | +4.0 ± 13.6 | +15.9 ± 13.6 | +22.2 ± 13.7 | **+23.3 ± 14.2** | +22.6 ± 14.1 |

So every preset takes the button: Max threat at 70%, Balanced and Max survival at 80% (at 10,000 on the final gear,
Max threat +13.2 ± 0.8 / +13.9 ± 0.8, Balanced +36.6 ± 2.2 / +31.0 ± 2.0, Max survival +27.2 ± 7.4 / +32.0 ± 7.1).
TB6's table had Max survival keeping the timer (−1.7 ± 26.0 at 50%, 200 fights a boss); at 3,000 the 50% button is
about even and the higher thresholds win. A threshold this high means pressing Barkskin soon after it comes back, in
a bad stretch; the replay's button costs no global cooldown in the live run, a small bias for it (the timer's GCD freed
is worth 7 to 52 SafeDPS a boss at Balanced, a few points of score past the threat curve's knee; an estimate). The
requests keep the timer line in their APLs, as the UI's do: the bench never casts it while the button is set, and a sim
without the replay (the UI) still uses Barkskin on its timer.

**TestForeverBear** (`sim/druid/tank/tank_test.go`) failed since the re-tune of 2026-12-14 put Demoralizing Roar back
into Balanced: it still wanted no Roar, as Balanced had from 2026-11-25. It now checks that the bear keeps its own Roar
up (over 80% of the fight).

## The re-tune of 2026-12-14

Superseded by the list above where they differ. Max threat and Balanced were re-searched on the final objective; the method and gains are in [The re-tune of 2026-12-14](tank_sim.md#the-re-tune-of-2026-12-14). Scores below the re-tune were measured on the old objective (a hard threat ceiling of 1,150, a DPS slot of 900, healing needed on the flat stream); the model now is the [threat curve](tank_sim.md#the-threat-curve) f(x) = E[min(x, D)], a DPS slot of 1,030 and [healing needed on the reactive shape](tank_sim.md#healing-needed-on-the-reactive-shape) (k95 times the mean stand-in rate), so old scores and healing-needed figures in this file are not comparable with today's.
The sections below are the history. Where one disagrees with this table, this table wins. The talents are `-5022233202310212551-055`
at Max threat and Balanced and `-5023133202310212551-055` at Max survival, all unchanged, Night Elf.

| Preset | Rotation | Re-tune gain (seed 1 / 2) |
|---|---|---|
| Max threat | Barkskin on cooldown from 20 s in (new); Lacerate kept up from 5 s left (new); Maul from 65 Rage (was 20); Enrage under 80 Rage (was 70) | +34.3 / +31.0 |
| Balanced (default) | Demoralizing Roar kept up (refreshed under 3 s left); no Frenzied Regeneration (it was cast at 100 Rage) | +51.8 / +46.3 |
| Max survival | unchanged (the same rotation) | none |

Balanced went from 1,934 to 1,977 in the Balanced ranking. The Frenzied Regeneration line, the Roar choices and the
Maul and Enrage Rage knobs in the history are superseded where they differ.

## After the 70753 update (2026-11-04)

The audit below was made on client 1.60.1.70753 already (its talent trees, Lacerate a row 4 talent with
its two new ranks, Primal Bite row 7 with three ranks and Leader of the Pack before it, came in with the
10-30 hotfix). Client 70755's spell tables are 70753's, and no hotfix push since (through 113483, all
rogue) touches a druid row. What moved for the bear is the November 2 notes, modelled under Forever at the
notes' value (standards 37, notes-only, `orchestration/round_70753/druid.md`):

- **Bear and Dire Bear Form threat 115%** (was 50%; 21178 still says 50): x2.15 (`bearFormThreatMultiplierNov2`,
  the orchestrator's change). It is applied once, on the form's aura: the threat tests read x2.15 on the
  form, Maul, Primal Bite and Demoralizing Roar.
- **Rend and Tear 3% a point** (was 2%; master's druid round): it raises the bear's Maul, Swipe, Primal
  Bite, Lacerate's hit and its ticks too. The tests read 1.15 at 5/5.
- **SafeDPS's reference member** makes 1 threat a point of damage (Salvation is gone; it was 0.7). Against
  the form's x2.15 / 1.5 = x1.43 that is a wash by design: the notes raised the form "to compensate for
  Blessing of Salvation being removed", and 1 / 0.7 is x1.43 too.
- The races' base stats (A2): the Night Elf bear has 3 Agility more and 1 Stamina less.
- The merge kept nothing twice: the bear's files took master's threat and Rend and Tear lines and nothing
  else (`git diff` of `sim/druid` since the pause). Two golden lines per DPS spec (the tank set's AllItems
  lines) kept their pre-round values and moved by the round's own factor (Feral x1.20, Balance x1.07).

**What it moved** (Balanced, the pre-update Balanced rotation and build, mean of the six scoring encounters,
3,000 iterations, the same seeds): **1,736.2 before, 1,833.6 after (+97.4)**, the 3% Rend and Tear and
the race stats; the threat change and the reference member's cancel.

## Rules audit (2026-11-03)

Against Forever's newest client, **1.60.1.70753** with its hotfix rows (`tools/sources/wago.py fetch
1.60.1.70753+hf`; 70753 writes the October 30 hotfix into the tables, and no hotfix row since touches a bear
spell), the talent rows and their trait curves (TraitDefinitionEffectPoints, CurvePoint), SkillLineAbility
for what a druid can learn, and the patch notes in `orchestration/update_ledger.md`. Tiers as the brief:
**T1** the client, **T2** wowsims/forever's in-game measurements and logs (github.com/wowsims/forever,
read at c7eafc85cd), **T3** Classic's (Era client, vmangos), **A** an assumption no source confirms (it's in
the calls at the end). The tooltip alone is never a source for a number the effect rows don't carry.

### Form and passives

| What | Client (T1) | Sim | Verdict |
|---|---|---|---|
| Dire Bear Form (9634, passive 9635), from 40 | armor from items +360% (aura 142 misc 1, also an aura 466 row of 360), health 600 + 32 a level (1,240 at 60), attack power 120 + 3 a level (180), 55% of base mana, GCD | the same; health takes the Tauren's 5% | right, tested |
| Bear Form (5487, passive 1178), 10 to 39 | +180%, 20 + 18 a level, 30 + 3 a level | the same | right, tested |
| Bear threat (Bear Form (Passive2) 21178) | A_MOD_THREAT 50 on every school: x1.5 (70753 and 70755 unchanged). The November 2 notes: "Threat bonus increased from 50% to 115%", for Salvation's removal | x2.15 under Forever (`bearFormThreatMultiplierNov2`) | notes-only (standards 37), tested (the form, Maul, Primal Bite, Roar; `TestForeverBearFormThreat`) |
| Bear swing | SpellShapeshiftForm 8: 2,500 ms, DamageVariance 0.4 | the weapon's DPS at 2.5 sec, 20% either side, the enchant's and stone's flat damage on top (T2: wowsims/forever b5d2e0b992) | right, tested |
| Rage from the swing | not in the client | the two-hander's 4.5 a second of swing whatever the weapon (T2: their log, 11.25 a 2.5 sec swing; standards 21), a crit twice that (T1: the October 8 notes, Bear and Dire Bear Form crit Rage 100%) | **was Classic's Rage from damage (13.2 for two swings at +0 attack power, 48.0 at +3,000), crits not doubled** (tank_mechanics-20261104-7) | fixed 2026-11-04, tested (TestBearWhiteHitRage) |
| Rage from damage taken | not in the client | standards 21's rule (engine) | engine's |
| The shift into Bear Form | Rage starts at 0 in the form (T2: their forms.go) | **was missing**: now a cast of Bear Form (also from Bear Form) spends the Rage and Furor adds its 10 | fixed, tested |
| Omen of Clarity (16864, baseline from 20) | Clearcasting 16870's class mask takes in Maul and Swipe (0x800), Demoralizing Roar (0x8), Bash (0x2000), Primal Bite and Lacerate (word 1 0x40, 0x100) | **the bear's attacks had no Omen flag, so a proc in Bear Form did nothing**; now they're free under it and use it up (Maul as it lands, since it's the swing) | fixed, tested |
| Omen's rate | the server's | 2 a minute at the swing speed (the cat's rule): 8.3% a 2.5 sec swing, 10 sec cooldown | A (the cat's rule, T2 for the cat) |

### Abilities

| Ability | Client (T1) | Sim | Verdict |
|---|---|---|---|
| Maul rank 7 (9881, 58) | weapon damage + 128, 15 Rage, next swing, 80% back on a miss (Attributes_1 0x8000000), no threat effect | the same; threat its damage x1.2, then the form's x2.15, under Forever (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: 1.2, "was 1.75"; the sim had x1 before) | notes-only, tested |
| Swipe rank 5 (9908, 54) | 83 to 3 enemies, 20 Rage, no refund, no threat effect | 83 + 3% of attack power (T1: the post 4 development notes; wowsims/forever's tester fit, PR #149, agrees) | right, tested; the 3% is T1, notes-only |
| Demoralizing Roar rank 5 (9898, 52) | -193 - 1.4 a level attack power (204 at 60) for 30 sec, 10 Rage, effect 1 THREAT 42 + 0.8 a level (48.4 at 60) | the same, x2.15 | right, tested |
| Enrage (5229, 12) | effect 1: 10 Rage at once; effect 0: 2 Rage a second for 10 sec; 1 min cooldown, no GCD; the armor cut is a dummy (effect 3) the server runs; the tooltip says 27% in Bear Form, 16% in Dire Bear Form; 25503 (no form) has -26% armor | 10 + 20 Rage, armor from items x0.84 in Dire Bear Form (x0.73 in Bear Form). **It lost its tenth tick** to the aura's expiry (28 Rage, not 30) | fixed, tested; the 16% is a call |
| Frenzied Regeneration (22842, 36; Forever's only rank) | 10 sec, effect 0 periodic 1 sec, "up to 10 Rage a second, each into $s1% health" with s1 1; 3 min cooldown, GCD | 1% of max health a point of Rage (T2 reads it the same) **lost its tenth tick** the same way | fixed, tested |
| Lacerate (talent; 1328617 at 25, 1328616 at 34, 414644 at 42, 1235826 at 50, 1235827 at 58) | ticks of 4 / 6 / 10 / 12 / 15 a stack every 3 sec for 15 sec, 5 stacks, effect 1 "10% weapon damage a stack already on" (in game a stack after the cast, so 1:2:3:4:5 and a first hit of 10%: wowsims/forever EV-0040, in the sim since 2026-11-25), 15 Rage, refund on a miss, no threat effect | **ranks 1 and 2 were missing** (no Lacerate under 42); Rend and Tear **didn't raise its ticks** (it does Rake's and Rip's, and wowsims/forever's Lacerate's). Under Forever from Dec 7 (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7): 20% weapon damage a stack (was 10%), threat x1.5 on the hit and x2.3 on the ticks before the form's (were 10/3, EV-0034, EV-0037) | fixed, tested; Dec 7 values notes-only |
| Primal Bite (talent; SkillLineAbility: 407995 at 40, 1238069 at 50, 1238070 at 60) | weapon damage + 42 / 62 / 77, 20 Rage, 6 sec cooldown, refund on a miss, no threat effect; the development notes (post 4, client 70170): "Threat generated by this ability has been roughly doubled" | **was 26 / 38 / 59 / 77 at 25 / 36 / 48 / 60, and 1238073 at 60**, a row no trainer or talent teaches (the 77 is the same); **its threat was the damage's only** until 2026-11-04 (tank_mechanics-20261104-2); then 3x (EV-0034); from Dec 7 2.1x (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7, "was 3"), then the form's 2.15x, under Forever (notes-only, standards 41) | fixed, tested |
| Barkskin (22812, 44) | 20% less **Physical** damage taken (aura 87, school 1) for **15 sec**, 1 min cooldown, the GCD, no cost, no shapeshift row (cast in any form) | was WotLK's: 20% of all damage for 12 sec, off the GCD, stopping auto attack, and never registered | fixed (rewritten), tested |
| Bash (5211 at 14, 6798 at 30, 8983 at 46) | a 2 / 3 / 4 sec stun, 10 Rage, 1 min cooldown, GCD, a melee attack with a refund, no damage or threat | **was missing**: added (raid bosses can't be stunned, so it scores nothing) | added, tested |
| Growl (6795), Challenging Roar (5209) | taunts: Growl's effect 114 (attack me) on an 8 sec cooldown; Challenging Roar 6 sec, 10 min, 15 Rage | not simmed | rightly nothing: the scoring fights have one tank on the boss (tank swaps are the engine's, `Target.tank_swap_seconds`), and a taunt adds no threat when the tank is already on top |
| Feral Charge (Bear) (16979 / talent 1238122) | charge, 5 Rage, 15 sec | not simmed | rightly nothing: the bench's bear starts in melee range |
| Faerie Fire (Feral) | none under Forever (16857, 17390 to 17392 have no client rows; the cat casts the caster one, free in form) | not cast by the bear | the raid's Faerie Fire is on the boss; the bear's threat from it is 0 (its E_THREAT has base 0, T2 51f0e9e08f) |
| Leader of the Pack (17007, aura 24932) | 3% crit of every kind (aura 290) for the party or raid in the feral forms | the raid buff, set by the bear in Bear Form | right, tested (it doesn't stack with Moonkin Aura, the user's ruling) |

### Talents a bear can reach

| Talent | Client (T1, the trait curves) | Sim | Verdict |
|---|---|---|---|
| Ferocity 5 | -1 Rage a point off Maul, Swipe (0x800) and Primal Bite (word 1 0x40) | the same | right, tested |
| Furor 5 | 20% a point to gain 10 Rage (17057) on a shift into the bear forms | **the bear half was missing** | added, tested (0, 40% and 100%) |
| Feral Swiftness 2 | 2% dodge a point (aura 49, no form row: always) | in the bear forms (the bear never leaves them) | right, tested |
| Feral Instinct 3 | 10% Swipe damage a point (word 1 0x100000) | the same | right, tested |
| Brutal Impact 2 | 0.5 sec more stun and 15 sec less Bash cooldown a point | with Bash | added, tested |
| Thick Hide 3 | dummies: 1 base armor a level a point (curve 1 / 2 / 3, measured 30 / 60 / 90 at 30, T2), and 0.67 / 1.33 / 2.00 base armor a point of Defense past five times the level (effect 0's curve 67 / 133 / 200, over 100), both raised by the form | the same, the Defense part read when the form comes up; under Forever from Dec 7 the Defense part is 1 / 2 / 3 a point (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: "armor per level increased to 1/2/3 (was 0.66/1.33/2)", read as the Defense curve, since the base part was 1 / 2 / 3 already) | tested; the Dec 7 reading is a call (notes.md Need to Verify) |
| Shredding Attacks 3 | -1 Rage a point off Lacerate (effect 1, -10 tenths) | the same | right, tested |
| Savage Fury 2 | 5% a point on Claw, Rake, Shred, Maul and Swipe (mask 0x9800) | the same | right, tested |
| Sharpened Claws 2 | 3% crit a point in the feral forms | the same | right, tested |
| Predatory Strikes 3 | 50% of the level as attack power a point in the feral forms | the same | right, tested |
| Lacerate, Primal Bite | the spells above | | |
| Blood Frenzy 2 | 50% a point to gain 5 Rage (16959) on a crit in the bear forms (ProcTypeMask melee) | the same | right, tested |
| Leader of the Pack | above | | |
| Natural Instinct 2 | 10% a point more crit damage bonus on 1223242's mask: word 0 0x839800 (Maul and Swipe's 0x800 among them), word 1 0x540 (Primal Bite, Lacerate, Rake) | **covered only the cat's attacks** | fixed, tested |
| Rend and Tear 5 (column 1 since 70753) | 2% a point on the melee abilities against a bleeding target (a dummy; the tree still says 2%). The November 2 notes: 3 / 6 / 9 / 12 / 15% | 3% a point under Forever, on Maul, Swipe, Primal Bite, Lacerate's hit and its ticks; Lacerate's bleed counts | the percent notes-only (standards 37); tested (the ticks T2) |
| Natural Reaction 5 | 1% dodge a point; 20% a point to gain 5 Rage (417053) on a dodge | the same; 2% dodge a point under Forever from Dec 7 (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7) | right, tested in a whole fight (5 Rage a dodge at 5/5) |
| Heart of the Wild 5 (Restoration) | 4% Stamina a point in the bear forms | the same | right, tested |
| Naturalist 5 (Restoration) | 2% damage a point | the same | right, tested |
| Natural Shapeshifter 3 (Restoration) | 10% a point off the shapeshifts' mana | the same | right (the prepull shift's mana) |
| Nature's Majesty 2, Nature's Reach 2 (Balance) | 2% crit / hit a point | the same (the cat's audit) | right |

### Idols

| Idol | Client (T1) | Sim | Verdict |
|---|---|---|---|
| Idol of Brutality (23198, Stratholme) | 28855: -20 tenths (2 Rage) off Maul and Swipe; 1.12's tooltip said 3 | **was a stub ("implemented in maul.go")** | added, tested |
| Enraged Idol (272428, Forever) | 1291060: +10 tenths on Enrage's effect 0, so 3 Rage a tick, 10 more in all | missing | added, tested |
| Idol of the Ursine Twins (279251, Forever, crafted) | 1306483: a Lacerate that lands resets Primal Bite 10% of the time | missing | added, tested |

### Assumptions that stay (calls at the end)

- **Superseded for Maul, Lacerate and Primal Bite by Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7**: Maul x1.2, Lacerate's hit x1.5 and ticks
  x2.3, Primal Bite x2.1, each before the form's. Swipe still has none. The old call: no threat beyond the form's 2.15x for Maul, Swipe and Lacerate, and Primal Bite's 2x from the notes
  ("roughly doubled", post 4, client 70170; the first audit missed it, tank_mechanics-20261104-2). No row
  states any of them and their tooltips' "high amount of threat" isn't a number; wowsims/forever (T2) also gives damage only
  (their TODOs say "in game research needed"). Classic's Maul and Swipe had 1.75x on top (T3, a server
  table, not the client).
- **Enrage's armor cut** at the tooltip's 16% of armor from items in Dire Bear Form: the client's only
  number is 25503's 26% (on no form), and wowsims/forever reads the tooltip too.
- **Omen of Clarity's rate in Bear Form**, the cat's 2 a minute at the swing speed.

## What the tests check

`sim/druid/tank/bear_rules_test.go` builds a level 60 bear with only what each test checks (a chest and the
two-hander, a level 63 target with no armor, exact damage), casts by hand and reads every result; its chest's
item effect records the results, since an aura can't be added once the sim is built. Each test fails when its
mechanic breaks: each compares the sim's result with the client's number, not with the code's (the tenth
Enrage and Frenzied Regeneration tick were found by them).

- **Form**: Dire Bear Form's health, attack power, armor x4.6 from items and threat x2.15 (on against
  cancelled); Bear Form at 30.
- **Every ability**: Maul (queued, struck in the swing's place, damage range +128, threat 2.15x, cost with
  Ferocity and the idol), Swipe (83 + 3% of attack power, 3 of 4 targets, 20 Rage, Feral Instinct and Savage
  Fury, the idol), Demoralizing Roar (204 attack power, 30 sec, both targets, 10 Rage, 48.4 x 2.15 threat),
  Lacerate (ranks by level, 15 Rage, stacks to 5, the hit by stacks, 5 ticks of 75 at 5 stacks, Shredding
  Attacks, Rend and Tear on the ticks), Primal Bite (ranks by level, damage +77, 20 Rage, 6 sec, threat,
  the refund on a miss, Ferocity), Enrage (10 at once, 30 in all, 40 with the idol, armor x0.84, no GCD, 1
  min), Frenzied Regeneration (10 Rage a second into 1% of health each), Barkskin (Physical only, 15 sec,
  1 min, GCD, in form), Bash (rank, cost, cooldown, stun, Brutal Impact), the shift (Rage to 0, Furor's 10
  at 0 / 2 / 5 points, its 40% at 2/5), Clearcasting on every bear attack and Maul, Omen procs in form.
- **Every talent's stats**: Feral Swiftness, Natural Reaction, Sharpened Claws, Predatory Strikes, Leader of
  the Pack, Heart of the Wild, Thick Hide with Defense; **damage**: Savage Fury, Naturalist, Rend and Tear,
  Natural Instinct; **Rage**: Blood Frenzy (every crit), Natural Reaction (every dodge, a whole fight).
- **Items**: the three idols and the armor trinket.
- `TestForeverBear` runs the bench's bear: the sheet, its rotation's casts, its own Roar, a tank score.

## Rotation (`tools/rotopt/druid_tank.go`)

The knobs are what a bear decides: Demoralizing Roar's refresh, Primal Bite on cooldown, Lacerate (kept at 5,
or the filler too) and its refresh, Swipe as a filler, Maul's Rage threshold and whether it leaves Primal
Bite its Rage, Enrage (before the pull at a chosen time, in the fight under a Rage, both), a shift before
the pull for Furor, Barkskin on its timer (ahead of the attacks or as the filler, from a time), Frenzied
Regeneration at a Rage, and the armor trinket. Nothing reads the bear's health. The bear keeps its own
Demoralizing Roar up (`tankscore.OwnDebuffs` drops the raid's Roar and Shout).

What round 1's searches found (round 2's changes are under "Presets"; the details per preset there):

- **The opener is most of SafeDPS.** SafeDPS is each fight's lowest moment for a reference DPS, and that is
  the pull, so what the bear has in its first seconds counts far over the rest: a shift into Dire Bear Form
  1.5 sec before the pull (+62 at Balanced even with Furor at 0, since the engine counts the mana that
  Judgement of Wisdom gives back as threat; +90 with Furor; measured when that threat was multiplied by the bear's
  2.15. Round 3, at 0.5 a mana flat: +25.5 at Balanced, +25.6 at Max threat, +22.0 at Max survival, all of it
  through Judgement of Wisdom, since without the debuff the shift is worth exactly 0), Enrage 1 sec before the pull in round 1 (its Rage at the
  pull, its armor cut over the first 9 sec; round 2's presets cast it in the fight instead; earlier, the Mighty Rage Potion at the pull runs into the 100
  Rage cap), the on-use Strength trinket at the pull (+166 over the armor trinket), and the Night Elf's
  Elune's Light (+172 over the Tauren after the update).
- **Barkskin on its timer, as the filler** (after Primal Bite and Lacerate's keep-up): +159 at Balanced.
  Ahead of the attacks it costs the opener's GCD (-145).
- **Lacerate is the filler** (to 5 stacks, refreshed under 4 sec, then cast whenever the GCD is free) and
  Primal Bite goes on cooldown; Maul at 30 Rage (20, and 10 at Max survival, in round 2). Swipe never beats
  Lacerate on one target. Frenzied Regeneration on a timer lost at every weight in round 1; at 100 Rage it
  fires once, at the pull's Rage peak, and round 2's Balanced keeps it there; Max survival takes it at 70 Rage
  since 2026-11-12 (Max survival re-searched, below).
- **Demoralizing Roar below Lacerate's keep-up line** (round 2, `roarAfterLacerate`): ahead of the attacks it
  took the pull's first GCD and 10 Rage, about +200 at every weight (tank_rotations-20261104-1).

## Gear (`tools/database/forever_synthetic_items_druid_tank.go`)

Standards 36's bear row: physical archetype (3 lines a piece, the cat's budgets), the feral two-hander at
0.90 x L(76), 729.5 weighted points against 729.3. The row's small shares (Intellect, crit, attack and spell
power, 4.8 points) went to the rest in proportion. Hit by the tank objective: the Flask of Natural Accuracy
(5% hit) is the best flask (Balanced: +105 over the Titans; with the gear's hit at 8%, +35 over Natural
Aggression; Max survival likewise, Max threat a tie with Aggression), so the set carries 3% and its 1.6%
over the 8% cap went into Agility (+43, against +27 for Defense and +18 for Stamina). 254 Stamina, 164
Agility, 125 Strength, 105 Defense, 3% hit (after tank_gear-20261104-4: the chest +1 Stamina, 3 Stamina to Strength).

- **Trinkets**: the tank stat trinket (23 Defense and 1% dodge, 46.5 weighted, 1.3% over 1b's 45.9 since no
  whole Defense and dodge fall in the 1% band) and, of standards 36's two on-use kinds, the cat's Strength
  on-use (165 Strength for 20 sec every 2 min). The defensive kind (990815, 1,665 bonus armor, made for the
  comparison) scores 166 lower at Balanced and lower at every weight: its armor never touches healing needed
  (the bad moments come later in a fight), while the Strength lifts the opener's threat.
- **Idol**: Idol of the Ursine Twins, then Idol of Brutality (-19) and Enraged Idol (-36).
- **Enchants, round 3** (tank_fairness-20261104-8, tank_gear-20261104-3 (b) and -7; every slot's alternatives
  at each preset's weight, paired abtest, 3,000 iterations on seed 1, each gain confirmed on the disjoint seed 2
  and the close ones at 10,000 on seeds 3 and 4; raw output in `orchestration/tank_handoff/druid/round3/`).
  Diffs are the alternative against the round-2 enchant, Max threat / Balanced / Max survival:

  | Slot (worn) | Alternative | w=1/3 | w=1 | w=3 | Verdict |
  |---|---|---|---|---|---|
  | Wrist (Superior Stamina 1886) | **Superior Deflection 1248665** (Defense +9) | +5.2 +- 1.9 | +4.3 +- 4.6; seed 2 +8.6 +- 5.2; **10k +6.1 +- 2.7** | +12.4 +- 13.9; seed 2 +20.3 +- 14.7; **10k +23.9 +- 7.3** | **Balanced and Max survival** |
  | | Superior Strength 1885 | **+15.1 +- 0.4** (seed 2 +15.1 +- 0.3) | +4.5 +- 1.1; 10k +4.3 +- 0.7 | -35.0 +- 3.7 | **Max threat** |
  | | Superior Agility 1248599 | +11.5 +- 1.6 (-4.9, -3.0 against Strength) | +7.1 +- 4.2; 10k +10.0 +- 2.4 (+2.8 +- 1.8 over Deflection, a tie) | -5.1 +- 12.6 | tie with Deflection at Balanced, so the tank one |
  | Back (Agility 1219587) | Superior Defense 1889 (+70 armor) | -4.6 +- 1.1; seed 2 -6.9 +- 1.2 | -9.3 +- 3.0; seed 2 -10.8 +- 3.5 | -1.8 +- 8.8; seed 2 +5.2 +- 9.6 | Agility stays at every weight |
  | Head and legs (Agility 1508) | Strength 1506 | +4.2 +- 1.4 (head); both, on Max threat's wrist and weapon: **+7.2 +- 1.9, seed 2 +7.9 +- 1.9** | -9.1 +- 4.1 | -24.1 +- 10.8 | **Max threat** |
  | | Stamina 1507 / 100 health 1503 / 125 armor 1504 | -9.1 / -9.1 / -7.9 | -13.1 / -13.3 / -11.2 | +4.8 +- 11.0 (seed 2 -7.1) / +0.9 / -0.2 | Agility stays |
  | Weapon (2H Agility 2646) | 2H Strength 1248668 | **+11.2 +- 2.3, seed 2 +6.3 +- 2.2** | -23.1 +- 5.8 | -77.9 +- 16.8 | **Max threat** |
  | Neck (Agility 1249059) | Strength 1249019 | +3.5 +- 1.1; seed 2 +1.0 +- 1.2; on the new set +1.7 / +1.4 +- 1.2 | -7.7 +- 3.1 | -12.9 +- 8.7 | Agility stays (a tie at Max threat) |
  | Chest (Greater Stats 1891) | Major Health 1892 / Superior Stamina 13858 / Rugged Armor Kit 1843 | -11.7 / -11.9 / -11.8 | -13.4 / -13.6 / -14.2 | -7.5 / -8.0 / -12.4 | Greater Stats stays |
  | Gloves (Superior Strength 1248640) | Greater Agility 1887 / Strength 13887 | -18.2 / -15.4 | -14.4 / -14.7 | +5.8 +- 11.8 (seed 2 +7.0 +- 12.0) / -13.9 | stays |
  | Boots (Greater Agility 1887) | Greater Stamina 929 | -7.8 +- 1.3 | -14.1 +- 3.7 | +2.2 +- 10.3 (seed 2 +4.7 +- 10.8) | stays |

  Max threat's whole Strength set (head, legs, wrist, weapon) is +30.1 +- 2.9 on seed 2. Enchant ids now, each
  found for its slot in `assets/database/db.json`: Balanced and Max survival head and legs 1508, neck
  1249059, back 1219587, chest 1891, wrist 1248665, gloves 1248640, boots 1887, weapon 2646; Max threat the
  same with head and legs 1506, wrist 1885, weapon 1248668 (its own UI gear set, "Bear (Max threat)"). A bear
  has no shield, so the dead shield 929 (tank_gear-20261104-3) never reached it.
- **Consumables, round 3** (the same runs): every slot holds but Max survival's food. The Flask of Natural
  Accuracy (Titans -301 / -246 / -126, Natural Aggression -237 / -224 / -225), Elixir of the Phalanx and
  Greater Fortitude (every tank's), the Mongoose (Greater Agility -46 / -48 / -42), Juju Power (Giants -9.8 /
  -9.3 / -8.9), Juju Might (Winterfall Firewater -4.7 / -4.5 / -4.2), Dragonbreath Chili (without it -22 / -32
  / -77), the Dense Weightstone (none -42 / -40 / -38) and the Mighty Rage Potion (Greater Stoneshield -618 /
  -550 / -471). Food: the Smoked Desert Dumpling at Max threat and Balanced (Dirge's Kickin' Chimaerok Chops,
  25 Stamina, -31.8 +- 0.5 / -3.1 +- 1.9; Grilled Squid and Blessed Sunfruit -17 to -21), **Dirge's chops at
  Max survival (+89.9 +- 6.9, seed 2 +79.2 +- 6.1)**. Explosives scored 0 here only because the sim
  then blocked every explosive in a form. The client allows the Goblin Sapper Charge and the Goblin Land Mine
  in Bear and Dire Bear Form (their spells lack NOT_SHAPESHIFTED; tank_mechanics-15), so they are re-run
  under Consumables, round 4. Dense Dynamite, Solid Dynamite and the Iron and Thorium Grenades carry the flag
  and still can't be used in a form. The Blasted Lands buffs and Rumsey Rum
  Black Label, left out then, are round 5's.
- **Consumables, round 4** (2026-11-04, branch bear-explosives on 22a7d79; abtest, 10,000 iterations on
  seeds 1 and 2, the six-boss mean at each preset's own weight, Max threat / Balanced / Max survival). The bear
  already has Engineering (with Blacksmithing), so the sapper displaces nothing. **The Goblin Sapper Charge
  gains at every weight**: Max threat 2,829.5 → 3,121.5 (+292.0 +- 4.2; seed 2 +298.7 +- 4.2), Balanced
  1,830.2 → 2,125.7 (+295.4 +- 6.4; seed 2 +287.7 +- 6.5), Max survival -684.7 → -500.7 (+184.1 +- 15.8; seed
  2 +227.2 +- 17.3). It goes off once in the 3 minute fight. With it, every filler explosive loses on both
  seeds: the Goblin Land Mine -4.5 / -4.7 / -17.5 (seed 2 -4.1 / -9.5 / -14.5, +- 0.5 / 1.3 / 4), the EZ-Thro
  Dark Bomb the same to 0.1, the EZ-Thro Thorium Grenade -5.0 / -5.1 / -18.0 (seed 2 -4.6 / -9.9 / -15.1).
  A filler is thrown about 2.4 times a fight for about 1,375 damage, which doesn't pay for the GCDs it takes.
  So every preset takes the sapper and no filler.
- **Consumables, round 5** (2026-11-04, branch warden-r5 on tank-fixes4; the full raid treatment, standards 11:
  the natural flasks are legitimate in a Level 60 zone, `naturalFlaskZone` on in every request, and the tanks
  now take the Zanza slot and the rum as the DPS presets do; the old call 10, which left them out for every tank,
  is gone with that ruling). abtest, 10,000 iterations on seeds 1 / 2, the six-boss mean at each preset's own
  weight, Max threat / Balanced / Max survival, B minus A. Raw output: `orchestration/tank_handoff/shaman/round5/`
  (`out/` the single slots, `out3/` and `out4/` the combinations, `out5/` before and after).
  - **Flask**: the Flask of Natural Precision (+5% expertise) over Natural Accuracy: +287.3 +- 2.9 / +264.7 +-
    5.4 / +214.9 +- 15.1 (seed 2 +284.3 +- 2.8 / +265.7 +- 5.2 / +206.4 +- 13.9). Natural Aggression -212 /
    -176 / -122 (seed 2 -207 / -176 / -167) and Natural Swiftness -235 / -203 / -176 lose.
  - **Zanza slot** (one of Spirit of Zanza, Swiftness of Zanza, Sheen of Zanza or a Blasted Lands buff), alone
    over none: Spirit +18 / +72 / +240, R.O.I.D.S. +53.5 / +52 / +49, Ground Scorpok Assay +48 / +69 / +152 (seed
    2 +46 / +65 / +105), Lung Juice Cocktail +10 / +37 / +123; Cerebral Cortex Compound, Gizzard Gum, Sheen and
    Swiftness about 0 (-0.3 to +0.7). In the combination, against each preset's pick: Max threat takes **R.O.I.D.S.** (Spirit
    -41.4 +- 0.3, Scorpok -8.3 +- 1.3, Lung -49.7); Balanced **Spirit of Zanza** (Scorpok -1.3 +- 3.1 / +0.2 +-
    3.4, a tie that keeps Spirit; R.O.I.D.S. -12, Lung -33); Max survival **Spirit** (Scorpok -93 / -89, Lung
    -110, R.O.I.D.S. -178).
  - **Rumsey Rum Black Label** +5.9 +- 0.2 / +22.5 +- 0.8 / +76.4 +- 2.5 (seed 2 +6.1 / +23.8 / +72.5); Kreeg's
    Stout Beatdown -0.5.
  - **Greater Stoneshield Potion, re-run.** Round 3's -618 / -550 / -471 was unfair: `autocastOtherCooldowns`
    never drinks a defensive potion in a tank score (`HpPercentForDefensives` is 0), so the variant lost the
    Mighty Rage Potion and drank nothing. With an explicit potion action before the autocast line ("Greater
    Stoneshield Potion on cooldown") on top of the rest of round 5: -222.7 +- 3.8 / -90.2 +- 5.4 / **+200.6 +-
    12.5** (seed 2 -214.2 / -78.7 / +215.0 +- 13.0). Max survival takes it (and its APL the potion line); the
    other two keep the Mighty Rage Potion.
  - **Before and after** (round 4's request against round 5's, paired): Max threat 3,121.5 → 3,473.7 (+352.1 +-
    3.0; seed 2 3,117.7 → 3,466.7, +349.1 +- 2.9), Balanced 2,125.7 → 2,481.2 (+355.7 +- 5.2; seed 2 2,117.0 →
    2,474.5, +357.5 +- 5.5), Max survival -500.7 → 221.5 (+722.1 +- 12.7; seed 2 -477.2 → 238.5, +715.9 +-
    14.0).

## Max survival re-searched (2026-11-12, tank_rotations-20261112-1)

The audit found Frenzied Regeneration at 100 Rage firing too rarely at Max survival: round 3 picked 100 on a 20 Rage
grid before the FR tenth-tick fix. `frRage` now steps by 10, and the template has a `potion` knob (the Greater
Stoneshield line the preset already had), so `rotopt -template druid_tank -tank max-survival` writes the shipped APL
byte for byte (`frRage=70,maulRage=40,lacerate=1,enrage=2,enrageRage=40,prepullShift=1,barkskin=2,barkskinAfter=15,
potion=1`, the rest at their defaults). The knob search from `frRage=70` (3,000 a candidate, 10,000 to confirm, six
scoring bosses at w = 3) moved one more knob: Maul at 40 Rage instead of 10 (+98.6 at 3,000; 35 -5.5, 45 -44.2 from
40), and kept FR at 70 (60 -258.7, 80 -4.8, 90 -129.6, 100 -332.5 from 70 with Maul at 40). Rage pooled for FR now
also feeds a bigger Maul instead of being spent at 10. Paired against the old preset at 10,000 (`abtest`):

| Change | Seed 1 | Seed 2 |
|---|---|---|
| FR at 70 Rage | +385.8 ± 9.8 | +366.0 ± 10.2 |
| then Maul at 40 Rage | +89.2 ± 11.8 | +114.2 ± 12.3 |
| both | **+474.9 ± 12.0** | **+480.2 ± 12.5** |

Six-boss mean -478.3 → **-3.5** (seed 1). Per boss (seed 1 / 2): Onyxia +1697 / +1708, Magmadar +811 / +768,
Golemagg +386 / +380, Vaelastrasz +215 / +225, Chromaggus -88 / -68, Broodlord -171 / -131; Ragnaros (benched) -378 /
-38. The talent search on the new knobs (`-talent-search -require feralSwiftness`, 1,000 a candidate) kept
`-5022233202310212551-055`. Balanced (FR at 100) and Max threat (no FR) were not touched: the audit's FR thresholds
lost there.

## Re-tuned on the main-hand Windfury rule (2026-11-12)

Standards 17 changed again the same day (`orchestration/round_notes_2026-11-11/windfury_rule.md`): Windfury Totem
rolls on white main-hand swings and on abilities whose client spell requires a main hand or is on next swing, Maul
among them (Lacerate and Primal Bite don't), which moved the bear's SafeDPS by +35 to +57. Each preset was
re-searched on it: `rotopt -template druid_tank -tank <preset>` on the six scoring bosses at its own weight, the knob
search from the shipped knobs (1,000 a candidate, 3,000 to confirm), then `-talent-search -require feralSwiftness`
on the knobs it found; candidates screened with paired `abtest` at 3,000 (seed 1), taken only at 10,000 on seeds 1
and 2. Knob strings the template turns into the shipped APLs byte for byte:

- Max threat: `barkskin=2,barkskinAfter=20,enrage=2,enrageRage=70,lacerate=2,maulRage=20,prepullShift=1`, the rest at
  their defaults.
- Balanced: unchanged (`barkskin=2,barkskinAfter=15,enrage=2,enrageRage=40,frRage=100,lacerate=2,maulRage=20,
  prepullShift=1`).
- Max survival: `frRage=80,maulRage=40,swipeRage=80,lacerate=1,enrage=2,enrageRage=40,prepullShift=1,barkskin=2,
  barkskinAfter=15,potion=1`.

| Preset | Change | Seed 1 | Seed 2 | Taken |
|---|---|---|---|---|
| Max threat | Barkskin from 20 sec in, not 15 (`barkskinAfter=20`) | **+6.9 ± 1.5** | **+4.8 ± 1.5** | yes |
| Max threat | that and Roar refreshed under 2 sec | +6.9 ± 1.5 | +5.0 ± 1.5 | no: the Roar adds nothing |
| Max survival | Frenzied Regeneration at 80 Rage, not 70 (`frRage=80`) | +101.9 ± 11.7 | +101.2 ± 11.5 | yes |
| Max survival | then Swipe as the filler at 80 Rage (`swipeRage=80`), against FR 80 alone | **+28.9 ± 9.8** | **+23.6 ± 9.3** | yes |
| Max survival | then Enrage under 50 Rage | -0.2 ± 1.2 | -1.4 ± 1.2 | no |
| Max survival | then talents `-5023133202310212551-055` (Feral Instinct 3, Brutal Impact 1: Swipe's threat) | **+2.4 ± 0.0** | **+2.3 ± 0.0** | yes |
| Max survival | all three taken, against the old preset | **+133.3 ± 12.6** | **+128.5 ± 13.3** | |

Max survival per boss (seed 1 / 2): Broodlord +270 / +284, Golemagg +167 / +191, Vaelastrasz +141 / +148, Onyxia +122
/ +40, Chromaggus +76 / +82, Magmadar +24 / +27; Ragnaros (benched) +96 / +306. With Maul now rolling Windfury, the
Rage pooled for Frenzied Regeneration is worth more spent; FR at 80 fires a little later and Swipe at 80 spends the
surplus. Screened and not taken (3,000, seed 1): Balanced's Roar refreshed under 7 sec (+4.1 ± 4.7), Enrage under 50
Rage (+6.3 ± 5.4) and Lacerate refreshed under 9 sec (+2.9 ± 1.9); Max survival's Swipe alone (-3.0 ± 21.5).
Balanced and Max threat kept their talents.

Six-boss means at the own weight, 10,000, seed 1 (`rotopt -eval`): Max threat 2,781.0 → **2,788.2**, Balanced
**1,862.8** (unchanged), Max survival 50.7 → **183.9**. The bear stays third at every weight, behind the warrior and
the paladin (Max threat 4,199.7 / 3,181.6, Balanced 3,420.6 / 2,767.1, Max survival 1,750.4 / 1,723.0) and ahead of
the Warden (2,527.5 / 1,179.4 / -2,396.1); the paladin and Warden presets roll no Windfury and don't move under the
rule (`sim/windfury_totem_rule_test.go`). Raw output: `orchestration/tank_handoff/windfury_retune/`.

## Re-checked on the all-abilities Windfury rule (2026-11-15)

Blizzard's hotfixes of November 13 make Windfury Totem roll on every landed main hand melee hit, white or special
(standards 17; `windfuryTotemRollsOnForever` in `sim/core/buffs.go`: a `ProcMaskMeleeMH` spell without
`SpellFlagNoWindfuryTotem`; until 2026-11-25 never during an extra attack, since then extra attacks roll it too, EV-0008). For the bear that adds Lacerate's hit, Primal Bite,
Swipe and Bash to Maul and the white swings; Lacerate's ticks and Demoralizing Roar don't roll. On the update-1115
base the presets read (six-boss mean at their own weight, 10,000 iterations, seed 1, `rotopt -eval`): Max threat
2,788.2 → **3,110.0**, Balanced 1,862.8 → **2,120.2**, Max survival 224 → **361.4**, all of it the rule.

Each preset was searched again the 2026-11-12 way (`rotopt -template druid_tank -tank <preset>` from the shipped
knobs, 1,000 a candidate, 3,000 to confirm, then `-talent-search -require feralSwiftness`; screens with paired
`abtest`, taken only at 10,000 on seeds 1 and 2). Nothing moved:

- Knob searches: Balanced and Max threat kept every knob. Max survival's search picked `maulReserve=1` and Roar
  refreshed under 7 sec (+36.7 at 3,000), but paired at 10,000 it is +20.8 ± 9.6 on seed 1 and +3.6 ± 10.1 on seed 2
  (`maulReserve=1` alone +5.4 ± 8.4): not taken.
- The template's new `wfGate` knob (Lacerate, Primal Bite and Swipe wait 0.1 sec after a swing (1), while the totem's
  100 ms cooldown runs (2), or 0.1 sec clear of both sides of the swing (3)) loses everywhere, since the bear's 1.5 sec
  GCD has nothing to gain from waiting: in the searches at 1,000 Balanced -58.9 / -7.2 / -128.4, Max threat -20.8 /
  +2.6 / -156.8, Max survival -124.9 / -26.2 / -177.4; `wfGate=2` paired at 3,000 (seed 1): Balanced -2.2 ± 4.0, Max
  threat -0.4 ± 1.8.
- Talent searches: every swap within the noise (the best, at Max survival, +22.5 with noise 43.6); all three keep
  their talents.

## Re-searched on the tank threat fixes (2026-11-25)

origin/phase0-tankheal 33792b77d fixed the bear's threat: Lacerate's threat 10/3 of its damage, Primal Bite's and
Faerie Fire's threat in the bear forms, Rage's threat 5 a Rage (Balanced TPS 1,628 → 2,372). Each preset was searched
again the 2026-11-12 way (`rotopt -template druid_tank -tank <preset>` on the six scoring bosses from the shipped
knobs, 1,000 a candidate, 3,000 to confirm; `-talent-search -require feralSwiftness` on the knobs it found; paired
`abtest` at 3,000 on seed 1, taken only at 10,000 on seeds 1 and 2), the gear left as the requests have it.

| Preset | Change | Seed 1 | Seed 2 | Seed 3 | Taken |
|---|---|---|---|---|---|
| Max threat | Enrage under 80 Rage, not 70 (`enrageRage=80`) | **+2.9 ± 0.3** | **+3.6 ± 0.3** | | yes |
| Max survival | Lacerate refreshed under 6 sec, not 4 (`lacerateRefresh=6`) | **+18.6 ± 9.4** | **+13.8 ± 9.5** | **+27.6 ± 9.9** | yes |
| Max survival | that and Roar refreshed at 0 sec | +28.6 ± 18.6 (3,000) | | | no: the Roar adds nothing |
| Balanced | Barkskin from 20 sec in (`barkskinAfter=20`) | +7.7 ± 7.9 (3,000) | | | no |

Balanced kept every knob (the search's best move was `barkskinAfter=20`, +14.0 with noise 13.4). The talent searches kept all three talent
strings (Balanced and Max threat `-5022233202310212551-055`, Max survival `-5023133202310212551-055`); every swap
lost or tied. Knob strings: Max threat as 2026-11-12 with `enrageRage=80`; Max survival as 2026-11-12 plus
`lacerateRefresh=6`. With Lacerate's threat now 10/3 its damage, keeping the stacks up longer is worth the earlier
GCD at Max survival, where Swipe at 80 Rage takes the filler.

After the Lacerate first-hit fix (EV-0040), paired `abtest` on the six bosses: Max survival `lacerateRefresh=10` (above rotopt's 1–9 range) beats 6 by **+68.7 ± 10.8** / **+87.9 ± 11.5** (10,000, seeds 1 / 2; 8 gave +27.6 / +25.0, 12 +64.9 ± 19.0 and 14 −276.4 at 3,000), so it is taken; Balanced and Max threat keep 4 (2 and 6 within ±0.5, Max threat 2 +0.0 ± 0.1 at 10,000).

With Lacerate's 10/3 threat Demoralizing Roar costs more than it saves, so Balanced and Max threat drop its line (`roarRefresh=0`, which never casts it): paired `abtest`, 10,000, seeds 1 / 2, Balanced **+46.1 ± 6.0** / **+52.4 ± 5.5**, Max threat **+143.4 ± 2.6** / **+149.6 ± 2.8**; six-boss means (`rotopt -eval -apl`, 10,000, seed 1) Balanced 3,637.4 → 3,683.5, Max threat 5,391.2 → 5,534.7; tankbench TPS (3,000, seed 1) Balanced 2,544 → 2,613, Max threat 2,799 → 2,887. Max survival keeps it (−119.5 ± 22.4 at 3,000, seed 1).

Six-boss means at the own weight, 10,000, seed 1 (`rotopt -eval -apl`): Max threat 4,530.5 → **4,533.4**, Balanced
**3,344.8** (unchanged), Max survival 1,298.8 → **1,317.4**. Tankbench, 3,000, seed 1, six-boss mean (score / SafeDPS /
TPS): Max threat 4,536 / 2,559 / 2,561 → 4,539 / 2,561 / 2,561; Balanced 3,334 / 2,309 / 2,371; Max survival 1,289 /
1,763 / 1,794 → 1,329 / 1,775 / 1,817.

## Re-tuned on the Dec 7 bear tuning (2026-12-05)

Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7, in the sim since step 1 of that round: Maul threat x1.2,
Lacerate's hit x1.5 and ticks x2.3 (were 10/3), Primal Bite x2.1 (was 3), Lacerate's hit 20% weapon damage a stack,
Natural Reaction 2% dodge a point, Thick Hide 1/2/3 armor a point of Defense. Each preset was searched again the
2026-11-25 way (knob search from the shipped knobs, then `-talent-search -require feralSwiftness`; candidates paired with
`abtest`, taken only at 10,000 on seeds 1 and 2). Raw output: the session's scratch, not kept.

- **Priorities hold.** Lacerate is still far the bear's best Rage (Max threat without it -2,660, keep-up only -1,046),
  Primal Bite on cooldown is still worth +384 (Max threat) / +340 (Balanced) / +427 (Max survival), Lacerate's
  keep-up above Primal Bite loses 384, and Maul stays the Rage dump: 15 to 30 Rage within 1 at Max threat and
  Balanced (20 kept), Max survival's 40 holds (35 -0.3, 45 -44).
- **Max threat**: Primal Bite and Lacerate timed to Windfury Totem (`wfGate=3`: 0.1 sec after a main hand swing and
  clear of the next), Lacerate refreshed under 14 sec (a refresh the filler Lacerate below makes anyway: the template now leaves that line out, scores unchanged, tank_rotations-20261205-3) and no Barkskin: **+32.6 ± 4.1 / +15.0 ± 4.2** (10,000, seeds 1 /
  2; `wfGate=3` alone +30.1 ± 7.7 at 3,000). With Lacerate's threat cut, the Windfury hits those GCDs gain count for more.
- **Balanced** and **Max survival** kept every knob (Balanced's `wfGate=3` -69, Max survival's -172).
- **Talents** kept at every weight. Natural Reaction and Thick Hide were maxed already, and worth more now: taking
  3 points out of either costs 70 / 84 (Max threat), 184 / 201 (Balanced), 461 / 456 (Max survival).
- **Race**: Night Elf stays first at Max threat and Balanced (about +250 over the other three). At Max survival the
  Night Elf now ties the Tauren (paired, 10,000: +6.2 ± 11.2 / +22.6 ± 11.0 on seeds 1 / 2); the Tauren stays, as no
  seed shows the Night Elf ahead by two errors on both.
- **Maul's "was 1.75"**: the sim's x1 before Dec 7 was the audit's deliberate call (Assumptions that stay, call 3:
  no client row states a Maul threat factor, wowsims/forever gives damage only, and Classic's 1.75 is a server table),
  not a slip. The post says the live game had 1.75, so the bear made more Maul threat than the sim gave it before Dec 7;
  from Dec 7 the sim takes the post's 1.2.
- The template drops Demoralizing Roar's line at `roarRefresh=0` (as the Balanced and Max threat APLs ship it), so it
  writes all three APLs byte for byte again.

Tankbench, 1,000 iterations, seed 1, six-boss mean (own score / SafeDPS / healing needed / TPS), the report before the
round against the re-tuned presets on the Dec 7 rules:

| Preset | Before | After |
|---|---|---|
| Max threat | 5,658.8 / 3,212.7 / 819.8 / 2,989 | **5,300.5** / 3,038.7 / 825.8 / 2,812 (the old APL 5,259.5) |
| Balanced | 4,058.7 / 2,935.7 / 635.7 / 2,809 | **3,834.7** / 2,747.8 / 584.7 / 2,600 |
| Balanced, Tauren on the Horde set | 3,828.6 / 2,802.3 / 617.8 / 2,732 (Tauren row) | **3,591.5** / 2,622.3 / 576.7 / 2,528 |
| Max survival | 2,038.7 / 1,903.2 / 225.5 / 1,872 | **2,082.2** / 1,752.8 / 184.7 / 1,705 |

Lacerate's and Primal Bite's threat cuts take 150 to 190 SafeDPS off every preset; the dodge and armor cut the
healing needed by 41 to 51 at Balanced and Max survival, which is why Max survival gains.

## Stat weights (2026-12-06)

Weights of the tank score itself, not of DPS: `rotopt -weights` with `-tank` (`tools/rotopt/tankweights.go`).
Each preset runs its shipped APL and tankbench gear (`tools/tankbench/req/druid_bear_<preset>.json`, the
must-take talents `-5023033212310212551-055`) on the six scoring bosses. Each stat moves a step either side of
the build (10 for an attribute, 20 for attack power and armor, 5 for Defense, 1 for a percent, 3 weapon DPS),
both sides on the build's seed; the weight is the paired difference per point (`tankscore.PairedDiff`), the
mean over the bosses. A percent stat's point is 1%, so hit and expertise read the mean of 1% either side.

```
rotopt -template druid_tank -apl ui/feral_tank_druid/apls/<preset>.apl.json \
  -settings tools/tankbench/req/druid_bear_<preset>.json -tank <preset> \
  -tank-encounter tools/encounters/{magmadar,golemagg,onyxia,broodlord,vaelastrasz,chromaggus}.json \
  -weights -confirm-iters <n>
```

(the encounters comma separated, no spaces). Iterations for every error under 1 attack power: 10,000 at Max
threat (41 sec on 32 threads), 45,000 at Balanced (57 sec), 360,000 at Max survival (7.5 min, 3 GB).

In attack power equivalents (± the paired error):

| Stat (per point) | Max threat (w=1/3) | Balanced (w=1) | Max survival (w=3) |
|---|---|---|---|
| Expertise (1%) | **78.1** ± 0.9 | **75.4** ± 0.8 | **92.6** ± 0.9 |
| Hit (1%) | 35.0 ± 0.7 | 26.4 ± 0.7 | 49.1 ± 0.8 |
| Crit (1%) | 25.1 ± 0.2 | 24.6 ± 0.3 | 26.1 ± 0.4 |
| Dodge (1%) | 4.2 ± 0.5 | 13.1 ± 0.6 | 36.9 ± 0.7 |
| Main-hand weapon DPS | 14.0 | 14.0 | 13.9 |
| Defense | 1.03 ± 0.07 | 2.41 ± 0.08 | 5.36 ± 0.11 |
| Stamina | 0.45 ± 0.01 | 1.38 ± 0.02 | 4.04 ± 0.01 |
| Agility | 1.63 ± 0.04 | 2.25 ± 0.05 | 3.78 ± 0.06 |
| Strength | 2.20 | 2.20 | 2.20 |
| Attack power | 1.00 | 1.00 | 1.00 |
| Armor (item) | 0.17 | 0.46 ± 0.01 | 0.80 ± 0.01 |
| Bonus armor | 0.03 | 0.10 | 0.18 |
| Score per attack power | 1.78 | 1.61 | 1.05 |
| Tank score | 5,295.8 ± 3.2 | 3,820.9 ± 2.5 | 2,061.7 ± 1.5 |

- **Expertise is the bear's best stat at every weight**: a point takes 1% off the boss's dodge and its parry
  (the bear fights from the front), so it is worth 2 to 3 times a point of hit. Parry haste plays no part:
  the scoring encounters turn it off (`docs/tank_sim.md`, parry haste).
- **Expertise and hit are worth more at Max survival only against attack power.** Per point of score they fall
  (expertise 139 → 97), but attack power falls further (1.78 → 1.05): the Max survival build Mauls less (40
  Rage, its Rage goes to Frenzied Regeneration), so fewer of its hits scale with attack power, while landing an
  attack still gains all of its threat. Crit, which scales with the hit, stays at 25 to 26 at every weight. The
  Frenzied Regeneration explanation is not measured: a run without it would test it.
- **The survival stats climb with the weight**: dodge 4 → 37, Stamina 0.45 → 4.0, Defense 1.0 → 5.4. Stamina
  and armor count only through the healing needed. Item armor is worth about 4.5 times bonus armor, since Dire
  Bear Form multiplies only the first.
- The tool also prints each weight's two parts (SafeDPS and healing needed per point). They are unpaired means
  without an error, and at these iterations their small values still change sign between runs (Balanced
  expertise's healing part −0.35 at 10,000, +0.82 at 45,000), so the table keeps to the paired totals.

## Flask after the Natural flask cut (2026-11-12)

Client 70862 halved the Natural flasks (30 Stamina, a 2% zone bonus), so each preset's flask was re-picked by its own objective (tank_fairness-20261111-1): the request against copies with each other flask, 3,000 iterations at seed 1, the winners at 10,000 on seeds 1 and 2 (`abtest`, paired, six-boss mean at the preset's weight). Max survival takes the Flask of the Titans: +115.9 ± 7.8 / +111.6 ± 7.6, -594.3 → **-478.3** (seed 1).
Max threat and Balanced keep their Natural flask. Food, Zanza and elixirs re-screened under the Titans: nothing else
moves. Not adopted: the Elemental Sharpening Stone at Max survival (+20.9 ± 2.9 / +21.3 ± 3.0), since its source is
raid-only (Molten Core plans), which the consumables pass rules out for launch phase 1.

## Max survival: gloves and race (2026-11-12, tank_fairness-20261112-2, -3)

Every legal Phase 1 enchant screened slot by slot on all three presets (3,000 iterations, seeds 1 and 2, six-boss mean at
the preset's weight). Max threat and Balanced: nothing over +3, they keep their enchants. Max survival: Gloves Greater
Agility (1887) over Superior Strength, +14.3 / +23.7 at 10,000 on seeds 1 / 2 (its own UI gear set, "Bear (Max
survival)", `level60_phase1_synthetic_max_survival.gear.json`), and the Tauren over the Night Elf on that set: +25.5 /
+0.1 / +17.8 / +42.0 at 10,000 on seeds 1 to 4 (a mean of +21, TPS -33; Night Elf stays at Max threat and Balanced, where the
Tauren lost 150 and 114 in the audit's pass 11). Together +39.8 / +23.8, 184 → **224** (seed 1, 10,000). On the Tauren every enchant
slot (3,000, seeds 1 and 2: the best is Constitution on the head, -2.8 / +7.8), the Frenzied Regeneration threshold (70,
90: -102, -412), Enrage (30, 50: ±1.5), Swipe (70, 90) and Maul (30, 50) thresholds hold; the talents were not re-searched,
since Endurance (+5% health) changes no rotation choice.
Superseded 2026-12-08: on the legal Phase 0 sets the Night Elf leads (item 9 below), and Max survival is a Night Elf.

## Presets (round 3, 2026-11-04: unmultiplied mana-gain threat, disjoint seeds)
> **Superseded by [the shipped presets now](#the-shipped-presets-now-tb8-re-search-2026-12-21):** the knobs below (Maul, Enrage, Roar, Frenzied Regeneration, Barkskin, Lacerate) are the 2026-11 and 2026-12-05 searches, and their scores are on the old objective.


Round 3 re-searched the three presets on master 95bd28c's engine: mana-gain threat at 0.5 a mana with no threat
multiplier (tank_mechanics-20261104-12; the bear's 2.15 had multiplied Judgement of Wisdom's mana), and `-seed s`
of tankbench, abtest and rotopt's tank runs on iterations disjoint from seed 1's (tank_rotations-20261104-13).
The search is round 2's (rotopt knobs and `-talent-search -require feralSwiftness` at 1,000 iterations a
candidate, 3,000 to confirm, the six scoring bosses at the preset's weight), then every gear, enchant and
consumable choice A/B'd with abtest (Gear above), and every choice resting on a small paired difference
confirmed on a disjoint seed. Raw output: `orchestration/tank_handoff/druid/round3/` (`ab_summary.txt`
indexes the abtest files; `rotopt/` the knob and talent searches; `tankbench/` the bench).

- **Talents**: `-5022233202310212551-055` at every weight, again (searched before and after the gear changes).
- **Max threat**: Enrage's Rage knob widened to 100 (tank_rotations-20261104-12). Enrage under 70 Rage is
  +4.0 +- 0.5 over 60 on seed 2 (80 and 100 the same, +4.0 and +3.9), so it takes 70, the search's pick.
  Strength enchants on the head, legs, wrist and weapon (+30.1 +- 2.9). The rest as round 2.
- **Balanced**: the rotation holds (Roar refreshed under 5 sec looked +5.7 at 3,000 on seed 1 and was -1.6 +- 5.4
  and -1.4 +- 4.9 on seeds 2 and 3). Superior Deflection on the wrist.
- **Max survival**: the rotation holds. Superior Deflection on the wrist, Dirge's chops for the Dumpling.
- **Every preset, round 5**: the Flask of Natural Precision and Rumsey Rum Black Label; R.O.I.D.S. at Max threat,
  Spirit of Zanza at Balanced and Max survival; the Greater Stoneshield Potion (with its APL's potion action) at
  Max survival (Gear, Consumables, round 5: +352 / +356 / +722 on seed 1, +349 / +358 / +716 on seed 2). The
  tankbench table below is round 5's.
- **Every preset, round 4**: the Goblin Sapper Charge and no filler explosive (Consumables, round 4: +292 / +295 /
  +184 on seed 1, +299 / +288 / +227 on seed 2). The tables below are round 3's builds with it; the
  before-and-after table is without it.
- **Judgement of Wisdom and the shift** (tank_mechanics-20261104-12's follow-up): with mana threat unmultiplied,
  the raid's Judgement of Wisdom is still worth 34 / 38 / 53 (Max threat / Balanced / Max survival, 3,000,
  without it against with it), and the pre-pull shift 25.6 / 25.5 / 22.0, every point of it through Judgement of
  Wisdom's mana (without the debuff, dropping the shift changes nothing). Both stay; the shift's value rests on
  the to-verify mana rule (call 6).
- **Race** (seed 3, 10,000, on the final Max survival): the Tauren is -19.8 +- 11.3 behind the Night Elf, a tie
  that leans Night Elf (seed 2 at 3,000 on round 2's build: +0.8 +- 22.4). At Max threat and Balanced the Tauren
  loses 161 +- 3 and 143 +- 7 (seed 2). Night Elf at every weight.
- **Before and after** (own weight; tankbench 1,000 iterations on seed 1, so the "before" is master's re-bench
  after the engine fix; the gain is paired, abtest at 3,000 on seed 2):

  | Preset | Round 2 build | Round 3 | Paired gain | 3,000 (rotopt confirm, seed 1) |
  |---|---|---|---|---|
  | Max threat | 2,808.5 | 2,842.5 | +33.1 +- 2.8 | 2,844.6 |
  | Balanced | 1,839.0 | 1,851.8 | +8.6 +- 5.2 (the wrist: +6.1 +- 2.7 at 10,000) | 1,849.1 |
  | Max survival | -775.0 | -633.8 | +102.8 +- 15.2 | -655.6 |

- **Each preset wins its own weight** (the other two builds against it, paired, 3,000, seed 2), so no two are the
  same build:

  | Weight | Max threat build | Balanced build | Max survival build |
  |---|---|---|---|
  | w=1/3 | **own** | -95.0 +- 5.2 | -259.5 +- 5.3 |
  | w=1 | -127.3 +- 9.4 | **own** | -91.9 +- 9.0 |
  | w=3 | -920.1 +- 26.3 | -125.8 +- 26.5 | **own** |

### Tankbench (round 5: round 3's builds, round 4's sapper, round 5's consumables)

`tools/tankbench`, 1,000 iterations, all seven encounters (`orchestration/audit/ref/tank_bench/summary.tsv`).
Mean of the six scoring encounters:

| Preset | TPS | DPS | SafeDPS | DTPS | Healing needed | Score at its own weight |
|---|---|---|---|---|---|---|
| Max threat | 1,874 | 720 | 2,024 | 610 | 614 | **3,491.8** |
| Balanced | 1,759 | 674 | 1,883 | 584 | 456 | **2,498.5** |
| Max survival | 1,528 | 583 | 1,649 | 544 | 372 | **237.5** |

Round 4 (before round 5's consumables): 3,132.0 / 2,125.3 / -515.7.

The bear's DPS is about 635 at Balanced with the sapper (610 without), down from about 755 in round 1: the white hits' flat 11.25 Rage is less
than Classic's Rage from damage gave at this gear, and the boss parries and blocks (round 2). Per encounter:

| Encounter | Preset | Score (own weight) | TPS | DPS | SafeDPS | DTPS | Healing needed | Death floor |
|---|---|---|---|---|---|---|---|---|
| Magmadar | max threat | 3190 | 1684 | 650 | 1785 | 372 | 327 | 0.0% |
| Magmadar | balanced | 2471 | 1607 | 619 | 1690 | 355 | 261 | 0.0% |
| Magmadar | max survival | 1014 | 1438 | 544 | 1546 | 355 | 199 | 0.0% |
| Golemagg | max threat | 3113 | 1670 | 646 | 1772 | 404 | 371 | 0.0% |
| Golemagg | balanced | 2349 | 1602 | 616 | 1674 | 385 | 286 | 0.0% |
| Golemagg | max survival | 457 | 1423 | 539 | 1526 | 384 | 248 | 0.0% |
| Onyxia | max threat | 3024 | 1761 | 674 | 1876 | 501 | 422 | 0.0% |
| Onyxia | balanced | 1926 | 1691 | 643 | 1799 | 482 | 323 | 0.0% |
| Onyxia | max survival | -728 | 1538 | 578 | 1681 | 481 | 264 | 0.0% |
| Broodlord | max threat | 3119 | 1743 | 669 | 1845 | 516 | 570 | 0.0% |
| Broodlord | balanced | 2059 | 1639 | 627 | 1738 | 492 | 472 | 0.0% |
| Broodlord | max survival | -872 | 1485 | 560 | 1613 | 492 | 455 | 0.0% |
| Vaelastrasz | max threat | 3685 | 1897 | 708 | 2123 | 1233 | 1336 | 0.0% |
| Vaelastrasz | balanced | 2763 | 1796 | 670 | 1978 | 1195 | 947 | 0.0% |
| Vaelastrasz | max survival | 471 | 1747 | 649 | 1946 | 1194 | 905 | 0.0% |
| Chromaggus | max threat | 2661 | 1641 | 640 | 1702 | 638 | 752 | 0.0% |
| Chromaggus | balanced | 1184 | 1605 | 626 | 1631 | 605 | 700 | 0.0% |
| Chromaggus | max survival | -3436 | 1355 | 518 | 1428 | 604 | 706 | 0.0% |
| Ragnaros | max threat | 1259 | 1651 | 643 | 1730 | 1333 | 2092 | 0.0% |
| Ragnaros | balanced | -3191 | 1595 | 619 | 1644 | 1314 | 2052 | 0.1% |
| Ragnaros | max survival | -15562 | 1385 | 528 | 1476 | 1317 | 1954 | 0.0% |

Ragnaros needs about 1,950 to 2,100 healing a second at every preset, past what the bench's healers give, so
it stays out of the score.

## Presets (round 2, 2026-11-04: the tank-facing engine and the audit's fixes)

Round 2 re-searched the three presets on master 5668ea5's engine (the boss faces the tank and parries and
blocks, the logs' swing gap with parry haste off, no health read in a scoring run) with this round's bear
fixes: the white hit's flat 11.25 Rage (22.5 on a crit), Primal Bite's 2x threat, Demoralizing Roar below
Lacerate's keep-up line (`roarAfterLacerate`), and the chest's budget. Scores are the mean of the six scoring
encounters (Magmadar, Golemagg, Onyxia, Broodlord, Vaelastrasz, Chromaggus; Ragnaros is benched, not
scored) at the preset's weight, 1,000 iterations a candidate, 3,000 to confirm; the +- is the paired error.

- **Talents.** Unchanged at every weight: `-5022233202310212551-055` (Feral Swiftness 2 pinned, standards
  26). The talent searches, rerun with the final knobs, moved nothing.
- **Shared knobs.** Roar below Lacerate's keep-up line, refreshed under 3 sec; Primal Bite on cooldown;
  Lacerate refreshed under 4 sec; a shift into Dire Bear Form 1.5 sec before the pull; Barkskin as the
  filler from 15 sec in; and **Enrage in the fight, not before the pull** (under a Rage threshold). The
  audit's pre-pull Enrage at -1 sec does beat -3 sec (+50.7 +- 16.0 at 3,000, tank_rotations-20261104-5), but
  Enrage in the fight beats both at every weight.
- **Max threat (w=1/3)**: Lacerate as the filler, Maul at 20 Rage, Enrage under 60 Rage, no Frenzied
  Regeneration. 2,836.6 at 3,000 iterations.
- **Balanced (w=1)**: Lacerate as the filler, Maul at 20 Rage, Enrage under 40 Rage, Frenzied Regeneration
  at 100 Rage (at the pull's Rage peak, about once a fight). 1,873.5 at 3,000. Maul at 10 with Roar refreshed
  under 8 looked +7.6 at 3,000 and was -1.6 +- 2.9 at 10,000, so it stays out.
- **Max survival (w=3)**: Lacerate kept at 5 stacks but not the filler, Maul at 10 Rage, Enrage under 40,
  Frenzied Regeneration at 100 Rage. -736.1 at 3,000.
- **Before and after** (own weight, 1,000 iterations; "before" is round 1's build on this code with the old
  Roar order, then with Roar moved):

  | Preset | Round 1 build | + Roar moved | Round 2 | Gain |
  |---|---|---|---|---|
  | Max threat | 2,586.8 | 2,804.6 | 2,837.3 | +250.6 +- 14.1 |
  | Balanced | 1,538.3 | 1,729.5 | 1,867.6 | +329.2 +- 18.7 |
  | Max survival | -1,166.4 | -896.0 | -750.2 | +416.2 +- 48.5 |

- **Each preset wins its own weight** (3,000 iterations; the gap to that weight's preset in brackets), so no
  two are the same build (tank_fairness-20261104-4, and the core worker's Max survival over Balanced at w=1
  is gone):

  | Build | w=1/3 | w=1 | w=3 |
  |---|---|---|---|
  | Max threat | **2,836.6** | 1,763.3 (-110 +- 9) | -1,456.8 (-721 +- 27) |
  | Balanced | 2,769.1 (-68 +- 5) | **1,873.5** | -813.4 (-77 +- 25) |
  | Max survival | 2,625.2 (-211 +- 5) | 1,784.9 (-89 +- 9) | **-736.1** |

- **Race** (3,000): Night Elf, +137 over the next race at Max threat and +134 at Balanced. At Max survival the
  Tauren ties it (-1.8 +- 11.8 at 10,000); Night Elf is kept. `sim.ts` still defaults the Horde to Skyborne
  Windshaper.
- **Gear choices.** The armor trinket (990815) still loses at every weight (-238 / -207 / -94); Idol of the
  Ursine Twins stays (Brutality ties at Balanced, +0.8 unpaired, and loses at the others; Enraged Idol loses
  everywhere). Enchants and consumables were re-checked in round 3 (Gear).

## Calls for the user

Each with the default the sim uses now.

1. **Bear Form threat at the notes' +115% (x2.15)**, though client 70753's 21178 still says 50%. Notes-only,
   gated under Forever (standards 37). Default: the notes. A bear tank's log would settle it.
2. **Rend and Tear at the notes' 3% a point**, though the tree still says 2%. Default: the notes.
3. **Superseded from Dec 7** (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: Maul 1.2, Lacerate 1.5 / 2.3, Primal Bite 2.1). Was: no threat beyond the form's for Maul, Swipe and Lacerate (Classic had 1.75x on Maul and Swipe).
   Default: none, as no row states one. Primal Bite takes the notes' "roughly doubled" as exactly 2x (notes
   only, no client row; standards 37). Default: 2x; a bear tank's threat log would settle it.
4. **Enrage's armor cut at the tooltip's 16%** of armor from items. Default: 16%.
5. **Omen of Clarity in Bear Form at the cat's 2 a minute**. Default: 2 a minute.
6. **Threat from mana gains.** The engine counts the mana that Judgement of Wisdom gives back as threat,
   0.5 a mana with no threat multiplier (it was multiplied by the bear's 2.15 until 2026-11-04; about 8 TPS then, about
   2 now; standards 40 keeps it unmultiplied until a Forever log shows otherwise). Judgement of Wisdom is still
   worth 34 / 38 / 53 to the presets, and the pre-pull shift's whole 22 to 26 rests on it (round 3). That is an
   engine rule for every tank, so not mine to change. Default: as it is.
7. **Furor scores nothing** for a bear that shifts before the pull, so the presets drop it. Default: Furor 0.
8. **Enrage in the fight, not before the pull**, at every weight (the round-1 presets cast it before the
   pull). Its armor cut lands mid-fight under a Rage threshold. Default: as the search found.
9. **Max survival's race**: the Tauren ties the Night Elf (round 3: -19.8 +- 11.3 at 10,000 on a disjoint seed;
   round 2: -1.8 +- 11.8). Since the 2026-11-12 re-tune the Tauren wins it (+21 over four seeds at 10,000,
   tank_fairness-20261112-3). On the legal Phase 0 sets (each faction its own, 2026-12-08) the Night Elf leads the
   Tauren by 39.3 (2.5), paired over 40,000 fights. Default (the user's ruling of 2026-12-08): Night Elf at all three.
10. *(Removed 2026-11-04.)* It left the Blasted Lands buffs and the rum out of every tank request. The standards
   item 11 ruling of 2026-11-04 gives the tanks the full raid treatment (natural flasks included), so the bear takes
   them (Gear, Consumables, round 5).
