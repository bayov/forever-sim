import * as PresetUtils from '../core/preset_utils.js';
import {
	Conjured,
	Consumes,
	Debuffs,
	Encounter,
	Flask,
	Food,
	HealingModel,
	HealingPowerBuff,
	IndividualBuffs,
	IntellectElixir,
	LevelingOptions,
	ManaRegenElixir,
	MobType,
	Potions,
	Profession,
	PseudoStat,
	Race,
	RaidBuffs,
	SpiritElixir,
	Stat,
	SunderRamp,
	TristateEffect,
	WeaponImbue,
	ZanzaBuff,
} from '../core/proto/common.js';
import { HealingPriest_Options as HealingPriestOptions } from '../core/proto/priest.js';
import { LevelingPlanSettings, LevelingRoute, SavedTalents } from '../core/proto/ui.js';
import { Stats } from '../core/proto_utils/stats.js';
import DisciplineTankHealerAPLJson from './apls/discipline_tank_healer.apl.json';
import HolyRaidHealerAPLJson from './apls/holy_raid_healer.apl.json';
import HolyTankHealerAPLJson from './apls/holy_tank_healer.apl.json';
import LevelingPlanHolyJSON from './apls/leveling_plan_holy.json';
import LevelingPlanSoloJSON from './apls/leveling_plan_solo.json';
import LevelingPlanDiscJSON from './apls/leveling_plan_disc.json';
import Level60Phase1SyntheticGearJSON from './gear_sets/level60_phase1_synthetic.gear.json';
import LevelingWeightsJSON from './leveling_weights.json';
import LevelingRouteJSON from '../warrior/leveling_route.json';

// The Holy and Discipline priest of the healing sim (docs/healing_priest.md). Its numbers come from
// tools/healbench, which scores a healer by the damage it carries in a role, as for the Restoration shaman.

///////////////////////////////////////////////////////////////////////////
//                                 Gear Presets
///////////////////////////////////////////////////////////////////////////

