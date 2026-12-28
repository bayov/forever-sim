import * as PresetUtils from '../core/preset_utils.js';
import {
	Conjured,
	Consumes,
	Debuffs,
	Flask,
	Food,
	HealingPowerBuff,
	IndividualBuffs,
	IntellectElixir,
	ManaRegenElixir,
	Potions,
	Profession,
	Race,
	RaidBuffs,
	SpiritElixir,
	SunderRamp,
	TristateEffect,
	UnitReference,
	UnitReference_Type as UnitType,
	WeaponImbue,
	ZanzaBuff,
} from '../core/proto/common.js';
import { RestorationDruid_Options as RestorationDruidOptions } from '../core/proto/druid.js';
import { SavedTalents } from '../core/proto/ui.js';
import RaidHealerAPLJson from './apls/raid_healer.apl.json';
import TankHealerAPLJson from './apls/tank_healer.apl.json';
import Level60Phase1SyntheticGearJSON from './gear_sets/level60_phase1_synthetic.gear.json';

// The Restoration druid, a healer of the healing sim (docs/healing_druid.md, docs/healing_sim.md H3). Its
// numbers come from tools/healbench, which scores a healer by the damage it carries in a role: the tank
// healer on the boss's melee and abilities on the tanks, the raid healer on the boss's damage on the rest.

///////////////////////////////////////////////////////////////////////////
//                                 Gear Presets
///////////////////////////////////////////////////////////////////////////

// The Restoration druid synthetic Phase 1 set (tools/database/forever_synthetic_items_druid_restoration.go, ids
// 990401 to 990413), on the Restoration druid row of orchestration/gear_targets.md: the two Wowhead druid lists'
// average, healing on top of spell power, Intellect, Spirit 10%, a little crit and MP5, no hit. The shaman's
// trinkets and enchants but Insight on the staff (docs/healing_druid.md, the split teams re-tune), the staff path, and
// the Idol of Swiftness (3 sec off Swiftmend).
export const GearLevel60Phase1Synthetic = PresetUtils.makePresetGear('Restoration', Level60Phase1SyntheticGearJSON, {
	tooltip: 'A guess at Phase 1 BiS for a healer under Forever, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});

export const GearPresets = [GearLevel60Phase1Synthetic];

export const DefaultGear = GearLevel60Phase1Synthetic;

///////////////////////////////////////////////////////////////////////////
//                                 APL Presets
///////////////////////////////////////////////////////////////////////////

// Both rotations cast Innervate on ourselves at 35% mana, Swiftmend and then Regrowth at whoever in the
// assignment is under the emergency line, and bind at most 4 ranks of a heal, each cast when what's missing
// covers its Expected Healing (Forever's downranking from the engine takes the low ranks' coefficients down).
//
// The tank healer: Rejuvenation on the tank whenever it's off, Regrowth on it when its HoT is off and the hole
// covers 70% of the heal, Swiftmend at it, Healing Touch 11, 8 and 6 at 80% of the heal, then Rejuvenation at the
// most hurt of the rest. The emergency line is 85%. 1,000 iterations on the seven boss files, carry (2026-11-04,
// docs/healing_druid.md): mean 1.140 against 1.069 for the 40% line and 90% Healing Touch. Nature's Swiftness
// waits for someone in the assignment under 45% for an instant Healing Touch 11 (60% before 2026-11-12: 1.242 ->
// 1.269 mean carry, every boss file up, since health values read the health the healer has seen).
export const APLTankHealer = PresetUtils.makePresetAPLRotation('Tank healer', TankHealerAPLJson, {
	tooltip: 'Rejuvenation and Regrowth on the tank, Swiftmend and bound ranks of Healing Touch at it, with Innervate on yourself.',
	group: 'Healing sim',
});
// The raid healer: Wild Growth at the most hurt, Rejuvenation 11 at the most hurt once it misses 20% of the HoT,
// Swiftmend once the hole covers 60% of it, Regrowth 9, then Healing Touch 11 and 9; the emergency line is 60%.
// 1,000 iterations on the seven boss files, carry (2026-11-04, docs/healing_druid.md): mean 1.437 against 1.425
// for the 50% line and the full Swiftmend gate.
export const APLRaidHealer = PresetUtils.makePresetAPLRotation('Raid healer', RaidHealerAPLJson, {
	tooltip: 'Rejuvenation, Wild Growth, Swiftmend and Regrowth at the most hurt, Healing Touch for a big hole, with Innervate on yourself.',
	group: 'Healing sim',
});

export const APLPresets = [APLTankHealer, APLRaidHealer];

export const DefaultAPL = APLTankHealer;

///////////////////////////////////////////////////////////////////////////
//                                 Talent Presets
///////////////////////////////////////////////////////////////////////////

// Thicc Resto (51 points, 40 of them Restoration and Genesis, Moonglow, Nature's Majesty and Nature's Splendor
// from Balance). On the tank healer at 500 iterations: Heart of the Wild for Nature's Focus is level (Onyxia
// 1.177 against 1.172), 46 Restoration with 5 Genesis loses 0.06 on Onyxia, all 51 in Restoration 0.08.
export const TalentsRestoration = PresetUtils.makePresetTalents('Restoration', SavedTalents.create({ talentsString: '05302001--5253005153113051' }), {
	tooltip: 'Wild Growth, Swiftmend, Bloom and Nature\'s Swiftness, with Genesis and Nature\'s Splendor from Balance.',
	group: 'Healing sim',
});

export const TalentPresets = [TalentsRestoration];

export const DefaultTalents = TalentsRestoration;

///////////////////////////////////////////////////////////////////////////
//                                 Options
///////////////////////////////////////////////////////////////////////////

// Innervate on ourselves.
export const DefaultOptions = RestorationDruidOptions.create({
	innervateTarget: UnitReference.create({ type: UnitType.Self }),
});

// Each healer preset takes the consumables that score best on its own bench objective (healbench damage carried,
// mean of the 7 boss files in its role; docs/healing_sim.md, Consumables): Greater Cleric's Elixir (healing; the
// Arcane Elixir's spell damage doesn't heal), Flask of Supreme Power, the phase 1 oils only (Brilliant Wizard and
// Brilliant Mana Oil have no Forever source, auction or logged user).
// The druid takes the Wicked Smoothie (20 Spirit), Flask of Distilled Wisdom and the Lesser Mana Oil in both roles
// (docs/healing_druid.md, the split teams re-tune: Supreme Power's spell power heals nothing under Forever).
export const DefaultConsumes = Consumes.create({
	defaultConjured: Conjured.ConjuredDemonicRune,
	defaultPotion: Potions.MajorManaPotion,
	flask: Flask.FlaskOfDistilledWisdom,
	food: Food.FoodWickedSmoothie,
	healingPowerBuff: HealingPowerBuff.GreaterClericsElixir,
	intellectElixir: IntellectElixir.ElixirOfGreaterIntellect,
	mainHandImbue: WeaponImbue.LesserManaOil,
	manaRegenElixir: ManaRegenElixir.GreaterMagebloodElixir,
	spiritElixir: SpiritElixir.ElixirOfSages,
	zanzaBuff: ZanzaBuff.CerebralCortexCompound,
});

// The shared level 60 raid buffs and debuffs, as the Restoration shaman's.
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
	moonkinAura: true,
	powerWordFortitude: TristateEffect.TristateEffectImproved,
	retributionAura: TristateEffect.TristateEffectImproved,
	shadowProtection: true,
	thorns: TristateEffect.TristateEffectImproved,
	trueshotAura: true,
	salvation: true,
});

