import { Phase } from '../core/constants/other.js';
import * as PresetUtils from '../core/preset_utils.js';
import {
	AgilityElixir,
	AttackPowerBuff,
	Consumes,
	Debuffs,
	Encounter,
	Flask,
	Food,
	IndividualBuffs,
	MobType,
	Potions,
	Profession,
	Race,
	RaidBuffs,
	Explosive,
	SapperExplosive,
	Stat,
	StrengthBuff,
	SunderRamp,
	TotemWeaponBuff,
	TristateEffect,
	WeaponImbue,
	ZanzaBuff,
} from '../core/proto/common.js';
import { SavedTalents } from '../core/proto/ui.js';
import { Warrior_Options as WarriorOptions, WarriorShout, WarriorStance } from '../core/proto/warrior.js';
import { Stats } from '../core/proto_utils/stats.js';
import Level60ArmsAPLJSON from './apls/level60_arms.apl.json';
import Level60ArmsShoutAPLJSON from './apls/level60_arms_battle_shout.apl.json';
import Level60ArmsDragonkinAPLJSON from './apls/level60_arms_dragonkin.apl.json';
import Level60ArmsSunderAPLJSON from './apls/level60_arms_sunder.apl.json';
import Level60FuryAPLJSON from './apls/level60_fury.apl.json';
import Level60Fury2HAPLJSON from './apls/level60_fury_2h.apl.json';
import Level60Fury2HShoutAPLJSON from './apls/level60_fury_2h_battle_shout.apl.json';
import Level60Fury2HSunderAPLJSON from './apls/level60_fury_2h_sunder.apl.json';
import Level60FuryShoutAPLJSON from './apls/level60_fury_battle_shout.apl.json';
import Level60FurySunderAPLJSON from './apls/level60_fury_sunder.apl.json';
import Level60Phase1SyntheticArmsGearJSON from './gear_sets/level60_phase1_synthetic_arms.gear.json';
import Level60Phase1SyntheticFuryGearJSON from './gear_sets/level60_phase1_synthetic_fury.gear.json';
import Level60Phase1SyntheticFuryHitPlus2GearJSON from './gear_sets/level60_phase1_synthetic_fury_hit+2.gear.json';

// Preset options for this spec.
// Eventually we will import these values for the raid sim too, so its good to
// keep them in a separate file.

///////////////////////////////////////////////////////////////////////////
//                                 Gear Presets
///////////////////////////////////////////////////////////////////////////

