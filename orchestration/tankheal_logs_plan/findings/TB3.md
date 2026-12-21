# TB3: Rage income of warrior and bear tanks on the level 63 Hyjal bosses (logs vs sim rage rule)

Tool: tools/warcraftlogs/wclrage.py (+ test_wclrage.py, 6 pytest cases pass). Data: 12 warrior and all 13 bear
tank-kills of `log_tanks.json` (Dusksong, Anara, Gharalis, Kathris), read with includeResources. WCL points spent:
about 169 (of 200). Outputs: this folder (hits_*.txt, fit_*.txt, income.txt, maul.txt).

## How the logs show Rage
- includeResources puts the tank's Rage (classResources type 1, tenths) on every event it is the source (casts,
  resource changes) or target (hits taken, heals) of. A hit taken reads AFTER its own Rage; a special's cast reads
  BEFORE its cost; the cast of "Melee" (every white swing) reads AFTER the swing's Rage. Rage from damage taken and
  dealt is never an event, so each is the step between neighbouring readings with nothing else between.
- Clean samples: 634 hits taken (warriors 519 + 115 melee; bears 270 + 80) and ~230 swings.

## 1. Rage from swings dealt: the sim's rule is right
Every landed white swing gives exactly 3.46 x weapon speed (6.2 at 1.8 s, 6.9 at 2.0, 8.3 at 2.4, 9.7 at 2.8, 4.8
at 1.4); crit exactly x2 (12.4, 13.8, 16.6...); glancing = a hit; blocked = a hit; miss/dodge/parry 0. Bears:
11.2 a hit, 22.5 a crit (sim's own-gear bears 13.2-14.7 a landed swing vs the logs' 13.2-14.6 a swing). Heroic
Strike/Cleave swings give no Rage (cast to next reading is exactly the cost: HS 12, Cleave 17, Shield Slam 17, TC 17,
Sunder 12, Shield Block 10, Revenge 5-3 = 2; a miss refunds 80%). Both match foreverWhiteHitRage. No change.

## 2. Rage from hits taken: the rule fails on physical ticks and on spell hits; A(63) is 0.38, not 0.40
k = observed / (the sim's formula, A = 0.40, c at level 63, mana factor 0.57 and doubling where the rule has them).
Per hit, D read two ways: unmit (WCL unmitigatedAmount x our stance, before armor/resist, the rule's D for melee autos,
spells and ticks) and land (amount + absorbed, what landed with our modifiers in it, the rule's D for physical specials).

| hit class (log) | n | k with D = unmit | k with D = land |
|---|---|---|---|
| melee auto, warriors (stance 0.9) | 115 | 1.04 ± 0.01 | - |
| melee auto, bears | 80 | 1.11 ± 0.03 | - |
| melee auto of a mana user (Anara) | 16+42 | 1.06 ± 0.03 / 1.09 ± 0.03 (0.57 applied) | - |
| physical special (Shoot, Ricochet, Rupture direct, Boiling Scream direct) | 70 | 0.31-0.43 | 1.02-1.03 (as the rule: land) |
| physical TICK (Rupture, Boiling Scream, Vicious Bite) | 220 + 150 | **0.31-0.40** | 1.00-1.03 |
| non-physical spell hit (Lightning Aura, Haunt, Lunar Cascade) | 150 | 0.71-1.02 | 1.02-1.06 |
| spell tick (Singularity, Lunar Mark, Shadow Vent, Malady) | 150 | 0.74-1.03 | 1.02-1.03 |
| all non-melee pooled, warriors / bears | 519 / 270 | 0.50 / 0.51 | **1.021 ± 0.006 / 1.053 ± 0.018** |

So Rage from every hit that is not a melee auto = 2 x 2.5 x (1-A)/c x what landed (after armor, resist, our modifiers,
block, before absorbs), ticks and spells included: k = 1.00-1.03 in every ability, mana users too. The sim reads ticks
and spells on the hit BEFORE armor/resist (AttackerDamage), which is 2.6-3x too much on physical bleed ticks (Rupture
600 pre-armor, 195 landed: log 2.5 Rage, rule 6.6) and 1.1-1.4x on spells (Haunt landed/unmit 0.62).
- Mana factor: confirmed (Anara melee 0.57 x, k 1.06-1.09; her spells and ticks k 1.02 with it). But the encounter
  files never set the mana bar on Anara (no usesMana in tools/encounters/anara.json), so the sim gives her hits full
  Rage: sim Rage per 1000 HP lost on Anara 13.3-14.6 vs the logs' 9.0-9.1 (+45-60%). Kathris, Gharalis, Dusksong and
  Stormwraith read as Rage/no-mana attackers (resource type 1, no mana max): factor 1, right.
- A(63): from k: warriors melee 0.376 ± .005, other 0.387 ± .004; bears melee 0.334 ± .016, other 0.368 ± .011;
  inverse-variance mean **0.381 ± 0.003** (bear melee is the outlier: 2.5 SE high).
- Our modifiers: WCL's unmit is before our stance (landed/unmit = armor x 0.9 exactly), so D = unmit x stance is right.

Effect on a log tank's Rage per 1000 HP lost (rule applied to the log's own hits vs what the logs read):
Dusksong 18.7 vs 15.0 (rule +25%), Gharalis warriors 18.8 vs 15.5 (+21%), Gharalis bears 17.6 vs 15.7 (+12%),
Kathris 14.7 vs 15.3 (-4%), Anara 8.9 vs 9.1 (-2%, mana set).
Sim own-gear runs: Dusksong 17.1 (log 15.0, +14%), Gharalis warriors 16.2 (+4%), Anara 13.3-14.6 (+50%, mana missing),
Kathris warriors 13.4 (-12%), bears Gharalis 12.8 (-18%) and Kathris 12.5 (-27%): the bears' shortfall isn't the rule
(the rule over-gives on their hits); it is the sim's damage mix/exposure (sim tanks lose 11-24k HP a minute vs 37-55k in
the logs per tanking minute on Kathris/Gharalis), not explained here: needs per-ability Rage in a sim run.

