import { Phase } from '../core/constants/other.js';
import * as PresetUtils from '../core/preset_utils.js';
import {
	AgilityElixir,
	AttackPowerBuff,
	Conjured,
	Consumes,
	Debuffs,
	Encounter,
	Explosive,
	Flask,
	Food,
	IndividualBuffs,
	IntellectElixir,
	ManaRegenElixir,
	MobType,
	Potions,
	Profession,
	Race,
	RaidBuffs,
	SapperExplosive,
	Stat,
	StrengthBuff,
	SunderRamp,
	TotemWeaponBuff,
	TristateEffect,
	WeaponImbue,
	ZanzaBuff,
} from '../core/proto/common.js';
import {
	Hunter_Options as HunterOptions,
	Hunter_Options_Ammo as Ammo,
	Hunter_Options_PetAttackSpeed as PetAttackSpeed,
	Hunter_Options_PetType as PetType,
	Hunter_Options_QuiverBonus,
} from '../core/proto/hunter.js';
import { SavedTalents } from '../core/proto/ui.js';
import { Stats } from '../core/proto_utils/stats.js';
import BeastMasteryAPL from './apls/bm.apl.json';
import LoneWolfAPL from './apls/lw.apl.json';
import MarksmanshipAPL from './apls/mm.apl.json';
import SurvivalAPL from './apls/sv.apl.json';
import Level60RangedGear from './gear_sets/level60_phase1_synthetic_ranged.gear.json';
import Level60SurvivalGear from './gear_sets/level60_phase1_synthetic_survival.gear.json';

// Preset options for this spec.
// Eventually we will import these values for the raid sim too, so its good to
// keep them in a separate file.
///////////////////////////////////////////////////////////////////////////
//                                 Gear Presets
///////////////////////////////////////////////////////////////////////////

