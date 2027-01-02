# Protection paladin tank

The Protection paladin (`ProtectionPaladin`, `sim/paladin/protection`, `ui/protection_paladin`) as a tank
under Forever: the rules audit of every tank ability and talent, what was fixed and built, the tests, the
rotation, the synthetic gear, the three presets and their numbers. The tank workers' brief
(`orchestration/brief_tanks.md`) set the work; `docs/tank_sim.md` has the scoring (threat against survival,
healing needed, the encounters) and the first pass of this audit, which this builds on.

**Sources, best first** (`docs/data_sources.md`): Forever's newest client, 1.60.1.70753 (2026-11-02, which
writes the launch realms' October 30 hotfix into the tables; `tools/sources/wago.py`), its talent trees
(`tools/forever_talents/client/paladin.json`), wowsims/forever (github.com/wowsims/forever, its paladin code
and the in-game measurements its commits cite), then Classic. "Client" below means 70753's SpellEffect,
SpellMisc, SpellLevels, SpellPower, SpellCooldowns and SpellDuration rows.

## Realignment after the 70753 update (2026-11-04)

The tank work paused on 2026-11-03 for the update to client 1.60.1.70753 and Blizzard's November 2 development
notes (`orchestration/round_70753/`, standards 37 to 39). This audit had already been read against 70753's rows;
the restart checked what came after it and what master's paladin round changed in the same code.

- **Client 1.60.1.70755** (2026-11-03): every row of the tank's spells is 70753's (`wago.py` SpellEffect,
  SpellMisc, SpellLevels, SpellPower, SpellCooldowns, SpellDuration, SpellAuraOptions, SpellCategories, Spell,
  SpellName for Righteous Fury, every Seal of Fury rank, its hit and Judgement, the taunt, the four Holy Shield
  ranks, Holy Strike, Templar's Bulwark, Divine Shield, Divine Protection, Forbearance, Redoubt, Reckoning, Iron
  Creed, Shieldsworn, Shield Specialization, Sacred Duty, Steadfast Libram's aura, Judgement, Swift Judgement and
  Lay on Hands: no difference). wowsims/forever's 041cd46 (2026-11-03) adds Holy Shield rank 4 from 70755 with the
  values this sim has had since 2026-11-03 (221 a block, 8%, 240 mana, level 60).
- **Server hotfixes since**: push 113483 is rogue only; push 113542, the paladin rows of the same second
  (`round_70753/hotfix_113483_paladin.md`), is Vengeance's 5 stacks and Two-Handed Weapon Specialization's Holy
  school, neither of which a shield tank reaches. No row for a tank spell.
- **The notes' Protection lines**, against the sim (tiers: C client, N notes):