// The healing priest synthetic Phase 1 set (tools/database/forever_synthetic_items_priest_healing.go, ids
// 990501 to 990514), on the healing priest row of orchestration/gear_targets.md (standards 35): Wowhead's
// Classic healing priest pre-raid list averaged with the Forever Restoration shaman list, since the Forever
// priest guides list no items yet. Spell power and healing on top of it, Intellect, Spirit, crit and MP5, no
// hit. The Restoration shaman's enchants and trinkets, Spellblasting on the staff, a Holy wand.
export const GearLevel60Phase1Synthetic = PresetUtils.makePresetGear('Healing', Level60Phase1SyntheticGearJSON, {
	tooltip: 'A guess at Phase 1 BiS for a healer under Forever, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});

export const GearPresets = [GearLevel60Phase1Synthetic];

export const DefaultGear = GearLevel60Phase1Synthetic;

///////////////////////////////////////////////////////////////////////////
//                                 APL Presets
///////////////////////////////////////////////////////////////////////////

// All three cast Flash Heal 7 at whoever in the assignment drops under the emergency line, Power Infusion on
// the priest when a big heal is due, Inner Focus right before the biggest heal, potions and runes through
// the other cooldowns, and bind at most 4 ranks of a heal (the user's ruling), each cast when what's missing
// covers its Expected Healing.
//
// Holy tank: Prayer of Mending and Renew on the tank whenever they're off, Flash Heal 7 and 4 first while mana
// is over 70%, then Greater Heal 5, 4 and 2 and Flash Heal 7 and 4. On tools/healbench (tank role, damage
// carried) it carries 1.23 of Onyxia's damage (the shaman tank healer 1.02) and 0.89 of Broodlord's (0.62);
// over 300 s it OOMs and carries 0.96 (0.96). No shield: on the tank it costs more mana than it saves.
export const APLHolyTankHealer = PresetUtils.makePresetAPLRotation('Holy tank healer', HolyTankHealerAPLJson, {
	tooltip: 'Prayer of Mending and Renew on the tank, Flash Heal while mana lasts, then bound ranks of Greater Heal.',
	group: 'Healing sim',
});
// Holy raid: Prayer of Mending at the most hurt whenever it's ready, a shield on whoever drops under 60%, then
// at the most hurt Flash Heal 7 and 4, Prayer of Healing 5, Renew once what's missing covers 60% of it, and
// Greater Heal 5 and 2. On tools/healbench (raid role, damage carried) it carries 0.71 of Onyxia's damage (the
// shaman raid healer 0.69), 0.88 of Broodlord's (0.87) and 0.59 over 300 s (0.56). Flash Heal first beats
// Prayer of Healing first: Forever's Prayer of Healing heals little for its mana.
export const APLHolyRaidHealer = PresetUtils.makePresetAPLRotation('Holy raid healer', HolyRaidHealerAPLJson, {
	tooltip: 'Flash Heal, Prayer of Healing, Renew and Greater Heal at the most hurt, Prayer of Mending, a shield for whoever drops low.',
	group: 'Healing sim',
});
// Discipline tank: Power Word: Shield whenever Weakened Soul is off the tank (under 50% mana only once what's
// missing covers a Greater Heal 5), Penance once what's missing covers its bolts, Renew, then the Holy tank
// healer's Flash Heal and Greater Heal. It carries 1.22 of Onyxia's damage and 0.88 of Broodlord's, under the
// Holy build on Onyxia, and 0.74 over 300 s (Holy 0.96), since the shields run it dry by 150 s.
export const APLDisciplineTankHealer = PresetUtils.makePresetAPLRotation('Discipline tank healer', DisciplineTankHealerAPLJson, {
	tooltip: 'Power Word: Shield, Penance and Renew on the tank, Flash Heal while mana lasts, then bound ranks of Greater Heal.',
	group: 'Healing sim',
});

export const APLPresets = [APLHolyTankHealer, APLHolyRaidHealer, APLDisciplineTankHealer];

export const DefaultAPL = APLHolyTankHealer;

///////////////////////////////////////////////////////////////////////////
//                                 Talent Presets
///////////////////////////////////////////////////////////////////////////

// Holy (18 Discipline, 33 Holy): the tank healer carries the most with it. Discipline (Power
// Infusion, Divine Aegis, Renewed Hope, Penance) carries less on every fight we bench, and a Penance build with
// 30 points in Holy sits between the two (docs/healing_priest.md).
export const TalentsHoly = PresetUtils.makePresetTalents('Holy', SavedTalents.create({ talentsString: '00500503113-03505103030121531' }), {
	tooltip: 'Prayer of Mending, Spiritual Guidance and Healing, Holy Binding, Litany of Light, with Inner Focus and Meditation.',
	group: 'Healing sim',
});
// The raid healer swaps Inspiration 3 (armor after a heal crit: for a tank, and the raid role has none) for Twilight
// Focus 3 (no pushback 70% of the time), as every other raid healer takes its pushback talent: +0.021 mean raid carry
// on two seeds, nearly all of it Vaelastrasz's raid-wide fire (healer_fairness-20261112-1).
export const TalentsHolyRaid = PresetUtils.makePresetTalents('Holy raid', SavedTalents.create({ talentsString: '00500503113-33505100030121531' }), {
	tooltip: 'The Holy talents with Twilight Focus in place of Inspiration, for the raid healer.',
	group: 'Healing sim',
});
export const TalentsDiscipline = PresetUtils.makePresetTalents('Discipline', SavedTalents.create({ talentsString: '005005031330011531-0350510303' }), {
	tooltip: 'Power Infusion, Divine Aegis, Renewed Hope, Penance and Soul Warding, with Inspiration and Improved Healing.',
	group: 'Healing sim',
});

export const TalentPresets = [TalentsHoly, TalentsHolyRaid, TalentsDiscipline];

export const DefaultTalents = TalentsHoly;

///////////////////////////////////////////////////////////////////////////
//                                 Options
///////////////////////////////////////////////////////////////////////////

// The rotation casts Power Infusion (on the priest) and Inner Focus; Inner Fire isn't simulated.
export const DefaultOptions = HealingPriestOptions.create({});

// Each healer preset takes the consumables that score best on its own bench objective (healbench damage carried,
// mean of the 7 boss files in its role; docs/healing_sim.md, Consumables): Greater Cleric's Elixir (healing; the
// Arcane Elixir's spell damage doesn't heal), Flask of Distilled Wisdom (Supreme Power's spell power heals nothing
// since the flask fix; re-tuned 2026-12-21, docs/healing_priest.md), any oil other players
// can sell (2026-12-28: the Brilliant ones too).
// The priests take Runn Tum Tuber Surprise (15 Intellect); Holy takes Brilliant Mana Oil (+0.5% damage carried
// over Wizard Oil on the raid and Lesser Mana Oil on the tank), Discipline keeps Lesser Mana Oil
// (DisciplineConsumes: no oil gains past the noise).
export const DefaultConsumes = Consumes.create({
	defaultConjured: Conjured.ConjuredDemonicRune,
	defaultPotion: Potions.MajorManaPotion,
	flask: Flask.FlaskOfDistilledWisdom,
	food: Food.FoodRunnTumTuberSurprise,
	healingPowerBuff: HealingPowerBuff.GreaterClericsElixir,
	intellectElixir: IntellectElixir.ElixirOfGreaterIntellect,
	mainHandImbue: WeaponImbue.BrilliantManaOil,
	manaRegenElixir: ManaRegenElixir.GreaterMagebloodElixir,
	spiritElixir: SpiritElixir.ElixirOfSages,
	zanzaBuff: ZanzaBuff.CerebralCortexCompound,
});
export const DisciplineConsumes = Consumes.create({ ...DefaultConsumes, mainHandImbue: WeaponImbue.LesserManaOil });
const DefaultConsumables = PresetUtils.makePresetEncounter('Healer consumables', undefined, { consumes: DefaultConsumes });
const DisciplineConsumables = PresetUtils.makePresetEncounter('Discipline consumables', undefined, { consumes: DisciplineConsumes });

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

// The races are within 0.02 of each other on the Holy tank healer (Onyxia and Broodlord, 300 iterations), so
// the shaman's Alliance pick and the Horde caster's: Human (10% Spirit) and Undead.
export const AllianceRace = Race.RaceHuman;
export const HordeRace = Race.RaceUndead;

export const OtherDefaults = {
	distanceFromTarget: 20,
	channelClipDelay: 115,
	profession1: Profession.Engineering,
	profession2: Profession.Alchemy,
	race: AllianceRace,
};

///////////////////////////////////////////////////////////////////////////
//                                 Builds
///////////////////////////////////////////////////////////////////////////

export const PresetBuildHolyTankHealer = PresetUtils.makePresetBuild('Holy tank healer', {
	group: 'Healing sim',
	tooltip: 'Level 60 Human on the healing priest synthetic set, Holy talents, the Holy tank healer rotation.',
	race: AllianceRace,
	level: 60,
	gear: DefaultGear,
	talents: TalentsHoly,
	rotation: APLHolyTankHealer,
	encounter: DefaultConsumables,
});

export const PresetBuildHolyRaidHealer = PresetUtils.makePresetBuild('Holy raid healer', {
	group: 'Healing sim',
	tooltip: 'Level 60 Human on the healing priest synthetic set, Holy raid talents (Twilight Focus), the Holy raid healer rotation.',
	race: AllianceRace,
	level: 60,
	gear: DefaultGear,
	talents: TalentsHolyRaid,
	rotation: APLHolyRaidHealer,
	encounter: DefaultConsumables,
});

export const PresetBuildDisciplineTankHealer = PresetUtils.makePresetBuild('Discipline tank healer', {
	group: 'Healing sim',
	tooltip: 'Level 60 Human on the healing priest synthetic set, Discipline talents, the Discipline tank healer rotation.',
	race: AllianceRace,
	level: 60,
	gear: DefaultGear,
	talents: TalentsDiscipline,
	rotation: APLDisciplineTankHealer,
	encounter: DisciplineConsumables,
});

///////////////////////////////////////////////////////////////////////////
//                                 Leveling
///////////////////////////////////////////////////////////////////////////

// The Holy priest's leveling plans live here, since we level and stay Holy (docs/leveling_priest.md).

// Stat weights for the leveling gear plan (2026-12-12), measured in the duo with our Prot warrior
// (tools/levelingplan -weights on configs/undead_priest_leveling_duo.json): the duo's kills in a
// 20 min session, every 5 levels, next to a point of spell power. Healing power adds almost nothing
// there (0.0 to 0.04 of spell power from 20, 0.25 at 10 to 15), because the warrior rarely needs
// heals and the priest's damage and mana set the pace. So the unit is spell power, and damage-only
// power is worth as much (docs/leveling_priest.md, "Stat weights").
type LevelingWeightsFile = { levels: Array<{ level: number; weights: Record<string, number | undefined> }> };

const levelingGearWeights = (file: LevelingWeightsFile) =>
	file.levels.map(({ level, weights }) => {
		const w = (name: string) => weights[name] ?? 0;
		return PresetUtils.makePresetEpWeights(
			`Level ${level} Leveling Gear`,
			Stats.fromMap(
				{
					[Stat.StatStamina]: w('Stamina'),
					[Stat.StatIntellect]: w('Intellect'),
					[Stat.StatSpirit]: w('Spirit'),
					[Stat.StatSpellPower]: w('SpellPower'),
					[Stat.StatSpellDamage]: weights['SpellDamage'] ?? w('SpellPower'),
					[Stat.StatHolyPower]: w('HolyPower'),
					[Stat.StatHealingPower]: w('HealingPower'),
					// Forever's gear hit and crit count for spells and the wand alike, so one weight
					// judges both kinds (MeleeHit and MeleeCrit, as -weights names them).
					[Stat.StatMeleeHit]: w('MeleeHit') || w('SpellHit'),
					[Stat.StatSpellHit]: w('MeleeHit') || w('SpellHit'),
					[Stat.StatMeleeCrit]: w('MeleeCrit') || w('SpellCrit'),
					[Stat.StatSpellCrit]: w('MeleeCrit') || w('SpellCrit'),
					[Stat.StatMP5]: w('MP5'),
				},
				{
					[PseudoStat.PseudoStatRangedDps]: w('RangedDps'),
				},
			),
			{
				tooltip: `Stat weights for a level ${level} Holy priest leveling in a duo with a warrior, by the duo's kills. The Leveling Gear tab judges items by them.`,
				group: 'Leveling Gear Plan',
			},
		);
	});

export const EPLevelingGearPlan = levelingGearWeights(LevelingWeightsJSON);

// The leveling plan of the Leveling mode, 1 to 60, with Talented's first talent at 5. The Discipline
// route: Discipline first and healing talents where it can, Penance at 30, Power Infusion at 35, then
// Holy, ending in the Discipline healer build (31/20/0). It's the default since 2026-12-14 (the user's
// ruling, for now): after Forever's Priest tuning of 2026-12-15 it heals dungeons as well as Holy or
// better at every level, and it levels a little faster alone (docs/leveling_priest.md). The Holy route
// stays a preset. Its rotations ("Solo 1" and "Solo 20") are the solo kill rotations, for the times we
// play alone. tools/levelingplan/configs/undead_priest_leveling_disc.json makes the same plan for the
// command line.
export const DefaultLevelingPlan = LevelingPlanSettings.fromJson(LevelingPlanDiscJSON as any);

// The healing route: Holy's healing talents first (Holy Binding at 20 with Flash Heal), Meditation by
// 39, Prayer of Mending at 50, and the Holy tank healer build above (18/33/0) at 55.
// tools/levelingplan/configs/undead_priest_leveling_holy.json makes the same plan for the command line.
export const LevelingPlanHoly = LevelingPlanSettings.fromJson(LevelingPlanHolyJSON as any);

// We're Undead, so we take the Undead warrior's RestedXP route (tools/leveling_route) for its quest
// rewards and dungeons. It has a few warrior class quests a priest wouldn't do.
export const LevelingRouteUndeadPriest = LevelingRoute.fromJson(LevelingRouteJSON);

// The Leveling mode with the options the plans were measured with: mobs a level below ours, packs of
// up to 12, a camp of mobs with their own places, and 1 point of Thrill of Adventure. The fight's
// duration and target only count when we go back to the DPS mode.
export const EncounterLevelingPlan = PresetUtils.makePresetEncounter(
	'Leveling',
	Encounter.create({
		duration: 180,
		durationVariation: 5,
		executeProportion20: 0.2,
		executeProportion25: 0.25,
		executeProportion35: 0.35,
		targets: [
			{
				id: 31146,
				name: 'Target Dummy',
				level: 60,
				mobType: MobType.MobTypeMechanical,
				stats: new Stats().withStat(Stat.StatArmor, 3731).withStat(Stat.StatHealth, 100000).asArray(),
				minBaseDamage: 0,
				swingSpeed: 2,
				tankIndex: 0,
			},
		],
		leveling: LevelingOptions.create({
			plan: true,
			mobLevelOffset: -1,
			maxPackSize: 12,
			campMobs: -1,
			thrillOfAdventure: 1,
		}),
	}),
	{ group: 'Leveling', healingModel: HealingModel.create({}) },
);

const makeLevelingBuild = (name: string, tooltip: string, levelingPlan: LevelingPlanSettings) =>
	PresetUtils.makePresetBuild(name, {
		group: 'Leveling',
		tooltip,
		encounter: EncounterLevelingPlan,
		race: Race.RaceUndead,
		options: DefaultOptions,
		levelingPlan,
	});

// The hours are solo grinding, 1 to 60, 8 gear seeds and 400 sessions a level (docs/leveling_priest.md).
// They compare builds, not real time, and say nothing of how well each heals.
export const PresetBuildLevelingHoly = makeLevelingBuild(
	'Leveling: Holy healer',
	'Holy healing talents first, ending in the Holy tank healer build (18/33/0). Solo sim: 194.1h, 21 deaths.',
	LevelingPlanHoly,
);
// wowforever.info's leveling build (21/23/7), for comparison: faster alone, weaker as a healer.
export const PresetBuildLevelingSolo = makeLevelingBuild(
	'Leveling: Solo 21/23/7',
	"wowforever.info's leveling build, Discipline first with Penance at 30. Solo sim: 181.7h, 21 deaths.",
	LevelingPlanSettings.fromJson(LevelingPlanSoloJSON as any),
);
// Our 1 to 60 plan (DefaultLevelingPlan): Discipline first, healing talents where it can, ending in the
// Discipline healer build (31/20/0).
export const PresetBuildLevelingDisc = makeLevelingBuild(
	'Leveling: Discipline 31/20',
	'Our 1 to 60 plan: Discipline first with Penance at 30, ending in the Discipline healer build (31/20/0). Solo sim: 187.2h.',
	DefaultLevelingPlan,
);