### Proposed fix (a later wave; not made here)
1. rage.go foreverRageDamage: every non-melee-auto hit, periodic or any school, reads D = result.PreAbsorbDamage (what
   landed, our modifiers in it, as isForeverPhysicalSpecial's branch does now), instead of AttackerDamage x mods for
   spells and ticks. Melee autos stay on AttackerDamage x all modifiers x crit/crush. The doubling, the 0.57 for mana
   attackers (not for physical specials) stay.
2. foreverDamageTakenRageArmorRows: {63, 0.38} instead of {63, 0.40} (+3.3% Rage on everything; the row at 59 is 0.38,
   so 38% flat from 50 to 63).
3. tools/encounters/anara.json: mark Anara Chillwind as a mana user (target option uses_mana; her adds don't: Umbral
   Void reads Rage). Re-fit nothing else.
Tests: a Rupture-like physical tick 600 unmit / 195 landed gives 2.4 Rage not 6.6; a Haunt-like hit scales with landed.
Verify with `wclrage.py income`: sim Rage/kHP within 10% of the logs'.
Not needed: swing rule, Maul/HS decision rules.

## 3. The bears' Maul rate: not Rage-limited, and the "47%" is one bear
- 47% (11.1 Maul + 12.5 white) is the FIRST bear in the file (Skarb Each, Anara). All 13 bears together (925 s
  tanking, 358 swings): Maul 16.3/min, white 6.9/min, Maul share 70%; per bear 47% to 100% (median 78%).
- Rage doesn't ration them: Maul costs 8 (10 for a few), and only 1 of 10 swings with under 8 Rage went Maul; swings
  with 40+ Rage before them went Maul only 73% (143 of 197), the same as at 8-40 (75-89%). Bears sit at 90+ Rage 38%
  of their tanking time (warriors 38%). The non-Maul swings are not queuing the button in time (execution/APM).
- Sim: own-gear bears Maul 70% of swings (0.54-0.79: 0.75-0.79 on Anara/Gharalis, 0.54-0.63 on Kathris where the sim's
  exposure is low and it IS Rage-limited); the Balanced preset 0.78 Anara, 0.76 Gharalis, 0.61 Kathris and 0.96 on
  Dusksong, where no log bear tanked (the bleed-tick over-gain inflates it: item 2.1). So the sim matches the logs'
  70% except on Dusksong; after the tick fix Dusksong's Maul share should fall toward 0.8. Log bears have no Rage
  limit, the sim's presets sometimes do (Kathris).

## 4. Warriors' Heroic Strike: logs idiosyncratic, not Rage-limited
Queued specials (HS + Cleave) a minute while tanking: logs 17.5 Dusksong, 3.8 Anara, 10.6 Gharalis, 23.1 Kathris, all
at 40+ Rage mean (41-94; 16-71% of the time at 90+). The sim's: 34, 16, 18, 9.5 (Kathris low only because its sim
tank gets a quarter of the log tank's damage). Player choice (HS mostly used as a Rage dump with a free GCD): no sim change.

## Other data notes
- Windfury's extra attacks give swing Rage too (counted in income); bears/warriors use "Windfury Totem" damage events.
- WCL key limit is 1,000 points an hour (shared by all runs); a bear tank-kill cost 4-17 points, a warrior 3-5.
