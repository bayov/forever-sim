import { Phase } from '../core/constants/other';
import * as PresetUtils from '../core/preset_utils';
import {
	Conjured,
	Consumes,
	Debuffs,
	Encounter,
	FirePowerBuff,
	Flask,
	Food,
	FrostPowerBuff,
	IndividualBuffs,
	IntellectElixir,
	ManaRegenElixir,
	MobType,
	Potions,
	Profession,
	Race,
	RaidBuffs,
	SpellPowerBuff,
	SpiritElixir,
	Stat,
	SunderRamp,
	TristateEffect,
	WeaponImbue,
	ZanzaBuff,
} from '../core/proto/common';
import { Mage_Options as MageOptions, Mage_Options_ArmorType as ArmorType, Mage_Options_StaffImbue as StaffImbue } from '../core/proto/mage';
import { SavedTalents } from '../core/proto/ui';
import { Stats } from '../core/proto_utils/stats';
import Level60ArcaneAPL from './apls/level60_arcane.apl.json';
import Level60FireAPL from './apls/level60_fire.apl.json';
import Level60FrostAPL from './apls/level60_frost.apl.json';
import Level60FrostfireAPL from './apls/level60_frostfire.apl.json';
import Level60Phase1SyntheticGear from './gear_sets/level60_phase1_synthetic.gear.json';
import Level60Phase1SyntheticArcaneGear from './gear_sets/level60_phase1_synthetic_arcane.gear.json';
import Level60Phase1SyntheticArcaneHitMinus1Gear from './gear_sets/level60_phase1_synthetic_arcane_hit-1.gear.json';

// The Level 60 presets were searched on 2026-10-12, and again on 2026-10-13 on the Forever
// budget gear, with tools/rotopt (the mage_arcane, mage_fire, mage_frost and mage_frostfire
// templates, mage_presets.sh) against the level 60 raid in tools/rotopt/mksettings
// (spec_mage.go): the Level 60 boss (level 63, 3731 armor, a generic boss of type Unknown),
// Blessings of Kings and Wisdom, Arcane Brilliance, Mana Spring Totem, Moonkin Aura, Curse of the
// Elements and the other shared debuffs. Improved Scorch and Winter's Chill are the mage's own
// under Forever, so the raid gives none. The DPS below is at 120 / 180 / 300 sec with 20000
// iterations, on the best race for the build.

///////////////////////////////////////////////////////////////////////////
//                                 Gear Presets
///////////////////////////////////////////////////////////////////////////