// A guess at Phase 1 BiS under Forever, made of the synthetic items in
// tools/database/forever_synthetic_items_warrior.go (ids from 991000, not in the game).
//
// Forever's level 60 gear in the client is not tuned yet, and Molten Core and Onyxia have no
// Forever data. The synthetic items take the place of the Era Phase 1 DPS warrior BiS
// (phase_1.gear.json) at the item levels every class shares (66 for the big armor slots, 71 for the
// neck, back, wrist, waist, rings, one-handers, bow and trinkets, 76 for a two-hander), priced on
// Forever's physical melee budget (standards 1b: L = 1.125 ilvl + 2, armor slot mod x L x 0.950 /
// 0.959 / 0.911, three stat lines a piece) in the fair stat mix (SoD level 60 BiS warrior shares,
// Stamina at about 19.7%): Strength first, then Stamina, Agility, crit and attack power, 8% hit (the
// special attack cap with no hit suppression under Forever; 9% until 2026-10-23, when the head and
// feet each traded 5 hit for 5 Strength; the dual wield set's own head and feet carry 10%, by sim,
// since 2026-10-24), no Spirit. Totals: armor 650.5, bow 19.5, swords 64.0, two-hander 79.0; the
// Fury set 733.5, the Arms / Fury 2H set 748.5. Only the head and legs carry Battlegear of Glory,
// Forever's Arms and Fury tier set, so only its 2-piece is live. The 4-piece (+36 attack
// power against Humanoids) would add 10.8 on Fury, 8.8 on two-hand Fury and 8.4 on Arms against a
// Humanoid boss (Undead, 180 sec). The 5-piece (Bloodrage -30 sec since client 71309, Recklessness
// -30 sec before) adds 8.8 on Fury, 5.7 on two-hand Fury and 7.8 on Arms (180 sec, Orc, 20,000
// iterations, seed 1, the set's 2-piece on in both runs; 2026-12-05). Arms and Fury share the
// armor, rings, bow and trinkets, the file has the details.
//
// Enchants: Lesser Arcanum of Voracity (8 Strength) on the head and legs, Forever's +5 Strength on
// the neck (+3.7 against +2.9 for Agility on Fury), Forever's Cloak - Agility (5), Greater Stats,
// Superior Strength on the bracers, Forever's Gloves - Superior Strength (15), Greater Agility on the
// boots (a Forceful Rugged Armor Kit there is within 0.3) and Crusader. Nothing for the shoulders
// outside raids.
//
// The trinkets are synthetic too (Forever removed the old dungeon trinkets and the sim does not
// model its launch trinkets yet): a stat trinket with 30 Strength and 16 crit (45.9 weighted), and an
// on-use trinket with +335 attack power for 20 sec every 2 min (37 weighted on average, Earthstrike's
// size; sim/warrior/forever_synthetic_trinkets.go).
//
// On 2026-10-13 the Level 60 Fury build (Human, 180 sec) does 1031.1 on the Fury set, and the Era
// Phase 1 set (phase_1.gear.json) 984.2 with the same talents and rotation.
export const GearLevel60Phase1SyntheticFury = PresetUtils.makePresetGear('Fury', Level60Phase1SyntheticFuryGearJSON, {
	tooltip: 'A guess at Phase 1 BiS under Forever for a dual wield warrior, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});
// The Fury set's hit+2 step (round 70753 phase 5, hit trade, orchestration/round_70753/hit_trade/warrior.md): 12% gear
// hit in place of 10%, for dual wield Fury and its duties. Paired +2 against +0: +3.48 / +2.68 / +0.88 at 120 / 180 / 300 sec.
export const GearLevel60Phase1SyntheticFuryHitPlus2 = PresetUtils.makePresetGear('Fury (hit+2)', Level60Phase1SyntheticFuryHitPlus2GearJSON, {
	tooltip: 'The Fury set with 2% more hit in place of other stats, for dual wield Fury and its duties.',
	group: 'Synthetic',
});
// The same armor with a two-hander in place of Bonereaver's Edge, for Arms and two-hand Fury. It is a
// 3.7 sec axe, the slowest Era Phase 1 BiS two-hand speed (standards 22).
export const GearLevel60Phase1SyntheticArms = PresetUtils.makePresetGear('Fury 2H', Level60Phase1SyntheticArmsGearJSON, {
	tooltip: 'A guess at Phase 1 BiS under Forever for a two-hand warrior, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});

export const GearPresets = {
	[Phase.Phase1]: [GearLevel60Phase1SyntheticFury, GearLevel60Phase1SyntheticFuryHitPlus2, GearLevel60Phase1SyntheticArms],
};

// The class default is two-hand Fury (user ruling 2026-11-15: each class defaults to its best 180 sec
// build), 1103.0 against dual wield Fury's 1092.8 in the deployed report (deploy 53d112b1, 180 +- 20 sec,
// 20,000 iterations, seed 1). Dual wield Fury (on the hit+2 set) was the default from 2026-11-12 until
// then, and two-hand Fury from the November 2 notes until that.
export const DefaultGear = GearLevel60Phase1SyntheticArms;

///////////////////////////////////////////////////////////////////////////
//                                 APL Presets
///////////////////////////////////////////////////////////////////////////

// The tools/rotopt search (template warrior_fury, see warrior_presets.sh) on the Level 60 Fury
// talents and set, 180 sec, with Forever's normalized Rage (standards 21: a white hit gives 3.46 Rage
// a second of weapon speed, the level 30 value at every level since the user's ruling of 2026-10-25):
// Whirlwind with 25 Rage, then Bloodthirst, Execute after them in the execute phase, Heroic Strike
// queued from 80 Rage, in the execute phase too (55 outside it at the old ×1.5 Rage at 60), and
// Hamstring as a filler from 10 Rage (its hits proc Windfury Totem's extra attacks and Flurry).
// Death Wish is held for the last 33 sec when that costs no use, with Recklessness while it is up,
// and the on-use trinket's last use for the last 30; Bloodrage under 20 Rage, no Berserker Rage. The
// 2026-10-25 re-search at flat Rage moved Heroic Strike, Bloodrage and the two holds: 972.5 to 986.6
// at 180 sec (Orc, seed 1; +14.5 / +14.0 / +7.9 at 120 / 180 / 300 sec, seed 1000003 within 1.8).
// The Mighty Rage Potion is held for the last 20 sec when that costs no use, so it goes at the pull
// only when a second fits. A pull potion in shorter fights too (+20.7 at 120 sec in the rotation
// auditor's pass 14) lost 2.4 at 120 sec after the two-hand Rage crit fix, since its 2 min cooldown
// outlasts the fight and costs the potion with Death Wish and Recklessness; dropped on 2026-11-02
// (+2.4 / +1.3 at 120 sec on seeds 1 / 1000003, identical at 180 and 300). The Sapper goes on cooldown with the other
// cooldowns (no Goblin Land Mine since 2026-10-24, see the consumables below); since 2026-12-16 on its own cooldown
// (mineSync=1), +2.5 / +3.0 / +3.4 at 120 / 180 / 300 sec over seeds 1 and 1000003 (it wins in the game before the
// December 15 tuning too; the Battle Shout duties take it, the Sunder duties lose 1 at 120 sec with it and don't). Blood Fury, Berserking and Elune's Light wait for Death Wish when that costs
// no use. It is 1031.1 (Human) where the old Classic rotation (dps_reck.apl.json) is 981.2. Slam on its 18 sec
// cooldown and holding the fillers for Bloodthirst and Whirlwind both lost then. 2026-11-04, on the
// November 2 notes' tree: Bloodthirst ahead of Whirlwind, Heroic Strike from 60 Rage and Hamstring
// from 20, both only when Bloodthirst and Whirlwind are 1 sec away or more, Bloodrage under 50: +2.0 / +0.4
// / +3.9 at 120 / 180 / 300 sec, ahead at every length on both seeds (the duty presets keep theirs).
export const APLLevel60Fury = PresetUtils.makePresetAPLRotation('Fury', Level60FuryAPLJSON, { group: 'Synthetic' });
// The same template on the two-hand Fury talents and the two-hand set: the Fury rotation with
// Heroic Strike from 90 Rage, Hamstring from 10 (20 until 2026-10-30, +3.1 at 180 sec), Bloodrage under 20, Berserker Rage under 10 for its
// Rage (Improved Berserker Rage 2/2), Slam from 60 Rage right after a main hand swing, ahead of
// Whirlwind (+8.4 at 180 sec from 30 Rage on the old ×1.5 Rage; Slam at any time loses), and
// Death Wish held for the last 36 sec with Recklessness for the last 30. The second potion and the
// trinket's last use are held for the last 20 and 34 sec, and Blood Fury and Berserking for the last
// 30 (Elune's Light keeps waiting for Death Wish, held it lost 7). The 34 and 30 sec holds, from 25,
// are +4.4 / +2.1 / +1.2 on the Orc at 120 / 180 / 300 sec (trinket +1.1 and Blood Fury +0.5 of it
// at 180 sec), Troll +0.9 and Undead +1.3 at 180 sec. With the raid damage hits' Rage (the
// rotation auditor's pass 21, 2026-10-16), Bloodrage moved from under 70 Rage to under 20 and
// Heroic Strike from 90 to 85: +0.7 / +2.5 / +1.9 at 120 / 180 / 300 sec (944.5 at 180). The
// 2026-10-25 re-search at flat Rage (Berserker Rage under 30, Heroic Strike from 90, Slam from 45,
// with Improved Berserker Rage 2 for a point of Enrage): 958.4 to 965.6 at 180 sec (Orc, seed 1;
// +5.8 / +7.3 / +4.4 at 120 / 180 / 300 sec, seed 1000003 within 1.1). The 2026-11-02 re-search
// after the two-hand Rage crit fix (120, 180 and 300 sec together) moved Berserker Rage from under 30
// Rage to under 10 and Slam from 45 Rage to 60: Berserker Rage takes a GCD a Hamstring would use, and
// the crits' Rage makes it and Slam's swing delay needed less often. 1038.9 to 1044.4 at 180 sec
// (Orc, seed 1; +5.6 / +5.5 / +3.8 at 120 / 180 / 300 sec, seed 1000003 +5.0 / +5.2 / +5.0).
// 2026-12-16: the Sapper on its own cooldown, +2.7 / +1.3 / +2.6 (as dual wield Fury). Neither Fury build takes
// Spearing Strike after the December 15 tuning: a stance dance for it (with no Rage floor now that it gives 15 Rage)
// and its talent point lose 2 to 3 on two-hand Fury and 15 on dual wield Fury after their own knob and talent searches.
export const APLLevel60Fury2H = PresetUtils.makePresetAPLRotation('Fury 2H', Level60Fury2HAPLJSON, { group: 'Synthetic' });
// The tools/rotopt search (template warrior_arms) on the Level 60 Arms talents and the two-hand
// set, Human, 180 sec: Battle Stance, Mortal Strike, Slam above 20 Rage (15 sec cooldown with
// Improved Slam), Overpower on dodges and Bloodthrill procs, Rend kept up for Bloodthrill, Execute
// after them in the execute phase, Heroic Strike from 90 Rage (70 before Forever's normalized Rage)
// and Hamstring from 10 Rage as a filler (2026-10-30: +4.3 at 180 sec over 30 once extra attacks kept
// the swing timer; it was 30 from the 2026-10-25 re-search at flat Rage and 20 before it. That re-search also
// moved Bloodrage from under 10 Rage to under 20: 903.3 to 906.6 at 180 sec, Orc, seed 1; +2.9 / +3.3
// / +2.4 at 120 / 180 / 300 sec, seed 1000003 within 0.3).
// With 25 sec left and Recklessness ready it moves to Berserker Stance for Recklessness (no more
// Rage than Tactical Mastery keeps), then back to Battle Stance once it is out, since Recklessness
// stays up (+6.1 at 180 sec; the rotation auditor's pass 14). The second potion is held for the last 15 sec
// (with Slam and Hamstring at 20, +6.9 at 180 sec, the rotation auditor's pass 2). The rotation audit found the stance swap and
// the Hamstring filler missing: without them Arms did 811.9, with them 868.7 (the auditor's
// numbers, on the earlier gear). Berserker Stance with Whirlwind in place of Overpower and
// Rend for the whole fight was 790.0 with its own talents on the earlier gear, 90 behind. Spearing Strike was worth
// nothing at 15 Rage for 40% weapon damage, except against Giants and Dragonkin (the preset below), until the December
// 15 tuning (15 Rage gained, 15 sec cooldown; Mortal Strike 150% weapon damage + 160): 2026-12-16, Arms takes the
// talent and casts it on cooldown after Mortal Strike and Slam, ahead of Overpower (first of the strikes loses 7 at
// 180 sec), about +45 at 180 sec. Slam stays ahead of Mortal Strike (Mortal Strike first loses 7). With the Sapper
// on its own cooldown (+4.4 / +3.0 / +3.7) and Heroic Strike from 80 Rage (+1.9 / +2.7 / +2.8 at 120 / 180 / 300
// sec over seeds 1 and 1000003): 1160.4 / 1131.1 / 1096.0 to 1211.0 / 1182.5 / 1147.9 (Orc, seed 1, 20,000
// iterations; 1090.9 / 1063.8 / 1030.9 before the tuning). The duty presets take the same Spearing Strike, Sapper
// and (Battle Shout duty) Heroic Strike changes.
// Under Windfury Totem's Forever rule (every landed main hand melee hit rolls it, with a 100 ms
// cooldown) Mortal Strike, Overpower, Rend, Execute and Hamstring wait out the 0.1 sec
// after a main hand swing, so a totem proc from the swing doesn't take their roll: +0.8 / +0.8 / +0.4
// at 120 / 180 / 300 sec (+0.7 / +2.0 / +1.9 on seed 1000003), and on both duty presets. Fury, two-hand
// Fury and the Dragonkin preset lose with it and don't wait.
export const APLLevel60Arms = PresetUtils.makePresetAPLRotation('Arms', Level60ArmsAPLJSON, { group: 'Synthetic' });
// Arms against a Giant or Dragonkin boss (Onyxia is Dragonkin in Phase 1), where Spearing Strike does
// 150% of normalized weapon damage instead of 75%: the Arms rotation with Spearing Strike on cooldown
// from 15 Rage (946.1 to 948.4 at 180 sec with the Arms re-search's Hamstring and Bloodrage, 2026-10-25).
// Since the December 15 tuning (2026-12-16) it casts it as Arms does, after Mortal Strike and Slam (+5.6 at 180
// sec), with Reckless Swings below 30 Rage, Heroic Strike from 70 and the Sapper on its own cooldown (+9.2 / +10.4 /
// +10.9 at 120 / 180 / 300 sec more): 1237.6 / 1207.4 / 1173.0 to 1256.0 / 1224.3 / 1189.1 (Orc, seed 1).
export const APLLevel60ArmsDragonkin = PresetUtils.makePresetAPLRotation('Arms · vs Dragonkin', Level60ArmsDragonkinAPLJSON, {
	group: 'Synthetic',
});

// The Battle Shout duty (standards 23): the base rotation, plus Battle Shout before the pull (with a
// Bloodrage for its Rage, 3 sec before the pull so its GCD is over by then) and again when 35 sec of it
// are left, unless it lasts the fight. Forever's Battle Shout lasts 3 min, so only a fight over about
// 177 sec refreshes it, at about 142 sec, before the execute phase.
// Since Windfury Totem rolls on Heroic Strike (standards 17), Fury's duty keeps a GCD free for Bloodthirst
// and Whirlwind and queues Heroic Strike from 60 Rage in Reckless Swings (+5.3 at 180 sec, 2026-11-12).
export const APLLevel60FuryShout = PresetUtils.makePresetAPLRotation('Fury · Battle Shout duty', Level60FuryShoutAPLJSON, { group: 'Synthetic' });
export const APLLevel60Fury2HShout = PresetUtils.makePresetAPLRotation('Fury 2H · Battle Shout duty', Level60Fury2HShoutAPLJSON, {
	group: 'Synthetic',
});
export const APLLevel60ArmsShout = PresetUtils.makePresetAPLRotation('Arms · Battle Shout duty', Level60ArmsShoutAPLJSON, { group: 'Synthetic' });

// The Sunder Armor duty: the base rotation, with 5 Sunder Armor stacks from the pull ahead of
// everything but the opening cooldowns, refreshed in their last 3 sec unless they last the fight.
// It is for a raid with no warrior tank, so the raid has no other Sunder Armor. Arms on the duty puts
// Slam ahead of Mortal Strike (2026-11-02: +2.3 at 180 sec, +1.5 to +3.0 at 120 / 180 / 300 sec on
// two seed sets), since the Sunders' GCDs cost Slam's 15 sec cooldown more than Mortal Strike's 6.
export const APLLevel60FurySunder = PresetUtils.makePresetAPLRotation('Fury · Sunder Armor duty', Level60FurySunderAPLJSON, {
	tooltip: 'Fury keeping 5 Sunder Armor stacks on the boss.',
	group: 'Synthetic',
});
export const APLLevel60Fury2HSunder = PresetUtils.makePresetAPLRotation('Fury 2H · Sunder Armor duty', Level60Fury2HSunderAPLJSON, {
	tooltip: 'Two-hand Fury keeping 5 Sunder Armor stacks on the boss.',
	group: 'Synthetic',
});
export const APLLevel60ArmsSunder = PresetUtils.makePresetAPLRotation('Arms · Sunder Armor duty', Level60ArmsSunderAPLJSON, {
	tooltip: 'Arms keeping 5 Sunder Armor stacks on the boss.',
	group: 'Synthetic',
});

export const APLPresets = {
	[Phase.Phase1]: [
		APLLevel60Fury,
		APLLevel60FuryShout,
		APLLevel60FurySunder,
		APLLevel60Fury2H,
		APLLevel60Fury2HShout,
		APLLevel60Fury2HSunder,
		APLLevel60Arms,
		APLLevel60ArmsShout,
		APLLevel60ArmsSunder,
		APLLevel60ArmsDragonkin,
	],
};

export const DefaultAPLs = [APLLevel60Fury2H];

///////////////////////////////////////////////////////////////////////////
//                                 Talent Presets
///////////////////////////////////////////////////////////////////////////

// Dual wield Fury, from the tools/rotopt talent search (alternated with the rotation search until
// neither moved) on the synthetic Fury set, Human, 180 sec: 32 Fury to Bloodthirst with Furious
// Precision, Dual Wield Specialization and Flurry, and 17 Arms to Impale. Enrage
// took a second point from Improved Berserker Rage in the 2026-10-16 search (+2.8 at 180 sec), now
// that the raid damage hits trigger it, and two more from Improved Bloodrage in the 2026-10-25
// search at flat Rage (+1.6 at 180 sec, 20,000 iterations). Weaponmaster
// hybrids (25 Arms for the swords' extra attacks, no Bloodthirst) were 823.5 on the earlier gear,
// 17% behind.
// 2026-11-03, the November 2 notes' tree (Flurry 3 points without Death Wish, Improved Tactical
// Mastery 3, Reckless Swings, Improved Whirlwind): the search from the remapped build drops Booming
// Voice and a point of Improved Berserker Rage for Reckless Swings, Improved Whirlwind 2/2 and Enrage
// 5/5, and fills Arms' rows with Improved Charge and Improved Overpower: 1069.6 to 1153.4 at 180 sec.
// 2026-11-04, hotfix push 113539 (Raging Blows gone): its point goes to Improved Bloodrage, +1.3 at
// 180 sec in the talent search (tools/rotopt/warrior_presets.sh).
export const TalentsLevel60Fury = PresetUtils.makePresetTalents('Fury', SavedTalents.create({ talentsString: '30313113002-050530055120100231-1' }), {
	tooltip: 'Level 60 dual wield Fury talents from the talent search.',
	group: 'Synthetic',
});
// Two-hand Fury from the same search on the two-hand set: Two-Handed Weapon Specialization in place
// of Dual Wield Specialization and Furious Precision. 899.4 at 180 sec (Human), 13% behind dual wield
// Fury but its own way to play, so it gets its own preset. At flat Rage (2026-10-25) a point of
// Enrage moves to Improved Berserker Rage (2/2, 10 Rage a Berserker Rage): +0.8 at 180 sec.
// 2026-11-03, the November 2 notes' tree: Flurry's 3 points left Bloodthirst short of its row, so the
// start takes Reckless Swings and Improved Whirlwind 2/2; the search then moves 2 points of Unbridled
// Wrath to Enrage 5/5: 1163.9 to 1170.1 at 180 sec. Furious Precision does nothing with a two-hander,
// but no move of its points scored better then. 2026-11-04: Unbridled Wrath 5/5 for Furious
// Precision's 3 points, the spare one in Blood Craze: +2.8 / +3.4 / +1.9 at 120 / 180 / 300 sec,
// ahead at every length on both seeds. 2026-11-04, hotfix push 113539 (Raging Blows gone): without
// its point Bloodthirst's row was a point short, and no talent in reach adds damage, so the point goes
// to Booming Voice 3/5 for the Battle Shout duty's shout.
export const TalentsLevel60Fury2H = PresetUtils.makePresetTalents('Fury 2H', SavedTalents.create({ talentsString: '30313113032-350500150122100231' }), {
	tooltip: 'Level 60 two-hand Fury talents from the talent search.',
	group: 'Synthetic',
});
// Arms from the same search on the two-hand set: 35 Arms to Mortal Strike with Bloodthrill,
// Weaponmaster (1% extra attacks a point with a sword), Improved Slam and Impale, and Cruelty,
// Unbridled Wrath and Booming Voice in Fury. Arms cannot reach Death Wish. Booming Voice does
// nothing here, since the raid has Battle Shout, but no other talent in reach does better with those
// points. 912.5 at 180 sec (Human), 12% behind dual wield Fury and just ahead of two-hand Fury, its
// own preset as the Mortal Strike spec. The 2026-10-25 search at flat Rage kept it: Improved Bloodrage
// 2/2 for Booming Voice and Improved Execute (which needs the Booming Voice points to open its row)
// loses 1.5 at 180 sec.
// 2026-11-03, the November 2 notes' tree (Improved Tactical Mastery 3, Bloodthrill 2 points for 20%,
// Two-Handed Weapon Specialization 6%, Reckless Swings): the 4 freed points and a third point of
// Improved Heroic Strike (to open Two-Handed Weapon Specialization's row again) go to Reckless
// Swings, Enrage 5/5 and Improved Bloodrage 2/2, for Booming Voice: 1050.6 to 1086.6 at 180 sec.
// 2026-12-16, the December 15 tuning (Spearing Strike gives 15 Rage on a 15 sec cooldown): Spearing Strike for the
// second point of Improved Bloodrage, the Dragonkin build below; the talent search moves nothing from there.
export const TalentsLevel60Arms = PresetUtils.makePresetTalents('Arms', SavedTalents.create({ talentsString: '30303213132215201-05050005012-1' }), {
	tooltip: 'Level 60 Arms talents from the talent search.',
	group: 'Synthetic',
});
// The talent and rotation searches on a Dragonkin boss take Spearing Strike and Improved Bloodrage
// for two points of Booming Voice and one of Improved Execute. On the November 2 notes' tree
// (2026-11-03) it is the Arms build with Spearing Strike for a point of Improved Bloodrage: 1129.7
// at 180 sec on the Dragonkin boss.
export const TalentsLevel60ArmsDragonkin = PresetUtils.makePresetTalents(
	'Arms · vs Dragonkin',
	SavedTalents.create({ talentsString: '30303213132215201-05050005012-1' }),
	{
		tooltip: 'Level 60 Arms talents against a Giant or Dragonkin boss, with Spearing Strike.',
		group: 'Synthetic',
	},
);

export const TalentPresets = {
	[Phase.Phase1]: [TalentsLevel60Fury, TalentsLevel60Fury2H, TalentsLevel60Arms, TalentsLevel60ArmsDragonkin],
};

export const DefaultTalents = TalentsLevel60Fury2H;

///////////////////////////////////////////////////////////////////////////
//                                 Options Presets
///////////////////////////////////////////////////////////////////////////

// The raid damage in the Level 60 encounters (PresetUtils.LEVEL_60_RAID_DAMAGE, the same for every
// spec): 2 direct Fire hits a minute at random times, 2400 damage each since 2027-01-01. Under
// Forever each gives 30.5 Rage in Battle Stance and 33.6 in Berserker Stance (core.ForeverDamageTakenRage:
// twice a melee hit's, times the stance's damage taken modifier; orchestration/rage_taken_by_stance.md),
// and has Enrage's 30% chance, because Forever's Enrage fires on any damage others do to us. The numbers
// below are from 2026-10-16, under that day's rule (1500 damage and 3.4 Rage a hit, the same in every stance).
// At 180 sec (10,000 iterations, the report requests) that is +3.4 on Fury (1040.4 to 1043.8),
// +11.0 on Fury two-hand (921.0 to 932.0), -1.1 on Arms (945.6 to 944.5: Slam's cast is pushed
// back) and -0.1 on Arms vs Dragonkin; at 10 hits a minute +16.0, +47.5, -4.1 and -3.3. With
// Classic's damage-taken Rage (15.4 a hit) each build was 4 to 5 higher at 2 a minute.

export const DefaultOptions = WarriorOptions.create({
	queueDelay: 250,
	startingRage: 0,
	shout: WarriorShout.WarriorShoutBattle,
	stance: WarriorStance.WarriorStanceBerserker,
});

// The class options the preset builds set. Fury starts in Berserker Stance, Arms in Battle Stance
// (Overpower, Rend and Bloodthrill need it).
const PresetBuildOptionsFury = {
	queueDelay: 250,
	startingRage: 0,
	shout: WarriorShout.WarriorShoutBattle,
	stance: WarriorStance.WarriorStanceBerserker,
};
const PresetBuildOptionsArms = { ...PresetBuildOptionsFury, stance: WarriorStance.WarriorStanceBattle };

// The level 60 consumables. On 2026-10-12 we tried every consumable the sim applies in each slot on
// the Level 60 Fury build (Undead) at 180 sec. A character takes at most one of Forever's five +2%
// crit elixirs (Mongoose, Grizzly, Owl, Sages, Whale; the client lists them as one elixir in role
// variants). Since the one-elixir-per-stat rule (2026-12-01) Ferocity's Agility adds nothing beside the
// Mongoose or Cunning, so Juju Power (30 Strength) took the Strength slot on 2026-12-07: +3 to +8
// DPS on every melee spec (paired 10k, fairness-20261207-4). Before that rule, Mongoose with Forever's Elixir of Ferocity (18 Strength and 18 Agility) was the best pair
// on all three builds: Fury 992.7, against 991.5 with Juju Power, 987.3 for Grizzly with Greater
// Agility and 987.2 with Elixir of Giants (on the earlier gear). Taking Grizzly as well would add
// 15.1 on Fury, 12.0 on Fury two-hand and 10.9 on Arms on the final gear (both crit elixirs together
// were +73.2 over neither). The rest of the set we started from won its slot: Juju Might
// (+13.9 over none), Smoked Desert Dumplings (+0.8 over Mightfish Steak, +7.2 over Flank au Poivre),
// the Mighty Rage Potion (+9.5 over the Major Frenzy Potion), R.O.I.D.S. and Dragonbreath Chili.
// Explosives only when they gain (standards 11, 2026-10-23): the Goblin Sapper Charge alone is 3.5 to
// 6.1 ahead of no explosive at 180 sec (seeds 1 and 1000003), and the Goblin Land Mine between
// Sappers loses on every build (its 1 sec cast resets the swing): without it Fury is +7.6, Fury on
// Battle Shout duty +7.2, Fury two-hand +3.8 and +3.4, Arms +0.2, +0.6 and +1.2 vs Dragonkin. Thorium
// Grenades and Dense Dynamite in its place lose 7 to 17, so the presets take the Sapper only.
// The flask was Flask of the Titans, which does nothing for the
// DPS, until the natural flasks (2026-10-23, below).
//
// A raid-made consumable counts when other players can buy it or top players use it: each weapon takes
// an Elemental Sharpening Stone (+7 to +10 on a two-hander, +27 on both of Fury's weapons, over Dense
// stones). The Smoked Desert Dumplings come from an AQ quest. They stand in for Forever's own
// +20 Strength foods (Bear Bruscitti and Steaming Stag Steak in client 70338), which the sim does not
// have yet.
export const DefaultConsumes = Consumes.create({
	agilityElixir: AgilityElixir.ElixirOfTheMongoose,
	attackPowerBuff: AttackPowerBuff.JujuMight,
	defaultPotion: Potions.MightyRagePotion,
	dragonBreathChili: true,
	// The natural flask (standards 11, 2026-10-23): Precision, +66.4 / +68.1 over the Flask of the Titans
	// on Fury / Fury two-hand at 180 sec. Arms takes Aggression (ArmsConsumes). On the 8% hit sets
	// (2026-10-23, 180 sec, seeds 1 and 1000003) Precision still leads: Fury 1060.1, Accuracy 1027.4,
	// Aggression 1020.6, Swiftness 1019.2; two-hand Fury 1029.6, Aggression 997.2, Swiftness 978.7,
	// Accuracy 961.5. The Mighty Rage Potion stays ahead of the Major Frenzy Potion (1042.6, 1012.6)
	// and the Dragonfire Potion (1039.5, 1011.5).
	flask: Flask.FlaskOfNaturalPrecision,
	food: Food.FoodSmokedDesertDumpling,
	mainHandImbue: WeaponImbue.ElementalSharpeningStone,
	offHandImbue: WeaponImbue.ElementalSharpeningStone,
	sapperExplosive: SapperExplosive.SapperGoblinSapper,
	// Goblin Land Mine since 2026-12-07: a throw keeps the swing since EV-0088 (2026-11-25), and on the
	// report requests it gains +2.2 Fury, +2.1 Fury 2H, +1.6 Arms (+1.1 dragonkin), paired 10k
	// (fairness-20261125-2).
	fillerExplosive: Explosive.ExplosiveGoblinLandMine,
	strengthBuff: StrengthBuff.JujuPower,
	zanzaBuff: ZanzaBuff.ROIDS,
});

// Arms takes the Flask of Natural Aggression, +31.8 over the Flask of the Titans at 180 sec (+33.1 vs
// Dragonkin) where Precision is +10.0 (+12.8) and Swiftness +27.6: its talents already take most of
// the dodge off. On the 8% hit set (2026-10-23): Aggression 957.0, Swiftness 952.6, Precision 934.9,
// Accuracy 924.9; Dragonfire Potion 943.0 and Major Frenzy Potion 941.3 against the Mighty Rage
// Potion.
export const ArmsConsumes = Consumes.create({
	...DefaultConsumes,
	flask: Flask.FlaskOfNaturalAggression,
});

// The raid the level 60 numbers were measured under (tools/rotopt/mksettings, spec fury and arms):
// the shared level 60 raid, Battle Shout from another warrior, and a shaman in the warrior's group
// with Strength of Earth and Windfury Totem, and Grace of Air from a second shaman in the raid as well (the user's ruling 2026-10-16, "both totems": client 1.60.1.70425 lets Grace of Air stack with Windfury Totem and makes both raid-wide).
export const DefaultRaidBuffs = RaidBuffs.create({
	arcaneBrilliance: true,
	battleShout: TristateEffect.TristateEffectImproved,
	bloodPact: TristateEffect.TristateEffectImproved,
	devotionAura: TristateEffect.TristateEffectImproved,
	divineSpirit: true,
	fireResistanceAura: true,
	frostResistanceAura: true,
	giftOfTheWild: TristateEffect.TristateEffectImproved,
	graceOfAirTotem: TristateEffect.TristateEffectRegular,
	leaderOfThePack: true,
	moonkinAura: true,
	powerWordFortitude: TristateEffect.TristateEffectImproved,
	retributionAura: TristateEffect.TristateEffectImproved,
	shadowProtection: true,
	strengthOfEarthTotem: TristateEffect.TristateEffectRegular,
	thorns: TristateEffect.TristateEffectImproved,
	totemWeaponBuff: TotemWeaponBuff.TotemWeaponBuffWindfury,
	trueshotAura: true,
});

// Kings and Might. A Rage user has no use for Wisdom.
export const DefaultIndividualBuffs = IndividualBuffs.create({
	blessingOfKings: true,
	blessingOfMight: TristateEffect.TristateEffectImproved,
	fengusFerocity: false,
	rallyingCryOfTheDragonslayer: false,
	songflowerSerenade: false,
	warchiefsBlessing: false,
});

// The shared level 60 raid's debuffs. The ones that matter to a warrior are Sunder Armor, Faerie
// Fire, Curse of Recklessness and Expose Armor.
export const DefaultDebuffs = Debuffs.create({
	curseOfElements: true,
	curseOfRecklessness: true,
	curseOfWeakness: TristateEffect.TristateEffectImproved,
	demoralizingRoar: TristateEffect.TristateEffectImproved,
	demoralizingShout: TristateEffect.TristateEffectImproved,
	exposeArmor: TristateEffect.TristateEffectMissing,
	faerieFire: true,
	insectSwarm: true,
	judgementOfLight: true,
	judgementOfTheCrusader: TristateEffect.TristateEffectImproved,
	judgementOfWisdom: true,
	scorpidSting: true,
	// The raid's Sunder Armor builds up from the pull (standard 32): a warrior tank stacks it and our own pull Sunder is the other warrior's.
	sunderRamp: SunderRamp.create({ tank: true }),
	thunderClap: TristateEffect.TristateEffectImproved,
});

// Orc is the best race for every warrior build since client 70425, whose Savage gives 1% crit with
// any weapon (it was Axe Specialization), and Human, whose Ruthless gives 2% crit with any weapon,
// is the best Alliance race. No racial depends on the weapon any more. See sim-status.md for the
// race table. At flat Rage (2026-10-25) Human ties Orc on dual wield Fury at 180 sec (986.5 against
// 986.6 on seed 1, 985.3 against 984.7 on seed 1000003), short of the 0.5 lead on both seed sets a
// switch needs, so Orc stays. Engineering is for the Goblin Sapper Charge.
// Race re-pick (2026-10-27, standards 29 and 16, on the 10-26 racial pass with each race's own rotation
// and gear): Arms, its Battle Shout duty and Arms (vs Dragonkin) are Undead, 900.9 at 180 sec against the
// Orc's 898.7 on Arms (verify.py, 20000 iterations, seed 1); the Fury builds stay Orc.
// Race re-pick (2026-11-03, the November 2 notes: Orc's Savage gone, Blood Fury 2 min, every race's
// Classic base stats; on the re-searched talents and rotations, verify.py at 180 +- 20 sec, 20,000
// iterations, seeds 1 / 1000003): Orc is the best race on every build again, Arms included (1094.0 /
// 1094.1 against Undead's 1090.2 / 1091.0), and Night Elf the best Alliance race (Fury 1146.8 / 1146.0
// against Orc's 1152.6 / 1151.9, two-hand Fury 1162.8 / 1162.9 against 1169.9 / 1170.8, Arms 1088.5 /
// 1089.2). Tauren, whose Endurance lost its hit and crit damage, is last everywhere.
export const OtherDefaults = {
	distanceFromTarget: 5,
	channelClipDelay: 115,
	profession1: Profession.Engineering,
	profession2: Profession.Alchemy,
	race: Race.RaceOrc,
};

///////////////////////////////////////////////////////////////////////////
//                                 Builds
///////////////////////////////////////////////////////////////////////////

// The level 60 raid setup: the sim's default boss (level 63, 3731 armor, type Unknown so that no
// creature-type bonus applies, standards 19), a 2:50 fight, and the default buffs, debuffs and
// consumes. The synthetic Phase 1 sets, their talents and rotations were searched at 180 sec.
export const EncounterLevel60 = PresetUtils.makePresetEncounter(
	'Generic boss',
	Encounter.create({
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
	}),
	{
		tanks: [],
		raidBuffs: DefaultRaidBuffs,
		debuffs: DefaultDebuffs,
		buffs: DefaultIndividualBuffs,
		consumes: DefaultConsumes,
	},
);

// The Level 60 raid without its Battle Shout, for the Battle Shout duty builds, whose warrior
// shouts for the party (standards 23).
export const EncounterLevel60BattleShoutDuty = PresetUtils.makePresetEncounter('Battle Shout duty', EncounterLevel60.encounter, {
	tanks: [],
	raidBuffs: RaidBuffs.create({ ...DefaultRaidBuffs, battleShout: TristateEffect.TristateEffectMissing }),
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: DefaultConsumes,
});

// The Level 60 raid without its Sunder Armor, for the Sunder Armor duty builds, whose warrior keeps
// the stacks up for a raid with no warrior tank.
export const EncounterLevel60SunderDuty = PresetUtils.makePresetEncounter('Sunder Armor duty', EncounterLevel60.encounter, {
	tanks: [],
	raidBuffs: DefaultRaidBuffs,
	debuffs: Debuffs.create({ ...DefaultDebuffs, sunderArmor: false }),
	buffs: DefaultIndividualBuffs,
	consumes: DefaultConsumes,
});

// The same boss as a Dragonkin, for Spearing Strike (standards 19).
export const EncounterLevel60Dragonkin = PresetUtils.makePresetEncounter(
	'Dragonkin boss',
	Encounter.create({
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
				mobType: MobType.MobTypeDragonkin,
				stats: new Stats().withStat(Stat.StatAttackPower, 805).withStat(Stat.StatArmor, 3731).withStat(Stat.StatHealth, 127393).asArray(),
				minBaseDamage: 3000,
				damageSpread: 0.3333,
				swingSpeed: 2,
				parryHaste: true,
			},
		],
	}),
	{
		tanks: [],
		raidBuffs: DefaultRaidBuffs,
		debuffs: DefaultDebuffs,
		buffs: DefaultIndividualBuffs,
		consumes: ArmsConsumes,
	},
);

// The Level 60 encounters with the Arms consumes.
export const EncounterLevel60Arms = PresetUtils.makePresetEncounter('Arms', EncounterLevel60.encounter, {
	tanks: [],
	raidBuffs: DefaultRaidBuffs,
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: ArmsConsumes,
});
export const EncounterLevel60ArmsBattleShoutDuty = PresetUtils.makePresetEncounter('Arms · Battle Shout duty', EncounterLevel60.encounter, {
	tanks: [],
	raidBuffs: RaidBuffs.create({ ...DefaultRaidBuffs, battleShout: TristateEffect.TristateEffectMissing }),
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: ArmsConsumes,
});
export const EncounterLevel60ArmsSunderDuty = PresetUtils.makePresetEncounter('Arms · Sunder Armor duty', EncounterLevel60.encounter, {
	tanks: [],
	raidBuffs: DefaultRaidBuffs,
	debuffs: Debuffs.create({ ...DefaultDebuffs, sunderArmor: false }),
	buffs: DefaultIndividualBuffs,
	consumes: ArmsConsumes,
});

// On 2026-10-15 at 20,000 iterations, 120 / 180 / 300 sec: Level 60 Fury (Undead) 1091.9 / 1057.9 /
// 1035.9, Level 60 Fury (Two-Hand) (Orc) 962.5 / 925.7 / 895.4 and Level 60 Arms (Orc) 963.5 /
// 951.0 / 925.4, with Forever's normalized Rage at s = 0.5 (standards 21). Arms keeps Rend up, which
// adds 2% of attack power a tick under Forever (user ruling 2026-10-15, settled
// by logs 2026-12-09): +19.5 at 180 sec over Rend with no attack power (933.1); the Fury builds don't cast it. The weapons have the type
// and speed each build sims best with among Era Phase 1 BiS speeds (standards 22): a 2.8 sec sword
// and a 1.7 sec axe for Fury (a 2.9 sec axe since 2026-10-16, below), a 3.7 sec axe for the two-hand builds. On the Era BiS swords the
// builds did 1038.1, 901.6 and 915.1 at 180 sec (Undead). The numbers below were measured on those swords. How k grows
// from level 30 to 60 is an assumption: flat (s = 0) is 950.6 / 835.0 / 861.4 at 180 sec, Classic-like (s = 1)
// 1076.1 / 924.2 / 935.0, and the off hand at half Rage (s = 0.5) 945.1 on Fury (-8.9%; the
// two-hand builds have no off hand). The Ahn'Qiraj book ranks being out (Heroic Strike VIII, the
// raid's Battle Shout VI, Strength of Earth and Grace of Air) cost 22.6 / 14.8 / 14.2 at 180 sec, and
// Deep Wounds' ticks not critting 1.6 / 6.7 / 7.2 (both measured before normalized Rage). With weapon
// racials off, Fury stays at its Undead numbers, and the Undead does 920.4 on two-hand Fury and 929.4
// on Arms at 180 sec (before Rend's attack power share). Every build spends its first GCD after the
// pull on one Sunder Armor (standards 23), which cost 4.8 / 3.5 / 2.3 on Fury, 2.1 / 1.8 / 2.3 on
// two-hand Fury and 5.4 / 1.6 / 1.6 on Arms; the numbers above include it.
//
// The Battle Shout duty builds (standards 23) shout for the party themselves, on the raid without
// its Battle Shout.
//
// On 2026-10-16 (client 70425's racials, the raid damage hits; 20,000 iterations, 120 / 180 / 300
// sec): Fury (Orc) 1093.5 / 1055.1 / 1031.4 (Undead, its race before, 1078.0 / 1043.8 / 1021.5),
// two-hand Fury (Orc) 973.5 / 932.3 / 903.6, Arms (Orc) 959.1 / 944.2 / 920.4 and Arms vs Dragonkin
// (Orc) 1000.0 / 982.4 / 958.3. On Battle Shout duty: Fury 1092.6 / 1053.2 / 1029.8, two-hand Fury
// 972.2 / 929.4 / 901.9 and Arms 959.4 / 942.5 / 918.2, so the duty costs 0.9 / 1.9 / 1.6,
// 1.3 / 2.9 / 1.7 and -0.3 / 1.7 / 2.2. The numbers above this paragraph are from before.
// On 2026-10-16, after the user's rulings that the off hand makes half the Rage (#75) and that
// Windfury Totem procs only from the main hand (#86), with Grace of Air in the melee raid (#88),
// Fury was re-searched (Orc, 20,000 iterations, 120 / 180 / 300 sec). The off hand became a 2.9
// sec axe (Deathbringer's speed; slow off hands from 2.4 to 2.9 sec were 5 to 7 ahead of the 1.7
// sec axe, the 2.8 sec main hand stayed best), Enrage took a point from Improved Berserker Rage,
// and Heroic Strike moved to 50 Rage: 1002.3 / 972.0 / 953.8 to 1019.9 / 987.9 / 968.7, the Battle
// Shout duty 998.2 / 968.1 / 951.4 to 1016.2 / 984.0 / 965.6. Two-hand Fury, unchanged at 1007.8 /
// 969.6 / 944.9, stays behind. Orc is still the best race (5.7 ahead of High Order Skyborne, the
// best Alliance race now, at 180 sec on two seed sets).
// The rotation auditor's pass 23 (2026-10-16): Recklessness gets its own line while Death Wish is
// up, just ahead of the other cooldowns line, so the trinket goes one GCD after it instead of in the
// same pass (+1.2 / +1.0 / +0.6 on Fury, +1.1 / +1.0 / +0.7 on the Battle Shout duty at 120 / 180 /
// 300 sec, on two seed sets). With it, Heroic Strike from 55 Rage beats 50 on both seed sets at
// every length (+1.4 to +2.1 on Fury; the duty +0.7 / +1.1 at 180 sec). Fury 1018.1 / 986.5 /
// 967.4 to 1020.8 / 989.0 / 970.0, the duty 1015.5 / 983.5 / 964.6 to 1018.1 / 985.2 / 967.3.
// The regear and rotation round (2026-10-23): the sets drop to Forever's 8% yellow hit cap (the 10
// rating into Strength), every build fights in a natural flask zone with its natural flask, and the
// rotations open with Charge. The knob and talent searches (180 sec, 10,000 iterations) kept every
// knob and talent string, and Orc stays the best race for every build (Human the best Alliance race,
// 0.2 to 4.1 behind at 180 sec). 20,000 iterations, 120 / 180 / 300 sec, seed 1 (seed 1000003 within
// 1.0), before the regear -> after: Fury 1102.0 / 1060.3 / 1034.0 -> 1102.3 / 1060.1 / 1033.6 (the
// off hand's white hits miss 1% more), its duty 1097.5 / 1055.8 / 1029.9 -> 1097.4 / 1056.4 / 1030.6,
// two-hand Fury 1072.1 / 1023.7 / 991.4 -> 1078.2 / 1029.6 / 997.3, its duty 1071.1 / 1021.4 /
// 990.0 -> 1077.4 / 1027.4 / 995.7, Arms 971.0 / 952.1 / 928.4 -> 975.8 / 957.0 / 933.1, its duty
// 970.5 / 950.5 / 926.8 -> 975.1 / 955.3 / 931.5, Arms vs Dragonkin 1014.1 / 994.2 / 969.3 ->
// 1019.3 / 999.3 / 974.3. The Hamstring filler stays (Arms without it is 44.4 lower at 180 sec, though
// Bloodthrill no longer procs from it), and so do Slam and Hamstring from 20 Rage and Heroic Strike
// from 90.
// The follow-up (2026-10-24): dual wield Fury's head and feet trade 20 Strength for 20 hit, 10%
// (standards 4, hit by sim: +0.6 on Fury and +0.9 on its duty at 180 sec, 100,000 iterations, over
// 8%), and no build takes the Goblin Land Mine (standards 11, see the consumables). Seed 1 (seed
// 1000003 within 1.3), 120 / 180 / 300 sec: Fury 1109.5 / 1068.7 / 1042.8, its duty 1105.4 / 1064.9 /
// 1039.8, two-hand Fury 1081.5 / 1033.7 / 1001.7, its duty 1080.3 / 1030.3 / 999.3, Arms 978.2 /
// 957.4 / 934.3, its duty 976.3 / 956.0 / 933.0, Arms vs Dragonkin 1020.9 / 1000.1 / 975.7. Orc stays
// 1.1 to 4.0 ahead of Human at 180 sec on both seed sets.
// The knob re-search after the two-hand Rage crit fix (2026-11-02, 120 / 180 / 300 sec together; see
// the rotations above), seed 1, 20,000 iterations, 120 / 180 / 300 sec: Fury 1076.0 / 1041.5 / 1017.7
// -> 1078.4 / 1041.5 / 1017.7, two-hand Fury 1078.2 / 1038.9 / 1005.2 -> 1083.9 / 1044.4 / 1009.0
// (its duties 1036.1 -> 1041.3 and 1007.6 -> 1009.0 at 180 sec), Arms unchanged at 1022.5 / 1008.7 /
// 986.4. Orc stays the best race for two-hand Fury (Undead 3.6 behind at 180 sec).
export const PresetBuildLevel60Fury = PresetUtils.makePresetBuild('Fury', {
	group: 'Synthetic',
	tooltip: 'Level 60 dual wield Fury on the synthetic Phase 1 gear, in a 2:50 raid fight.',
	gear: GearLevel60Phase1SyntheticFuryHitPlus2,
	talents: TalentsLevel60Fury,
	rotation: APLLevel60Fury,
	encounter: EncounterLevel60,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsFury,
});
export const PresetBuildLevel60FuryShout = PresetUtils.makePresetBuild('Fury · Battle Shout duty', {
	group: 'Synthetic',
	tooltip: 'Level 60 dual wield Fury keeping Battle Shout up. The warrior shouts for the party, so the raid has no other Battle Shout.',
	gear: GearLevel60Phase1SyntheticFuryHitPlus2,
	talents: TalentsLevel60Fury,
	rotation: APLLevel60FuryShout,
	encounter: EncounterLevel60BattleShoutDuty,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsFury,
});
export const PresetBuildLevel60FurySunder = PresetUtils.makePresetBuild('Fury · Sunder Armor duty', {
	group: 'Synthetic',
	tooltip: 'Level 60 dual wield Fury keeping Sunder Armor up. The warrior keeps 5 Sunder Armor stacks up, so the raid has no other Sunder Armor.',
	gear: GearLevel60Phase1SyntheticFuryHitPlus2,
	talents: TalentsLevel60Fury,
	rotation: APLLevel60FurySunder,
	encounter: EncounterLevel60SunderDuty,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsFury,
});
export const PresetBuildLevel60Fury2H = PresetUtils.makePresetBuild('Fury 2H', {
	group: 'Synthetic',
	tooltip: 'Level 60 two-hand Fury on the synthetic Phase 1 gear, in a 2:50 raid fight.',
	gear: GearLevel60Phase1SyntheticArms,
	talents: TalentsLevel60Fury2H,
	rotation: APLLevel60Fury2H,
	encounter: EncounterLevel60,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsFury,
});
export const PresetBuildLevel60Fury2HShout = PresetUtils.makePresetBuild('Fury 2H · Battle Shout duty', {
	group: 'Synthetic',
	tooltip: 'Level 60 two-hand Fury keeping Battle Shout up. The warrior shouts for the party, so the raid has no other Battle Shout.',
	gear: GearLevel60Phase1SyntheticArms,
	talents: TalentsLevel60Fury2H,
	rotation: APLLevel60Fury2HShout,
	encounter: EncounterLevel60BattleShoutDuty,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsFury,
});
export const PresetBuildLevel60Fury2HSunder = PresetUtils.makePresetBuild('Fury 2H · Sunder Armor duty', {
	group: 'Synthetic',
	tooltip: 'Level 60 two-hand Fury keeping Sunder Armor up. The warrior keeps 5 Sunder Armor stacks up, so the raid has no other Sunder Armor.',
	gear: GearLevel60Phase1SyntheticArms,
	talents: TalentsLevel60Fury2H,
	rotation: APLLevel60Fury2HSunder,
	encounter: EncounterLevel60SunderDuty,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsFury,
});
export const PresetBuildLevel60Arms = PresetUtils.makePresetBuild('Arms', {
	group: 'Synthetic',
	tooltip: 'Level 60 Arms on the synthetic Phase 1 gear, in a 2:50 raid fight.',
	gear: GearLevel60Phase1SyntheticArms,
	talents: TalentsLevel60Arms,
	rotation: APLLevel60Arms,
	encounter: EncounterLevel60Arms,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsArms,
});
export const PresetBuildLevel60ArmsShout = PresetUtils.makePresetBuild('Arms · Battle Shout duty', {
	group: 'Synthetic',
	tooltip: 'Level 60 Arms keeping Battle Shout up. The warrior shouts for the party, so the raid has no other Battle Shout.',
	gear: GearLevel60Phase1SyntheticArms,
	talents: TalentsLevel60Arms,
	rotation: APLLevel60ArmsShout,
	encounter: EncounterLevel60ArmsBattleShoutDuty,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsArms,
});
export const PresetBuildLevel60ArmsSunder = PresetUtils.makePresetBuild('Arms · Sunder Armor duty', {
	group: 'Synthetic',
	tooltip: 'Level 60 Arms keeping Sunder Armor up. The warrior keeps 5 Sunder Armor stacks up, so the raid has no other Sunder Armor.',
	gear: GearLevel60Phase1SyntheticArms,
	talents: TalentsLevel60Arms,
	rotation: APLLevel60ArmsSunder,
	encounter: EncounterLevel60ArmsSunderDuty,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsArms,
});
// Against a Dragonkin boss (Orc, 20,000 iterations, 120 / 180 / 300 sec): 1002.5 / 988.6 / 962.8
// with the Sunder opener (1008.2 / 991.0 / 964.5 before), where the generic Arms build did 968.9 /
// 952.6 / 927.0 before the Sunder opener (+4.0% at 180 sec). Fury doesn't get one:
// Spearing Strike needs Battle Stance, and a stance dance for it, with the talent searches, is +0.5%
// on dual wield Fury and +0.8% on two-hand Fury at 180 sec.
export const PresetBuildLevel60ArmsDragonkin = PresetUtils.makePresetBuild('Arms · vs Dragonkin', {
	group: 'Synthetic',
	tooltip: 'Level 60 Arms with Spearing Strike, against a Giant or Dragonkin boss such as Onyxia.',
	gear: GearLevel60Phase1SyntheticArms,
	talents: TalentsLevel60ArmsDragonkin,
	rotation: APLLevel60ArmsDragonkin,
	encounter: EncounterLevel60Dragonkin,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	options: PresetBuildOptionsArms,
});