| Note | Tier | Sim |
|---|---|---|
| Righteous Fury: 33% all threat, 90% more on Holy (80% all threat since Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7) | N, C | right (`righteous_fury.go`, `TestRighteousFuryThreat`, `TestTuning1205RighteousFuryAllThreat`) |
| Righteous Fury at level 10, free with The Quick and the Dead | N, C | n/a at level 60 |
| Salvation, Mass Salvation, Revoke removed | N, C | SafeDPS's reference member makes 1 threat a point of damage (the orchestrator's `tank_score.go` and `tankbench -dps-threat`); no bench request carries Salvation |
| Judgement of Fury 3 sec | N, C | right (the taunt, 20232, isn't modelled: a tank on top gains nothing) |
| Reckoning performs its number of attacks by stacks; no stacks while sitting | N | right: the next swing spends every stored attack, up to 4 (`core.StoreExtraMHAttack`); sitting n/a |
| Divine Intellect to Protection row 1; Toughness row 3; Anticipation row 4; Templar's Bulwark row 3; Holy Shield row 5 | N, C | the 10-30 trees the sim already reads (`client/paladin.json`); no talent string moved |
| Sacred Duty row 2: 30 sec / 1 min off Divine Shield, Divine Protection and Templar's Bulwark, 5 / 10 sec off Forbearance, no Stamina | N, C | right (`TestTemplarsBulwark`) |
| Improved Seal of Fury, One-Handed Weapon Specialization removed | N, C | right (not in the tree) |
| Templar's Bulwark is a Magic effect and dispellable | N, **C**: 1311015's SpellCategories DispelType is 1 (Magic) in 70753 and 70755, 0 in 70707 (round 70753's `paladin.md` and foreverchanges.pro list it as notes-only; the client does carry it) | moves nothing: nothing in the sim dispels a tank's buff and no scoring encounter has a boss who dispels; the sim's auras have no dispel type to set |
| Improved Righteous Fury 3 / 6 / 9% (4 / 8 / 12% since Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7) | N, C | right (`TestTuning1205ImprovedRighteousFury`) |
| Shield Specialization 15 / 30% block value, 50 / 100% for 4% of max mana | N, C | right (its mana makes no threat) |
| Swift Judgement unleashes the seal, its own cooldown | N, C | right (master's `swift_judgement.go`; it judges Seal of Fury too) |
| Stoicism 10 / 20% off stun and charm | N, C | not simmed; worth nothing on the scoring bosses |
| Iron Creed 3 points, 10 / 20 / 30% Holy Strike threat, 2 / 4 / 6% damage taken for 6 sec | N, C | right (any Holy Strike, as wowsims/forever measured) |
| Shieldsworn | N, C | right (the tooltip names Holy Shield and Shield Specialization only, so a Shieldsworn Holy Strike rolls no Reckoning) |
| Two-Handed Weapon Specialization's threat cut | N, C | n/a with a shield |
| Talents lose the low-rank proc penalty; spells keep Forever's downranking penalty | N | master's `core/downrank.go` (b57f5cc0a). **Fixed here**: Seal of Fury's hit and Judgement of Fury, rank-less sub-spells, now carry their seal rank's learn level (`DownrankLevel`), as master's round did for Seal of Righteousness and Seal of Command; the top rank (58) loses nothing at 60. `TestSealOfFury` |

**Master's paladin round against this work.** The automatic merge left `sim/paladin/` consistent: master
changed `talents.go` (Vengeance, Two-Handed Weapon Specialization), `consecration.go`, `soc.go` and `sor.go`
(the downranking penalty), none of which a shield tank's Seal of Fury, Holy Shield, Holy Strike, Templar's Bulwark
or immunities read; nothing is applied twice or lost (every tank test passes). Two things the merge exposed:

- `TestProtection`'s settings runs (blank gear, the UI's `basic_prot` rotation) had dropped by about half since
  2026-11-03, not under 1% as this doc said: the rotation cast Holy Shield only while aura 20134 was up, the old
  Redoubt id that this work corrected to 20128, so it never cast it. Both UI rotations now read 20128 and cast
  Holy Shield rank 4; the suite is back within 0.5% of master's golden, except the unbuffed settings runs on
  blank gear (-2% to -16%: rank 4 costs 240 mana to rank 3's 195).
- `TestRaidForeverReportHashesStable`: the ten report paladin builds (Retribution, Shock Ret, Sub Holy and their
  duties) moved on the tank branch (659cad198) against master's hashes, and nothing here moves them further. Their
  DPS, TPS and every action's casts, damage and threat are identical to master's to the last digit; the result
  only lists 12 more auras at zero uptime (Seal of Fury's ranks, Divine Shield and Protection, Templar's Bulwark,
  Forbearance and so on, which the tank code registers for every paladin), and the hash covers the aura list. The
  paladin lines of `sim/testdata/report_hashes.txt` are rewritten for that reason alone. (The ten warrior lines also
  move on 659cad198, threat only, DPS identical; that is the warrior work's, not this.)
- `TestRetribution`'s two lines for this set (AllItems, 365.2 to 341.3 and 354.6 to 330.1) were stale since the
  70753 merge (bc2bfa009): master's round moved the Retribution baseline from 354.57 to 330.13 (its own
  `RetributionSyntheticSpellPowerOn-UseTrinket` line, equal to this set's trinket line before and after), and the
  merge took master's golden but kept the branch's values for lines master doesn't have. The set's own stats don't
  move them (the same 341.3 / 330.1 with the old or the new rings and main hand).
- The synthetic set's hit was the gear row's 3.2% (5.7% with Precision); the restart brief sizes it to the 8% cap
  counting talents (standards 4), +29 at Balanced (Gear, below).

**What the update moved** (Balanced, the mean of the six scoring encounters, the 2026-11-03 bench request: the
synthetic set before the hit change, Tauren, the old rotation; tankbench, 1,000 iterations): **2085 before, 1133
after**. The paladin's own rules moved it by -8 (2085 to 2077 with the old 0.7 reference, within the noise); the
SafeDPS reference member's 1 threat a point of damage (Salvation gone) is the rest, -944: SafeDPS 1572 to 1101.
Through rotopt's objective (the template's defaults, 2,000 iterations) it is 3348 to 2101.

## Rules audit

### Abilities

| Ability | Client (70753) | Sim before | Source, tier | Verdict |
|---|---|---|---|---|
| Righteous Fury (25780) | +33% all threat, +90% more on Holy (effects 4 and 0, each its own factor), 30 min, 30% of base mana | 1.33 x, Holy 1.9 x on top, on for the fight (option) | client | right; 1.8 x all threat under Forever since Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7 |
| Improved Righteous Fury's damage cut (Righteous Fury effect 1) | 0 base, the talent's 3% a rank | 3% a rank while Righteous Fury is on | client | right; 4% a rank under Forever since Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7 |
| Seal of Fury (20423 at 58, 1311649 to 20422 below) | 200 mana, 30 sec; each white hit 35 Holy (20418) + 10% of spell power; with a shield an absorb of 50% of the hit; Judgement of Fury (20414): 153 + 3.69 a level to 64, 8.76% spread, 42.9% of spell power, ranged table and a ranged special since the Nov 11 hotfixes (never dodged, parried or blocked), then a 3 sec taunt (20232) | **missing** | client; wowsims/forever's seal_of_fury.go reads the same | **built** (`seal_of_fury.go`); since Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7 (hotfix push 114696, 1.60.1.71309+hf) the absorb is 100% of the hit (effect 1, 50 -> 100) less the target level's share, 8.4% at 63, since 2027-01-02 (`core.LevelPayoutShare`, user ruling, Forever's Warcraft Logs), the hit 29 Holy + 8.2% of spell power at rank 7 (lower ranks 5 / 7 / 11 / 16 / 21 / 26, were 6 / 9 / 14 / 19 / 25 / 32) and Judgement of Fury 125 + 3.03 a level + 35.2% (lower ranks' base and per level cut the same ~18%): the rows' own values, no multiplier |
| Seal of Fury's effect 0 / Judgement of Fury's effect 2 | a dummy of 1607 + 42 a level, 9% / 18% of spell power | - | client, no tooltip names it | not read, a call (below) |
| Judgement of Fury's taunt (20232) | taunt, 3 sec | - | client | not modelled: a tank on top gains nothing from a taunt |
| Seal of Righteousness (20293) | the DPS audit's | right | client, wowsims/forever | right; 97 behind Seal of Fury at Balanced (Valor set) |
| Judgement (20271) | 6% of base mana, 10 sec, off the global cooldown, doesn't consume the seal | the same | client | right |
| Holy Shield (20925 / 20927 / 20928) | 30% block, 4 charges, 10 sec, 75 / 110 / 153 a block, 8% of spell power, 1.2 x threat, 100 / 150 / 195 mana at 30 / 40 / 50, one 10 sec category cooldown (931) | the same, each rank its own cooldown | client | right; the ranks now share their cooldown; under Forever since Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7 (hotfix push 114696) 62 / 90 / 125 a block and 6.5% of spell power (were 75 / 110 / 153 and 8%) |
| Holy Shield rank 4 (1239570) | 60, 240 mana, 221 a block (181 since Dec 7, hotfix push 114696), the rest as above | **missing** (the top rank was 20928) | client (new in the hotfix) | **added** |
| Holy Strike (10333) | 20 mana, 10 sec (category 2404), 50% weapon + 93 Holy, Holy school, melee table | the DPS audit's | client | right; its threat is its damage x Righteous Fury x Iron Creed (no flat threat in the rows) |
| Consecration (20924) | 565 mana, 8 sec, 8 sec cooldown | the DPS audit's | client | right |
| Templar's Bulwark (1311015, talent) | absorb 100% of max health, 8 sec, 110 mana, 5 min, off the global cooldown, Forbearance | **missing** (the talent did nothing) | client; wowsims/forever's templars_bulwark.go | **built** (`templars_bulwark.go`) |
| Divine Shield (642, 1020) | immune to all, -50% damage dealt, 10 / 12 sec, 75 / 110 mana, 5 min (category 37), Forbearance | missing | client | **built** (`divine_shield.go`), not in a scoring rotation |
| Divine Protection (498, 5573) | immune to all, pacify, 6 / 8 sec, 15 / 35 mana, the same category | missing | client | **built**, not in a scoring rotation |
| Forbearance (25771) | 1 min, Sacred Duty -5 sec a rank | the same | client | right |
| Lay on Hands (10310) | heals max health, drains all mana, 550 mana to the target, 20 min | the same, cast by name only | client | right (a health button, out of scoring) |
| Devotion Aura (10293) | 735 armor | the raid buff's 735 under Forever (both factions) | client | right: the tank's own aura is the raid's |
| Blessing of Kings (20217) | 10% stats, 1 hr | the raid buff | client | right |
| Blessing of Sanctuary (20911-20914) | **no row**: gone from Forever | registered when chosen | client | **fixed**: Classic only |
| Exorcism, Holy Wrath, Hammer of Wrath | the DPS audit's | right | client | n/a on the scoring bosses (no Undead or Demon, execute only) |
| Taunts | Forever has no Righteous Defense or Hand of Reckoning trainer spell; Judgement of Fury is the taunt | - | client | n/a |

### Talents (Protection, and what a tank build reaches elsewhere)

| Talent | Client (70753, the trait ranks) | Sim before | Source, tier | Verdict |
|---|---|---|---|---|
| Divine Intellect | 2% Intellect a rank | the same | client | right |
| Redoubt | 10% of damaging melee hits taken give 6% block a rank (5/5: 30%) for 10 sec or 5 blocks (20128) | the same, aura id 20134 (no such spell) | client | right; id fixed to 20128 |
| Precision | 1% melee and spell hit a rank | the same | client | right |
| Guardian's Favor | Blessing of Protection and Freedom | not simmed | client | worth nothing on a boss |
| Sacred Duty | -30 sec a rank off Divine Shield, Divine Protection and Templar's Bulwark, -5 sec a rank off Forbearance | Forbearance only (the spells didn't exist) | client | **fixed** with the spells |
| Templar's Bulwark | see Abilities | missing | client | **built** |
| Improved Hammer of Justice | Hammer of Justice's cooldown | not simmed | client | worth nothing on a boss |
| Shield Specialization | +15% block value a rank; a block (or a Shieldsworn Holy Strike) restores 4% of max mana, 50% a rank, once every 3 sec | the same, but the mana made threat | client: 1310925 has the no threat attribute (Attributes_1 0x400); wowsims/forever reads it the same | **fixed**: its mana makes no threat (`core/mana.go` honours a source's NoThreat for mana, as for Rage) |
| Toughness | 2% armor from items a rank | the same | client | right |
| Swift Judgement | a free Judgement on its own 1 min cooldown, off the global cooldown | the same | client | right |
| Improved Righteous Fury | 3% less damage taken a rank with Righteous Fury (4% since Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7) | the same | client | right |
| Anticipation | 4 Defense a rank | the same | client | right |
| Stoicism | stun and charm durations | not simmed | client | worth nothing on the scoring bosses |
| Holy Shield | see Abilities | ranks 1-3 | client | rank 4 **added** |
| Reckoning | 8% a rank after a block (at most once every 1.5 sec), 20% a rank after a crit taken; up to 4 stored extra attacks, spent by the next swing | the same, but the 1.5 sec held crits back too | client ("Cannot occur from Blocks more than once every 1.5 sec"), wowsims/forever | **fixed**: the cooldown is the blocks' |
| Iron Creed | +10% Holy Strike threat a rank; with Righteous Fury a Holy Strike takes 2% a rank off damage taken for 6 sec | the same, but only after a Holy Strike that landed | client; wowsims/forever checked in game that a missed or avoided Holy Strike still gives the cut (talents_protection.go) | **fixed**: any Holy Strike |
| Shieldsworn | Holy Strike 4 sec faster, deals Holy Shield's damage and rolls Shield Specialization's mana without a charge or cooldown; spells blockable for 6 sec (1328551) | the same, but the spell block | client | right; the spell block is moot: the encounters' magic is unblockable either way (wowsims/forever reads it as letting melee of any school be blocked) |
| Benediction (Retribution) | 2% off instant costs a rank | the same | client | right |
| Improved Judgement (Retribution) | -1 sec a rank | the same | client | right |
| Deflection (Retribution) | 1% parry a rank | the same | client | right |
| Eye for an Eye (Retribution) | 5% of a crit taken back, a rank | not simmed | client | live since 2026-12-21 (a raid boss crits at Classic's 5.6% less 0.04% a Defense point past 300, docs/tank_sim.md), but small: Max threat, the lowest Defense (366, 3.0% crits), takes about 7 DTPS from crits, so 2/2 would hand back about 0.7 DPS, near 1 TPS under Righteous Fury, for 2 points behind Retribution's 15 point row (the presets spend 10 to 13 there). Not simmed, so the talent search can't take it, and it wouldn't pay ([The wave 4 re-search](#the-wave-4-re-search-2026-12-21)) |
| Pursuit of Justice (Retribution) | movement speed | not simmed | client | worth nothing in the score; a call (below) |

### Relics

| Libram | Client | Verdict |
|---|---|---|
| Steadfast Libram (279247, crafted) | +30% block value while Holy Shield is up (1306749, aura 272) | **built**, added to the other block value percents as Shield Specialization's (the same aura); the preset's libram |
| Sentinel's Libram (272434, a dungeon drop) | Swift Judgement -10 sec | **built**; 104 behind Steadfast at Balanced |
| Libram of Law (272435) | 4% on Judgement of Righteousness and Judgement of Fury | Judgement of Fury **added** to it; 98 behind Steadfast |

### Threat, as the sim has it

- Everything the paladin does is threat = damage x the spell's multiplier x 1.8 (Righteous Fury's all threat;
  1.33 before Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7),
  and Holy spells x 1.9 more. Holy Shield's block damage carries 1.2 on top, Holy Strike Iron Creed's 1.3 at 3/3.
  The client states no flat threat on any paladin spell, so there is none (wowsims/forever has none either).
- Mana gains make 0.5 threat a mana under Forever (the raid's Judgement of Wisdom, mana potions), split over
  the enemies, except a source with the no threat attribute: Shield Specialization's.
- Not modelled: the taunt. Seal of Fury's absorb makes no threat (it heals nothing).

## What was built and fixed

- **Seal of Fury**, all seven ranks, with its absorb and Judgement of Fury; `PaladinSeal.Fury` (proto
  `paladin.proto`, 3) for the primary seal option and the UI. On the Valor set at Balanced it scores 97 over
  Seal of Righteousness.
- **Holy Shield rank 4** and the shared cooldown. The bench's rotation cast rank 3.
- **Templar's Bulwark**, **Divine Shield** and **Divine Protection**, with Sacred Duty's cooldown cut. None
  fires by itself: a rotation casts them by name (on a health condition in the UI, on a timer in scoring).
- **Shield Specialization's mana makes no threat**; **Reckoning's** block cooldown no longer holds back crits;
  **Iron Creed** from any Holy Strike; **Redoubt's** aura id; **Blessing of Sanctuary** Classic only.
- **The tank librams** (Steadfast, Sentinel's) and Libram of Law on Judgement of Fury.
- **What it costs the class to leave the health buttons out of scoring:** Templar's Bulwark on a timer (cast
  from 10 to 20 sec in, then on cooldown) is worth about 280 to 320 score points at Balanced (it's the
  difference between the rotation with and without it, 3,000 iterations, the six scoring encounters), so the
  presets keep it on that timer, which reads no health. Divine Shield, Divine Protection and Lay on Hands stay
  out: an immunity's worth depends on what the boss does to an immune tank (a call, below), and Lay on Hands
  heals in reaction to health.

## Tests

`sim/paladin/protection/tank_test.go`, a level 60 Human paladin with a sword and a shield against a level 63
boss under Forever; each checks the mechanic against the same paladin without it:

- `TestHolyShieldRank4`: cost, level, 30% block, 10 sec, 4 charges, the shared cooldown, 221 + 8% of spell
  power a block, threat 1.2 x 1.9 x 1.33, a block spends a charge and deals the damage.
- `TestSealOfFury`, `TestSealOfFuryNeedsShield`: cost, duration, a white hit's 35 + 10% of spell power at
  Righteous Fury's threat, the absorb of half of it (a boss swing loses exactly that), none with a
  two-hander, none on a miss, Judgement of Fury's range at level 60 and that Judgement judges it.
- `TestTemplarsBulwark`: cost, cooldown, no global cooldown, Forbearance, the absorb holds exactly max
  health, refused under Forbearance, Sacred Duty 2/2's 4 min and 50 sec Forbearance, nothing without the talent.
- `TestDivineShieldAndProtection`: 0 damage taken, half damage dealt and back, the shared cooldown, Divine
  Protection stops the swings and they come back.
- `TestRighteousFuryThreat`: 1.33 all threat, 1.9 on Holy Strike, a white swing's own multiplier untouched,
  Improved Righteous Fury 9% only with Righteous Fury.
- `TestProtectionStatTalents`: Anticipation's 20 Defense and its 0.8% dodge on the tank sheet, Toughness'
  10% of item armor, Redoubt's 30% block, 10 sec, gone after 5 blocks, a 10% proc rate over 20,000 swings,
  Shield Specialization's 30% of the shield's block value, Precision's melee and spell hit, Divine Intellect.
- `TestShieldSpecializationMakesNoThreat`: 4% of max mana and no threat, where 100 other mana makes 66.5.
- `TestIronCreedAndShieldsworn`: 1.3 x Holy Strike threat, the 6% cut after a missed Holy Strike, none
  without Righteous Fury, Shieldsworn's 6 sec cooldown and Holy Shield's damage without a charge.
- `TestReckoning`: a 40% chance a block at 5/5. `TestReckoningCharges` (retribution package): two crits store
  two charges, many blocks inside 1.5 sec one.
- `TestBlessingOfSanctuaryGone`.
- `TestProtection` (the class suite) and `TestRetribution` moved: Iron Creed, Reckoning and Holy Shield's
  shared cooldown move the prot suite's item runs by under 1%, and the new tank items join both suites' item
  runs. (Its settings runs fell by half until the 2026-11-04 fix of the UI rotation's Redoubt id, above.)

## Rotation

`tools/rotopt/paladin_tank.go` (`-template paladin_tank`): the seal (Fury or Righteousness) kept up and judged
on cooldown with Swift Judgement, Holy Shield on cooldown and before the pull, Holy Strike on cooldown,
Consecration above a mana floor, Templar's Bulwark on a timer, mana floors for each. Nothing reads the tank's
health. The paladin keeps none of the raid's debuffs itself (`tankscore.OwnDebuffs` unchanged): Judgement of
Fury leaves no debuff, and the raid's Judgements are other paladins'.

## Flask and weapon oil after the Natural flask cut (2026-11-12)

Client 70862 halved the Natural flasks (30 Stamina, a 2% zone bonus), so each preset's flask was re-picked by its own objective (tank_fairness-20261111-1): the request against copies with each other flask, 3,000 iterations at seed 1, the winners at 10,000 on seeds 1 and 2 (`abtest`, paired, six-boss mean at the preset's weight). Max survival takes the Flask of Supreme Power for Natural Precision: +145.6 ± 7.9 / +151.5 ± 8.7 (the Titans
+132.7 / +141.3, and 13.0 ± 5.0 / 10.2 ± 5.8 behind Supreme head to head), 1,564.8 → **1,730.7** with the oil below
(seed 1). Max threat and Balanced already took Supreme Power. All three presets swap the Elemental Sharpening Stone
(raid-only source, Molten Core plans, which the consumables pass rules out for launch phase 1) for the Wizard Oil, which
also scores more: Max threat +18.9 ± 0.2 / +18.9 ± 0.2, Balanced +19.8 ± 0.4 / +19.1 ± 0.4, Max survival +20.2 ± 1.0 /
+18.8 ± 1.0. Not adopted: the Brilliant Wizard Oil (+52 to +53), raid-only too. Food, Zanza and elixirs re-screened
under the new flask: nothing else moves. Whole requests, old against new (10,000, seed 1): Max threat 3,168.8 →
**3,188.0**, Balanced 2,755.3 → **2,775.2**.

## Judgements as ranged attacks (November 11 hotfix, 2026-11-12)

Re-searched on the current requests with `rotopt -template paladin_tank` over the six bosses (1,000 iterations a
candidate, 3,000 to confirm, Templar's Bulwark frozen at 10 sec, no Divine Shield): knobs and talents at each
weight. Max threat (3,245.9 ± 4.2) and Balanced (2,804.5 ± 6.7) keep every knob and string. Seal of Righteousness
loses heavily at all three weights. Max survival's knob search picked Consecration down to 80% mana (from 60%,
1,775.7 → 1,784.0, noise 17), but paired `abtest` at 10,000 iterations does not separate it: six-boss +3.1 ± 5.5
(seed 1) and +3.3 ± 5.5 (seed 2), and -4.2 ± 4.4 / -6.1 ± 4.1 without Broodlord, so it stays at 60%. Its talent
search drifted on noise to a lower score (1,751.2 against 1,775.7 at the start). Nothing changes for the tank.

## Holy Strike rolls Windfury Totem (November 13 hotfixes, 2026-11-15)

Re-searched as in the November 11 round (six bosses, 1,000 iterations a candidate, 3,000 to confirm, Templar's
Bulwark frozen), with two new template knobs for Holy Strike's Windfury timing (`wfIcdGate`, hold it during the
totem's 100 ms internal cooldown; `swingGap`, hold it when the next swing is that close). Knobs and talents at each
weight: nothing changes. Balanced's search picked Consecration at any mana (from 60%), but `-eval` at 10,000 iterations
gives +0.9 (seed 1) and +0.7 (seed 2), noise. `wfIcdGate` is -0.7 to +0.0 at the three weights (10,000 iterations,
two seeds), `swingGap` at 1,000 iterations -6.3 to +0.9 against noise 1 to 14. Seal of Righteousness still loses (-43
Max threat, -92 Balanced, -204 Max survival). Max survival's talent search moved Precision 1 to Divine Intellect on a
mana tie-break, -36 at 10,000 iterations on both seeds; Max threat and Balanced kept their strings.

## Class tuning, December 7 (2026-12-05)

Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: Righteous Fury 80% all threat (was 33%), Seal / Judgement of
Fury and Holy Shield's damage x0.82, Seal of Fury absorbs 100% of its damage, Improved Righteous Fury 4 / 8 / 12%.
(Settled 2026-12-06 from hotfix push 114696: the rows cut each rank's base points, per level and coefficient by
about 18%, rounded to whole points: Seal of Fury 35 -> 29 and 10% -> 8.2%, Judgement of Fury 153 + 3.69 -> 125 + 3.03 a
level and 42.9% -> 35.2%, Holy Shield 221 -> 181 and 8% -> 6.5%. The sim takes those rows since; the x0.82 below was
the guess this round tuned on. Base and spell power come out the same as x0.82, but the raid's Judgement of the
Crusader (161 Holy damage taken, added through each spell's coefficient outside the damage multiplier) now drops with
the coefficients, so at 180 s, 1,000 iterations, seed 1 (tankbench) the presets move: balanced 3403 -> 3352 (its
objective; SafeDPS 2145 -> 2121), max survival 1246 -> 1193 (1702 -> 1679), max threat 4148 -> 4136 (2240 -> 2234). Improved Righteous Fury's trait curve 82954 reads -4 / -8 / -12 in push 114696.)
Re-tuned as in round 5 (rotopt `-template paladin_tank` on the six scoring bosses, 1,000 a candidate, 3,000 to confirm,
`-freeze bulwarkAt`; paired `abtest`, 10,000 on seeds 1 and 2 for every change taken):

- **Seal.** Seal of Righteousness now beats Seal of Fury at Max threat (+159.6 ± 0.7 / +160.2 ± 0.7: +105 SafeDPS a
  boss for 60 to 90 more healing needed) and at Balanced (+27.2 ± 1.6 / +23.6 ± 1.5, all of it Vaelastrasz, +236; the
  other five lose 10 to 35 each). Max survival keeps Seal of Fury, whose absorb is worth more there (-278 at w = 3).
- **One seal on every boss (user ruling 2026-12-05, tank_rotations-20261205-2).** No preset switches seal per boss (no
  APL or request reads the boss), and each keeps the seal that wins the most bosses, paired `abtest`, 3,000
  iterations, seed 1, the six scoring bosses (Ragnaros reported). Balanced: Seal of Fury wins Broodlord +29.5 ± 13.1,
  Chromaggus +8.4 ± 2.9, Golemagg +30.4 ± 5.6, Onyxia +52.1 ± 14.5 (four of six; Ragnaros +133.7 ± 38.2) and loses
  Magmadar -5.7 ± 4.7 and Vaelastrasz -243.5 ± 3.9, so **Balanced goes to Seal of Fury** (scoring mean 4,501.8 to 4,480.5,
  -21.5 ± 3.6 paired; its gear, talents and Consecration stay Max threat's). Max threat keeps Righteousness (six of six,
  Fury -131 to -291 a boss, mean -161.6 ± 1.3; Ragnaros -95.3). Max survival keeps Fury (five of six, Righteousness
  -278.1 ± 8.8; only Vaelastrasz +49.7 ± 8.9; Ragnaros -353.0).
- **Talents.** The searches at each weight keep Max threat's and Balanced's strings (under either seal); Max threat's
  string is +8.5 ± 5.6 at w = 1, a tie. Max survival's search from its own string finds nothing, but Balanced's string
  (Improved Seals 5 and a fifth point of Divine Strength over Anticipation 5 and a point of Toughness) beats it at w = 3:
  +35.9 ± 8.8 / +47.9 ± 8.7. With every threat point worth 80% more, the threat talents now buy more than the
  survival ones even at w = 3. **Max survival takes `05005-25300102413001531-5023`.**
- **Balanced is Max threat's build.** Max threat's whole request beat Balanced at w = 1 (+112.3 ± 8.6, 3,000): its
  Phase 0 gear list +85.1 ± 4.6 / +78.9 ± 4.3, Consecration at any mana +17.1 ± 1.8 / +16.5 ± 1.8 on top, its talents
  inside the noise; the consumables are already the same. So Balanced's request and gear file are now Max threat's
  (the seal aside, see above) (kept as their own files, as Max survival was in round 3). The Balanced gear list was searched under
  the old score; a Phase 0 re-search at w = 1 may find better.
- **Improved Righteous Fury** (12% now): its three points are worth 326 at Balanced and 729 at Max survival (the
  searches' Divine Intellect / Sanctified Judgement swaps); two points 92 at Max threat. Every preset keeps 3/3.
- **Gear.** Max survival on Max threat's list -159 ± 19, on Balanced's old list -17 ± 20: it keeps its own.

Before (the published report, 1,000 iterations, seed 1) and after (`tankbench`, the same), six-boss means at each
preset's own weight:

| Preset | Score | SafeDPS | TPS | DTPS | Healing needed |
|---|---|---|---|---|---|
| Max threat | 4,054 → **5,224** | 2,202 → 2,795 | 1,959 → 2,479 | 444 → 455 | 376 → 387 |
| Balanced | 3,296 → **4,491** | 2,098 → 2,795 | 1,860 → 2,479 | 420 → 455 | 323 → 387 |
| Max survival | 1,660 → **2,787** | 1,681 → 2,133 | 1,494 → 1,892 | 380 → 363 | 208 → 182 |

The step 1 rules alone, on the old presets: 5,065 / 4,373 / 2,762; the re-tune adds +159 / +117 / +25.

## The wave 4 re-search (2026-12-21)

**How the shipped presets play (2026-12-22).** Ideal play, every raid buff, each boss at its logs' median kill, the
stand-in healer and no dispels ([What the shipped presets assume](tank_sim.md#what-the-shipped-presets-assume-2026-12-22)).
Every preset presses Templar's Bulwark under 25% health in the survival replay, and a Dwarf Stoneform under 60%
(`tankScoring.stoneformBelow` 0.6: +2.2 ± 0.6 / +5.4 ± 1.7 / +13.9 ± 4.2 on seed 2 against Stoneform on cooldown,
Max threat / Balanced / Max survival; [Stoneform](tank_sim.md#stoneform-2026-12-22)).

Every preset was searched again after the tank and heal fixes of the Warcraft Logs comparison
(`orchestration/tankheal_logs_plan`, tank_behavior TB8): raid bosses crit at Classic's rate (Defense counts to 440), and
Templar's Bulwark is pressed by the survival replay when health drops (`TankScoring.templars_bulwark_below`,
[Emergency buttons](tank_sim.md#emergency-buttons-2026-12-21)). On the four Hyjal bosses at the final objective, in the
spec's order: consumables, gear, talents, knobs, then the button's threshold. Screens with paired `abtest` (1,500 to 3,000
fights, seed 1), the searches with rotopt and `bis_phase0.sh` (below), and every change paired against the shipped
request at 10,000 fights on seeds 1 and 2, as the re-tune of 2026-12-14. The four-boss mean, shipped → now:

| Preset | Score, seed 1 | Paired gain, seed 1 / 2 | What changed |
|---|---|---|---|
| Max threat | 2,770 → **2,806** | +36.2 (0.5) / +36.0 (0.5) | Bulwark button, Elixir of Holy Power |
| Balanced (default) | 2,309 → **2,400** | +91.3 (1.9) / +96.1 (2.0) | Bulwark button, Elixir of Holy Power |
| Max survival | 1,216 → **1,511** | +295.0 (5.7) / +287.2 (5.9) | Bulwark button, Elixir of Holy Power, Flask of Supreme Power, talents |

- **Templar's Bulwark under 25% health** at every preset, its timer line gone from the requests (with the button set,
  the timer line is dead: dropping it moved nothing, 0.0 paired). Thresholds at 2,000 fights, the button against the
  shipped timer: Balanced +72.6 (15%), +78.2 (20%), **+80.8 (25%)**, +77.1 (30%), +76.2 (35%), +71.7 (40%), ± about 4;
  Max survival +151 to +163 over 15 to 40% (± 9.5); Max threat +25.1 at 25% (+19.1 at 40%, ± 1.2). Rechecked on the
  final requests (3,000): 25% stays best or tied at all three (20%: Balanced −3.1 (1.8), Max survival −5.6 (3.9), Max threat
  +0.1 (0.5)). The UI's APLs press it under 25% health (`currentHealthPercent`), since the UI has no replay.
- **Elixir of Holy Power** (`firePowerBuff: ElixirOfGreaterFirepower`, Forever's +40 Holy on the Greater Firepower's
  item) on top of the Greater Arcane Elixir: Balanced +18.2 (0.9), Max survival +28.6 over Supreme Power alone. In place
  of the Arcane Elixir it only ties it (+0.8 (0.5)), so both are taken. It was in no tank request before.
- **Flask of Supreme Power at Max survival** (was the Titans since the Phase 0 set): +42.1 (6.7); the Titans lose −54.1
  (2.8) at Balanced and −42.5 (1.1) at Max threat. Every Natural flask and Distilled Wisdom lose at every preset
  (−18 to −104). The logs' paladins mostly ran the Titans (11 of 13, R-AUDIT/TB2), so the bench's Holy damage being higher
  than theirs is partly the bench's choice of flask and elixirs, which the search confirms is the better one. Nothing else
  moved: Superior Defense for the Phalanx −1.4 to −2.6, Elixir of Giants, Greater Agility, Ground Scorpok Assay and
  R.O.I.D.S. all lose, Dirge's Chops tie the soup at Balanced (+1.1 (2.5)) and Max survival keeps them (the soup −14.9).
  The Brilliant Wizard Oil scores +6.8 (Balanced) and +20.6 (Max survival) but is raid-sourced, which the consumables
  standard still rules out, so the Wizard Oil stays.
- **Gear: unchanged.** `PHASE=1 tools/rotopt/bis_phase0.sh` for each preset (the scored shortlist at 500 fights, then
  the search at 400 a candidate, a screen at 150 keeping 6, the ranking of 15 a slot confirmed at 1,500; lighter than the
  script's tank defaults, for a machine shared by several searches). It proposed Basaltus' Seal and Superior Defense on
  the cloak for Balanced and Gorget of Remorse for Max threat, and nothing for Max survival. Paired at 3,000 none held:
  Balanced +11.3 (4.1) / +0.2 (3.4), Max threat −1.3 (1.3) / −0.9 (1.3). Max survival's ranking put 29 items ahead of
  their picks (up to 50 at 400 fights), and none was ahead paired at 3,000 (best +11.5 (10.4)). The lists and sets stay
  the 2026-12-18 ones. Defense is worth something now, though not enough to move a pick: per point, on the current sets
  (the shortlist's weights), Balanced 1.60 (Stamina 0.48, Dodge 9.0 a percent), Max threat 0.42, Max survival 4.98 (Stamina
  1.96). The sets sit at 398, 366 and 414 Defense (434 with Max survival's new Anticipation 5).
- **Talents.** rotopt `-talent-search` (500 a candidate, 2,000 to confirm) on the new consumables and button. Max
  survival takes **`01-25300102513501531-50233`**: Anticipation 5 for Improved Seals 5 (+86 in the search), Toughness 1
  and Sanctified Judgement 3 for four points of Divine Strength; paired +49.0 (10.7) / +48.5 (9.7) (and the search's
  second round, `04-25300102513501531-5023`, +46.5 (10.7) / +41.8 (9.5), ties it, +2.5 (6.9)). Balanced's search
  offered Shield Specialization for Reckoning (+5.1 (4.1)) or for Improved Judgement (+2.7 (3.9)): noise, so it keeps its
  string. Max threat's found nothing. Eye for an Eye is not simmed (about 1 TPS, see the Talents audit).
- **Knobs.** rotopt from the shipped knobs, Bulwark's timer frozen off (1,000 a candidate, 3,000 to confirm): every
  preset keeps its knobs (Max threat's best +0.1, Max survival's and Balanced's the start).

Max threat and Max survival no longer share a string: `TalentsLevel60` is Max threat's, `TalentsLevel60MaxSurvival`
Max survival's (`ui/protection_paladin/presets.ts`). The 2026-12-14 tables below are history.

## The shipped presets now (re-tune of 2026-12-14)

Every preset was re-searched on the final objective; the method and gains are in [The re-tune of 2026-12-14](tank_sim.md#the-re-tune-of-2026-12-14). Scores below the re-tune were measured on the old objective (a hard threat ceiling of 1,150, a DPS slot of 900, healing needed on the flat stream); the model now is the [threat curve](tank_sim.md#the-threat-curve) f(x) = E[min(x, D)], a DPS slot of 1,030 and [healing needed on the reactive shape](tank_sim.md#healing-needed-on-the-reactive-shape) (k95 times the mean stand-in rate), so old scores and healing-needed figures in this file are not comparable with today's.
The tables below are the history. Where one disagrees with this list, this list wins
(`tools/tankbench/req/paladin_protection_*.json`, `ui/protection_paladin/presets.ts`).

| Preset | Talents | Seal and rotation | Re-tune gain (seed 1 / 2) |
|---|---|---|---|
| Max threat | `05005-25300102413001531-5023` (Shield Specialization 2 for Anticipation 2; Max survival's string) | **Seal of Fury** (was Righteousness since the Dec 7 tuning: it wins Kathris, Anara and Dusksong and loses Gharalis), put back under 3 s left | +16.3 / +19.6 |
| Balanced (default) | `05005-25300100413201531-5023` (the 2026-12-04 string; its talent search gained nothing significant; it is no longer Max survival's build) | Seal of Fury put back under 2 s left; Templar's Bulwark from 9 s (was 10) | +8.7 / +10.3 |
| Max survival | `05005-25300102413001531-5023` (unchanged) | unchanged | none (knobs about 0, talents -36) |

**Since 2026-12-21** ([the wave 4 re-search](#the-wave-4-re-search-2026-12-21)) all three press Templar's Bulwark under 25% health in place of its timer and take the Elixir of Holy Power; Max survival also takes the Flask of Supreme Power and `01-25300102513501531-50233`.

All three seal Fury now, one seal on every boss. In the UI, `TalentsLevel60` is the string of Max survival and Max threat and
`TalentsLevel60Balanced` Balanced's. The "Balanced is Max threat's whole build" and "Seal of Righteousness" lines in the
history are superseded.

## Presets (step 6)
> **Superseded by [the shipped presets now](#the-shipped-presets-now-re-tune-of-2026-12-14):** the table's talents and seal for Max threat and Balanced changed on 2026-12-14, and its scores are on the old objective.


The presets now (round 5: Balanced on Max threat's talents and boots, Greater Agility boots at every preset, Max
threat's Consecration at any mana; the rest of the rotation unchanged since the first round):

| Preset | Weight | Race | Talents | Rotation | Request, APL |
|---|---|---|---|---|---|
| Max threat | 1/3 | Undead | `05005-25300100413201531-5023` | **`seal=2`** (Seal of Righteousness, since the December 7 tuning), `consecrationMana=0` | `paladin_protection_max_threat.json`, `level60_max_threat.apl.json` |
| Balanced (default) | 1 | Undead | `05005-25300100413201531-5023` (Max threat's whole build since the December 7 tuning) | Max threat's | `paladin_protection_balanced.json`, `level60_balanced.apl.json` |
| Max survival | 3 | Undead | **`05005-25300102413001531-5023`** (since the December 7 tuning) | the template's defaults (Seal of Fury) | `paladin_protection_max_survival.json`, `level60_max_survival.apl.json` |

Enchants since round 5, every preset, one shared UI gear set (`level60_phase1_synthetic.gear.json`; Max threat's own
set is gone): wrist Superior Deflection 1248665, shield Lesser Block 863, cloak Agility 1219587, boots Greater Agility
1887. Consumables as round 4 left them (below); Max threat and Balanced now differ in the Zanza slot and Max threat's
Consecration condition only.

**Enchants per weight (2026-11-12, tank_fairness-20261112-2).** Every legal Phase 1 enchant screened slot by slot at
3,000 iterations (seeds 1 and 2), then the winners paired at 10,000 on seeds 1 and 2 against the old set (six-boss
mean, own weight). Each weight now has its own UI gear set: Balanced `level60_phase1_synthetic.gear.json`, Max threat
`..._max_threat.gear.json`, Max survival `..._max_survival.gear.json`.

| | head, legs | neck | wrist | gloves | chest | gain at 10,000 (seed 1 / 2) |
|---|---|---|---|---|---|---|
| was (all three) | Voracity Stamina 1507 | Strength 1249019 | Superior Deflection 1248665 | Superior Strength 1248640 | Greater Stats 1891 | |
| Max threat | Voracity Agility 1508 | Spell Power 1249057 | Greater Spellpower 1220624 | Holy Power 1213622 | Mystic Rugged Armor Kit 1254966 | +70.5 / +71.2, then the kit +4.3 / +3.8 |
| Balanced | Voracity Agility 1508 | Spell Power 1249057 | Superior Deflection | Holy Power 1213622 | Greater Stats | +53.5 / +53.3 |
| Max survival | Voracity Agility 1508 | Agility 1249059 | Superior Deflection | Holy Power 1213622 | Greater Stats | +75.2 / +76.7 |

Gloves Holy Power (+20 holy damage, a non-raid formula, standards 7) is the biggest single slot at every weight (+26 to
+28, TPS +11); the finding's Greater Agility gloves tie it at Max survival on seed 1 and lose on seed 2 (gH − gA: −3.1 /
+14.5 / −1.3 / +8.7 on seeds 1 to 4), and give up 30 at the other two weights. Balanced's neck: Spell Power over Agility by
+2.7 / +2.5 (paired, in the full set). A rescreen of every slot on the new sets (3,000, seed 1) found nothing else over +3
but the kit at Max threat.

**Round 3 (2026-11-04, tank-paladin-3, on master a096b3e: mana-gain threat without the threat multiplier,
tank_mechanics-20261104-12; disjoint tank-tool seeds, tank_rotations-20261104-13).** The same search as round 2
(rotopt on the six scoring encounters, 1,000 iterations a candidate, 3,000 to confirm, `-freeze bulwarkAt` at
10), plus the enchant A/Bs round 2 skipped (tank_fairness-20261104-8, tank_gear-20261104-3 / -7). Every choice
resting on a paired difference was checked on a second, disjoint seed (`-seed 2`); a change is taken only over
twice its paired error on both. The raw output, scripts and exact commands are in
`orchestration/tank_handoff/paladin/round3/` (`ab_summary.txt` has every A/B).

- **Shield** (round 2's 929 is gone from the database; 1886 Greater Stamina +9 is the start). Paired, 3,000, B
  minus 1886, seed 1 / seed 2, at w = 1/3, 1, 3: **Lesser Block 863** (+2% block, a world-drop formula)
  +24.6 ± 1.8 / +20.2 ± 1.8, +35.3 ± 4.0 / +37.0 ± 4.4, +68.8 ± 11.7 / +76.8 ± 12.9: **taken at every
  preset**. Lesser Protection 848 (+30 armor) -3.8 / -9.0 / -24.8 and Superior Spirit 1890 -4.8 / -11.0 / -31.1
  lose. Not tried: Frost Resistance 926 (standards 36: no resistances), Off-Hand Wisdom 1219579 (held-in-off-hand
  items only), Law of Nature 7603 (Season of Discovery), Stamina +5 852 (below 1886).
- **Wrist: Superior Deflection 1248665 against Greater Stamina 1886**: +10.5 ± 2.1 / +4.8 ± 2.0, +20.8 ± 4.6 /
  +17.6 ± 4.6, +64.2 ± 13.3 / +59.8 ± 13.4: **taken at every preset**, as the warrior did.
- **Cloak: Superior Defense 1889 against Agility 1219587**: -3.1 ± 1.2 / -4.7 ± 1.3, -2.1 ± 2.7 / +0.2 ± 2.5,
  -0.2 ± 8.0 / +8.6 ± 7.3; on the new wrist and shield -4.3 / -6.2 / -14.8 (seed 1). **Agility stays** at every
  preset.
- **Boots: Greater Agility 1887 against Greater Stamina 929** (on the new wrist and shield): +7.5 ± 1.5 / +4.4 ±
  1.4 at w = 1/3, +3.5 ± 3.5 / -1.2 ± 3.4 at w = 1, +0.9 ± 10.3 / -5.9 ± 9.9 at w = 3. **Taken at Max threat
  only**; Agility +5 (904) ties. So Max threat has its own UI gear set
  (`level60_phase1_synthetic_max_threat.gear.json`, the same but for the boots); each preset's gear equals its
  request.
- **Gear rows.** Only enchants moved; `python3 tools/audit/tank_gear/paladin.py` still passes (Stamina 32.6
  against 32.4 ± 1.5, set total 841.8 against 844.1).
- **Talents.** The search at each weight on the new enchants again found only mana tie-breaks
  (`02-25300102513501531-50232`, `03-25300102513501531-50231`), -2 to -23 paired on both seeds: the strings stay.
  Max threat's build at w = 1 is +11.9 ± 6.0 (seed 1) / +1.4 ± 5.7 (seed 2): a tie, so Balanced keeps its own.
- **Rotation.** The knob search kept every default at all three weights.
- **Races** (paired, final build): Undead leads at w = 1 (Night Elf -22.0 ± 7.1) and w = 3 (-92.6 ± 19.6); at
  Max threat Night Elf ties (-1.8 ± 4.1 / +2.4 ± 3.9), so Undead stays.
- **Templar's Bulwark at 13 s minus 10 s** (final build, paired, seed 1 / seed 2): on the six +15.6 / +18.9,
  +51.4 / +50.4, +154.2 / +151.1, all of it Broodlord (+107 / +322 / +964 on him alone); on the five without him
  -2.6 / -1.2, -2.6 / -6.9, -7.8 / -20.8. **10 s stays**: a call (below).
- **Max survival is still Balanced's build**: searched at w = 3 it lands on the same talents, rotation, race and
  enchants, so the two requests are byte-identical. Max survival keeps its own files, as in round 2; a call.
- **Before and after** (own weight, six-boss mean, 10,000 iterations, seed 1; "before" is the requests at
  a096b3e with the 1886 shield): Max threat 2756.7 ± 2.1 → **2793.7 ± 2.1**, Balanced 2362.2 ± 3.7 → **2415.0 ±
  3.9**, Max survival 1317.3 ± 9.8 → **1445.2 ± 10.5**. Each preset at each weight (3,000, seed 1): Max threat's
  build 2800.7 / 2430.2 / 1320.2, Balanced's (and Max survival's) 2741.7 / 2418.3 / 1449.0 at w = 1/3, 1, 3:
  each preset wins its own weight, Balanced over Max threat at w = 1 inside the noise.

**Round 4 consumables (2026-11-04, tank-fixes5 and tank-fixes6, tank_fairness-20261104-10).** The bear's consumable
A/B (`orchestration/tank_handoff/druid/round3`) run for the paladin: `tools/audit/tank_rotations/abtest`, paired, six
scoring bosses at each preset's own weight, one consumable at a time against the round-3 request (3,000 iterations,
seed 1; about 40 variants a preset: food, flask, Zanza, elixirs, Juju, potion, stone, alcohol, Sapper, chili), then
the winners stacked and the finalists at 10,000 iterations on seeds 1 and 2 (disjoint). Raw output, scripts and the
summary are in `orchestration/tank_handoff/paladin/round4/` (`ab_summary.txt`; the second pass in `extras/`). The
first pass (tank-fixes5) left the Zanza slot, Rumsey Rum and the Goblin Sapper out, as the other tanks did then; that
was a worker's choice, not a ruling, and the second pass (tank-fixes6, below) gives the paladin the full raid
treatment of `orchestration/standards.md` item 11, as every DPS preset has.

| Slot | Max threat | Balanced | Max survival | Was (round 3) |
|---|---|---|---|---|
| Flask | Supreme Power | Supreme Power | **Natural Precision** | Titans |
| Food | Nightfin Soup | Nightfin Soup | Dirge's Kickin' Chimaerok Chops | Smoked Desert Dumpling |
| Weapon stone | Elemental Sharpening Stone | same | same | Dense |
| Zanza / Blasted Lands | **Ground Scorpok Assay** | **Spirit of Zanza** | **Spirit of Zanza** | none |
| Alcohol | Rumsey Rum Black Label | same | same | none |
| Explosive | Goblin Sapper Charge (Engineering, which every preset already has) | same | same | none |

The elixirs (Mongoose, Phalanx, Greater Fortitude, Greater Arcane), Juju Power and Might, Dragonbreath Chili and the
Major Mana Potion stay at every preset. Max survival's request is not Balanced's: the flask and food differ; Max
threat's differs from Balanced's in the Zanza slot only.

**First pass, standard set** (no Zanza, Rum or Sapper), 10,000 iterations, paired against round 3's request, seed 1 /
seed 2: Max threat Supreme Power + Nightfin + Elemental **+319.5 ± 0.6 / +318.8 ± 0.7** (Natural Precision in place of
Supreme Power +256 / +255); Balanced the same **+197.7 ± 1.8 / +200.7 ± 1.9**, with Natural Precision in place of
Supreme Power +211.1 ± 3.7 / +204.7 ± 3.4 (direct, Supreme Power → Natural Precision +13.4 ± 3.6 / +4.0 ± 3.7: not
beyond the error on both seeds, so Supreme Power stays); Max survival Natural Precision + Dirge's chops + Elemental
**+142.3 ± 10.2 / +129.3 ± 10.3**, ahead of Tender Wolf Steak (direct +10.0 ± 7.0 / +14.4 ± 7.3), Nightfin (+97.9 /
+83.2) and Titans with Dirge (3,000: +74). Dirge's chops alone over the Dumpling (the audit's item), 10,000: Balanced
+11.9 ± 1.0 / +12.4 ± 1.0, Max survival +64.4 ± 2.9 / +65.8 ± 3.1. Stone: Dense -14 and Consecrated -35 against
Elemental, every preset, both seeds. Greater Stoneshield against the Major Mana Potion is 0.0 ± 0.0 at every weight:
the paladin APL never drinks one. Own weight, six-boss mean, 10,000, seed 1 / seed 2: Max threat 2793.7 ± 2.1 →
3113.0 ± 2.3 / 2795.8 → 3114.7 ± 2.3; Balanced 2415.0 ± 3.9 → 2612.8 ± 3.7 / 2416.7 → 2617.5 ± 4.0; Max survival
1445.2 ± 10.5 → 1587.3 ± 10.4 / 1442.2 → 1571.5 ± 9.9.

**Second pass, the full raid set** (tank-fixes6, `orchestration/tank_handoff/paladin/round4/extras/`, with the
first pass's requests as the start, which are master's). Single swaps, 3,000, seed 1 (`screen_s1_3k.txt`), Max threat
/ Balanced / Max survival: Spirit of Zanza +31.7 / +81.2 / +192.1; Ground Scorpok Assay +34.1 / +68.2 / +145.5; Lung
Juice Cocktail +16.8 / +41.1 / +108.9; R.O.I.D.S. +22.5 / +23.8 / +31.7; Cerebral Cortex, Gizzard Gum, Sheen and
Swiftness of Zanza 0 to +3; Darnassus Gift Collection (a Love is in the Air buff) +39.3 / +80.1 / +167.6, left out as a
seasonal item no DPS preset takes (a call, below). Alcohol: Rumsey Rum Black Label +10.0 / +23.6 / +63.8, ahead of
Gordok Green Grog and Rumsey Rum Dark (+6.7 / +16.0 / +39.5) and Light; Kreeg's 0. Explosives: Goblin Sapper Charge
+81.4 / +85.1 / +69.9; Holy Hand Grenade +16 / +25 / +13; every other (Solid and Dense Dynamite, Thorium Grenade,
Goblin Land Mine, both EZ-Thro) loses, -20 to -59. The stacks (Zanza slot + Rum + Sapper) against the start,
10,000, seed 1: Max threat Scorpok +129.4 ± 2.2, Spirit +125.1, R.O.I.D.S. +117.4, Lung Juice +110.1; Balanced Spirit
+182.9 ± 3.7, Scorpok +173.3; Max survival Spirit +285.4 ± 9.8, Scorpok +268.5. Direct, Spirit → Scorpok, 10,000,
seed 1 / seed 2: Max threat **+4.4 ± 1.3 / +4.9 ± 1.3** (Scorpok taken), Balanced -9.5 ± 2.6 / -10.8 ± 2.8, Max
survival -16.8 ± 7.2 / -27.0 ± 8.2 (Spirit kept). Each part of the stack gains on both seeds (leaving it out, Spirit
stack): the Sapper -84.3 / -84.2, -78.8 / -77.0, -65.4 / -73.8; the Rum -9.2 / -8.9, -21.7 / -20.2, -45.5 / -49.6.
The Holy Hand Grenade on top of the Sapper loses (-3.5 / -3.9, -8.7 / -9.5, -23.6 / -28.6: they share the explosive
cooldown), so the Sapper alone. Engineering was already each preset's profession (with Blacksmithing), so nothing
is given up for it. **Re-confirmed on the final stack** (every flask, food, stone, elixir, Juju, potion and chili
variant, 3,000, seed 1, `reconfirm_s1_3k.txt`): nothing wins; the close ones at 10,000, seed 1 / seed 2: Balanced
Natural Precision -7.1 ± 3.3 / -7.4 ± 3.8, Tender Wolf Steak -6.0 ± 2.3 / -5.9 ± 2.4; Max survival Tender Wolf Steak
+1.1 ± 6.3 / -3.2 ± 7.4 (a tie: Dirge's chops stay). The natural-flask zone flag stays on at all six bosses, Onyxia
included, as in every DPS preset.

**Before and after** (own weight, six-boss mean, 10,000 iterations, `tankbench` via `bench.py`; before = master's
requests, the first pass's; `extras/before_10k_seed*.txt`, `extras/after_10k_seed*.txt`), seed 1 / seed 2: Max threat
3113.0 ± 2.3 → **3242.7 ± 2.2** / 3114.7 ± 2.3 → **3245.3 ± 2.2** (paired +129.4 ± 2.2 / +130.6 ± 2.3); Balanced
2612.8 ± 3.7 → **2795.5 ± 3.4** / 2617.5 ± 4.0 → **2796.2 ± 3.8** (+182.9 ± 3.7 / +178.6 ± 4.1); Max survival 1587.3 ±
10.4 → **1872.8 ± 9.0** / 1571.5 ± 9.9 → **1869.7 ± 10.4** (+285.4 ± 9.8 / +298.0 ± 10.9). Max threat's build scores
2812.8 / 2814.2 at w = 1, ahead of Balanced's 2795.5 / 2796.2 (it was ahead before this pass too, 2645.0 against
2612.8, seed 1): a call, below. Max threat and Max survival each win their own weight. The bench's 1,000-iteration
rows are in `orchestration/tank_handoff/paladin/round4/summary_paladin_rows.tsv`, for
`orchestration/audit/ref/tank_bench/summary.tsv`.

The Sapper is one 450-750 Fire hit every 5 minutes with 375-625 back on the tank in the sim
(`sim/core/consumes.go`); its size is worth a check in the game. The UI (`ui/protection_paladin/presets.ts`) carries
each preset's consumables, plus the bench's boss and 600 HPS healer as an encounter preset; its buffs, debuffs, APLs,
gear, talents, race and professions were checked equal to the requests (the paladin has no queue delay option and
`tankscore.OwnDebuffs` strips nothing from a paladin's raid, so the debuffs stay as the requests set them; reaction
time is the UI's 200 ms, as the requests).

**Round 5 (2026-11-04, tank-fixes6 on master 9495b20: talents, enchants, race and rotation re-searched on the round 4
consumables; call 14).** Raw output, scripts and commands in `orchestration/tank_handoff/paladin/round5/` (its
README). Searches as round 3 (rotopt `-template paladin_tank`, six scoring bosses, 1,000 a candidate, 3,000 to
confirm, Bulwark frozen at 10 s); every change paired (`abtest`) at 10,000 on seeds 1 and 2 (disjoint) and taken only
over twice its error on both.

- **Balanced: Max threat's build wins at w = 1** (call 14, resolved). Max threat's talents and Greater Agility boots,
  keeping Spirit of Zanza and Undead, against Balanced's request: **+30.9 ± 3.1 / +32.0 ± 3.1**; the talents alone
  +20.2 ± 3.3 / +27.4 ± 3.1, the boots alone +10.8 ± 1.9 / +12.3 ± 2.0; Max threat's whole request (Scorpok) +17.1 /
  +17.9. Balanced's own talent search from its string stays put (a local search does not reach Improved Seals 5);
  from Max threat's string it lands on a mana tie-break (`05004-25300102413001531-50231`) that loses paired (-18.9 ±
  4.1 / -15.9 ± 3.7). So **Balanced and Max threat now share a build** (talents and gear); they differ in the Zanza slot
  and Max threat's Consecration condition (below).
- **Boots: Greater Agility at every preset.** At Max survival it now beats Greater Stamina too (+17.1 ± 4.9 / +16.3 ±
  5.5; round 3 tied); Max threat's talents there lose (-128.1 / -134.0), so Max survival keeps its string. The rest of
  round 3's enchant screen on the new base (3,000, seed 1: cloak Superior Defense, shield Greater Stamina / Lesser
  Protection / Superior Spirit, wrist Greater Stamina, boots Agility +5 or Greater Stamina) loses at every weight.
- **Races: Undead stays at every preset.** The paladin's races are Dwarf, Human and Undead
  (`ui/core/proto_utils/utils.ts`, `paladinRaces`); against Undead, paired, 3,000, seed 1: Human -78.0 ± 4.0 /
  -127.7 ± 6.9 / -333.0 ± 18.2 and Dwarf -100.6 ± 4.0 / -152.5 ± 6.9 / -365.1 ± 18.9 (Max threat / Balanced / Max
  survival). The screen also ran races a paladin can't be (raw output in `round5/`, `ab/nightelf_illegal/`); none is
  taken.
- **Talents** at each weight: Max threat's and Max survival's strings stay (Max survival's search again ends on the
  mana tie-break `03-25300102513501531-50231`, -14.5 ± 9.7 / -14.1 ± 10.6).
- **Rotation**: Max threat's knob search takes `consecrationMana=0` (Consecration at any mana, not only above 60%):
  +1.0 ± 0.2 / +0.7 ± 0.2 paired, small but over twice its error on both seeds, so `level60_max_threat.apl.json` and
  its request change. Balanced and Max survival keep every default (APLs unchanged); their closest, `resealWindow=30`
  at Balanced (+2.5 ± 1.1 / -0.0 ± 1.1) and at Max survival (0.0 / +4.8 ± 2.7), and `consecrationMana=80` at Max
  survival (+4.0 ± 3.5 / -3.3 ± 3.9), are inside the noise on a seed.
- **Before → after** (own weight, six-boss mean, 10,000, `tankbench` via `bench.py`, seed 1 / seed 2): Max threat
  3242.7 ± 2.2 → **3243.5 ± 2.2** / 3245.3 ± 2.2 → **3246.0 ± 2.2**; Balanced 2795.5 ± 3.4 → **2826.7 ± 3.9** /
  2796.2 ± 3.8 → **2828.2 ± 3.6**; Max survival 1872.8 ± 9.0 → **1889.7 ± 9.2** / 1869.7 ± 10.4 → **1886.2 ± 10.8**.
  Each preset wins its own weight (Max threat at w = 1: 2814.3 / 2814.7, against Balanced's 2826.7 / 2828.2). The bench rows (1,000, default seed) are in
  `round5/summary_paladin_rows.tsv` and `orchestration/audit/ref/tank_bench/summary.tsv`.

**Round 2 (2026-11-04, tank-paladin, on the engine of 5668ea5: the tank faces the boss, the logs' swing gap with
parryHaste off, health-blind survival cooldowns, Elixir of the Phalanx and Greater Fortitude on every tank).**
Before the searches: Reckoning takes spell crits (tank_mechanics-20261104-9), the trinket line is first
(tank_rotations-20261104-6), the set's Stamina share is back at its row (tank_gear-20261104-1). rotopt on the six
scoring encounters, 1,000 iterations a candidate and 3,000 to confirm, `-freeze bulwarkAt` at 10 (below):

- **Talents.** The talent search at each weight from its preset's string found only mana tie-breaks that score
  lower at 3,000: Max threat `05004-25300102413001531-50231` 2775.5 against the start's 2782.0, Balanced
  `02-25300102513501531-50232` 2384.5 against 2387.2, Max survival `01-25300102513501531-50233` 1326.9 against
  1336.9. The strings stay.
- **Rotation.** The knob search kept every default at all three weights; the APLs rotopt wrote are the
  committed ones.
- **Races** (3,000 iterations, the preset's build): Undead / Night Elf / Human / Dwarf, Max threat 2782.0 /
  2784.4 / 2681.8 / 2662.5 (Night Elf +2.4, inside the noise of about 3: a tie, Undead kept), Balanced 2387.2 /
  2353.0 / 2227.7 / 2209.0, Max survival 1336.9 / 1223.0 / 1017.6 / 997.3.
- **Templar's Bulwark at 13 sec** (tank_rotations-20261104-3; the knob now steps by 1 sec). Paired, 3,000, 13 s
  minus 10 s: on the five scoring bosses without Broodlord -1.1 ± 1.1 (Max threat), -6.2 ± 3.0 (Balanced),
  -18.5 ± 9.0 (Max survival); with Broodlord +16.5 ± 1.4 / +49.3 ± 3.9 / +147.9 ± 11.7. Broodlord alone is +105
  / +327 / +980 (13 s covers his first Mortal Strike, Knock Away and Blast Wave, timers his file calls probably
  wrong), Vaelastrasz -24 / -66 / -199, Onyxia +9 / +26 / +79. So 10 s stays: a call (below).
- **Max survival is Balanced's build** (tank_fairness-20261104-4): searched at w = 3 on its own, it lands on the
  same talents, rotation and race. The two presets are the same; Max survival keeps its own name and files.
- **What the round moved** (Balanced unless it says otherwise): the trinket first +14 at every weight (the
  audit's paired 3,000); the Stamina rebalance -12 / -27 / -72 (Max threat / Balanced / Max survival; the old
  set emulated with rotopt's `-bonus Stamina=-20,Defense=6,BlockValue=10,Strength=5,Agility=2`, 3,000, same
  seed): less block value at the paladin's ×1.6 costs more than 20 Stamina buys. Reckoning's spell crits are
  under 1% of a point.

The first round, for its history:

rotopt (`-template paladin_tank`) on the six scoring encounters, the settings of
`tools/tankbench/req/paladin_protection_balanced.json` (the synthetic set and its enchants, Steadfast Libram,
Seal of Fury, Devotion Aura, Righteous Fury, Engineering and Blacksmithing), 600 iterations a candidate, 3,000
to confirm, and 20,000 paired iterations where the confirms were inside the noise. Everything below is on the
merged code (the healer merge and `claude/clever-galileo-qim1ee`, 2026-11-04); the pre-merge bests re-evaluated
at 3,000 within 10 of their old scores (Human Balanced 2432.0 to 2422.5, Undead 2544.2 to 2543.7).

- **Talents.** Balanced's search (from the pre-merge best, Undead) took three rounds to
  `03-15310102513501531-50231` (Divine Strength 5 to 4, Anticipation back, Sanctified Judgement +1, Divine
  Intellect -1, Guardian's Favor +1), each step inside its own noise; at 20,000 paired iterations it is 2538.0
  against the start's 2544.5, so the start stays. Max survival's search went to `03-25300102513501531-50231`:
  1228.7 against the start's 1232.4 at 20,000, so it keeps Balanced's string. Max threat's search from
  `05005-25300102413001531-5023` (Improved Seals 5, no Anticipation, one less Toughness) found nothing in a
  round: 3034.2, against 2981.3 for Balanced's string at that weight; Balanced's string scores 2544.5 at w = 1 to
  its 2535.3, and 1230.9 at w = 3 to its 1039.1.
- **Rotation.** The knob search at each weight kept every default (`seal=1` Fury, `resealWindow=0`,
  `holyShieldMana=0`, `holyShieldFirst=1`, `prepullHolyShield=1`, `holyStrikeMana=0`, `judgementMana=0`,
  `swiftJudgement=1`, `consecrationMana=60`, `consecrationFirst=0`, `bulwarkAt=10`); no alternative beats it by
  more than its noise (the closest, Max threat's `bulwarkAt=20`, +2.8 against a noise of 4.2). The three APLs are
  the same rotation today; each keeps its own file for the next search.
- **Races** (3,000 iterations, the preset's string; Max threat's top two at 20,000):

| Race | Max threat | Balanced | Max survival |
|---|---|---|---|
| **Undead** | **3034.2** | **2543.7** | **1230.9** |
| Night Elf | 3031.1 | 2524.5 | 1170.5 |
| Troll | 2981.6 | 2451.4 | 1028.7 |
| Orc | 2972.8 | 2444.6 | 1010.9 |
| Tauren | 2944.6 | 2447.3 | 1112.3 |
| Human | 2948.6 | 2422.5 | 998.0 |
| Gnome | 2937.8 | 2413.9 | 994.4 |
| Dwarf | 2928.6 | 2404.1 | 979.5 |
| Skyborne (either) | 2951.3 | 2417.3 | - |

  **Why Undead leads, per encounter** (Balanced, 3,000 iterations, Human / Dwarf / Undead): Magmadar 2867 / 2844
  / 3000, Golemagg 2643 / 2617 / 2764, Onyxia 2931 / 2924 / 3093, Broodlord 1817 / 1802 / 1889, Vaelastrasz 2812 /
  2793 / 2935, Chromaggus 1467 / 1446 / 1582. It leads on every encounter by about the same, fear or no fear, so
  it is not Will of the Forsaken (the scoring fights leave Panic and Bellowing Roar out anyway). It is Forever's
  Touch of the Grave (`sim/core/racials_forever.go`): every ability rolls 20% to drain up to 5% of max health, at
  most once every 15 sec, as Shadow damage that heals the tank (since 2027-01-01 Seal of Fury's and Seal of
  Righteousness's hits don't roll it and it heals 1.25 times the drain; the numbers here are from before). Against Human it is +26 to +47 SafeDPS a fight (the
  drain's damage at Righteous Fury's threat) and 3 to 23 less healing needed. The drain is modelled at its cap
  ("up to" isn't published), so this is the racial's upper bound: a call (below). Undead's 10 Shadow resistance
  and its base stats (below Human's but for Spirit) don't explain it. Night Elf is second, a tie at Max threat
  (3.1 apart, paired noise about 1.7).
- **The UI**: `ui/protection_paladin/presets.ts` and `sim.ts` carry the synthetic gear (`GearLevel60Synthetic`),
  the three APLs, the two talent strings and three builds (`makePresetBuild` with the race, the professions and
  `{primarySeal: Fury, righteousFury: true, aura: DevotionAura}`), Balanced first. The page's defaults (its
  launch state) are as they were. `npx tsc --noEmit -p .` is clean for `ui/protection_paladin`.
- `paladin_protection_valor.json` (the old Valor bench request) is removed; nothing read it.
  `TestForeverProtTankScore` reads the new Balanced request and passes as it is.

## Numbers (step 7)

`tankbench -iters 3000 -seed 1` for the three requests on all seven Anniversary encounters (round 3,
2026-11-04; `orchestration/tank_handoff/paladin/round3/matrix_3k_seed1.txt`; the 1,000-iteration rows of
`orchestration/audit/ref/tank_bench/summary.tsv` are the same requests). Healing needed is at 5% deaths, in HPS;
the three scores are the objective at w = 1/3, 1 and 3; the mean is over the six scoring encounters (Ragnaros
is reported, not scored). The six-boss means carry about ± 4 / 7 / 19 at w = 1/3 / 1 / 3.

| Preset | TPS | SafeDPS | DTPS | Healing needed | Max threat | Balanced | Max survival |
|---|---|---|---|---|---|---|---|
| Max threat | 1,342 | 1,493 | 304 | 221 | **2,801** | 2,430 | 1,320 |
| Balanced | 1,306 | 1,452 | 288 | 197 | 2,742 | **2,418** | 1,449 |
| Max survival | 1,306 | 1,452 | 288 | 197 | 2,742 | 2,418 | **1,449** |

Before round 3 (the requests at a096b3e, with the 1886 shield; 10,000 iterations, seed 1): 2,757 / 2,362 / 1,317
at each preset's own weight; after, on the same count and seed, 2,794 / 2,415 / 1,445. Round 2's own bench
(1,000 iterations, before the mana-threat fix): 2,785 / 2,398 / 1,363; Max survival is 1,337 ± 14 at 3,000
(tank_fairness-20261104-9).

Per encounter (Max survival is Balanced's build, so its rows equal Balanced's and are left out):

| Encounter | Preset | TPS | DTPS | SafeDPS | Healing needed | Max threat | Balanced | Max survival |
|---|---|---|---|---|---|---|---|---|
| Magmadar | Max threat | 1327 | 150 | 1449 | 19 | 2877 | 2833 | 2703 |
| Magmadar | Balanced | 1292 | 139 | 1411 | 3 | 2819 | 2813 | 2795 |
| Golemagg | Max threat | 1306 | 186 | 1422 | 71 | 2762 | 2596 | 2100 |
| Golemagg | Balanced | 1274 | 173 | 1387 | 52 | 2712 | 2590 | 2224 |
| Onyxia | Max threat | 1397 | 166 | 1558 | 21 | 3078 | 3004 | 2783 |
| Onyxia | Balanced | 1360 | 155 | 1515 | 10 | 3013 | 2978 | 2875 |
| Broodlord | Max threat | 1322 | 304 | 1457 | 339 | 2576 | 1897 | -138 |
| Broodlord | Balanced | 1286 | 288 | 1417 | 302 | 2532 | 1928 | 116 |
| Vaelastrasz | Max threat | 1405 | 613 | 1678 | 417 | 3181 | 2830 | 1779 |
| Vaelastrasz | Balanced | 1365 | 592 | 1626 | 387 | 3089 | 2764 | 1789 |
| Chromaggus | Max threat | 1294 | 405 | 1392 | 459 | 2330 | 1421 | -1306 |
| Chromaggus | Balanced | 1261 | 383 | 1354 | 428 | 2285 | 1437 | -1105 |
| Ragnaros | Max threat | 1172 | 943 | 1269 | 1667 | 784 | -2725 | -13251 |
| Ragnaros | Balanced | 1142 | 937 | 1234 | 1598 | 785 | -2579 | -12672 |

Max threat buys about 41 SafeDPS (36 TPS) for 24 more healing needed: Improved Seals over
Anticipation's 20 Defense, and Greater Agility on the boots.

**Next to the other tanks** (Balanced preset, mean of the six, 1,000 iterations, from their docs on this branch):

| Tank | SafeDPS | DTPS | Healing needed | Max threat | Balanced | Max survival |
|---|---|---|---|---|---|---|
| Protection paladin (round 3, 3,000 iterations) | 1,452 | 288 | 197 | 2,742 | 2,418 | 1,449 |
| Feral tank (`docs/tank_druid.md`) | 1,589 | 576 | 484 | 2,732 | 1,839 | -839 |
| Warden shaman (`docs/tank_shaman.md`) | 1,542 | 792 | 905 | 2,232 | 530 | -4,579 |
| Protection warrior | no committed numbers yet | | | | | |

## Calls for the user

Each with the default this work uses and what the alternatives measure (Balanced, the mean of the six scoring
encounters, unless it says otherwise).

1. **Seal of Fury's effect 0 and Judgement of Fury's effect 2.** The client gives both a dummy effect of 1607 +
   42 a level with 9% / 18% of spell power, and no tooltip says what it does. **Default: not read** (the seal's
   35 Holy a hit, its absorb and the Judgement's damage are what the tooltips name, and what wowsims/forever
   models). Not measured: no source says whether it is damage, an absorb cap or a server-side script, so there is
   nothing to model. If it is damage it would be the seal's largest part; an in-game log of a Judgement of Fury
   would settle it.
2. **The immunities out of scoring.** Divine Shield, Divine Protection and Lay on Hands are built, tested and in
   the UI, but no preset casts them: an immune or pacified tank keeps no threat and the boss turns to someone
   else, which the tank score doesn't model (it has one tank), and Lay on Hands reacts to health. **Ruled
   out** (user, 2026-11-04: a bubble loses the paladin its aggro; standards 40). No paladin tank rotation casts
   Divine Shield, Divine Protection or Blessing of Protection, and `no_bubble_test.go` fails if one does. Templar's Bulwark stays in on a timer (`bulwarkAt=10`, worth 280 to 320 at Balanced), and it shares
   Forbearance with them, so casting either would cost it.
3. **Pursuit of Justice** (movement speed). **Default: not taken**; the score has no movement, so it is worth 0 in
   every preset. A call only if movement matters on a fight the bench doesn't model.
4. **Hit to the cap, and the Stamina it no longer takes.** The synthetic set's hit is sized to the 8% cap counting
   Precision (standards 4), +29 at Balanced over the row's 3.2%. Round 2 moved what pays for it from Stamina to
   the other stats (tank_gear-20261104-1, gear_targets.md's hit-adjusted rule): Stamina 32.6% against the row's
   32.4. **Default: the row**, which costs 12 / 27 / 72 (Max threat / Balanced / Max survival) against the old
   set: block value at the paladin's ×1.6 is worth more to the score than Stamina.
5. **Templar's Bulwark is Magic** (dispellable). The client carries it since 70753 (SpellCategories DispelType 1
   on 1311015; round 70753's `paladin.md` and foreverchanges.pro list it as notes-only). **Default: as the client
   says, and it moves nothing**: no scoring boss dispels, and the sim's auras have no dispel type to set. The
   round file now says "N, C" (tank_mechanics-20261104-13).
6. **Undead over Human and Dwarf.** Round 5: Undead still leads the paladin's three races at every weight (Human
   -78 / -128 / -333, Dwarf -101 / -153 / -365, 3,000, seed 1). Night Elf and Tauren, named below, are not paladin
   races (`paladinRaces`); if the drain is well under its cap, Human is the fallback. Round 3: Undead led at
   every weight, through Touch of the Grave modelled at its cap
   (5% of max health every 15 sec at the most, "up to" with no published amount; Presets, above). **Default:
   Undead** (+121 over Human at Balanced, +140 over Dwarf, +19 over Night Elf; +86 / +105 / +3 at Max threat;
   +233 / +251 / +60 at Max survival). If the drain is well under its cap the lead shrinks, and Night Elf (at
   Max survival perhaps Tauren's 5% health) may be the pick: Undead's base stats are below Human's but for Spirit.
   Not measured with a smaller drain (it needs a sim change to the shared racial). An in-game log
   of the drain's amount would settle it.
7. **Templar's Bulwark at 13 sec instead of 10** (tank_rotations-20261104-3). Round 3, final build, paired,
   3,000, seed 1 / seed 2: 13 s wins on the six scoring bosses (+15.6 / +18.9, +51.4 / +50.4, +154.2 / +151.1 at
   Max threat / Balanced / Max survival) but loses on the five without Broodlord (-2.6 / -1.2, -2.6 / -6.9,
   -7.8 / -20.8). **Default: 10 s**, since the gain is Broodlord's first-ability timers, which his file calls
   probably wrong. Take 13 s if those timers are confirmed (a log of the pull).
8. **Templar's Bulwark on a timer every pull** (the core worker, tank_fairness-20261104-2 (b)). It absorbs 100%
   of max health for 8 sec once a fight, worth about 38 DTPS on a 53 sec encounter (Magmadar / Golemagg: +38 /
   +31 DTPS with it off). **Default: in**, at 10 s. The alternative: a scored preset keeps no emergency button
   on a timer (the line removed); the presets would lose that much.
9. **Block value's price for the paladin** (tank_fairness-20261104-2 (a)). Standards 36 prices block value at 0.4
   a point for every tank; the paladin gets ×1.6 from it (Shield Specialization and Steadfast), so its set
   carries 72 more points than the warrior's for the same budget (+32 / +30 DTPS on Magmadar / Golemagg). The set
   follows its row (6.7% against 6.8% hit-adjusted). **Default: as standards 36 has it.** The alternative, a
   class price of 0.64, would move about 50 points of block value into the other stats.
10. **Steadfast Libram's +30 block value** (tank_fairness-20261104-2 (c)). It rests on the in-game capture of the
    item (BayovCore ItemsSeen, client 70450, `assets/db_inputs/forever_seen_in_game.json:79`); Wowhead lists no
    stats for it and nothing newer exists. **Default: +30.** A look at its tooltip on the current build would
    confirm it (+14 / +13 DTPS on Magmadar / Golemagg with it off).
11. **Lesser Block on the shield** (round 3). Enchant 863 (+2% block, a world-drop formula; Forever lists "Block %
    2 added") beats Greater Stamina 1886 by +25 / +35 / +69 (Max threat / Balanced / Max survival, paired,
    confirmed on a second seed), so all three paladin presets take it. **Default: taken**, as the A/B says. The
    warrior and the Warden were tested with 863 too, and both lose it to 1886 (`docs/tank_warrior.md` "Round 3
    gear A/Bs": -8.6 / -12.6 / -40.6; `docs/tank_shaman.md`), so the paladin is the one shield tank on 863: the
    shield is a per-class result of each class's own paired A/B, not a gap.
12. **Max survival as its own preset.** Searched at w = 3 again in round 3, its best is Balanced's build in every
    part, enchants included, and the two requests were byte-identical (round 4's consumables now set them apart, and
   since round 5 the talents too: Balanced took Max threat's string, which loses at w = 3). **Default: kept as its own files**, as in
    round 2 (tank_fairness-20261104-4: not forced apart). The alternative: drop it, or point it at Balanced's.
13. **Darnassus Gift Collection in the Zanza slot** (round 4, second pass). The sim has it (+30 Agility, one slot
    with Zanza and the Blasted Lands buffs) and it would beat the Ground Scorpok Assay at Max threat (+39.3 against
    +34.1 as a single swap, 3,000, seed 1) and come close to Spirit of Zanza at Balanced (+80.1 against +81.2). It is
    a Love is in the Air buff, and no DPS preset takes it. **Default: left out** (Scorpok at Max threat, Spirit of
    Zanza at the others). The alternative: allow seasonal buffs, and Max threat takes it.
14. **Max threat's build at w = 1** (round 4). **Resolved in round 5**: re-searched at w = 1, Max threat's talents
    and boots win paired (+30.9 ± 3.1 / +32.0 ± 3.1, 10,000, seeds 1 / 2), so Balanced now shares Max threat's
    build (Undead and Spirit of Zanza kept; Presets, round 5).