// A guess at Phase 1 BiS under Forever, made of the synthetic items in
// tools/database/forever_synthetic_items_mage.go (ids from 996001, not in the game), on the
// cross-class standards every class's Level 60 preset follows. Each piece is priced on the
// Forever budget (standards 1b): spell power at 0.86, each armor piece at its slot's share of
// L = 1.125 x item level + 2.0 times the caster factor, with four stat lines like a real caster
// epic, at one item level table for everyone (66 for head, shoulders, chest, hands, legs and
// feet, 71 for the rest), and Forever's caster weapon rate for the staff (193.4) and wand (21.3).
// Armor totals 708, weapons 215. The stats are a fair mix in the proportions of Season of
// Discovery's level 60 BiS mage sets (standards 5a), with hit at the cap. Frostfire, Fire and
// Frost share one set: 429 spell power, 154 Intellect, 119 Stamina, 88 Spirit, 9% hit and 103
// crit rating (7.4%). Arcane has its own set with more spell power and less crit: 460 spell
// power, 147 Intellect, 10% hit, 70 crit rating (5%), the rest about the same. With Elemental
// Precision 3 (6% since the 2026-10-20 hotfix) or Arcane Focus 5 and Manaflare Regalia's 2 piece
// bonus (1% hit, on the head and chest only) the hit is the 16% cap against a level 63 boss. The
// main set had 10% until 2026-10-23, one over the cap with the hotfix; its head moved those 10 hit
// rating to 3 Intellect and 8 spell power (+5.3 Fire, +7.3 Frostfire, +2.1 Frost at 180 sec). The 4
// piece works only against Elementals. The 5 piece (since client 71309: Arcane Power -60 sec, a 4th
// Combustion crit, Fingers of Frost +5%; it was all Frostfire Bolt, worth 56.8 there) adds 33.9 on
// Frostfire, 22.5 on Frost, 9.6 on Fire and 16.6 on Arcane (180 sec, 20,000 iterations, seed 1, the
// 2-piece on in both runs; 2026-12-05).
//
// The trinkets are synthetic too (Forever's real Phase 1 trinkets are gone or not simulated):
// 41 spell power and 11 crit rating, and an on-use +140 spell power for 20 sec every 2 min.
//
// The weapon is a staff with Staff of Dominance's damage. With Forever's 2H Spellblasting (+65
// spell power) it is 32 to 43 ahead of the sword and off hand. Since client 70425 no racial
// depends on the weapon, so the sword no longer helps a Human. The enchants are the best Phase 1 ones without a raid source:
// Lesser Arcanum of Voracity (Intellect), +6 spell power on the neck, Mystic Rugged Armor Kits
// (+6 spell power) on chest, hands, legs and feet, Greater Spellpower (+16) on the wrist and
// Spellblasting on the staff. Arcane wears Gloves - Arcane Power (+20 Arcane) instead of the kit,
// 7.7 ahead.
export const GearLevel60Phase1Synthetic = PresetUtils.makePresetGear('Fire', Level60Phase1SyntheticGear, {
	tooltip: 'A guess at Phase 1 BiS under Forever, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});
export const GearLevel60Phase1SyntheticArcane = PresetUtils.makePresetGear('Arcane', Level60Phase1SyntheticArcaneGear, {
	tooltip: 'The Level 60 synthetic Arcane set (more spell power, less crit) with Gloves - Arcane Power.',
	group: 'Synthetic',
});

// The hit-1 step of the Arcane set (round 70753 phase 5, hit trade): the Gnome's racial hit put the Arcane
// build at 17% against the 16% cap, so 10 hit rating on the head goes to other stats (16/16). +7.1 / +7.0 /
// +6.8 at 120 / 180 / 300 sec on the old talents. The Arcane build wears it.
export const GearLevel60Phase1SyntheticArcaneHitMinus1 = PresetUtils.makePresetGear('Arcane (hit-1)', Level60Phase1SyntheticArcaneHitMinus1Gear, {
	tooltip: 'The Level 60 synthetic Arcane set with 1% hit traded away, for a Gnome at the cap with Precision 3.',
	group: 'Synthetic',
});

export const GearPresets = {
	[Phase.Phase1]: [GearLevel60Phase1Synthetic, GearLevel60Phase1SyntheticArcane, GearLevel60Phase1SyntheticArcaneHitMinus1],
};

export const DefaultGear = GearLevel60Phase1Synthetic;

///////////////////////////////////////////////////////////////////////////
//                                 APL Presets
///////////////////////////////////////////////////////////////////////////

// Frostfire Bolt as the filler. Scorch puts up 5 stacks of Fire Vulnerability and keeps them
// (again with under 7 sec left on them), Pyroblast waits for 3 Heating Up stacks (a 1.5 sec
// cast), Ice Lance goes on every Fingers of Frost charge, ahead of Scorch and Pyroblast (3 times
// the damage on a Frozen target since client 70425, with SoD's 42.9% spell power coefficient), and
// Arcane Missiles takes a Missile Barrage proc. Since 70425 every Fire Blast adds a Heating Up
// stack, so Fire Blast goes on cooldown above 80% mana and below that with the mana the fight
// can't use (above 70 a second of the fight left). Evocation below 20% mana with at least 45 sec
// of the fight left, then rank 2 Frostfire Bolt when the mana won't last. The on-use trinket waited
// for the 5th Fire Vulnerability stack until 2027-01-01. When a Frostfire Bolt would not land before the end (its
// cast plus 1.5 sec) Ice Lance goes instead. The knobs were searched over 120, 180 and 300 sec
// together, with the raid's hits (pushback); the rotation auditor's pass 23 moved the Scorch
// refresh, Evocation and spare-mana Fire Blast thresholds (+6.0 at 180 sec). It wands when
// nothing else can be cast (2026-10-23): +2.2 at 480 sec, nothing at 120 to 300 sec. The
// 2026-10-23 search, after Fingers of Frost's charges came to be spent a spell batch after each
// cast, put Ice Lance on the last charge only (the first goes on a Frostfire Bolt, which reads the
// target as Frozen for Shatter), Evocation below 10% with 90 sec left and rank 2 below 30 mana a
// second of the fight left: +15 / +44 / +39 at 120 / 180 / 300 sec on both seed sets. Since Ice
// Lance took 0.11 of spell power (2026-11-22, a quarter of SoD's 0.429) it is worth 3.6 here, and
// Fire Blast goes on cooldown above 40% mana, not 80% (tools/rotopt/mage_presets.sh).
export const APLLevel60Frostfire = PresetUtils.makePresetAPLRotation('Frostfire', Level60FrostfireAPL, {
	tooltip: 'Frostfire Bolt, Pyroblast on 3 Heating Up stacks, Ice Lance on the last Fingers of Frost charge, Scorch for Fire Vulnerability, Fire Blast.',
	group: 'Synthetic',
});
// Frostbolt, with Ice Barrier before the pull and again when Frigid Power has under 2 sec left, so
// its 15% Frost damage never drops (the launch realms' 2026-10-30 hotfix; 5% more while the shield
// holds). Ice Lance (4 times the damage on a Frozen target since that hotfix, and Shatter's crit)
// goes on the last Fingers of Frost charge as a Frostbolt completes: the charge is spent a spell
// batch after the cast, so the Frostbolt and the Ice Lance both read Frozen. That is +5 at 120 /
// 180 / 300 sec together over Ice Lance on every charge (the 2026-11-01 knob search; it lost 11 to
// 23 at 180 sec when Ice Lance did 3 times the damage). No Evocation. When a Frostbolt would not
// land before the end (its cast plus 1 sec), Ice Lance instead. Since Ice Lance took 0.11 of spell
// power (2026-11-22, a quarter of SoD's 0.429) it still goes there: none is 28 behind. Arcane
// Missiles takes Missile Barrage's procs, and Ice Barrier waits for 2 sec of Frigid Power left, not
// 6 (tools/rotopt/mage_presets.sh).
export const APLLevel60Frost = PresetUtils.makePresetAPLRotation('Frost', Level60FrostAPL, {
	tooltip: 'Frostbolt, with Ice Barrier for Frigid Power and Ice Lance on the last Fingers of Frost charge as a Frostbolt lands.',
	group: 'Synthetic',
});
// Scorch to 5 Fire Vulnerability stacks and before they run out, Pyroblast at 3 Heating Up
// stacks, Arcane Missiles on Missile Barrage, Fire Blast above 10% mana (every Fire Blast adds a
// Heating Up stack since client 70425, two on a crit; 20% before the rotation auditor's pass 23),
// and Fireball. Combustion and the on-use
// trinket wait for the 5th Fire Vulnerability stack. When a Fireball would not land before the
// end (its cast plus 1.25 sec, the Fireball's flight from Fire's 30 yd), Fire Blast and Scorch
// instead. Since round 70753 (2026-11-03) Scorch refreshes the stacks with under 9 sec left on
// them, not 5: +1.4 / +0.6 / +1.5 at 120 / 180 / 300 sec on two seed sets. It is 1066.8 / 1057.9 /
// 1042.0 as a Human (20,000 iterations, seed 1, the report request).
export const APLLevel60Fire = PresetUtils.makePresetAPLRotation('Fire', Level60FireAPL, {
	tooltip: 'Fireball, Pyroblast on 3 Heating Up stacks, Scorch for Fire Vulnerability, Fire Blast.',
	group: 'Synthetic',
});
// Client 70425 made Arcane Blast's stacks spell damage: 12% of Intellect each since the 2026-10-31
// update (15% before), up to 4, for 18 sec from the first (15 before), and nothing ends them early.
// So Arcane builds four stacks at the start of every buff (the fourth costs 4 times the first, 6.25
// times before the update); below 20% mana only one until 70707. Since the cheaper stacks Arcane
// Wrath goes on cooldown and Presence of Mind on an Arcane Wrath (the 2026-11-01 search). Arcane
// Missiles on a Missile Barrage proc goes first, ahead of the Arcane Blasts: each Arcane Blast has
// 40% to proc it, so a proc during the ramp is used while the stacks boost it instead of being
// rolled over (+40.5 at 180 sec, the rotation auditor's pass 23). Frostbolt is the filler: it
// beats Arcane Missiles that aren't free. No Evocation. Arcane Power and Presence of Mind wait for
// the on-use trinket the line names, when it's worn, unless it won't be back before the last 15 sec. When a Frostbolt would not
// land before the end (its cast plus 0.75 sec), Fire Blast instead. Arcane stands at Fire Blast's
// 20 yd, out of Arcane Explosion's 10, so the finisher no longer casts it (2026-11-02).
// Round 70753 (2026-11-03): the build ended its fights with about 5000 mana it couldn't spend, so
// Arcane Blast goes ahead of the Frostbolt filler while the mana is more than 75 a second of the
// fight left (blastFiller, tools/rotopt/mage_arcane.go).
// Since the exploratory search of 2026-11-03 Arcane Blast also goes on Clearcasting (the free cast goes
// where four stacks make the cost five times the base), and Fireball is the filler in place of
// Frostbolt, with the finisher's pad Fireball's flight from 20 yd (0.85 sec).
// As the top players play it (2026-12-30, Forever's Warcraft Logs, with the Pyroblast talents): Fire
// Blast on cooldown above 10% mana and Pyroblast at 3 Heating Up stacks (a 1.5 sec cast), both ahead
// of the Arcane Blasts, about 8 Fire Blasts and 3 Pyroblasts a minute as in the logs. The knob search
// at 170 sec then put Arcane Blast ahead of the filler at 25 mana a second left (75 before), stacks
// only with over 6 sec left on the buff, and Evocation below 30% mana (tools/rotopt/mage_presets.sh).
export const APLLevel60Arcane = PresetUtils.makePresetAPLRotation('Arcane', Level60ArcaneAPL, {
	tooltip: 'Four Arcane Blast stacks for spell damage, Fire Blast on cooldown, Pyroblast on 3 Heating Up stacks, Arcane Wrath on cooldown, Arcane Missiles on Missile Barrage, Fireball.',
	group: 'Synthetic',
});

export const APLPresets = {
	[Phase.Phase1]: [APLLevel60Frostfire, APLLevel60Frost, APLLevel60Fire, APLLevel60Arcane],
};

// Frostfire is the mage default by the user's ruling (2026-11-02, "frostfire should be mage default"):
// 1076.6 against Fire's 1056.4 at 180 sec (the DPS Report, 20000 iterations, seed 1). Fire stays a preset.
export const DefaultAPL = APLLevel60Frostfire;

///////////////////////////////////////////////////////////////////////////
//                                 Talent Presets
///////////////////////////////////////////////////////////////////////////

// Each build is the talent search's best on the client 1.60.1.70425 tree, seeded from the last
// builds and searched again on the final rotation over 120, 180 and 300 sec together, with the
// raid's 2 hits a minute (pushback). 70425 moved Missile Barrage to Arcane row 1 (2 points) and
// added Arcane Wrath, so every Arcane string reads differently from the 70338 ones. Fire Power
// is 3 points and Critical Mass 5, and Winter's Chill only helps Cone of Cold now.
//
// The 2026-10-20 hotfix to 70450 took Piercing Ice out of the Frost tree, made Elemental Precision
// 3 points of 2%, and swapped Frostbite with Permafrost and Frost Channeling with Improved Blizzard
// (the Frost strings read differently from here on). The freed points were placed by sims at 180
// sec, 10,000 to 40,000 iterations; the other points are as the search left them.
//
// 1.60.1.70707 reworked the tree again: Arcane Focus is gone, Elemental Precision is Precision (2%
// hit with all spells a point), Improved Fireball is Accelerant (it also takes 0.1 sec a point off
// Arcane Wrath), Incineration has 5 points, Critical Mass 3, and Ice Lance has an 8 sec cooldown.
// Every string reads differently from here on. The freed points were placed by talent searches at
// 180 sec seeded from the old builds, the best confirmed at 20,000 iterations on two seeds.
//
// Frostfire (0/29/22): Incineration 2, Accelerant, Ignite, Burning Soul 3 (pushback),
// Pyroblast, Improved Scorch, Heating Up, Master of Elements 3, Critical Mass 3 and Fire Power 3 in
// Fire, Precision, Ice Shards, Frost Channeling, Ice Lance, Shatter and Fingers of Frost
// in Frost. Frostfire Bolt is Fire and Frost at once, so it gets Fire Power, Ignite and Critical
// Mass and also Ice Shards and Shatter. A second seed with Arcane Blast (10 Arcane points, without
// Fingers of Frost) ended 65 behind on a Combustion build. It is 1112.7 / 1096.4 / 1078.6 at 120 /
// 180 / 300 sec (Human; 1081.9 at 180 before the hotfix, 1041.5 after it, then +7.3 for the hit
// over the cap going to Intellect and spell power and +44 for the 2026-10-23 rotation). The talent
// search on the new gear and rotation (2026-10-23) kept every point. Frost Channeling 3 does nothing for this
// build (the client leaves Frostfire Bolt out of it): the points are the 20 in Frost that Fingers
// of Frost needs, and since the hotfix so are Improved Frostbolt 2, Improved Blizzard 1 and Arctic
// Reach 2, the five Piercing Ice and Elemental Precision gave back. Leaving Fingers of Frost for 12
// Arcane points (Arcane Subtlety, Arcane Concentration) is 1009.3. 70707's two Critical Mass points
// are Incineration 2 and Master of Elements 3: 1051.0 at 180 sec (1096.4 before, the loss is
// Critical Mass and Ice Lance's cooldown). The rotation search over 120, 180 and 300 sec kept every
// knob.
// Ice Lance took 0.11 of spell power on 2026-11-22 (0.429 before). The talent search over 120, 180
// and 300 sec together then moved Burning Soul 3 to Incineration 5 (0/29/22), with Fire Blast on
// cooldown above 40% mana: +3.4 / +1.7 / +7.2 (Human, 40,000 iterations, seed 1; seed 7777 within
// 0.1). Dropping Fingers of Frost, Shatter and Ice Lance for 12 Arcane points is still 83 behind.
export const TalentsLevel60Frostfire = PresetUtils.makePresetTalents(
	'Frostfire',
	SavedTalents.create({ talentsString: '-5550000103013303-0235000311203002' }),
	{ tooltip: 'Fire and Frost for Frostfire Bolt: Heating Up, Fingers of Frost, Shatter.', group: 'Synthetic' },
);
// Frost (28/1/22, 2026-10-30): Frost to Fingers of Frost (Improved Frostbolt, Precision, Ice
// Shards, Frost Channeling, Ice Lance, Shatter) and 28 points of Arcane: Improved Channeling 5
// (pushback), Arcane Subtlety 2, Arcane Concentration 5, Missile Barrage 2, Arcane Impact, Arcane
// Blast, Arcane Meditation, Arcane Wrath, Arcane Mind 5 and Arcane Instability 3. Arcane
// Mind's 15% Intellect also grows the Arcane Blast stacks' spell damage, so the rotation keeps two
// (three since 70707).
// The talent search (180 sec, 3000 iterations, the search's best confirmed at 20,000) was seeded
// from the old deep-Frost preset, wowsims/forever's string, a 22 Frost / 26 Arcane / 3 Fire split,
// a 29 Arcane split, a 31 Frost / 20 Arcane split and a Frost / Fire / Arcane hybrid. The two
// Arcane Mind seeds ended here (946.6 at 180 sec; Arcane Concentration 3 with Improved Channeling
// 4 is 1 behind on both seed sets); every seed that kept Ice Barrier stopped near 845 (the old
// preset's points with Arcane Subtlety, 844.3; wowsims/forever's points without Winter's Chill,
// 845.8), and Fire points 838. It is 945.5 / 946.6 / 942.3 (High Order, with the Major
// Spellblasting Potion and the Greater Frost scroll), against 825.4 / 822.8 / 816.3 for the old
// preset `05020050031001-03-253500133101301201` on the same gear: +121 / +124 / +126. 70425 cost
// it Winter's Chill's crit and Ice Lance's fourth times on a Frozen target. 70707 took Arcane
// Focus's five points and put an 8 sec cooldown on Ice Lance; two talent searches (seeded from this
// build and from the 22 Frost / 29 Arcane fill) put the points in Arcane Concentration 5, Arcane
// Meditation, Arcane Wrath and Incineration, and moved Presence of Mind's point there too (28/1/22;
// one with Wand Specialization, Arcane Resilience and Magic Absorption for Arcane Concentration 2
// ties). With the cooldown the rotation keeps three Arcane Blast stacks and skips Evocation. It is
// 911.2 / 908.3 / 886.6 (946.6 at 180 sec before).
// The launch realms' 2026-10-30 hotfix (Frigid Power 15%, Ice Barrier 5% while shielded, Ice Lance 4
// times on Frozen) made Ice Barrier worth its 31 Frost points (16/4/31): Frost to Ice Barrier with
// Fingers of Frost, Shatter, Ice Lance, Frost Channeling, Ice Shards, Improved Frostbolt and Precision
// (the row fillers are Frost Warding 2, Permafrost 2, Arctic Reach, Ice Block, Cold Snap and one
// Winter's Chill point), Arcane to Arcane Meditation (Improved Channeling 5, Arcane Subtlety 2, Arcane
// Concentration 5, Arcane Impact 3), and Incineration 4. Talent searches over 120, 180 and 300 sec
// together (3000 iterations, refined at 20,000), seeded from this build and from a 20 Arcane / 31
// Frost split: the old build stayed (927.3 with its knobs), the Ice Barrier seed dropped Arcane Blast
// and Missile Barrage for Incineration and ended 936.5 after the knob search (Arcane Blast back at 1
// to 4 stacks is 25 to 170 behind). It is 945.3 / 944.9 / 937.6 as a Skyborne High Order, against
// 927.0 / 929.3 / 925.6 for the old build on the hotfix (Undead, 20,000 iterations, seed 1).
// Ice Lance took 0.11 of spell power on 2026-11-22 (0.429 before; the build fell to 834.6 at 180
// sec). The talent search over 120, 180 and 300 sec together moved Arcane Concentration 2 and Arcane
// Meditation to Missile Barrage 2 (Frostbolt's procs make Arcane Missiles free and twice as fast)
// and Incineration 5 (16/4/31 becomes 15/5/31: 050203203-5-253500230111301211). With Ice Barrier
// refreshed at 2 sec of Frigid Power left it is +3.9 / +3.9 / +4.0 as a Skyborne High Order (40,000
// iterations, seed 1; +3.5 / +3.6 / +3.9 on seed 7777), and still ends a 180 sec fight with 5000 mana.
export const TalentsLevel60Frost = PresetUtils.makePresetTalents('Frost', SavedTalents.create({ talentsString: '050203203-5-253500230111301211' }), {
	tooltip: 'Frost to Ice Barrier: Frigid Power, Fingers of Frost, Shatter and Ice Lance, with Arcane Concentration and Missile Barrage.',
	group: 'Synthetic',
});
// Fire (14/34/3): every Fire damage talent to Combustion with Critical Mass 3, Burning Soul 2
// (pushback) and Master of Elements 3, with Arcane Concentration and Missile Barrage 2 (Fireball
// has 20% to make Arcane Missiles free and fast) and Precision 3. The two points the
// hotfix took off Elemental Precision are Arcane Subtlety 2 (30 less resistance on the boss), worth
// more than Improved Flamestrike and Blast Wave (1067.2) or Improved Channeling 2 (1067.1). It is
// 1106.4 / 1101.0 / 1088.3 (Human, with the Greater Flame scroll; 1067.6 at 180 before the
// hotfix, 1094.3 before the main set's hit went to the cap). Every Fire Blast adds a Heating Up
// stack since 70425. Fire was the mage's default build from 2026-10-23 (3.4 to 4.6 ahead of
// Frostfire at 180 sec on both seed sets) to 2026-11-02, when Frostfire took it (DefaultAPL). The talent search on the new gear kept every point.
// 70707 took Arcane Focus (4) and two Critical Mass points. The two are Incineration 5, and Arcane
// row 1 still needs five points for Arcane Concentration: Improved Channeling 5 (pushback on
// Missile Barrage's Arcane Missiles), with Burning Soul's third point (Wand Specialization and
// Arcane Resilience instead are 1060.8). It is 1061.0 at 180 sec (1101.0 before), 10 ahead of
// Frostfire.
export const TalentsLevel60Fire = PresetUtils.makePresetTalents('Fire', SavedTalents.create({ talentsString: '0502052-55500201230133031-003' }), {
	tooltip: 'Deep Fire to Combustion, with Missile Barrage from Arcane.',
	group: 'Synthetic',
});
// Arcane (31/5/15): Arcane to Arcane Power with Arcane Blast, Missile Barrage 2 and Improved
// Channeling 5 (pushback on Arcane Blast), Arcane Subtlety 2, Incineration 5 (it covers Arcane
// Blast) and Frost for the Frostbolt filler (Improved Frostbolt, Precision, Ice Shards).
// Arcane Wrath lost to Missile Barrage's second point: a free Arcane Missiles at twice the speed is
// worth more than the 3.5 sec cast. The five points Piercing Ice and Elemental Precision gave back
// are Arcane Subtlety 2 and Improved Channeling 3 (982.0 at 180 sec, 40,000 iterations), ahead of
// Arcane Subtlety with Frost Channeling 3 (977.3) and of Frost Channeling and Ice Lance (951.1). It
// is 990.6 / 982.5 / 971.9, 11% behind Fire (Human, on the Arcane gear, with the Precision
// scroll; 964.7 at 180 before the hotfix). The 2026-10-23 talent and knob searches kept it. 70707's
// Precision covers Arcane, so Arcane Focus's five points are Incineration 5 and Frost Channeling 2
// (Arcane Blast's mana): 926.1 / 915.5 / 895.4 as a Gnome (901.6 at 180 sec before), with the
// rotation keeping four stacks at any mana.
// The 2026-10-31 update made the stacks 12% of Intellect for 18 sec at +100% mana a stack, so four
// cost 10 times one Arcane Blast where they cost 14.5, and the old build ended the fight with 6500
// mana (899.5 / 893.6 / 887.9). That mana goes into Arcane Wrath now: its point from Arcane
// Meditation, and the talent search over 120, 180 and 300 sec together moved Incineration 5 and
// Frost Channeling 2 to Accelerant 5 (0.5 sec off Arcane Wrath's cast) and Incineration 2 (31/7/13).
// With Presence of Mind on Arcane Wrath it is 947.3 / 939.0 / 931.1 as a Gnome (20,000 iterations,
// seed 1; seed 1000003 within 0.4), +48 / +45 / +43.
// Round 70753 (2026-11-03): with the extra Arcane Blasts spending the spare mana, the talent search
// at 180 sec moved Ice Shards 4 to Arcane Meditation 3 and Incineration 5 (31/10/10). With the
// rotation it is 981.3 / 953.9 / 936.8 as a Gnome (20,000 iterations, seed 1, the report request),
// +36.4 / +16.6 / +6.3 over the old build and rotation on two seed sets.
// Exploratory search (2026-11-03, talent searches seeded from Arcane + Fire, Arcane + Frost and deep
// Arcane): with Fireball as the filler the Frost points go to Ignite 5 and Flame Throwing 1, keeping
// Precision 3 (31/16/3+, 050205203100311531-5551-003). 986.1 / 962.3 / 944.5 as a Gnome (20,000
// iterations, seed 1, the report request), +4.5 / +8.3 / +7.5 on two seed sets. The Frostbolt build
// with Arcane Blast on Clearcasting is 983.5 / 956.9 / 940.8. Gnome stays best (962.4 at 180 sec),
// then Undead 960.2, Human 957.7, Orc 957.6, High Order 951.8 (own opener), Troll 950.1.
// Round 70753 phase 5 (2026-11-04, hit trade, orchestration/round_70753/hit_trade/mage.md): on the
// Arcane set's hit-1 step (the Gnome was 1% over the cap), the search moved Flame Throwing 1 to Master
// of Elements 1 (050205203100311531-5550000000001-003, +0.3 / +0.6 / +0.8 on the step, small). 993.5 /
// 969.9 / 952.1 as a Gnome (20,000 iterations, seed 1), +7.4 / +7.6 / +7.6, nearly all from the step.
// As the top players play it (2026-12-30): the nine best Arcane parses on Forever's Warcraft Logs
// (Ancient of Decay, Hyjal) all take 050205203100311531-525000012001-003, the same Arcane and Frost
// with Pyroblast, Improved Fire Blast 2 and Heating Up in Fire for 3 Accelerant points and Master of
// Elements. Fire Blast on cooldown and Pyroblast at 3 Heating Up stacks, as in the logs: 1045.9 /
// 1165.1 at 170 / 75 sec as a Gnome (20,000 iterations, the report request), +82 / +83. Accelerant 5
// for Incineration 3 is 3 / 10 behind, Master of Elements for an Arcane Subtlety point 9 / 15.
export const TalentsLevel60Arcane = PresetUtils.makePresetTalents('Arcane', SavedTalents.create({ talentsString: '050205203100311531-525000012001-003' }), {
	tooltip: 'Arcane to Arcane Power: four Arcane Blast stacks for spell damage, Arcane Wrath, Missile Barrage, and Pyroblast on Heating Up with Improved Fire Blast.',
	group: 'Synthetic',
});

export const TalentPresets = {
	[Phase.Phase1]: [TalentsLevel60Frostfire, TalentsLevel60Frost, TalentsLevel60Fire, TalentsLevel60Arcane],
};

export const DefaultTalents = TalentsLevel60Frostfire;

///////////////////////////////////////////////////////////////////////////
//                                 Options
///////////////////////////////////////////////////////////////////////////

// Mage Armor gives 50% casting regen under Forever (Classic 30%), 8 to 17 DPS over Ice Armor.
// Forever has no Molten Armor.
//
// Forever's mage-only staff imbue scrolls (the Comprehension skill, client 70338 items 277500 to
// 277502) go in the class imbue slot, so they stack with Wizard Oil. Each build takes its best:
// Greater Flame (+20 Fire) for Frostfire and Fire, Greater Frost (+20 Frost) for Frost, Precision
// (+1% spell crit) for Arcane. Report assumption mage_imbue_scrolls, user ruling 2026-10-15: the
// scrolls are in the game, though foreverchanges.pro lists them as hidden. At 180 sec they add
// 10.8 to 11.4 (Greater Flame, Greater Frost) and 6.2 (Precision).
export const DefaultOptions = MageOptions.create({
	armor: ArmorType.MageArmor,
	staffImbue: StaffImbue.ImbueGreaterFlame,
});
export const FrostOptions = MageOptions.create({ ...DefaultOptions, staffImbue: StaffImbue.ImbueGreaterFrost });
export const ArcaneOptions = MageOptions.create({ ...DefaultOptions, staffImbue: StaffImbue.ImbuePrecision });

// The level 60 consumables. On 2026-10-12 we tried every consumable the sim applies in each slot
// on all four builds at 180 sec. The presets model Forever's launch, with no raid open, so nothing
// that only a raid sells: Wizard Oil in place of Brilliant Wizard Oil (nothing shows it in Forever's Phase 1; Wizard Oil
// is 12 to 16 over none). Cerebral Cortex Compound is a Blasted Lands quest. A character takes one
// of Forever's +2% crit elixirs (Mongoose, Grizzly, Owl, Sages, Whale: the client makes them role
// variants of one elixir). Elixir of Sages (25 Spirit, 2% crit) with Elixir of Greater Intellect
// is 0.3 to 1 ahead of the Owl with Greater Spirit, and Elixir of the Owl on top would add 10 to
// 21 if they stacked (open). Greater Mageblood Elixir (20 mp5) is 0 to 6, Lobster Stew
// (28 spell power) 3 to 4 over Nightfin Soup. Major Spellblasting Potion is 7 ahead of the Major
// Mana Potion for Frost and 15 behind for Frostfire, so the mana potion stays. Elixir of Greater
// Firepower is the Elixir of Holy Power under Forever (+40 Holy), so the Fire elixir is the plain
// Elixir of Firepower. Flask of Supreme Power is 75 to 90 ahead of Distilled Wisdom, and the
// Goblin Land Mine costs 2 to 11, because throwing it takes a GCD.
export const DefaultConsumes = Consumes.create({
	defaultConjured: Conjured.ConjuredDemonicRune,
	defaultPotion: Potions.MajorManaPotion,
	firePowerBuff: FirePowerBuff.ElixirOfFirepower,
	// The fight is in a natural flask zone (standards 11), but the best natural flask is 61 to 80 behind
	// the Flask of Supreme Power at 180 sec (Aggression on Arcane, Fire and Frostfire, Swiftness on
	// Frost).
	flask: Flask.FlaskOfSupremePower,
	food: Food.FoodLobsterStew,
	frostPowerBuff: FrostPowerBuff.ElixirOfFrostPower,
	intellectElixir: IntellectElixir.ElixirOfGreaterIntellect,
	mainHandImbue: WeaponImbue.WizardOil,
	manaRegenElixir: ManaRegenElixir.GreaterMagebloodElixir,
	spiritElixir: SpiritElixir.ElixirOfSages,
	// No Goblin Sapper Charge: it only reaches 10 yd (2026-11-01) and the mage stands at 20 or 30 yd.
	spellPowerBuff: SpellPowerBuff.GreaterArcaneElixir,
	zanzaBuff: ZanzaBuff.CerebralCortexCompound,
});

// The shared level 60 raid of tools/rotopt/mksettings (every class's presets use it), with the mage's
// changes: a shaman's Mana Spring Totem, and Blessing of Wisdom in place of Might. Only Arcane
// Brilliance, Divine Spirit, Gift of the Wild, Fortitude, Mana Spring and Moonkin Aura move a
// mage's damage; the rest are there so the raid matches the other classes'. Both factions have
// paladins and shamans under Forever.
export const DefaultRaidBuffs = RaidBuffs.create({
	arcaneBrilliance: true,
	battleShout: TristateEffect.TristateEffectImproved,
	bloodPact: TristateEffect.TristateEffectImproved,
	devotionAura: TristateEffect.TristateEffectImproved,
	divineSpirit: true,
	fireResistanceAura: true,
	frostResistanceAura: true,
	giftOfTheWild: TristateEffect.TristateEffectImproved,
	leaderOfThePack: true,
	manaSpringTotem: TristateEffect.TristateEffectRegular,
	moonkinAura: true,
	powerWordFortitude: TristateEffect.TristateEffectImproved,
	retributionAura: TristateEffect.TristateEffectImproved,
	shadowProtection: true,
	thorns: TristateEffect.TristateEffectImproved,
	trueshotAura: true,
});

// Blessings of Kings and Wisdom.
export const DefaultIndividualBuffs = IndividualBuffs.create({
	blessingOfKings: true,
	blessingOfWisdom: TristateEffect.TristateEffectImproved,
	rallyingCryOfTheDragonslayer: false,
	slipkiksSavvy: false,
	songflowerSerenade: false,
	spiritOfZandalar: false,
	warchiefsBlessing: false,
});

// The shared raid's debuffs. Curse of the Elements covers Arcane, Fire and Frost under Forever
// (Curse of Shadow is gone, so it is left out here; the sim ignores it under Forever), and
// Judgement of Wisdom gives mana back on spell hits too. The armor and attack power debuffs
// don't touch spells. Improved Scorch and Winter's Chill are
// the mage's own debuffs under Forever and the rotations put them up.
export const DefaultDebuffs = Debuffs.create({
	curseOfElements: true,
	curseOfRecklessness: true,
	curseOfWeakness: TristateEffect.TristateEffectImproved,
	demoralizingRoar: TristateEffect.TristateEffectImproved,
	demoralizingShout: TristateEffect.TristateEffectImproved,
	faerieFire: true,
	insectSwarm: true,
	judgementOfLight: true,
	judgementOfTheCrusader: TristateEffect.TristateEffectImproved,
	judgementOfWisdom: true,
	scorpidSting: true,
	// The raid's Sunder Armor builds up from the pull (standard 32): a warrior tank stacks it and a DPS warrior casts one on its first GCD.
	sunderRamp: SunderRamp.create({ tank: true, pullSunders: 1 }),
	thunderClap: TristateEffect.TristateEffectImproved,
});

// Engineering was for the Goblin Sapper, out of reach from range since 2026-11-01. Tailoring
// makes the Manaflare Regalia, the set the synthetic pieces stand in for. Alchemy and Enchanting changed nothing.
// Each build stands at the longest range every spell of its rotation reaches (standards 33,
// orchestration/caster_distance.md): Frostfire and Arcane at Fire Blast's 20 yd, Fire and Frost at
// 30 (Scorch, Arcane Missiles, Arcane Blast and the wand). The default is Frostfire's.
export const DistanceFrostfire = 20;
export const DistanceFire = 30;
export const DistanceFrost = 30;
export const DistanceArcane = 20;
export const OtherDefaults = {
	// The gap from a channel's end to the next cast. The client queues a spell behind a hard cast but not behind a
	// channel, so even the top players wait: Warcraft Logs, 19 top-ranked mages after a full Arcane Missiles, median
	// 146 ms [117, 183], while the same players chain hard casts at 0 ms. 115 ms is the user's ruling of 2026-12-27,
	// as for Shadow; it was 50. wowsims/forever draws 100-250 ms (EV-0255).
	channelClipDelay: 115,
	distanceFromTarget: DistanceFrostfire,
	profession1: Profession.Engineering,
	profession2: Profession.Tailoring,
	race: Race.RaceHuman,
};

///////////////////////////////////////////////////////////////////////////
//                                 Builds
///////////////////////////////////////////////////////////////////////////

// The level 60 raid setup: the sim's default boss (level 63, 3731 armor), a 2:50 fight, and
// the default buffs, debuffs and consumes.
const level60Encounter = Encounter.create({
	...PresetUtils.LEVEL_60_FIGHT,
	executeProportion20: 0.2,
	executeProportion25: 0.25,
	executeProportion35: 0.35,
	...PresetUtils.LEVEL_60_RAID_DAMAGE,
	...PresetUtils.LEVEL_60_ZONE,
	targets: [
		{
			id: 213336,
			name: 'Level 60',
			level: 63,
			mobType: MobType.MobTypeUnknown,
			stats: new Stats().withStat(Stat.StatAttackPower, 805).withStat(Stat.StatArmor, 3731).withStat(Stat.StatHealth, 127393).asArray(),
			minBaseDamage: 3000,
			damageSpread: 0.3333,
			swingSpeed: 2,
			parryHaste: true,
		},
	],
});
export const EncounterLevel60 = PresetUtils.makePresetEncounter('Generic boss', level60Encounter, {
	tanks: [],
	raidBuffs: DefaultRaidBuffs,
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: DefaultConsumes,
});
// Frost has the mana to spare for a Major Spellblasting Potion in place of the Major Mana Potion:
// +7.9 at 180 sec and +4.6 at 300 (the consumables auditor), and +10.5 / +7.6 with Ice Lance on
// the charges (2026-10-15). Frostfire runs dry with it at 300 sec
// (-77), Fire loses 24 / 18 and Arcane is +2.7 / -2.1, so they keep the Major Mana Potion.
export const EncounterLevel60Frost = PresetUtils.makePresetEncounter('Frost', level60Encounter, {
	tanks: [],
	raidBuffs: DefaultRaidBuffs,
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: Consumes.create({ ...DefaultConsumes, defaultPotion: Potions.MajorSpellblastingPotion }),
});

// Races (2026-10-23), on each build with its rotation, 20000 iterations, 180 sec, seeds 1 and
// 1000003 (each within 1.1 of the other), with the 70425 racials (no racial depends on the weapon
// any more). Human (Ruthless, 2% crit) is best on Frostfire, Fire and Arcane, with Orc (Savage,
// 1% crit, and Blood Fury) 0.3 behind on Arcane, within the noise. On Frost, High Order's 3% haste
// is 1.5 ahead of Human. The best Horde race is Orc on all four. Windshaper can't be a mage.
//   Frostfire: Human 1096.4, Gnome 1088.8, Orc 1085.2, Undead 1073.7, Troll 1066.0, High Order 1059.3.
//   Fire:      Human 1101.0, Orc 1095.8, Gnome 1091.5, Undead 1087.8, Troll 1081.0, High Order 1074.5.
//   Arcane:    Human 982.5, Orc 982.1, Gnome 978.4, Undead 974.4, High Order 971.9, Troll 969.0.
//   Frost:     High Order 946.6, Human 945.1, Orc 944.1, Gnome 939.9, Undead 938.4, Troll 933.8.
// Race re-pick (2026-10-27, standards 29 and 16, on the 10-26 racial pass with each race's own rotation
// and gear): Arcane moves to the Gnome, 901.6 at 180 sec against the Human's 899.1 (verify.py, 20000
// iterations, seed 1). Frostfire and Fire stay Human, Frost High Order.
// Frost moves to Undead (2026-10-30, the fairness audit after the 70707 talent re-pick): Undead 911.6,
// Gnome 909.9, Orc 909.3, High Order 908.3, Human 907.4, Troll 904.4 at 180 sec (20000 iterations,
// seed 1, the report request with only the race changed).
// Race check (2026-11-01, standards 29, after the October 30 hotfix and the Arcane Blast update; 20000
// iterations, seed 1, 120 / 180 / 300 sec, each race's own rotation where it has one). Frost moves to
// High Order: its 2% haste is 6 ahead at 180 sec, and a knob and talent search at High Order kept the
// preset's (Read Leyline stays out).
//   Frost:     High Order 945.3 / 944.9 / 937.6, Undead 938.7 / 938.8 / 931.9, Troll 941.9 / 938.7 / 931.4,
//              Gnome 937.9 / 937.3 / 930.2, Orc 936.9 / 937.1 / 929.8, Human 935.6 / 934.7 / 928.2.
//   Arcane:    Gnome 947.3 / 939.0 / 931.1, Undead 946.6 / 939.2 / 931.0, High Order (opener at -1.47 sec)
//              946.8 / 938.5 / 929.0, Orc 944.3 / 937.0 / 928.3, Human 942.0 / 934.6 / 928.2, Troll 943.8 / 934.1 / 923.8.
//              Gnome and Undead tie, so Arcane stays Gnome.
//   Fire:      Human 1065.6 / 1056.4 / 1039.9, Gnome 1063.9 / 1056.9 / 1037.1 (a tie), Undead 1067.6 / 1053.7 / 1039.4,
//              Orc 1065.4 / 1053.3 / 1037.1, Troll 1061.1 / 1045.9 / 1030.8, High Order 1044.2 / 1034.0 / 1017.3
//              (+14 with its own rotation).
//   Frostfire: Human 1078.6 / 1076.6 / 1055.7, Gnome 1076.7 / 1075.1 / 1050.9, Undead 1075.5 / 1070.8 / 1050.2,
//              Orc 1073.0 / 1070.5 / 1048.5, Troll 1069.1 / 1063.7 / 1043.4, High Order 1063.9 / 1055.5 / 1036.0
//              (+14 with its own rotation).
// Race check (2026-11-03, round 70753: Classic's race base stats, the Nov 2 racials; 20000 iterations,
// seed 1, 180 sec, each race's own rotation where it has one). Every preset keeps its race.
//   Arcane:    Gnome 953.9, Undead 952.2, High Order 948.4, Human 948.3, Orc 948.1, Troll 944.3.
//   Fire:      Gnome 1058.4, Human 1057.9 (Gnome's 0.4 is under the 0.5 a switch needs), Undead 1057.0,
//              Orc 1054.6, High Order 1046.8, Troll 1046.7.
//   Frost:     High Order 944.7, Troll 938.4, Undead 937.9, Orc 937.2, Gnome 937.0, Human 934.5.
//   Frostfire: Human 1064.3, Gnome 1061.5, Troll 1059.4, Undead 1058.4, Orc 1058.3, High Order 1055.3.
const buildCommon = {
	group: 'Synthetic',
	gear: GearLevel60Phase1Synthetic,
	encounter: EncounterLevel60,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2] as [Profession, Profession],
	options: DefaultOptions,
};

export const PresetBuildLevel60Frostfire = PresetUtils.makePresetBuild('Frostfire', {
	...buildCommon,
	distanceFromTarget: DistanceFrostfire,
	tooltip: 'Level 60 Human Frostfire on the synthetic Phase 1 gear, in a 2:50 raid fight.',
	talents: TalentsLevel60Frostfire,
	rotation: APLLevel60Frostfire,
	race: Race.RaceHuman,
});
export const PresetBuildLevel60Frost = PresetUtils.makePresetBuild('Frost', {
	...buildCommon,
	distanceFromTarget: DistanceFrost,
	tooltip: 'Level 60 Skyborne High Order Frost on the synthetic Phase 1 gear, in a 2:50 raid fight, with a Major Spellblasting Potion.',
	encounter: EncounterLevel60Frost,
	talents: TalentsLevel60Frost,
	rotation: APLLevel60Frost,
	race: Race.RaceSkyborneHighOrder,
	options: FrostOptions,
});
export const PresetBuildLevel60Fire = PresetUtils.makePresetBuild('Fire', {
	...buildCommon,
	distanceFromTarget: DistanceFire,
	tooltip: 'Level 60 Human Fire on the synthetic Phase 1 gear, in a 2:50 raid fight.',
	talents: TalentsLevel60Fire,
	rotation: APLLevel60Fire,
	race: Race.RaceHuman,
});
export const PresetBuildLevel60Arcane = PresetUtils.makePresetBuild('Arcane', {
	...buildCommon,
	distanceFromTarget: DistanceArcane,
	tooltip: 'Level 60 Gnome Arcane on the synthetic Phase 1 gear, in a 2:50 raid fight.',
	gear: GearLevel60Phase1SyntheticArcaneHitMinus1,
	talents: TalentsLevel60Arcane,
	rotation: APLLevel60Arcane,
	race: Race.RaceGnome,
	options: ArcaneOptions,
});
