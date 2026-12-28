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
	WeaponImbue,
	ZanzaBuff,
} from '../core/proto/common.js';
import { PaladinAura, PaladinOptions as HolyPaladinOptions } from '../core/proto/paladin.js';
import { SavedTalents } from '../core/proto/ui.js';
import RaidHealerAPLJson from './apls/raid_healer.apl.json';
import TankHealerAPLJson from './apls/tank_healer.apl.json';
import BlankGear from './gear_sets/blank.gear.json';
import Level60Phase1SyntheticGearJSON from './gear_sets/level60_phase1_synthetic.gear.json';

// The Holy paladin, a healer of the healing sim (docs/healing_sim.md, H3; docs/healing_paladin.md has the
// audit, the tuning and the numbers). Its numbers come from tools/healbench, which scores a healer by the
// damage it carries in a role: the tank healer on the boss's melee and abilities on the tanks, the raid
// healer on the boss's damage on the rest. The presets come out of
// orchestration/tools/healers/paladin_holy_requests.py, with tools/healbench/req/paladin_holy*.json.

///////////////////////////////////////////////////////////////////////////
//                                 Gear Presets
///////////////////////////////////////////////////////////////////////////

// The Holy synthetic Phase 1 set (tools/database/forever_synthetic_items_paladin_holy.go, ids 990301 to
// 990314), on the healer row of orchestration/gear_targets.md (standards 35): plate, healing and spell
// power, Intellect, Stamina, Spirit, MP5 and a little crit, no hit, a caster main hand and held off-hand,
// the Retribution set's spell power trinkets, and Libram of Economy (5% off Holy Light). The head and chest
// carry Justice Armor's 2-piece (+10 Spirit). The Restoration shaman's enchants, with Mighty Intellect on
// the main hand and Off-Hand - Wisdom.
export const GearLevel60Phase1Synthetic = PresetUtils.makePresetGear('Holy', Level60Phase1SyntheticGearJSON, {
	tooltip: 'A guess at Phase 1 BiS for a Holy paladin under Forever, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});

export const GearBlank = PresetUtils.makePresetGear('Blank', BlankGear);

export const GearPresets = [GearLevel60Phase1Synthetic, GearBlank];

export const DefaultGear = GearLevel60Phase1Synthetic;

///////////////////////////////////////////////////////////////////////////
//                                 APL Presets
///////////////////////////////////////////////////////////////////////////

// Both rotations put the trinkets, Major Mana Potion and Demonic Rune out through Autocast Other
// Cooldowns, cast Holy Shock at whoever in the assignment drops under 50% health and Flash of Light 6
// under 35%, Lay on Hands under 10%, and bind at most 4 ranks of a heal (the user's ruling), each cast when
// what's missing covers 70% of its Expected Healing (healer_fairness-20261104-2 and -20261104-5).
//
// The tank healer: Oath of Light on the tank (at -1.5 sec and whenever it's off: 400 more on its Holy
// Lights, 115 on its Flashes), Holy Shock only at whoever drops under 60% (an emergency heal, not on
// cooldown), Divine Favor before a Holy Light 8 the tank misses, Holy Light 8 at the tank while above 80% mana
// (Flash of Light below it), and Flash of Light 6 at the most hurt in between. The bench cancels its heals at 75%
// overheal (docs/healing_paladin.md, the split-team re-tune of 2026-12-21).
export const APLTankHealer = PresetUtils.makePresetAPLRotation('Tank healer', TankHealerAPLJson, {
	tooltip: 'Oath of Light on the tank, bound ranks of Holy Light at it with Divine Favor, Flash of Light for the rest, Holy Shock when someone drops low.',
	group: 'Healing sim',
});
// The raid healer: no Oath, Holy Light or Divine Favor; Flash of Light 6 and 4 at the most hurt, the biggest
// that 70% of what's missing covers. Its old Holy Light 9 and 8 and Divine Favor lines cost it 0.028 mean raid
// carry (1.400 -> 1.430 seed 101, 1.402 -> 1.429 seed 202; healer_fairness-20261104-5).
export const APLRaidHealer = PresetUtils.makePresetAPLRotation('Raid healer', RaidHealerAPLJson, {
	tooltip: 'Flash of Light 6 and 4 at the most hurt, Holy Shock and Flash of Light when someone drops low, Lay on Hands to save a life.',
	group: 'Healing sim',
});

export const APLPresets = [APLTankHealer, APLRaidHealer];

export const DefaultAPL = APLTankHealer;

///////////////////////////////////////////////////////////////////////////
//                                 Talent Presets
///////////////////////////////////////////////////////////////////////////

// 31 Holy points to Light's Vigil: Spiritual Focus 5, Healing Light 3, Reverence 2, Divine Favor,
// Illumination 5, Infusion of Light 2, Oath of Light, Holy Shock, Boundless Light 2, Holy Power 5; Divine
// Intellect 5 in Protection; Benediction 5, Improved Judgement 2, Conviction 3, Sanctified Judgement 3 and
// Pursuit of Justice 2 in Retribution. Compared on tools/healbench (docs/healing_paladin.md, Talents).
export const TalentsHoly = PresetUtils.makePresetTalents('Holy', SavedTalents.create({ talentsString: '53320015002101251-5-052330002' }), {
	tooltip: 'Deep Holy to Light\'s Vigil, with Oath of Light, Holy Power, Illumination and Conviction.',
	group: 'Healing sim',
});

// The raid sim's placeholder Holy paladin (sim/compsearch/presets.go), which gives its buffs.
export const StandardTalents = {
	name: 'Standard',
	data: SavedTalents.create({
		talentsString: '50320215022101251-510221305',
	}),
};

export const TalentPresets = [TalentsHoly];

export const DefaultTalents = TalentsHoly;

///////////////////////////////////////////////////////////////////////////
//                                 Options
///////////////////////////////////////////////////////////////////////////

export const DefaultOptions = HolyPaladinOptions.create({
	aura: PaladinAura.NoPaladinAura,
});

// The raid sim's placeholder keeps its options and consumables as they were.
export const RaidSimOptions = HolyPaladinOptions.create({
	aura: PaladinAura.DevotionAura,
});
export const RaidSimConsumes = Consumes.create({
	flask: Flask.FlaskUnknown,
	food: Food.FoodUnknown,
});

// Each healer preset takes the consumables that score best on its own bench objective (healbench damage carried,
// mean of the 7 boss files in its role; docs/healing_sim.md, Consumables): Greater Cleric's Elixir (healing; the
// Arcane Elixir's spell damage doesn't heal), the phase 1 oils only (Brilliant Wizard and Brilliant Mana Oil have
// no Forever source, auction or logged user). The paladin takes Flask of Distilled Wisdom since the split-team re-tune (2026-12-21):
// Supreme Power's spell power heals nothing.
// The paladin takes Runn Tum Tuber Surprise (15 Intellect); the tank healer the Wizard Oil, the raid healer the
// Lesser Mana Oil (RaidHealerConsumes).
export const DefaultConsumes = Consumes.create({
	defaultConjured: Conjured.ConjuredDemonicRune,
	defaultPotion: Potions.MajorManaPotion,
	flask: Flask.FlaskOfDistilledWisdom,
	food: Food.FoodRunnTumTuberSurprise,
	healingPowerBuff: HealingPowerBuff.GreaterClericsElixir,
	intellectElixir: IntellectElixir.ElixirOfGreaterIntellect,
	mainHandImbue: WeaponImbue.WizardOil,
	manaRegenElixir: ManaRegenElixir.GreaterMagebloodElixir,
	spiritElixir: SpiritElixir.ElixirOfSages,
	zanzaBuff: ZanzaBuff.CerebralCortexCompound,
});
export const RaidHealerConsumes = Consumes.create({ ...DefaultConsumes, mainHandImbue: WeaponImbue.LesserManaOil });
const TankHealerConsumables = PresetUtils.makePresetEncounter('Tank healer consumables', undefined, { consumes: DefaultConsumes });
const RaidHealerConsumables = PresetUtils.makePresetEncounter('Raid healer consumables', undefined, { consumes: RaidHealerConsumes });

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
	profession1: Profession.Engineering,
	profession2: Profession.Alchemy,
	race: Race.RaceHuman,
};

///////////////////////////////////////////////////////////////////////////
//                                 Builds
///////////////////////////////////////////////////////////////////////////

export const PresetBuildTankHealer = PresetUtils.makePresetBuild('Tank healer', {
	group: 'Healing sim',
	tooltip: 'Level 60 Human on the Holy synthetic set with the tank healer rotation.',
	race: Race.RaceHuman,
	level: 60,
	gear: DefaultGear,
	talents: TalentsHoly,
	rotation: APLTankHealer,
	encounter: TankHealerConsumables,
});

export const PresetBuildRaidHealer = PresetUtils.makePresetBuild('Raid healer', {
	group: 'Healing sim',
	tooltip: 'Level 60 Human on the Holy synthetic set with the raid healer rotation.',
	race: Race.RaceHuman,
	level: 60,
	gear: DefaultGear,
	talents: TalentsHoly,
	rotation: APLRaidHealer,
	encounter: RaidHealerConsumables,
});