// A guess at Phase 1 BiS under Forever, made of the synthetic items in
// tools/database/forever_synthetic_items_hunter.go (ids from 993000, not in the game).
//
// Forever's level 60 gear in the client is not tuned yet, and Molten Core and Onyxia have no
// Forever data. Each piece takes the place of an Era Phase 1 hunter BiS piece (the Giantstalker
// set, Onyxia Tooth Pendant, Wristguards of True Flight, the Devilsaur hands and legs, Quick Strike
// Ring, Barbarous Blade, Rhok'delar) on the cross-class item level table (66 for the six armor
// pieces, 71 for neck, back, wrist, waist and rings, 76 for the two-hander, 71 for the ranged weapon) and the
// cross-class budget 1b (orchestration/standards.md, 2026-10-13): each armor piece's weighted stats
// are slot mod x (1.125 ilvl + 2.0) x the hunter's 1.028 / 1.056 / 0.977 per tier, on 4 / 4 / 3
// stat lines. The file has the math. Ranged set totals: armor 704.0 (target 706.1), two-hander
// 85.6, ranged weapon 19.8. Beast Mastery, Marksmanship and Lone Wolf share the Ranged set: they shoot
// on the same stats, and the pet takes 10% of the hunter's ranged attack power and all of its crit.
// The ranged weapon keeps Rhok'delar's damage per second as a 2.5 sec bow, Striker's Mark's speed and
// spread, the Phase 1 BiS speed the three ranged specs sim best with (standards 22, Ranged: +3.5 /
// +2.7 / +3.3 over Rhok'delar's 2.9 sec bow at 180 sec), with the 15% quiver.
// Stamina 17.2% of the points and Spirit 10% (the 5a targets), hit 80 rating (8%, the ranged cap
// against a level 63 boss with no hit suppression), then Agility 35.2%, crit 18.4%, ranged attack power 4.7%, Intellect
// 3.5% and Strength 1.1%. The head and chest carry Wildstalker Armor, so only its 2 piece bonus (1%
// attack and cast speed) is live.
// Trinkets are synthetic too (standards 1b), since Forever's launch trinkets are not simulated: 32
// Agility and 14 crit rating (45.9 of budget), and an on-use 415 ranged attack power for 20 sec
// every 2 min (37 weighted points over a 2:50 fight, Earthstrike's size).
export const GearLevel60Ranged = PresetUtils.makePresetGear('Beast Mastery', Level60RangedGear, {
	tooltip: 'A guess at Phase 1 BiS for a ranged hunter under Forever, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});
// The Survival set: melee attack power and Strength in place of ranged attack power, a pair of
// one-handers for Predator's Edge's off hand bonus at Brutality Blade's damage per second (a 2.9 sec
// axe and a 1.6 sec dagger, the Era Phase 1 BiS types and speeds Survival sims best with, standards
// 22), and
// 5% hit, since Survival takes Surefooted's 3% (8% yellow cap). Totals: armor 705.5 (target 706.1),
// swords 34.5 each (the standard has no hunter one-hander: the physical 0.39 x the hunter /
// physical two-hander ratio, 0.42 x L(71)), bow 19.5 (Rhok'delar's 2.9 sec: Survival never shoots,
// so every ranged candidate sims the same for it). Stamina 15.4%, Spirit 10.1%, Agility 32.1%,
// crit 15.0%, Strength 11.2%, attack power 9.9%, hit 6.3%. Crusader on the main hand and Agility on
// the off hand (+4 over Agility on both). Trinkets: 32 Agility and 14 crit rating, and an on-use
// 335 attack power and ranged attack power for 20 sec every 2 min.
export const GearLevel60Survival = PresetUtils.makePresetGear('Survival', Level60SurvivalGear, {
	tooltip: 'A guess at Phase 1 BiS for a melee Survival hunter under Forever, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});

export const GearPresets = {
	[Phase.Phase1]: [GearLevel60Ranged, GearLevel60Survival],
};

// The class default is Lone Wolf (user ruling 2026-11-12: each class defaults to its best 180 sec
// build), 1291.2 against Beast Mastery's 1174.8 in the deployed report. Beast Mastery was the default
// until then. Both wear the ranged set.
export const DefaultGear = GearLevel60Ranged;

///////////////////////////////////////////////////////////////////////////
//                                 APL Presets
///////////////////////////////////////////////////////////////////////////

// The rotations come from the tools/rotopt templates (hunter_ranged, hunter_sv), see
// tools/rotopt/hunter_presets.sh. Auto Shot keeps firing through casts under Forever, so the
// ranged rotations only weigh the shots against each other: Serpent Sting when it is down,
// Aimed Shot on the cooldown it shares with Multi-Shot, Arcane Shot on its own (shared with
// Summon Hawk), Sniper Shot on its own, Rapid Fire, Bestial Wrath and the racials at the pull and
// on cooldown. The knob searches (last 2026-10-23, at 120 / 180 / 300 sec on the gear for the 8% hit
// cap): all three put Arcane Shot above Aimed Shot with no mana floor on it or on Serpent Sting
// (Beast Mastery +4.4, Serpent Sting last). Marksmanship and Lone Wolf cast Serpent Sting after
// the shared cooldown's shot and Sniper Shot while the mana covers 10 a second of the fight left.
// Marksmanship and Lone Wolf cast Aimed Shot on the shared cooldown only above 40% mana, and
// Multi-Shot below. They cast Multi-Shot on it at any mana from 2026-10-25 (after the hunter's crit
// per Agility became Classic's at 60); the recheck of 2026-11-02 takes Aimed Shot back: Marksmanship
// +6.0 / +2.7 / -0.3 at 120 / 180 / 300 sec, Lone Wolf +7.6 / +2.6 / +0.2 (20000 iterations, seed 1;
// seed 1000003 +6.5 / +3.0 / +0.1 and +7.5 / +2.9 / -0.2). Beast Mastery keeps Aimed Shot at any
// mana; the other knobs held.
// Round 70753 (2026-11-03, the 2026-11-03 server hotfix: Aimed Shot +350, Serpent Sting 675 and 5% a
// tick, Sniper Shot +590): Marksmanship and Lone Wolf cast Aimed Shot at any mana again, and
// Marksmanship casts Serpent Sting first again (+1.3 / +10.0 / +12.8 and Lone Wolf +1.8 / +10.0 /
// +9.8 at 120 / 180 / 300 sec, 20000 iterations, seed 1). Beast Mastery weaves only when Arcane Shot
// and the Aimed Shot cooldown stay down until it is back at range, with no slack (+1.3 / +1.6 / +2.0).
// Update 2026-11-17 (the pet's white swings no longer take the hunter's crit, Predator's Edge twice on
// Raptor Strike): Beast Mastery walks in for every main hand swing the weave fits, with Raptor Strike
// queued when it is ready (+0.2 / +0.4 / +2.3 at 120 / 180 / 300 sec, 20000 iterations, seed 1; seed
// 1000003 +0.8 / +1.0 / +2.2). The DPS report's 180 sec numbers after this update: Beast Mastery Orc
// 1115.4 (Tallstrider 1057.1, Wolf 1065.6), Marksmanship 1201.3, Survival 1012.1.
// The ranged rotations melee weave from 12 yd: between Auto Shots the hunter walks in for a main hand
// swing with Raptor Strike queued, when that holds the next Auto Shot back 1.2 sec or less and the
// shot cooldowns stay down meanwhile (Beast Mastery +9.5 over standing at range). Marksmanship and
// Lone Wolf weave only while the mana covers 25 a second of the fight left: weaving wins a short
// fight and costs a long one its mana (2026-10-23; at range Marksmanship is 4.7 behind at 120 sec,
// 1.3 and 1.8 ahead at 180 and 300).
// Every rotation keeps up the hunter's own Hunter's Mark (standards 23, user ruling 2026-10-25: Mark
// duty is assumed, the raid's mark is off): 1.5 sec before the pull (it doesn't pull; user ruling
// 2026-10-15) and again before its 2 min run out, never held back for the hunter's own damage. Against
// the raid's mark it costs 0.5 to 2.5 DPS at 180 sec.
const markTooltip = " Keeps up its own Hunter's Mark, cast 1.5 sec before the pull and again before it drops.";
const weaveTooltip =
	' Melee weaves from 12 yd: walks in for every main hand swing, with Raptor Strike queued when ready, when the next Auto Shot waits 1.2 sec or less.';
const manaWeaveTooltip =
	' Melee weaves from 12 yd while the mana covers 25 a second of the fight left: walks in for a main hand swing with Raptor Strike queued when the next Auto Shot waits 1.2 sec or less.';
export const APLBeastMastery = PresetUtils.makePresetAPLRotation('Beast Mastery', BeastMasteryAPL, {
	tooltip:
		'Arcane Shot, Aimed Shot and Sniper Shot on cooldown, then Serpent Sting when down, Bestial Wrath and Rapid Fire on cooldown, no mana floors.' +
		weaveTooltip +
		markTooltip,
	group: 'Synthetic',
});
export const APLMarksmanship = PresetUtils.makePresetAPLRotation('Marksmanship', MarksmanshipAPL, {
	tooltip:
		'Serpent Sting when down, Arcane Shot, Aimed Shot, and Sniper Shot while the mana lasts the fight, Rapid Fire on cooldown.' +
		manaWeaveTooltip +
		markTooltip,
	group: 'Synthetic',
});
export const APLLoneWolf = PresetUtils.makePresetAPLRotation('Lone Wolf', LoneWolfAPL, {
	tooltip: 'The Marksmanship rotation, for no pet.' + manaWeaveTooltip + markTooltip,
	group: 'Synthetic',
});
// Melee: Mongoose Bite whenever Expose Prey opens it, Strider Kick and Immolation Trap on
// cooldown (the trap ahead of Raptor Strike since it scales with ranged attack power,
// hunter_trap_ap), Raptor Strike and Wing Clip in every free global cooldown,
// held only for an opened Mongoose Bite (rotation audit pass 23: +3.5 to +3.8 over the old order
// with a Strider Kick hold too). The Wing Clip filler was the knob search's one change (+31 at 180
// sec), and since Wing Clip rolls Windfury Totem it has no mana floor (+1.0 at 180 sec, +3.6 at 300). It walks in 6 sec before the
// pull, since the fight starts at range. No Lacerate (2026-12-22, user ruling): no Forever log shows a hunter
// casting it, and Wowhead lists no trainer for any of its ranks, so it is likely not trainable.
export const APLSurvival = PresetUtils.makePresetAPLRotation('Survival', SurvivalAPL, {
	tooltip: 'Melee: Mongoose Bite, Strider Kick, Immolation Trap, Raptor Strike, Wing Clip filler.' + markTooltip,
	group: 'Synthetic',
});

export const APLPresets = {
	[Phase.Phase1]: [APLBeastMastery, APLMarksmanship, APLLoneWolf, APLSurvival],
};

export const DefaultAPL = APLLoneWolf;

///////////////////////////////////////////////////////////////////////////
//                                 Talent Presets
///////////////////////////////////////////////////////////////////////////

// The talent searches (tools/rotopt -talent-search, a hill climb) ran on the synthetic sets in
// the mksettings raid at 180 sec, from several starting builds per spec, on 2026-10-12, and last
// on the standards 1b gear with its trinkets (2026-10-13), where every build held, and again on
// 2026-10-23 on the gear for the 8% hit cap, where Lone Wolf and Survival held. On 2026-10-25, after
// the hunter's crit per Agility became Classic's at 60 (Agility-scaling talents like Lightning
// Reflexes worth less), every build held at 180 sec (Survival's one move, a Resourcefulness point to
// Efficiency, was a mana tie-break at the same DPS, and Survival never runs low on mana).
//
// Beast Mastery 31/20: Bestial Wrath, Frenzy 4, Ferocity, Unleashed Fury, Focused Fire and
// Deadly Aspects, and Careful Aim, Lethal Attacks, Improved Arcane Shot 3, Improved Stings 2 and
// Mortal Shots 5 in Marksmanship (Improved Arcane Shot 4 and Improved Stings 1 since round 70753). The 2026-10-23 search (8% hit cap gear, 180 sec) moved the
// Trueshot Aura point to Mortal Shots (+12.2): the raid's Trueshot Aura already covers the hunter.
// The searches drop Summon Hawk: for a point of Spirit Bond it is 11.8 behind at 180 sec.
// The 2026-10-30 hotfix moved Pathfinding to row 3, so the filler point that opens row 3 is
// Improved Aspect of the Monkey now, not Pathfinding (neither is simulated).
// Round 70753 (2026-11-03, after the 2026-11-03 server hotfix's Arcane Shot 280 and 15% of attack
// power): the search moves an Improved Stings point to Improved Arcane Shot 4, +2.2 at 180 sec
// (seed 1000003 +1.9, 20000 iterations), +0.8 at 120 and -2.3 at 300. Marksmanship, Lone Wolf and
// Survival hold, and a Marksmanship / Survival hybrid for Lightning Reflexes' 15% (0/21/30) ends
// 81 behind deep Marksmanship.
// Summon Hawk for a Spirit Bond point, the report request's talents (2026-12-31, 20,000 iterations: 1142.7 DPS
// against 1105.1 for the talents before, +37 to +38 with the cat, wolf and tallstrider).
export const TalentsBeastMastery = PresetUtils.makePresetTalents('Beast Mastery', SavedTalents.create({ talentsString: '5021201505101251-00520503005' }), {
	tooltip: 'Level 60 Beast Mastery 31/20 from the talent search.',
	group: 'Synthetic',
});
// Marksmanship 7/39/5 with a pet: Efficiency 5, Careful Aim, Rapid Killing 1, Improved Arcane Shot 5,
// Trueshot Aura, Mortal Shots, Barrage, Ranged Weapon Specialization, Sniper Shot, Improved
// Stings, Deadly Aspects, Focused Fire and Improved Tracking 5. A search from a ranged Survival
// build ended on Marksmanship too. The 2026-10-23 search moved a Rapid Killing point (it never
// triggers on a single boss) into Efficiency 5 (+4.3 at 180 sec).
export const TalentsMarksmanship = PresetUtils.makePresetTalents('Marksmanship', SavedTalents.create({ talentsString: '502-0053551501503051-5' }), {
	tooltip: 'Level 60 Marksmanship 7/39/5 from the talent search, with a pet.',
	group: 'Synthetic',
});
// Marksmanship with Lone Wolf (20% damage with no pet out) and the pet dismissed: Lone Wolf and Rapid
// Killing 2 where the pet build has Focused Fire.
export const TalentsLoneWolf = PresetUtils.makePresetTalents('Lone Wolf', SavedTalents.create({ talentsString: '5-0053552511503051-5' }), {
	tooltip: 'Level 60 Marksmanship 5/41/5 with Lone Wolf, played without a pet.',
	group: 'Synthetic',
});
// Survival 7/10/34, the melee spec: Predator's Edge, Expose Prey, Strider Kick, Lightning
// Reflexes, Lacerating Strikes, Savage Strikes, Surefooted, Improved Tracking, Clever Traps and
// Survivalist's Discipline, Deadly Aspects (Quick Strikes with Aspect of the Beast), Focused
// Fire, Lethal Attacks and Careful Aim. Two searches from different starting builds ended
// here.
export const TalentsSurvival = PresetUtils.makePresetTalents('Survival', SavedTalents.create({ talentsString: '502-0050051-500230230250022151' }), {
	tooltip: 'Level 60 melee Survival 7/10/34 from the talent search.',
	group: 'Synthetic',
});

export const TalentPresets = {
	[Phase.Phase1]: [TalentsBeastMastery, TalentsMarksmanship, TalentsLoneWolf, TalentsSurvival],
};

export const DefaultTalents = TalentsLoneWolf;

///////////////////////////////////////////////////////////////////////////
//                                 Options
///////////////////////////////////////////////////////////////////////////

// A cat at 1.0 sec (Broken Tooth, Badlands). With the family abilities from the client (2026-10-23,
// 180 sec, 20000 iterations, rechecked on the gear for the 8% hit cap) the raptor's Savage Rend puts
// it 2.5 Beast Mastery, 1.5 Marksmanship and 1.5 Survival over a cat of the same speed, but at 1.2 sec
// it is 2.0, 1.0 and 0.8 behind the 1.0 sec cat, and no tamable raptor swings faster than 2.0 sec in
// the creature data (the beasts' Faster Attack passives aren't in it) nor in any source we have, so
// the preset keeps the cat. Slower Attack III (2.7 sec) costs 16.4, 8.7 and 9.4. The
// numbers below are from before the family abilities. A pet's hit scales with its attack speed, as in
// Classic (user ruling 2026-10-15, settled by logs 2026-12-09: the beta's "every pet hits
// like a 2.0 sec pet" is treated as a bug), so its white damage a second is the same at any speed.
// Every pet family at 1.0, 1.2, 1.5 and 2.0 sec was simmed on Beast Mastery, Marksmanship and
// Survival (180 sec, 10000 iterations, 2026-10-15): the cat is still best (the raptor ties it, with
// the same damage modifier, Bite and Claw), 5 to 9 ahead of the next family (the owl, then the
// bat), and the cat's speeds sim within 1 DPS of each other (20000 iterations), so the preset
// keeps the 1.0 sec cat. The pet knows Cobra Reflexes (30% faster, hits as much smaller), as
// wowsims/forever's presets have it. Without Pet Aggression (no trainer teaches it, 2026-11-01) it ties:
// -0.8 to +0.9 at 180 sec on Beast Mastery, Marksmanship and Survival (10000 iterations), so it stays. The ammo is Swiftfeather Arrow, Forever's
// Engineering 300 arrow at 24.5 damage a second (+15 to +22 over Thorium Headed Arrow at range; the user
// put it in the presets on 2026-10-23).
export const CatOptions = HunterOptions.create({
	ammo: Ammo.SwiftfeatherArrow,
	quiverBonus: Hunter_Options_QuiverBonus.Speed15,
	petAttackSpeed: PetAttackSpeed.One,
	petType: PetType.Cat,
	petUptime: 1,
	cobraReflexes: true,
});

export const LoneWolfOptions = HunterOptions.create({
	...CatOptions,
	petType: PetType.PetNone,
});

// The UI's default options are the default build's, Lone Wolf with no pet (user ruling 2026-11-12).
export const DefaultOptions = LoneWolfOptions;

// The pets a hunter brings for the raid in place of the cat: a wolf for Furious Howl, which stands in
// for Battle Shout when no warrior shouts, and a Tallstrider for Dust Cloud, which fills the minor
// armor slot when no druid or warlock does. Both have Bite and no Claw, so they do less damage than
// the cat. The builds keep the full raid, so they show what the pet costs the hunter.
export const WolfOptions = HunterOptions.create({
	...CatOptions,
	petType: PetType.Wolf,
});
export const TallstriderOptions = HunterOptions.create({
	...CatOptions,
	petType: PetType.Tallstrider,
});

// The level 60 consumables, tried one at a time on the Beast Mastery, Lone Wolf and Survival builds
// at 180 sec, last after the shared consumables merge (the list and the numbers are in
// tools/rotopt/mksettings/spec_hunter.go). Every build keeps Elixir of the Mongoose as its one +2%
// crit elixir, Ground Scorpok Assay, Juju Might and an explosive (Survival the Goblin Sapper, the
// ranged specs the EZ-Thro Dark Bomb, see below and SurvivalConsumes), and takes Juju Power (since 2026-12-07: under the one-elixir-per-stat rule Elixir of Ferocity's
// Agility adds nothing beside the Mongoose; Juju Power is +3.3 Survival, +0.5 Beast Mastery, level on
// Marksmanship and Lone Wolf, fairness-20261207-4),
// Flank au Poivre and Elixir of Greater Intellect.
// The ranged specs take Major Mana Potion (Major Frenzy Potion falls behind once the mana runs
// out), Demonic Rune, Greater Mageblood Elixir (ahead of
// Mageblood Potion) and Flask of Distilled Wisdom. Beast Mastery and Marksmanship put an Elemental
// Sharpening Stone on the two-hander (+2.9 to +7.2); Lone Wolf, with no pet, would take Lesser
// Mana Oil (+1.3, 0.3 over the stone), as its request does. No pet consumables: Forever pets take no player buffs,
// and Juju and the pet scrolls are player-cast buffs on the pet (they would add 17 to Beast
// Mastery if Forever allows them).
export const DefaultConsumes = Consumes.create({
	agilityElixir: AgilityElixir.ElixirOfTheMongoose,
	attackPowerBuff: AttackPowerBuff.JujuMight,
	defaultConjured: Conjured.ConjuredDemonicRune,
	defaultPotion: Potions.MajorManaPotion,
	// The Goblin Land Mine and the Goblin Sapper Charge only reach 10 yd (2026-11-01), and the ranged
	// specs stand at 12 yd (Beast Mastery) or 25 yd (Marksmanship, Lone Wolf). The Land Mine's 1 sec
	// cast doesn't fit a melee weave (1.0 to 1.7 behind). They threw the EZ-Thro Dark Bomb until
	// 2026-11-25, when a stun explosive started doing nothing to a raid boss (EV-0088): on the report
	// requests Dense Dynamite is +8.8 Beast Mastery, +7.9 Marksmanship and +11.9 Lone Wolf over the
	// Dark Bomb and +2.6 to +8.4 over none at 180 sec, level with the Holy Hand Grenade (the same 400
	// average) and 3.5 to 4.3 ahead of Solid Dynamite. They take no Sapper (consumables-20261101-1):
	// it goes off only when a melee weave has the hunter within its 10 yd at its cooldown, worth 0.4
	// Beast Mastery, 0.1 Marksmanship and 0.0 Lone Wolf at 180 sec. Since 2026-12-07 they take it
	// (fair-comparison ruling, standards 11): +0.8 Beast Mastery, 0.0 Marksmanship and Lone Wolf on the
	// report requests (paired 10k, fairness-20261125-2).
	fillerExplosive: Explosive.ExplosiveDenseDynamite,
	sapperExplosive: SapperExplosive.SapperGoblinSapper,
	// The natural flask (standards 11, 2026-10-23, rechecked on the gear for the 8% hit cap):
	// Aggression, on Beast Mastery / Lone Wolf at 180 sec 14.4 / 6.6 ahead of Swiftness, 37.1 / 39.6 of
	// Accuracy (the hit is capped) and 36.0 / 20.9 of the Flask of Distilled Wisdom. Major Mana Potion is
	// 25.7 / 46.1 ahead of Major Frenzy Potion, and the Dragonfire and Caustic Smog Potions are as far
	// behind.
	flask: Flask.FlaskOfNaturalAggression,
	food: Food.FoodFlankAuPoivre,
	intellectElixir: IntellectElixir.ElixirOfGreaterIntellect,
	manaRegenElixir: ManaRegenElixir.GreaterMagebloodElixir,
	strengthBuff: StrengthBuff.JujuPower,
	zanzaBuff: ZanzaBuff.GroundScorpokAssay,
});

// Survival never runs short of mana, so the rune, Mageblood and the flask do nothing for it. It
// takes Major Frenzy Potion (+5.9), Dragonbreath Chili (+3.2) and an Elemental Sharpening Stone on
// each weapon (+19.8 to +20.9 over two Dense stones). Fire-toasted Bun's 2%
// hit would add 9, but Forever's is a seasonal item that expires 14 days after looting.
export const SurvivalConsumes = Consumes.create({
	agilityElixir: AgilityElixir.ElixirOfTheMongoose,
	attackPowerBuff: AttackPowerBuff.JujuMight,
	defaultPotion: Potions.MajorFrenzyPotion,
	dragonBreathChili: true,
	// No filler explosive (standards 11, 2026-10-23: explosives only when they gain). The Goblin Land
	// Mine's 1 sec cast resets the swing timer, so dropping it is +7.2 / +7.0 at 180 sec on seeds 1 and
	// 1000003 (+6.2 / +6.0 at 120, +7.8 / +7.7 at 300). The EZ-Thro Dark Bomb ties the Land Mine (the
	// same 450 average and the same cast) and the EZ-Thro Thorium Grenade is 0.9 behind it. The Goblin
	// Sapper Charge needs no cast and stays (+4.7 at 180 sec). The ranged specs throw the EZ-Thro Dark
	// Bomb (see DefaultConsumes). Since 2026-11-25 a throw keeps the swing timer (EV-0088, the user's
	// ruling of that day), so this pick is due a re-check.
	// The natural flask (standards 11, 2026-10-23): Precision, +50.7 over none at 180 sec; on the gear
	// for the 8% hit cap +30.0 over Accuracy, +31.3 over Swiftness and +32.8 over Aggression. Major
	// Frenzy Potion stays 1.0 ahead of the Dragonfire Potion and 1.4 of Caustic Smog.
	flask: Flask.FlaskOfNaturalPrecision,
	food: Food.FoodFlankAuPoivre,
	mainHandImbue: WeaponImbue.ElementalSharpeningStone,
	offHandImbue: WeaponImbue.ElementalSharpeningStone,
	intellectElixir: IntellectElixir.ElixirOfGreaterIntellect,
	sapperExplosive: SapperExplosive.SapperGoblinSapper,
	strengthBuff: StrengthBuff.JujuPower,
	zanzaBuff: ZanzaBuff.GroundScorpokAssay,
});

// The raid the level 60 numbers were measured under (tools/rotopt/mksettings): both paladin
// blessings, Arcane Brilliance and every debuff but Hunter's Mark (the hunter keeps up its own), and a shaman
// in the hunter's group for Grace of Air and Mana Spring, and the raid's Trueshot Aura (a raid aura
// since client 1.60.1.70425, so a Marksmanship hunter in the raid covers every hunter).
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
	manaSpringTotem: TristateEffect.TristateEffectRegular,
	moonkinAura: true,
	powerWordFortitude: TristateEffect.TristateEffectImproved,
	retributionAura: TristateEffect.TristateEffectImproved,
	shadowProtection: true,
	thorns: TristateEffect.TristateEffectImproved,
	trueshotAura: true,
});

// Survival melees, so its shaman drops Windfury Totem and Strength of Earth for the melee group,
// on top of the Grace of Air every hunter has (the user's ruling 2026-10-16, "both totems":
// client 1.60.1.70425 lets Grace of Air stack with Windfury Totem and makes both raid-wide).
export const SurvivalRaidBuffs = RaidBuffs.create({
	...DefaultRaidBuffs,
	strengthOfEarthTotem: TristateEffect.TristateEffectRegular,
	totemWeaponBuff: TotemWeaponBuff.TotemWeaponBuffWindfury,
});

export const DefaultIndividualBuffs = IndividualBuffs.create({
	blessingOfKings: true,
	blessingOfMight: TristateEffect.TristateEffectImproved,
	blessingOfWisdom: TristateEffect.TristateEffectImproved,
});

export const DefaultDebuffs = Debuffs.create({
	curseOfElements: true,
	curseOfRecklessness: true,
	curseOfWeakness: TristateEffect.TristateEffectImproved,
	demoralizingRoar: TristateEffect.TristateEffectImproved,
	demoralizingShout: TristateEffect.TristateEffectImproved,
	faerieFire: true,
	// No Hunter's Mark of the raid's: every hunter keeps up its own (standards 23, user ruling 2026-10-25).
	huntersMark: TristateEffect.TristateEffectMissing,
	insectSwarm: true,
	judgementOfLight: true,
	judgementOfTheCrusader: TristateEffect.TristateEffectImproved,
	judgementOfWisdom: true,
	// Scorpid Sting is no hunter duty: it shares Insect Swarm's slot, which Balance keeps up (standards 23,
	// user ruling 2026-10-25).
	scorpidSting: true,
	// The raid's Sunder Armor builds up from the pull (standard 32): a warrior tank stacks it and a DPS warrior casts one on its first GCD.
	sunderRamp: SunderRamp.create({ tank: true, pullSunders: 1 }),
	thunderClap: TristateEffect.TristateEffectImproved,
});

// The hunter is an engineer for the Goblin Sapper, which only Survival takes (the EZ-Thro Dark Bomb
// the ranged specs throw needs no profession), and an alchemist.
// The synthetic gear is fixed, so no gear needs a profession.
// Where the hunter and its pet start (standards 33: a weaving hunter stands where weaving does
// best). Every ranged rotation walks to 12 yd before the pull and shoots from there, just outside
// Forever's 11.67 yd deadzone, so this only moves the pet's run in: Beast Mastery's pet starts at
// the hunter's side at 12 yd (+3 to +4 at 120 + 180 + 300 sec against 25 yd, both seeds),
// Marksmanship's gains are inside 2 standard errors (+0.3 to +1.7), so it starts at 25, and Lone
// Wolf is the same from anywhere (2026-11-02, orchestration/caster_distance.md). The default is
// Lone Wolf's, the default build's (user ruling 2026-11-12; Beast Mastery's 12 yd until then).
export const DistanceBeastMastery = 12;
export const DistanceMarksmanship = 25;
export const OtherDefaults = {
	distanceFromTarget: DistanceMarksmanship,
	channelClipDelay: 115,
	profession1: Profession.Engineering,
	profession2: Profession.Alchemy,
	race: Race.RaceNightElf,
};

///////////////////////////////////////////////////////////////////////////
//                                 Builds
///////////////////////////////////////////////////////////////////////////

const level60Boss = Encounter.create({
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

// The level 60 raid setup: the generic level 60 boss (level 63, 3731 armor, type Unknown) in a
// 2:50 fight, and the raid and consumes above. The builds were searched at 180 sec.
export const EncounterLevel60 = PresetUtils.makePresetEncounter('Generic boss', level60Boss, {
	tanks: [],
	raidBuffs: DefaultRaidBuffs,
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: DefaultConsumes,
});
export const EncounterLevel60Melee = PresetUtils.makePresetEncounter('Survival', level60Boss, {
	tanks: [],
	raidBuffs: SurvivalRaidBuffs,
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: SurvivalConsumes,
});

// The numbers are without the Ahn'Qiraj book ranks (Aspect of the Hawk 5, Serpent Sting 8) and
// with the shared raid buff caps (Grace of Air 77, Strength of Earth 42, Battle Shout 115).
// Races (2026-10-25, at Classic's crit per Agility and Forever's race base stats of that day, the
// talents and rotations above, 20000 iterations at 120 / 180 / 300 sec on seeds 1 and 1000003,
// forever-wiki/sim-status.md has the table): no racial depends on the weapon. Beast Mastery is best as
// a Human (Ruthless's 2% crit reaches its weave swings and, through the hunter's melee crit, the pet),
// 4.2 / 3.7 ahead of the Orc, the best Horde race, at 180 sec. Marksmanship moves from the Windshaper
// to the Human, 3.0 / 2.9 ahead at 180 sec (5.3 / 1.0 at 120 / 300 sec); the Windshaper and the Orc
// tie for the best Horde race. Lone Wolf keeps the Windshaper: the Human and the High Order tie it
// (the Human +0.1 / -0.6 at 180 sec), and the Orc is 1.8 / 2.2 behind. For Survival the Human is best
// at 180 and 300 sec, 0.5 / 0.9 and 2.2 / 2.2 ahead of the Orc, which leads by 1.9 / 1.3 at 120 sec.
// Race re-pick (2026-10-27, standards 29 and 16, on the 10-26 racial pass with each race's own rotation
// and gear): Beast Mastery, Marksmanship and Survival move to the Orc, Lone Wolf to the Night Elf. At
// 180 sec (verify.py, 20000 iterations, seed 1): Beast Mastery 1146.1 against the Human's 1133.7,
// Marksmanship 1132.4 against 1126.3, Survival 1024.9 against 1016.3, Lone Wolf 1118.9 against the
// Windshaper's 1116.9.
// Round 70753 (2026-11-03, after Classic's race base stats and the 2026-11-03 hotfix; verify.py, 180
// sec, 20000 iterations, seeds 1 / 1000003): every preset keeps its race. Marksmanship Orc 1254.3 /
// 1253.7 ties the Night Elf's 1254.3 / 1253.6; Lone Wolf Night Elf 1313.7 / 1313.4, both Skyborne
// 1309.2 / 1308.6; Beast Mastery Orc 1195.6 / 1195.2, Night Elf 1189.6 / 1189.3; Survival Orc 1041.2 /
// 1041.3, Night Elf 1034.0 / 1034.5. Tauren is last for all four.
// With the Wildstalker Armor 4
// and 5 piece bonuses on top of the 2 piece (the presets carry the 2 piece only, as every class
// does), Lone Wolf would gain 17, Marksmanship 13, Beast Mastery 1 and Survival nothing, with the
// rotations re-tuned for the shorter Aimed Shot cooldown (measured on the 2026-10-12 gear, before
// standards 1b and its trinkets).
const professions: [Profession, Profession] = [OtherDefaults.profession1, OtherDefaults.profession2];

// Round 70753 (2026-11-03, the 2026-11-03 server hotfix's hunter values, the new talents and rotation):
// 1197.3 / 1195.6 / 1176.3 at 120 / 180 / 300 sec on its Orc in the DPS report's request (each 20 sec
// either way, 20000 iterations, seed 1), from 1049.7 / 1046.5 / 1033.3 before the round. Earlier:
// 1146.5 / 1141.6 / 1128.3 at 120 / 180 / 300 sec (20000 iterations, seed 1; seed 1000003 1146.0 /
// 1141.3 / 1128.2; 2026-10-25, Classic's crit per Agility at 60), the class's best at 180 sec, 2.2
// ahead of Marksmanship: a Human, Mortal Shots 5 for Trueshot Aura, and Arcane Shot first with no mana
// floors. Its own Hunter's Mark (standards 23) cost 0.4 / 0.5 / 1.4 against the raid's mark. It was
// 1176.5 / 1171.5 / 1157.9 with 22% more crit per Agility than Classic, and 1151.4 / 1145.6 / 1124.3
// on the Windshaper before the 2026-10-23 round.
export const PresetBuildBeastMastery = PresetUtils.makePresetBuild('Beast Mastery', {
	group: 'Synthetic',
	tooltip: 'Level 60 Beast Mastery on the synthetic Phase 1 ranged gear with a 1.0 sec cat, in a 2:50 raid fight.',
	gear: GearLevel60Ranged,
	talents: TalentsBeastMastery,
	rotation: APLBeastMastery,
	encounter: EncounterLevel60,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	distanceFromTarget: DistanceBeastMastery,
	options: CatOptions,
});
export const PresetBuildBeastMasteryWolf = PresetUtils.makePresetBuild('Beast Mastery · Wolf', {
	group: 'Synthetic',
	tooltip: "Beast Mastery with a wolf. The wolf's Furious Howl stands in for Battle Shout when no warrior shouts.",
	gear: GearLevel60Ranged,
	talents: TalentsBeastMastery,
	rotation: APLBeastMastery,
	encounter: EncounterLevel60,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	distanceFromTarget: DistanceBeastMastery,
	options: WolfOptions,
});
export const PresetBuildBeastMasteryTallstrider = PresetUtils.makePresetBuild('Beast Mastery · Tallstrider', {
	group: 'Synthetic',
	tooltip: "Beast Mastery with a Tallstrider. The Tallstrider's Dust Cloud fills the minor armor slot when no druid or warlock does.",
	gear: GearLevel60Ranged,
	talents: TalentsBeastMastery,
	rotation: APLBeastMastery,
	encounter: EncounterLevel60,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	distanceFromTarget: DistanceBeastMastery,
	options: TallstriderOptions,
});
// Round 70753 (2026-11-03): 1268.9 / 1254.3 / 1217.6 at 120 / 180 / 300 sec on its Orc in the DPS
// report's request (each 20 sec either way, 20000 iterations, seed 1), from 1081.1 / 1066.3 / 1039.1.
// 1081.8 / 1066.4 / 1039.1 at 120 / 180 / 300 sec on its Orc in the DPS report's request (each 20 sec
// either way, 20000 iterations, seed 1; 2026-11-02, with Aimed Shot above 40% mana; 1075.8 / 1063.7 /
// 1039.4 with Multi-Shot at any mana). Earlier, on a Human:
// 1157.9 / 1139.4 / 1109.0 at 120 / 180 / 300 sec (20000 iterations, seed 1; seed 1000003 1157.6 /
// 1139.2 / 1109.0; 2026-10-25), 2.2 behind Beast Mastery at 180 sec, on a Human with Multi-Shot on the
// shared cooldown. At Classic's crit per Agility the Windshaper with Aimed Shot read 1151.5 / 1134.6 /
// 1106.5 (1183.5 / 1166.1 / 1137.3 with 22% more crit per Agility). Its own Hunter's Mark cost 1.3 /
// 1.4 / 2.9 against the raid's (1176.2 / 1145.7 / 1108.4 before the 8% hit cap gear, Efficiency 5 and
// the mana-gated weave).
export const PresetBuildMarksmanship = PresetUtils.makePresetBuild('Marksmanship', {
	group: 'Synthetic',
	tooltip: 'Level 60 Marksmanship on the synthetic Phase 1 ranged gear with a 1.0 sec cat, in a 2:50 raid fight.',
	gear: GearLevel60Ranged,
	talents: TalentsMarksmanship,
	rotation: APLMarksmanship,
	encounter: EncounterLevel60,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	distanceFromTarget: DistanceMarksmanship,
	options: CatOptions,
});
export const PresetBuildMarksmanshipWolf = PresetUtils.makePresetBuild('Marksmanship · Wolf', {
	group: 'Synthetic',
	tooltip: "Marksmanship with a wolf. The wolf's Furious Howl stands in for Battle Shout when no warrior shouts.",
	gear: GearLevel60Ranged,
	talents: TalentsMarksmanship,
	rotation: APLMarksmanship,
	encounter: EncounterLevel60,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	distanceFromTarget: DistanceMarksmanship,
	options: WolfOptions,
});
export const PresetBuildMarksmanshipTallstrider = PresetUtils.makePresetBuild('Marksmanship · Tallstrider', {
	group: 'Synthetic',
	tooltip: "Marksmanship with a Tallstrider. The Tallstrider's Dust Cloud fills the minor armor slot when no druid or warlock does.",
	gear: GearLevel60Ranged,
	talents: TalentsMarksmanship,
	rotation: APLMarksmanship,
	encounter: EncounterLevel60,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	distanceFromTarget: DistanceMarksmanship,
	options: TallstriderOptions,
});
// Round 70753 (2026-11-03): 1332.4 / 1313.7 / 1264.7 at 120 / 180 / 300 sec on its Night Elf in the
// DPS report's request (each 20 sec either way, 20000 iterations, seed 1), from 1106.7 / 1089.9 /
// 1055.5, the class's best at 180 sec.
// 1107.6 / 1090.0 / 1055.5 at 120 / 180 / 300 sec on its Night Elf in the DPS report's request (each
// 20 sec either way, 20000 iterations, seed 1; 2026-11-02, with Aimed Shot above 40% mana; 1100.0 /
// 1087.4 / 1055.3 with Multi-Shot at any mana). Earlier:
// 1142.8 / 1127.0 / 1089.9 at 120 / 180 / 300 sec (20000 iterations, seed 1; seed 1000003 1141.6 /
// 1127.6 / 1090.1; 2026-10-25), with Multi-Shot on the shared cooldown (1141.1 / 1125.3 / 1088.7 with
// Aimed Shot at Classic's crit per Agility, 1172.9 / 1156.8 / 1119.3 with 22% more): Lone Wolf's 20% is
// 12.4 behind a cat at 180 sec (it was 1166.0 / 1139.5 / 1101.8 before the 2026-10-23 round). Its own
// Hunter's Mark cost 1.3 / 2.5 / 3.5 against the raid's. Holds up in a 5 minute fight with Sniper Shot
// and the weave held back for mana.
export const PresetBuildLoneWolf = PresetUtils.makePresetBuild('Lone Wolf', {
	group: 'Synthetic',
	tooltip: 'Level 60 Marksmanship with Lone Wolf and no pet, on the synthetic Phase 1 ranged gear, in a 2:50 raid fight.',
	gear: GearLevel60Ranged,
	talents: TalentsLoneWolf,
	rotation: APLLoneWolf,
	encounter: EncounterLevel60,
	race: Race.RaceNightElf,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	distanceFromTarget: DistanceMarksmanship,
	options: LoneWolfOptions,
});
// Round 70753 (2026-11-03): 1048.6 / 1041.2 / 1032.7 at 120 / 180 / 300 sec on its Orc in the DPS
// report's request (each 20 sec either way, 20000 iterations, seed 1), from 1031.9 / 1024.6 / 1016.3:
// only Lightning Reflexes' 15% and Serpent Sting's gain reach a melee hunter.
// 1033.1 / 1025.2 / 1018.6 at 120 / 180 / 300 sec in the mksettings raid (Human, 20000 iterations,
// seed 1; seed 1000003 1032.8 / 1025.2 / 1018.3; 2026-10-25, Classic's crit per Agility at 60; 1063.0 /
// 1055.0 / 1047.8 with 22% more); its own Hunter's Mark cost 1.2 / 1.5 / 1.6 against the raid's. The
// rotation walks in before the pull, so starting at range in the UI costs nothing.
export const PresetBuildSurvival = PresetUtils.makePresetBuild('Survival', {
	group: 'Synthetic',
	tooltip: 'Level 60 melee Survival on the synthetic Phase 1 Survival gear, in a 2:50 raid fight with a melee group.',
	gear: GearLevel60Survival,
	talents: TalentsSurvival,
	rotation: APLSurvival,
	encounter: EncounterLevel60Melee,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	options: CatOptions,
});
export const PresetBuildSurvivalWolf = PresetUtils.makePresetBuild('Survival · Wolf', {
	group: 'Synthetic',
	tooltip: "Survival with a wolf. The wolf's Furious Howl stands in for Battle Shout when no warrior shouts.",
	gear: GearLevel60Survival,
	talents: TalentsSurvival,
	rotation: APLSurvival,
	encounter: EncounterLevel60Melee,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	options: WolfOptions,
});
export const PresetBuildSurvivalTallstrider = PresetUtils.makePresetBuild('Survival · Tallstrider', {
	group: 'Synthetic',
	tooltip: "Survival with a Tallstrider. The Tallstrider's Dust Cloud fills the minor armor slot when no druid or warlock does.",
	gear: GearLevel60Survival,
	talents: TalentsSurvival,
	rotation: APLSurvival,
	encounter: EncounterLevel60Melee,
	race: Race.RaceOrc,
	level: 60,
	bonusTalentPoints: 0,
	professions,
	options: TallstriderOptions,
});