export const DefaultIndividualBuffs = IndividualBuffs.create({
	blessingOfKings: true,
	blessingOfWisdom: TristateEffect.TristateEffectImproved,
});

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
	sunderRamp: SunderRamp.create({ tank: true, pullSunders: 1 }),
	thunderClap: TristateEffect.TristateEffectImproved,
});

export const OtherDefaults = {
	distanceFromTarget: 20,
	channelClipDelay: 115,
	profession1: Profession.Engineering,
	profession2: Profession.Alchemy,
	race: Race.RaceSkyborneWindshaper,
};

///////////////////////////////////////////////////////////////////////////
//                                 Builds
///////////////////////////////////////////////////////////////////////////

export const PresetBuildTankHealer = PresetUtils.makePresetBuild('Tank healer', {
	group: 'Healing sim',
	tooltip: 'Level 60 Windshaper Skyborne on the Restoration synthetic set with the tank healer rotation.',
	race: Race.RaceSkyborneWindshaper,
	level: 60,
	gear: DefaultGear,
	talents: TalentsRestoration,
	rotation: APLTankHealer,
});

export const PresetBuildRaidHealer = PresetUtils.makePresetBuild('Raid healer', {
	group: 'Healing sim',
	tooltip: 'Level 60 Windshaper Skyborne on the Restoration synthetic set with the raid healer rotation.',
	race: Race.RaceSkyborneWindshaper,
	level: 60,
	gear: DefaultGear,
	talents: TalentsRestoration,
	rotation: APLRaidHealer,
});
