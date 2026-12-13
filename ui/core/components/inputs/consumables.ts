import { IndividualSimUI } from '../../individual_sim_ui';
import { Player } from '../../player';
import {
	AgilityElixir,
	Alcohol,
	ArmorElixir,
	AttackPowerBuff,
	Class,
	Conjured,
	Consumes,
	Explosive,
	FirePowerBuff,
	Flask,
	Food,
	ForceElixir,
	FrostPowerBuff,
	HealingPowerBuff,
	HealthElixir,
	HitConsumable,
	IntellectElixir,
	ItemSlot,
	ManaRegenElixir,
	NaturePowerBuff,
	Potions,
	Profession,
	SapperExplosive,
	ShadowPowerBuff,
	Spec,
	SpellPowerBuff,
	SpiritElixir,
	Stat,
	StrengthBuff,
	TrollsBloodElixir,
	WeaponImbue,
	WeaponType,
	ZanzaBuff,
} from '../../proto/common';
import { Ruleset } from '../../proto/api';
import { ActionId } from '../../proto_utils/action_id';
import { isBluntWeaponType, isSharpWeaponType, isWeapon } from '../../proto_utils/utils';
import { EventID, TypedEvent } from '../../typed_event';
import { IconEnumValueConfig } from '../icon_enum_picker';
import { makeBooleanConsumeInput, makeBooleanMiscConsumeInput, makeBooleanPetMiscConsumeInput, makeEnumConsumeInput } from '../icon_inputs';
import { IconPicker, IconPickerDirection } from '../icon_picker';
import * as InputHelpers from '../input_helpers';
import { MultiIconPicker, MultiIconPickerConfig, MultiIconPickerItemConfig } from '../multi_icon_picker';
import { DeadlyPoisonWeaponImbue, InstantPoisonWeaponImbue, WoundPoisonWeaponImbue } from './rogue_imbues';
import { ActionInputConfig, ItemStatOption, PickerStatOptions, StatOptions } from './stat_options';

export interface ConsumableInputConfig<T> extends ActionInputConfig<T> {
	value: T;
}

export interface ConsumableStatOption<T> extends ItemStatOption<T> {
	config: ConsumableInputConfig<T>;
}

// The Forever consumables the sim saves but doesn't apply yet, by the Consumes field that holds
// them. ConsumesPicker marks a slot with a warning when its pick is one of these.
export const NOT_SIMULATED_CONSUMES = new Map<keyof Consumes, Set<number>>();

// A Forever consumable the sim doesn't apply yet, see NOT_SIMULATED_CONSUMES. A weapon imbue names
// both hands, because the same imbue shows in each.
function notSimulated<T extends number>(
	fields: keyof Consumes | Array<keyof Consumes>,
	itemId: number,
	value: T,
	showWhen?: (player: Player<any>) => boolean,
): ConsumableInputConfig<T> {
	for (const field of Array.isArray(fields) ? fields : [fields]) {
		if (!NOT_SIMULATED_CONSUMES.has(field)) NOT_SIMULATED_CONSUMES.set(field, new Set());
		NOT_SIMULATED_CONSUMES.get(field)!.add(value);
	}
	return { actionId: () => ActionId.fromItemId(itemId), value, showWhen };
}

function consumable<T extends number>(itemId: number, value: T): ConsumableInputConfig<T> {
	return { actionId: () => ActionId.fromItemId(itemId), value };
}

export interface ConsumeInputFactoryArgs<T extends number> {
	consumesFieldName: keyof Consumes;
	// Additional callback if logic besides syncing consumes is required
	onSet?: (eventactionId: EventID, player: Player<any>, newValue: T) => void;
	showWhen?: (player: Player<any>) => boolean;
}

function makeConsumeInputFactory<T extends number>(
	args: ConsumeInputFactoryArgs<T>,
): (options: ConsumableStatOption<T>[], tooltip?: string) => InputHelpers.TypedIconEnumPickerConfig<Player<any>, T> {
	return (options: ConsumableStatOption<T>[], tooltip?: string) => {
		return {
			type: 'iconEnum',
			tooltip: tooltip,
			numColumns: 4,
			values: [{ value: 0 } as unknown as IconEnumValueConfig<Player<any>, T>].concat(
				options.map(option => {
					return {
						actionId: option.config.actionId,
						value: option.config.value,
						showWhen: (player: Player<any>) => !option.config.showWhen || option.config.showWhen(player),
					} as IconEnumValueConfig<Player<any>, T>;
				}),
			),
			equals: (a: T, b: T) => a == b,
			zeroValue: 0 as T,
			changedEvent: (player: Player<any>) =>
				TypedEvent.onAny([
					player.consumesChangeEmitter,
					player.gearChangeEmitter,
					player.professionChangeEmitter,
					player.raceChangeEmitter,
					player.sim.rulesetChangeEmitter,
				]),
			showWhen: (player: Player<any>) => !args.showWhen || args.showWhen(player),
			getValue: (player: Player<any>) => player.getConsumes()[args.consumesFieldName] as T,
			setValue: (eventID: EventID, player: Player<any>, newValue: number) => {
				const newConsumes = player.getConsumes();

				if (newConsumes[args.consumesFieldName] === newValue) {
					return;
				}

				(newConsumes[args.consumesFieldName] as number) = newValue;
				TypedEvent.freezeAllAndDo(() => {
					player.setConsumes(eventID, newConsumes);
					if (args.onSet) {
						args.onSet(eventID, player, newValue as T);
					}
				});
			},
		};
	};
}

type MultiIconConsumeInputFactoryArg<ModObject> = Omit<MultiIconPickerConfig<ModObject>, 'values'>;

export const makeMultiIconConsumesInputFactory = <ModObject>(
	config: MultiIconConsumeInputFactoryArg<ModObject>,
): ((parent: HTMLElement, modObj: ModObject, simUI: IndividualSimUI<Spec>, options: StatOptions<any, any>) => MultiIconPicker<any>) => {
	return (parent: HTMLElement, modObj: ModObject, simUI: IndividualSimUI<Spec>, options: StatOptions<any, any>) => {
		const pickerConfig = {
			...config,
			values: options.map(option => option.config) as Array<MultiIconPickerItemConfig<ModObject>>,
		};
		return new MultiIconPicker(parent, modObj, pickerConfig, simUI);
	};
};

///////////////////////////////////////////////////////////////////////////
//                                 CONJURED
///////////////////////////////////////////////////////////////////////////

export const ConjuredHealthstone: ConsumableInputConfig<Conjured> = {
	actionId: () => ActionId.fromItemId(5509),
	value: Conjured.ConjuredHealthstone,
};
export const ConjuredGreaterHealthstone: ConsumableInputConfig<Conjured> = {
	actionId: () => ActionId.fromItemId(5510),
	value: Conjured.ConjuredGreaterHealthstone,
};
export const ConjuredMajorHealthstone: ConsumableInputConfig<Conjured> = {
	actionId: () => ActionId.fromItemId(9421),
	value: Conjured.ConjuredMajorHealthstone,
};

export const ConjuredMinorRecombobulator: ConsumableInputConfig<Conjured> = {
	actionId: () => ActionId.fromItemId(4381),
	value: Conjured.ConjuredMinorRecombobulator,
	showWhen: (player: Player<any>) => player.getGear().hasTrinket(4381),
};
export const ConjuredDemonicRune: ConsumableInputConfig<Conjured> = {
	actionId: () => ActionId.fromItemId(12662),
	value: Conjured.ConjuredDemonicRune,
};
// Forever lets druids drink Rage potions and Thistle Tea (Blizzard's World of Warcraft: Forever
// class deep dive, Druid: "Rage potions and Thistletea are also now usable by Druids").
//
// The sim gives only the Feral specs a rage bar and only Feral (cat) an energy bar, so the
// other druid specs don't get these.
const foreverDruid = (player: Player<any>) => player.getClass() == Class.ClassDruid && player.sim.getRuleset() === Ruleset.RulesetForever;
const foreverRageDruid = (player: Player<any>) => foreverDruid(player) && [Spec.SpecFeralDruid, Spec.SpecFeralTankDruid].includes(player.spec);
const foreverEnergyDruid = (player: Player<any>) => foreverDruid(player) && player.spec === Spec.SpecFeralDruid;

export const ConjuredRogueThistleTea: ConsumableInputConfig<Conjured> = {
	actionId: () => ActionId.fromItemId(7676),
	value: Conjured.ConjuredRogueThistleTea,
	showWhen: player => player.getClass() == Class.ClassRogue || foreverEnergyDruid(player),
};

export const CONJURED_CONFIG: ConsumableStatOption<Conjured>[] = [
	{ config: ConjuredMajorHealthstone, stats: [Stat.StatArmor] },
	{ config: ConjuredGreaterHealthstone, stats: [Stat.StatArmor] },
	{ config: ConjuredHealthstone, stats: [Stat.StatArmor] },

	{ config: ConjuredDemonicRune, stats: [Stat.StatIntellect] },
	{ config: ConjuredMinorRecombobulator, stats: [Stat.StatIntellect] },

	{ config: ConjuredRogueThistleTea, stats: [] },
];

export const makeConjuredInput = makeConsumeInputFactory({ consumesFieldName: 'defaultConjured' });

///////////////////////////////////////////////////////////////////////////
//                                 EXPLOSIVES
///////////////////////////////////////////////////////////////////////////

export const SapperGoblinSapper: ConsumableInputConfig<SapperExplosive> = {
	actionId: () => ActionId.fromItemId(10646),
	showWhen: player => player.hasProfession(Profession.Engineering),
	value: SapperExplosive.SapperGoblinSapper,
};

export const ExplosiveSolidDynamite: ConsumableInputConfig<Explosive> = {
	actionId: () => ActionId.fromItemId(10507),
	showWhen: player => player.hasProfession(Profession.Engineering),
	value: Explosive.ExplosiveSolidDynamite,
};

export const ExplosiveGoblinLandMine: ConsumableInputConfig<Explosive> = {
	actionId: () => ActionId.fromItemId(4395),
	showWhen: player => player.hasProfession(Profession.Engineering),
	value: Explosive.ExplosiveGoblinLandMine,
};

export const ExplosiveDenseDynamite: ConsumableInputConfig<Explosive> = {
	actionId: () => ActionId.fromItemId(18641),
	showWhen: player => player.hasProfession(Profession.Engineering),
	value: Explosive.ExplosiveDenseDynamite,
};

export const ExplosiveThoriumGrenade: ConsumableInputConfig<Explosive> = {
	actionId: () => ActionId.fromItemId(15993),
	showWhen: player => player.hasProfession(Profession.Engineering),
	value: Explosive.ExplosiveThoriumGrenade,
};

// Forever's explosives that need no profession, only the item's level.
export const ExplosiveEZThroDarkBomb: ConsumableInputConfig<Explosive> = {
	actionId: () => ActionId.fromItemId(260817),
	showWhen: player => player.getLevel() >= 60,
	value: Explosive.ExplosiveEZThroDarkBomb,
};

export const ExplosiveEZThroThoriumGrenade: ConsumableInputConfig<Explosive> = {
	actionId: () => ActionId.fromItemId(260816),
	showWhen: player => player.getLevel() >= 57,
	value: Explosive.ExplosiveEZThroThoriumGrenade,
};

export const ExplosiveHolyHandGrenade: ConsumableInputConfig<Explosive> = {
	actionId: () => ActionId.fromItemId(284868),
	showWhen: player => player.getLevel() >= 52,
	value: Explosive.ExplosiveHolyHandGrenade,
};

export const ExplosiveSAFTCleverDynamite: ConsumableInputConfig<Explosive> = {
	actionId: () => ActionId.fromItemId(260814),
	showWhen: player => player.getLevel() >= 50,
	value: Explosive.ExplosiveSAFTCleverDynamite,
};

export const EXPLOSIVES_CONFIG: ConsumableStatOption<Explosive>[] = [
	{ config: ExplosiveSolidDynamite, stats: [] },
	{ config: ExplosiveDenseDynamite, stats: [] },
	{ config: ExplosiveThoriumGrenade, stats: [] },
	{ config: ExplosiveGoblinLandMine, stats: [] },
	{ config: ExplosiveEZThroDarkBomb, stats: [] },
	{ config: ExplosiveEZThroThoriumGrenade, stats: [] },
	{ config: ExplosiveHolyHandGrenade, stats: [] },
	{ config: ExplosiveSAFTCleverDynamite, stats: [] },
];

export const SAPPER_CONFIG: ConsumableStatOption<SapperExplosive>[] = [{ config: SapperGoblinSapper, stats: [] }];

export const makeExplosivesInput = makeConsumeInputFactory({
	consumesFieldName: 'fillerExplosive',
	//showWhen: (player) => !!player.getProfessions().find(p => p == Profession.Engineering),
});

export const makeSappersInput = makeConsumeInputFactory({
	consumesFieldName: 'sapperExplosive',
});

///////////////////////////////////////////////////////////////////////////
//                                 FLASKS
///////////////////////////////////////////////////////////////////////////

// Original lvl 50 not obtainable in Phase 3
export const FlaskOfTheTitans: ConsumableInputConfig<Flask> = {
	actionId: () => ActionId.fromItemId(13510),
	value: Flask.FlaskOfTheTitans,
};
// Original lvl 50 not obtainable in Phase 3
export const FlaskOfDistilledWisdom: ConsumableInputConfig<Flask> = {
	actionId: () => ActionId.fromItemId(13511),
	value: Flask.FlaskOfDistilledWisdom,
};
// Original lvl 50 not obtainable in Phase 3
export const FlaskOfSupremePower: ConsumableInputConfig<Flask> = {
	actionId: () => ActionId.fromItemId(13512),
	value: Flask.FlaskOfSupremePower,
};
// Original lvl 50 not obtainable in Phase 3
export const FlaskOfChromaticResistance: ConsumableInputConfig<Flask> = {
	actionId: () => ActionId.fromItemId(13513),
	value: Flask.FlaskOfChromaticResistance,
};

export const FLASKS_CONFIG: ConsumableStatOption<Flask>[] = [
	{ config: FlaskOfTheTitans, stats: [] },
	{ config: FlaskOfDistilledWisdom, stats: [Stat.StatIntellect] },
	{ config: FlaskOfSupremePower, stats: [Stat.StatMP5, Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: FlaskOfChromaticResistance, stats: [] },
	// 30 Stamina (client 1.60.1.70862), and their bonus when the encounter is in a natural flask zone (Hyjal, the Barrow Deeps).
	{ config: consumable(274273, Flask.FlaskOfNaturalAccuracy), stats: [] },
	{ config: consumable(274274, Flask.FlaskOfNaturalAggression), stats: [] },
	{ config: consumable(274275, Flask.FlaskOfNaturalPrecision), stats: [] },
	{ config: consumable(274276, Flask.FlaskOfNaturalSwiftness), stats: [] },
];

export const makeFlasksInput = makeConsumeInputFactory({ consumesFieldName: 'flask' });

///////////////////////////////////////////////////////////////////////////
//                                 FOOD
///////////////////////////////////////////////////////////////////////////

export const DirgesKickChimaerokChops: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(21023),
	value: Food.FoodDirgesKickChimaerokChops,
};
export const GrilledSquid: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(13928),
	value: Food.FoodGrilledSquid,
};
// Original lvl 50 not obtainable in Phase 3
export const SmokedDesertDumpling: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(20452),
	value: Food.FoodSmokedDesertDumpling,
};
// Original lvl 45 not obtainable in Phase 3
export const RunnTumTuberSurprise: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(18254),
	value: Food.FoodRunnTumTuberSurprise,
};
export const BlessSunfruit: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(13810),
	value: Food.FoodBlessSunfruit,
};
export const BlessedSunfruitJuice: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(13813),
	value: Food.FoodBlessedSunfruitJuice,
};
export const NightfinSoup: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(13931),
	value: Food.FoodNightfinSoup,
};
export const TenderWolfSteak: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(18045),
	value: Food.FoodTenderWolfSteak,
};
export const SagefishDelight: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(21217),
	value: Food.FoodSagefishDelight,
};
export const HotWolfRibs: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(13851),
	value: Food.FoodHotWolfRibs,
};
export const SmokedSagefish: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(21072),
	value: Food.FoodSmokedSagefish,
};
// Forever's level 25 well fed food.
export const BarbecuedBuzzardWing: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(4457),
	value: Food.FoodBarbecuedBuzzardWing,
};
export const MithrilHeadTrout: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(8364),
	value: Food.FoodMithrilHeadTrout,
};
export const BearBrisket: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(250074),
	value: Food.FoodBearBrisket,
};
export const TastyLionSteak: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(3728),
	value: Food.FoodTastyLionSteak,
};
export const BrinySeafoodStew: ConsumableInputConfig<Food> = {
	actionId: () => ActionId.fromItemId(274971),
	value: Food.FoodBrinySeafoodStew,
};

// Grouped by what the food gives, the biggest first. Forever gives each well fed food one stat,
// in tiers by level.
export const FOOD_CONFIG: ConsumableStatOption<Food>[] = [
	// Strength
	{ config: SmokedDesertDumpling, stats: [Stat.StatStrength] },
	{ config: consumable(250065, Food.FoodSavoryStagSliders), stats: [Stat.StatStrength] },
	{ config: BearBrisket, stats: [Stat.StatStrength] },
	{ config: BlessSunfruit, stats: [Stat.StatStrength] },
	{ config: consumable(2685, Food.FoodSucculentPorkRibs), stats: [Stat.StatStrength] },
	{ config: consumable(724, Food.FoodGoretuskLiverPie), stats: [Stat.StatStrength] },
	{ config: consumable(2681, Food.FoodRoastedBoarMeat), stats: [Stat.StatStrength] },
	// Agility
	{ config: consumable(250069, Food.FoodFlankAuPoivre), stats: [Stat.StatAgility] },
	{ config: TenderWolfSteak, stats: [Stat.StatAgility] },
	{ config: TastyLionSteak, stats: [Stat.StatAgility] },
	{ config: HotWolfRibs, stats: [Stat.StatAgility] },
	{ config: consumable(1017, Food.FoodSeasonedWolfKabob), stats: [Stat.StatAgility] },
	{ config: consumable(2684, Food.FoodCoyoteSteak), stats: [Stat.StatAgility] },
	{ config: consumable(2680, Food.FoodSpicedWolfMeat), stats: [Stat.StatAgility] },
	// Critical strike
	{ config: GrilledSquid, stats: [Stat.StatMeleeCrit, Stat.StatSpellCrit] },
	// Attack power
	{ config: consumable(13934, Food.FoodMightfishSteak), stats: [Stat.StatAttackPower] },
	{ config: consumable(13927, Food.FoodCookedGlossyMightfish), stats: [Stat.StatAttackPower] },
	{ config: MithrilHeadTrout, stats: [Stat.StatAttackPower] },
	{ config: consumable(4592, Food.FoodLongjawMudSnapper), stats: [Stat.StatAttackPower] },
	{ config: consumable(787, Food.FoodSlitherskinMackerel), stats: [Stat.StatAttackPower] },
	{ config: consumable(6290, Food.FoodBrilliantSmallfish), stats: [Stat.StatAttackPower] },
	// Spell damage
	{ config: consumable(13933, Food.FoodLobsterStew), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: NightfinSoup, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: BrinySeafoodStew, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: SagefishDelight, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: SmokedSagefish, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: consumable(5095, Food.FoodRainbowFinAlbacore), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	// Intellect
	{ config: consumable(250075, Food.FoodPrehistoricPulledRaptor), stats: [Stat.StatIntellect] },
	{ config: RunnTumTuberSurprise, stats: [Stat.StatIntellect] },
	{ config: BarbecuedBuzzardWing, stats: [Stat.StatIntellect] },
	{ config: consumable(12210, Food.FoodRoastRaptor), stats: [Stat.StatIntellect] },
	{ config: consumable(250077, Food.FoodTwiceSpicedRaptorSlice), stats: [Stat.StatIntellect] },
	{ config: consumable(250079, Food.FoodTastyRaptorBites), stats: [Stat.StatIntellect] },
	// Spirit
	{ config: consumable(249876, Food.FoodWickedSmoothie), stats: [Stat.StatSpirit] },
	{ config: consumable(249875, Food.FoodSpicySmoothie), stats: [Stat.StatSpirit] },
	{ config: BlessedSunfruitJuice, stats: [Stat.StatSpirit] },
	{ config: consumable(249874, Food.FoodCalcifiedSmoothie), stats: [Stat.StatSpirit] },
	{ config: consumable(249873, Food.FoodMrrgglSmrrthle), stats: [Stat.StatSpirit] },
	{ config: consumable(249872, Food.FoodSlimySmoothie), stats: [Stat.StatSpirit] },
	{ config: consumable(249871, Food.FoodVenomousSmoothie), stats: [Stat.StatSpirit] },
	// Stamina
	{ config: DirgesKickChimaerokChops, stats: [Stat.StatStamina] },
	{ config: consumable(250068, Food.FoodSavoryTurtleStew), stats: [Stat.StatStamina] },
	{ config: consumable(17222, Food.FoodSpiderSausage), stats: [Stat.StatStamina] },
	{ config: consumable(250078, Food.FoodGiantScrambledEggs), stats: [Stat.StatStamina] },
	{ config: consumable(3665, Food.FoodCuriouslyTastyOmelet), stats: [Stat.StatStamina] },
	{ config: consumable(250080, Food.FoodBreakfastOmelette), stats: [Stat.StatStamina] },
	{ config: consumable(263509, Food.FoodSkywallSouffle), stats: [Stat.StatStamina] },
	// Healing
	{ config: consumable(249870, Food.FoodSagesTea), stats: [Stat.StatHealingPower] },
	{ config: consumable(249869, Food.FoodSunnyTea), stats: [Stat.StatHealingPower] },
	{ config: consumable(249868, Food.FoodTriageTea), stats: [Stat.StatHealingPower] },
	{ config: consumable(249867, Food.FoodRootTea), stats: [Stat.StatHealingPower] },
	{ config: consumable(249866, Food.FoodRoyalTea), stats: [Stat.StatHealingPower] },
	{ config: consumable(249865, Food.FoodPeaceTea), stats: [Stat.StatHealingPower] },
	// Armor
	{ config: consumable(286152, Food.FoodPlatedArmorfish), stats: [] },
];

export const makeFoodInput = makeConsumeInputFactory({ consumesFieldName: 'food' });

export const DragonBreathChili = makeBooleanConsumeInput({
	actionId: () => ActionId.fromItemId(12217),
	fieldName: 'dragonBreathChili',
});

// Dragonbreath Chili as a slot with a dropdown like the other consumables, where we pick the
// chili or nothing. The sim still reads it as an on or off consumable.
export const DragonBreathChiliSlot: InputHelpers.TypedIconEnumPickerConfig<Player<any>, number> = {
	type: 'iconEnum',
	numColumns: 4,
	values: [{ value: 0 }, { actionId: () => ActionId.fromItemId(12217), value: 1 }],
	equals: (a: number, b: number) => a == b,
	zeroValue: 0,
	changedEvent: (player: Player<any>) => player.consumesChangeEmitter,
	getValue: (player: Player<any>) => (player.getConsumes().dragonBreathChili ? 1 : 0),
	setValue: (eventID: EventID, player: Player<any>, newValue: number) => {
		const consumes = player.getConsumes();
		consumes.dragonBreathChili = newValue == 1;
		player.setConsumes(eventID, consumes);
	},
};

export const RumseyRumBlackLabel: ConsumableInputConfig<Alcohol> = {
	actionId: () => ActionId.fromItemId(21151),
	value: Alcohol.AlcoholRumseyRumBlackLabel,
};
export const GordokGreenGrog: ConsumableInputConfig<Alcohol> = {
	actionId: () => ActionId.fromItemId(18269),
	value: Alcohol.AlcoholGordokGreenGrog,
};
export const RumseyRumDark: ConsumableInputConfig<Alcohol> = {
	actionId: () => ActionId.fromItemId(21114),
	value: Alcohol.AlcoholRumseyRumDark,
};
export const RumseyRumLight: ConsumableInputConfig<Alcohol> = {
	actionId: () => ActionId.fromItemId(20709),
	value: Alcohol.AlcoholRumseyRumLight,
};
export const KreegsStoutBeatdown: ConsumableInputConfig<Alcohol> = {
	actionId: () => ActionId.fromItemId(18284),
	value: Alcohol.AlcoholKreegsStoutBeatdown,
};

export const ALCOHOL_CONFIG: ConsumableStatOption<Alcohol>[] = [
	{ config: RumseyRumBlackLabel, stats: [Stat.StatStamina] },
	{ config: GordokGreenGrog, stats: [Stat.StatStamina] },
	{ config: RumseyRumDark, stats: [Stat.StatStamina] },
	{ config: RumseyRumLight, stats: [Stat.StatStamina] },
	{ config: KreegsStoutBeatdown, stats: [Stat.StatSpirit] },
];

export const makeAlcoholInput = makeConsumeInputFactory({ consumesFieldName: 'alcohol' });

///////////////////////////////////////////////////////////////////////////
//                                 DEFENSIVE CONSUMES
///////////////////////////////////////////////////////////////////////////

// Armor
export const ElixirOfSuperiorDefense: ConsumableInputConfig<ArmorElixir> = {
	actionId: () => ActionId.fromItemId(13445),
	value: ArmorElixir.ElixirOfSuperiorDefense,
};
export const ElixirOfGreaterDefense: ConsumableInputConfig<ArmorElixir> = {
	actionId: () => ActionId.fromItemId(8951),
	value: ArmorElixir.ElixirOfGreaterDefense,
};
export const ElixirOfDefense: ConsumableInputConfig<ArmorElixir> = {
	actionId: () => ActionId.fromItemId(3389),
	value: ArmorElixir.ElixirOfDefense,
};
export const ElixirOfMinorDefense: ConsumableInputConfig<ArmorElixir> = {
	actionId: () => ActionId.fromItemId(5997),
	value: ArmorElixir.ElixirOfMinorDefense,
};
export const ScrollOfProtection: ConsumableInputConfig<ArmorElixir> = {
	actionId: () => ActionId.fromItemId(10305),
	value: ArmorElixir.ScrollOfProtection,
};
// Every class gets the armor slot, even when its sim doesn't show Armor, because the PvP presets
// weigh armor.
export const ARMOR_CONSUMES_CONFIG: ConsumableStatOption<ArmorElixir>[] = [
	{ config: consumable(250329, ArmorElixir.ElixirOfThePhalanx), stats: [] },
	{ config: ElixirOfSuperiorDefense, stats: [] },
	{ config: ElixirOfGreaterDefense, stats: [] },
	{ config: ElixirOfDefense, stats: [] },
	{ config: ElixirOfMinorDefense, stats: [] },
	{ config: ScrollOfProtection, stats: [] },
];

export const makeArmorConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'armorElixir' });

// Health
export const ElixirOfFortitude: ConsumableInputConfig<HealthElixir> = {
	actionId: () => ActionId.fromItemId(3825),
	value: HealthElixir.ElixirOfFortitude,
};
export const ElixirOfMinorFortitude: ConsumableInputConfig<HealthElixir> = {
	actionId: () => ActionId.fromItemId(2458),
	value: HealthElixir.ElixirOfMinorFortitude,
};
export const HEALTH_CONSUMES_CONFIG: ConsumableStatOption<HealthElixir>[] = [
	{ config: consumable(250335, HealthElixir.ElixirOfGreaterFortitude), stats: [Stat.StatStamina] },
	{ config: consumable(250334, HealthElixir.ElixirOfFortitudeForever), stats: [Stat.StatStamina] },
	{ config: ElixirOfFortitude, stats: [Stat.StatStamina] },
	{ config: ElixirOfMinorFortitude, stats: [Stat.StatStamina] },
];

export const makeHealthConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'healthElixir' });

// Health regen
//
// Forever turned the Troll's Blood potions into elixirs. The sim has no health regen, so they
// don't change results yet.
export const TROLLS_BLOOD_CONFIG: ConsumableStatOption<TrollsBloodElixir>[] = [
	{ config: notSimulated('trollsBloodElixir', 20004, TrollsBloodElixir.MajorTrollsBloodElixir), stats: [] },
	{ config: notSimulated('trollsBloodElixir', 3826, TrollsBloodElixir.TrollsBloodElixirRegular), stats: [] },
	{ config: notSimulated('trollsBloodElixir', 3388, TrollsBloodElixir.LesserTrollsBloodElixir), stats: [] },
	{ config: notSimulated('trollsBloodElixir', 3382, TrollsBloodElixir.MinorTrollsBloodElixir), stats: [] },
];

export const makeTrollsBloodInput = makeConsumeInputFactory({ consumesFieldName: 'trollsBloodElixir' });

///////////////////////////////////////////////////////////////////////////
//                                 PHYSICAL DAMAGE CONSUMES
///////////////////////////////////////////////////////////////////////////

// Attack Power
export const JujuMight: ConsumableInputConfig<AttackPowerBuff> = {
	actionId: () => ActionId.fromItemId(12460),
	value: AttackPowerBuff.JujuMight,
};
export const WinterfallFirewater: ConsumableInputConfig<AttackPowerBuff> = {
	actionId: () => ActionId.fromItemId(12820),
	value: AttackPowerBuff.WinterfallFirewater,
};

export const ATTACK_POWER_CONSUMES_CONFIG: ConsumableStatOption<AttackPowerBuff>[] = [
	{ config: JujuMight, stats: [Stat.StatAttackPower] },
	{ config: WinterfallFirewater, stats: [Stat.StatAttackPower] },
	{ config: consumable(246948, AttackPowerBuff.DistilledFirewater), stats: [Stat.StatAttackPower] },
];

export const makeAttackPowerConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'attackPowerBuff' });

// Physical damage
//
// Forever's force elixirs add flat damage to every physical hit. Minor Force doesn't stack with
// Bogling Root (user, 2026-12-11).
export const FORCE_ELIXIR_CONFIG: ConsumableStatOption<ForceElixir>[] = [
	{ config: consumable(247755, ForceElixir.ElixirOfMinorForce), stats: [Stat.StatAttackPower] },
];

export const makeForceElixirInput = makeConsumeInputFactory({ consumesFieldName: 'forceElixir' });

// Agility
export const ElixirOfTheMongoose: ConsumableInputConfig<AgilityElixir> = {
	actionId: () => ActionId.fromItemId(13452),
	value: AgilityElixir.ElixirOfTheMongoose,
};
export const ElixirOfGreaterAgility: ConsumableInputConfig<AgilityElixir> = {
	actionId: () => ActionId.fromItemId(9187),
	value: AgilityElixir.ElixirOfGreaterAgility,
};
export const ElixirOfAgility: ConsumableInputConfig<AgilityElixir> = {
	actionId: () => ActionId.fromItemId(8949),
	value: AgilityElixir.ElixirOfAgility,
};
export const ElixirOfLesserAgility: ConsumableInputConfig<AgilityElixir> = {
	actionId: () => ActionId.fromItemId(3390),
	value: AgilityElixir.ElixirOfLesserAgility,
};
export const ScrollOfAgility: ConsumableInputConfig<AgilityElixir> = {
	actionId: () => ActionId.fromItemId(10309),
	value: AgilityElixir.ScrollOfAgility,
};

export const AGILITY_CONSUMES_CONFIG: ConsumableStatOption<AgilityElixir>[] = [
	{ config: consumable(250328, AgilityElixir.ElixirOfCunning), stats: [Stat.StatAgility] },
	{ config: ElixirOfTheMongoose, stats: [Stat.StatAgility, Stat.StatMeleeCrit] },
	{ config: ElixirOfGreaterAgility, stats: [Stat.StatAgility] },
	{ config: ElixirOfAgility, stats: [Stat.StatAgility] },
	{ config: ElixirOfLesserAgility, stats: [Stat.StatAgility] },
	{ config: ScrollOfAgility, stats: [Stat.StatAgility] },
];

export const makeAgilityConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'agilityElixir' });

// Strength
export const JujuPower: ConsumableInputConfig<StrengthBuff> = {
	actionId: () => ActionId.fromItemId(12451),
	value: StrengthBuff.JujuPower,
};
export const ElixirOfGiants: ConsumableInputConfig<StrengthBuff> = {
	actionId: () => ActionId.fromItemId(9206),
	value: StrengthBuff.ElixirOfGiants,
};
export const ElixirOfOgresStrength: ConsumableInputConfig<StrengthBuff> = {
	actionId: () => ActionId.fromItemId(3391),
	value: StrengthBuff.ElixirOfOgresStrength,
};
export const ScrollOfStrength: ConsumableInputConfig<StrengthBuff> = {
	actionId: () => ActionId.fromItemId(10310),
	value: StrengthBuff.ScrollOfStrength,
};

export const ElixirOfGiantGrowth: ConsumableInputConfig<StrengthBuff> = {
	actionId: () => ActionId.fromItemId(6662),
	value: StrengthBuff.ElixirOfGiantGrowth,
};

export const STRENGTH_CONSUMES_CONFIG: ConsumableStatOption<StrengthBuff>[] = [
	{ config: consumable(250351, StrengthBuff.ElixirOfTheGrizzly), stats: [Stat.StatStrength] },
	{ config: consumable(250350, StrengthBuff.ElixirOfFerocity), stats: [Stat.StatStrength, Stat.StatAgility] },
	{ config: consumable(250349, StrengthBuff.ElixirOfStrength), stats: [Stat.StatStrength] },
	{ config: JujuPower, stats: [Stat.StatStrength] },
	{ config: ElixirOfGiants, stats: [Stat.StatStrength] },
	{ config: ElixirOfOgresStrength, stats: [Stat.StatStrength] },
	{ config: ScrollOfStrength, stats: [Stat.StatStrength] },
	{ config: ElixirOfGiantGrowth, stats: [Stat.StatStrength] },
];

export const makeStrengthConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'strengthBuff' });

///////////////////////////////////////////////////////////////////////////
//                                 Misc Throughput Consumes
///////////////////////////////////////////////////////////////////////////

// Blasted Lands Consumes
export const ROIDS: ConsumableInputConfig<ZanzaBuff> = {
	actionId: () => ActionId.fromItemId(8410),
	value: ZanzaBuff.ROIDS,
};
export const GroundScorpokAssay: ConsumableInputConfig<ZanzaBuff> = {
	actionId: () => ActionId.fromItemId(8412),
	value: ZanzaBuff.GroundScorpokAssay,
};
export const LungJuiceCocktail: ConsumableInputConfig<ZanzaBuff> = {
	actionId: () => ActionId.fromItemId(8411),
	value: ZanzaBuff.LungJuiceCocktail,
};
export const CerebralCortexCompound: ConsumableInputConfig<ZanzaBuff> = {
	actionId: () => ActionId.fromItemId(8423),
	value: ZanzaBuff.CerebralCortexCompound,
};
export const GizzardGum: ConsumableInputConfig<ZanzaBuff> = {
	actionId: () => ActionId.fromItemId(8424),
	value: ZanzaBuff.GizzardGum,
};
export const DarnassusGiftCollection: ConsumableInputConfig<ZanzaBuff> = {
	actionId: () => ActionId.fromItemId(22133),
	value: ZanzaBuff.DarnassusGiftCollection,
};

// Zanza Potions
export const SpiritOfZanza: ConsumableInputConfig<ZanzaBuff> = {
	actionId: () => ActionId.fromItemId(20079),
	value: ZanzaBuff.SpiritOfZanza,
};

export const ZANZA_BUFF_CONSUMES_CONFIG: ConsumableStatOption<ZanzaBuff>[] = [
	{ config: SpiritOfZanza, stats: [Stat.StatStamina, Stat.StatSpirit] },
	{ config: ROIDS, stats: [Stat.StatStrength] },
	{ config: GroundScorpokAssay, stats: [Stat.StatAgility] },
	{ config: LungJuiceCocktail, stats: [Stat.StatStamina] },
	{ config: CerebralCortexCompound, stats: [Stat.StatIntellect] },
	{ config: GizzardGum, stats: [Stat.StatSpirit] },
	{ config: DarnassusGiftCollection, stats: [Stat.StatAgility] },
];
export const makeZanzaBuffConsumesInput = makeConsumeInputFactory({ consumesFieldName: 'zanzaBuff' });

// Hit Consumables
export const FireToastedBun: ConsumableInputConfig<HitConsumable> = {
	actionId: () => ActionId.fromItemId(23327),
	value: HitConsumable.FireToastedBun,
};
export const DarkDesire: ConsumableInputConfig<HitConsumable> = {
	actionId: () => ActionId.fromItemId(22237),
	value: HitConsumable.DarkDesire,
};
export const HIT_CONSUMABLE_CONFIG: ConsumableStatOption<HitConsumable>[] = [
	{ config: FireToastedBun, stats: [Stat.StatMeleeHit] },
	{ config: DarkDesire, stats: [Stat.StatMeleeHit] },
];
export const makeHitConsumableInput = makeConsumeInputFactory({ consumesFieldName: 'hitConsumable' });

export const JujuFlurry = makeBooleanMiscConsumeInput({
	actionId: () => ActionId.fromItemId(12450),
	fieldName: 'jujuFlurry',
});
export const BoglingRoot = makeBooleanMiscConsumeInput({ actionId: () => ActionId.fromItemId(5206), fieldName: 'boglingRoot' });
export const RaptorPunch = makeBooleanMiscConsumeInput({
	actionId: () => ActionId.fromItemId(5342),
	fieldName: 'raptorPunch',
});

// Used again each time its 15s Fire Shield ends, so it's up the whole fight.
export const OilOfImmolation = makeBooleanMiscConsumeInput({
	actionId: () => ActionId.fromItemId(8956),
	fieldName: 'oilOfImmolation',
	showWhen: player => player.getLevel() >= 31,
});

export const MISC_OFFENSIVE_CONSUMES_CONFIG: PickerStatOptions[] = [
	{ config: JujuFlurry, picker: IconPicker, stats: [Stat.StatAttackPower] },
	{ config: RaptorPunch, picker: IconPicker, stats: [Stat.StatIntellect] },
	{ config: BoglingRoot, picker: IconPicker, stats: [Stat.StatAttackPower] },
	{ config: OilOfImmolation, picker: IconPicker, stats: [] },
];

export const makeMiscOffensiveConsumesInput = makeMultiIconConsumesInputFactory({
	direction: IconPickerDirection.Vertical,
	numColumns: 4,
	tooltip: 'Misc Offensive',
});

export const JujuEmber = makeBooleanMiscConsumeInput({
	actionId: () => ActionId.fromItemId(12455),
	fieldName: 'jujuEmber',
});
export const JujuChill = makeBooleanMiscConsumeInput({
	actionId: () => ActionId.fromItemId(12457),
	fieldName: 'jujuChill',
});
export const JujuEscape = makeBooleanMiscConsumeInput({
	actionId: () => ActionId.fromItemId(12459),
	fieldName: 'jujuEscape',
});

export const MISC_DEFENSIVE_CONSUMES_CONFIG: PickerStatOptions[] = [
	{ config: JujuEmber, picker: IconPicker, stats: [] },
	{ config: JujuChill, picker: IconPicker, stats: [] },
	{ config: JujuEscape, picker: IconPicker, stats: [Stat.StatDodge] },
];

export const makeMiscDefensiveConsumesInput = makeMultiIconConsumesInputFactory({
	direction: IconPickerDirection.Vertical,
	numColumns: 4,
	tooltip: 'Misc Defensive',
});

///////////////////////////////////////////////////////////////////////////
//                                 PET
///////////////////////////////////////////////////////////////////////////

export const PetAttackPowerConsumable = makeEnumConsumeInput({
	direction: IconPickerDirection.Vertical,
	values: [
		{ value: 0, tooltip: 'None' },
		{ actionId: () => ActionId.fromItemId(12460), value: 1 },
	],
	fieldName: 'petAttackPowerConsumable',
});

export const PetAgilityConsumable = makeEnumConsumeInput({
	direction: IconPickerDirection.Vertical,
	values: [
		{ value: 0, tooltip: 'None' },
		{ actionId: () => ActionId.fromItemId(10309), value: 1 },
		{ actionId: () => ActionId.fromItemId(4425), value: 2 },
		{ actionId: () => ActionId.fromItemId(1477), value: 3 },
		{ actionId: () => ActionId.fromItemId(3012), value: 4 },
	],
	fieldName: 'petAgilityConsumable',
});

export const PetStrengthConsumable = makeEnumConsumeInput({
	direction: IconPickerDirection.Vertical,
	values: [
		{ value: 0, tooltip: 'None' },
		{ actionId: () => ActionId.fromItemId(12451), value: 1 },
		{ actionId: () => ActionId.fromItemId(10310), value: 2 },
		{ actionId: () => ActionId.fromItemId(4426), value: 3 },
		{ actionId: () => ActionId.fromItemId(2289), value: 4 },
		{ actionId: () => ActionId.fromItemId(954), value: 5 },
	],
	fieldName: 'petStrengthConsumable',
});

export const JujuFlurryPet = makeBooleanPetMiscConsumeInput({
	actionId: () => ActionId.fromItemId(12450),
	fieldName: 'jujuFlurry',
});

export const MISC_PET_CONSUMES: PickerStatOptions[] = [{ config: JujuFlurryPet, picker: IconPicker, stats: [] }];

export const makeMiscPetConsumesInput = makeMultiIconConsumesInputFactory({
	direction: IconPickerDirection.Vertical,
	tooltip: 'Misc Pet Consumes',
});

///////////////////////////////////////////////////////////////////////////
//                                 POTIONS
///////////////////////////////////////////////////////////////////////////

export const GreaterHealingPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(1710),
	value: Potions.GreaterHealingPotion,
};
export const SuperiorHealingPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(3928),
	value: Potions.SuperiorHealingPotion,
};
export const MajorHealingPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(13446),
	value: Potions.MajorHealingPotion,
};

export const ManaPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(3827),
	value: Potions.ManaPotion,
};
export const GreaterManaPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(6149),
	value: Potions.GreaterManaPotion,
};
export const SuperiorManaPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(13443),
	value: Potions.SuperiorManaPotion,
};
export const MajorManaPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(13444),
	value: Potions.MajorManaPotion,
};

export const MightRagePotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(13442),
	value: Potions.MightyRagePotion,
	showWhen: player => player.getClass() == Class.ClassWarrior || foreverRageDruid(player),
};
export const GreatRagePotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(5633),
	value: Potions.GreatRagePotion,
	showWhen: player => player.getClass() == Class.ClassWarrior || foreverRageDruid(player),
};
export const RagePotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(5631),
	value: Potions.RagePotion,
	showWhen: player => player.getClass() == Class.ClassWarrior || foreverRageDruid(player),
};

export const FrenzyPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(250940),
	value: Potions.FrenzyPotion,
};
export const SpellblastingPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(250934),
	value: Potions.SpellblastingPotion,
};

export const MagicResistancePotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(9036),
	value: Potions.MagicResistancePotion,
};
// TODO: Not yet implemented in the back-end. Missing school shields and shields don't actually absorb damage right now
// export const GreaterArcaneProtectionPotion: ConsumableInputConfig<Potions> = {
// 	actionId: () => ActionId.fromItemId(13461),
// 	value: Potions.GreaterArcaneProtectionPotion,
// };
// export const GreaterFireProtectionPotion: ConsumableInputConfig<Potions> = {
// 	actionId: () => ActionId.fromItemId(13457),
// 	value: Potions.GreaterFireProtectionPotion,
// };
// export const GreaterFrostProtectionPotion: ConsumableInputConfig<Potions> = {
// 	actionId: () => ActionId.fromItemId(13456),
// 	value: Potions.GreaterFrostProtectionPotion,
// };
// export const GreaterHolyProtectionPotion: ConsumableInputConfig<Potions> = {
// 	actionId: () => ActionId.fromItemId(13460),
// 	value: Potions.GreaterHolyProtectionPotion,
// };
// export const GreaterNatureProtectionPotion: ConsumableInputConfig<Potions> = {
// 	actionId: () => ActionId.fromItemId(13458),
// 	value: Potions.GreaterNatureProtectionPotion,
// };
// export const GreaterShadowProtectionPotion: ConsumableInputConfig<Potions> = {
// 	actionId: () => ActionId.fromItemId(13459),
// 	value: Potions.GreaterShadowProtectionPotion,
// };

export const GreaterStoneshieldPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(13455),
	value: Potions.GreaterStoneshieldPotion,
};
export const LesserStoneshieldPotion: ConsumableInputConfig<Potions> = {
	actionId: () => ActionId.fromItemId(4623),
	value: Potions.LesserStoneshieldPotion,
};

export const POTIONS_CONFIG: ConsumableStatOption<Potions>[] = [
	{ config: MajorHealingPotion, stats: [Stat.StatArmor] },
	{ config: SuperiorHealingPotion, stats: [Stat.StatArmor] },
	{ config: GreaterHealingPotion, stats: [Stat.StatArmor] },
	{ config: notSimulated('defaultPotion', 282011, Potions.RestoredHealingPotion), stats: [Stat.StatArmor] },
	{ config: notSimulated('defaultPotion', 247242, Potions.SuperiorDiscoloredHealingPotion), stats: [Stat.StatArmor] },
	{ config: notSimulated('defaultPotion', 247241, Potions.GreaterDiscoloredHealingPotion), stats: [Stat.StatArmor] },
	{ config: notSimulated('defaultPotion', 247240, Potions.DiscoloredHealingPotion), stats: [Stat.StatArmor] },
	{ config: notSimulated('defaultPotion', 247239, Potions.LesserDiscoloredHealingPotion), stats: [Stat.StatArmor] },
	{ config: notSimulated('defaultPotion', 4596, Potions.MinorDiscoloredHealingPotion), stats: [Stat.StatArmor] },

	{ config: MajorManaPotion, stats: [Stat.StatIntellect] },
	{ config: SuperiorManaPotion, stats: [Stat.StatIntellect] },
	{ config: GreaterManaPotion, stats: [Stat.StatIntellect] },
	{ config: ManaPotion, stats: [Stat.StatIntellect] },
	{ config: notSimulated('defaultPotion', 282013, Potions.RestoredManaPotion), stats: [Stat.StatIntellect] },
	{ config: notSimulated('defaultPotion', 274935, Potions.TessasTonic), stats: [Stat.StatIntellect, Stat.StatArmor] },

	{ config: consumable(250943, Potions.MajorFrenzyPotion), stats: [Stat.StatAttackPower] },
	{ config: consumable(250942, Potions.SuperiorFrenzyPotion), stats: [Stat.StatAttackPower] },
	{ config: consumable(250941, Potions.GreaterFrenzyPotion), stats: [Stat.StatAttackPower] },
	{ config: FrenzyPotion, stats: [Stat.StatAttackPower] },
	{ config: consumable(250939, Potions.LesserFrenzyPotion), stats: [Stat.StatAttackPower] },
	{ config: consumable(250938, Potions.MinorFrenzyPotion), stats: [Stat.StatAttackPower] },
	{ config: notSimulated('defaultPotion', 250955, Potions.PotionOfBeastSlaying), stats: [Stat.StatAttackPower] },

	{ config: consumable(250937, Potions.MajorSpellblastingPotion), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: consumable(250936, Potions.SuperiorSpellblastingPotion), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: consumable(250935, Potions.GreaterSpellblastingPotion), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: SpellblastingPotion, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: consumable(250933, Potions.LesserSpellblastingPotion), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: consumable(250932, Potions.MinorSpellblastingPotion), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: notSimulated('defaultPotion', 250954, Potions.PotionOfElementalPurging), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },

	{ config: notSimulated('defaultPotion', 250949, Potions.MajorMendersPotion), stats: [Stat.StatHealingPower] },
	{ config: notSimulated('defaultPotion', 250948, Potions.SuperiorMendersPotion), stats: [Stat.StatHealingPower] },
	{ config: notSimulated('defaultPotion', 250947, Potions.GreaterMendersPotion), stats: [Stat.StatHealingPower] },
	{ config: notSimulated('defaultPotion', 250946, Potions.MendersPotion), stats: [Stat.StatHealingPower] },
	{ config: notSimulated('defaultPotion', 250945, Potions.LesserMendersPotion), stats: [Stat.StatHealingPower] },
	{ config: notSimulated('defaultPotion', 250944, Potions.MinorMendersPotion), stats: [Stat.StatHealingPower] },

	{ config: consumable(250953, Potions.DragonfirePotion), stats: [] },
	{ config: consumable(250951, Potions.CausticSmogPotion), stats: [] },

	{ config: MightRagePotion, stats: [] },
	{ config: GreatRagePotion, stats: [] },
	{ config: RagePotion, stats: [] },

	// { config: MagicResistancePotion, stats: [] },
	{ config: GreaterStoneshieldPotion, stats: [Stat.StatArmor] },
	{ config: LesserStoneshieldPotion, stats: [Stat.StatArmor] },
];

export const makePotionsInput = makeConsumeInputFactory({ consumesFieldName: 'defaultPotion' });

///////////////////////////////////////////////////////////////////////////
//                                 SPELL DAMAGE CONSUMES
///////////////////////////////////////////////////////////////////////////

// Arcane
export const GreaterArcaneElixir: ConsumableInputConfig<SpellPowerBuff> = {
	actionId: () => ActionId.fromItemId(13454),
	value: SpellPowerBuff.GreaterArcaneElixir,
};
export const ArcaneElixir: ConsumableInputConfig<SpellPowerBuff> = {
	actionId: () => ActionId.fromItemId(9155),
	value: SpellPowerBuff.ArcaneElixir,
};

export const LesserArcaneElixir: ConsumableInputConfig<SpellPowerBuff> = {
	actionId: () => ActionId.fromItemId(250342),
	value: SpellPowerBuff.LesserArcaneElixir,
};

export const SPELL_POWER_CONFIG: ConsumableStatOption<SpellPowerBuff>[] = [
	{ config: GreaterArcaneElixir, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: ArcaneElixir, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: LesserArcaneElixir, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: consumable(247754, SpellPowerBuff.MinorArcaneElixir), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
];

export const makeSpellPowerConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'spellPowerBuff' });

// Fire
// Original lvl 40 not obtainable in Phase 3
export const ElixirOfGreaterFirepower: ConsumableInputConfig<FirePowerBuff> = {
	actionId: () => ActionId.fromItemId(21546),
	value: FirePowerBuff.ElixirOfGreaterFirepower,
};
export const ElixirOfFirepower: ConsumableInputConfig<FirePowerBuff> = {
	actionId: () => ActionId.fromItemId(6373),
	value: FirePowerBuff.ElixirOfFirepower,
};

export const FIRE_POWER_CONFIG: ConsumableStatOption<FirePowerBuff>[] = [{ config: ElixirOfFirepower, stats: [Stat.StatFirePower] }];

export const makeFirePowerConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'firePowerBuff' });

// Holy
//
// Forever made the Elixir of Greater Firepower the Elixir of Holy Power (+40 Holy instead of Fire).
// It still lives in the fire elixir field, so picking it clears the Elixir of Firepower.
export const HOLY_POWER_CONFIG: ConsumableStatOption<FirePowerBuff>[] = [{ config: ElixirOfGreaterFirepower, stats: [Stat.StatHolyPower, Stat.StatFirePower] }];

export const makeHolyPowerConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'firePowerBuff' });

// Nature
export const NATURE_POWER_CONFIG: ConsumableStatOption<NaturePowerBuff>[] = [
	{ config: consumable(250343, NaturePowerBuff.ElixirOfNaturePower), stats: [Stat.StatNaturePower, Stat.StatSpellPower] },
];

export const makeNaturePowerConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'naturePowerBuff' });

// Healing
export const HEALING_POWER_CONFIG: ConsumableStatOption<HealingPowerBuff>[] = [
	{ config: consumable(250333, HealingPowerBuff.GreaterClericsElixir), stats: [Stat.StatHealingPower] },
	{ config: consumable(250332, HealingPowerBuff.ClericsElixir), stats: [Stat.StatHealingPower] },
	{ config: consumable(250331, HealingPowerBuff.LesserClericsElixir), stats: [Stat.StatHealingPower] },
	{ config: consumable(250330, HealingPowerBuff.MinorClericsElixir), stats: [Stat.StatHealingPower] },
];

export const makeHealingPowerConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'healingPowerBuff' });

// Frost
export const ElixirOfFrostPower: ConsumableInputConfig<FrostPowerBuff> = {
	actionId: () => ActionId.fromItemId(17708),
	value: FrostPowerBuff.ElixirOfFrostPower,
};

export const FROST_POWER_CONFIG: ConsumableStatOption<FrostPowerBuff>[] = [{ config: ElixirOfFrostPower, stats: [Stat.StatFrostPower] }];

export const makeFrostPowerConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'frostPowerBuff' });

// Shadow
export const ElixirOfShadowPower: ConsumableInputConfig<ShadowPowerBuff> = {
	actionId: () => ActionId.fromItemId(9264),
	value: ShadowPowerBuff.ElixirOfShadowPower,
};

export const SHADOW_POWER_CONFIG: ConsumableStatOption<ShadowPowerBuff>[] = [{ config: ElixirOfShadowPower, stats: [Stat.StatShadowPower] }];

export const makeShadowPowerConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'shadowPowerBuff' });

// MP5
export const MagebloodPotion: ConsumableInputConfig<ManaRegenElixir> = {
	actionId: () => ActionId.fromItemId(20007),
	value: ManaRegenElixir.MagebloodPotion,
};

export const LesserMagebloodElixir: ConsumableInputConfig<ManaRegenElixir> = {
	actionId: () => ActionId.fromItemId(250340),
	value: ManaRegenElixir.LesserMagebloodElixir,
};

export const MP5_CONFIG: ConsumableStatOption<ManaRegenElixir>[] = [
	{ config: consumable(250341, ManaRegenElixir.GreaterMagebloodElixir), stats: [Stat.StatMP5] },
	{ config: MagebloodPotion, stats: [Stat.StatMP5] },
	{ config: consumable(250336, ManaRegenElixir.ElixirOfWickedRegeneration), stats: [Stat.StatMP5] },
	{ config: LesserMagebloodElixir, stats: [Stat.StatMP5] },
	{ config: consumable(250339, ManaRegenElixir.MinorMagebloodElixir), stats: [Stat.StatMP5] },
];

export const makeMp5ConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'manaRegenElixir' });

// Intellect
export const ElixirOfWisdom: ConsumableInputConfig<IntellectElixir> = {
	actionId: () => ActionId.fromItemId(3383),
	value: IntellectElixir.ElixirOfWisdom,
};
export const ElixirOfLesserIntellect: ConsumableInputConfig<IntellectElixir> = {
	actionId: () => ActionId.fromItemId(250353),
	value: IntellectElixir.ElixirOfLesserIntellect,
};

export const INTELLECT_CONFIG: ConsumableStatOption<IntellectElixir>[] = [
	{ config: consumable(250337, IntellectElixir.ElixirOfTheOwl), stats: [Stat.StatIntellect] },
	{ config: consumable(9179, IntellectElixir.ElixirOfGreaterIntellect), stats: [Stat.StatIntellect] },
	{ config: consumable(250354, IntellectElixir.ElixirOfIntellect), stats: [Stat.StatIntellect] },
	{ config: ElixirOfWisdom, stats: [Stat.StatIntellect] },
	{ config: ElixirOfLesserIntellect, stats: [Stat.StatIntellect] },
	{ config: notSimulated('intellectElixir', 277493, IntellectElixir.ScrollOfCatFamiliar), stats: [Stat.StatIntellect] },
	{ config: notSimulated('intellectElixir', 277483, IntellectElixir.ScrollOfFrogFamiliar), stats: [Stat.StatIntellect] },
	{ config: notSimulated('intellectElixir', 275069, IntellectElixir.ScrollOfRatFamiliar), stats: [Stat.StatIntellect] },
];

// Spirit
export const SPIRIT_CONFIG: ConsumableStatOption<SpiritElixir>[] = [
	{ config: consumable(250348, SpiritElixir.ElixirOfTheWhale), stats: [Stat.StatSpirit] },
	{ config: consumable(250338, SpiritElixir.ElixirOfSages), stats: [Stat.StatSpirit] },
	{ config: consumable(250347, SpiritElixir.ElixirOfGreaterSpirit), stats: [Stat.StatSpirit] },
	{ config: consumable(250346, SpiritElixir.ElixirOfSpirit), stats: [Stat.StatSpirit] },
	{ config: consumable(250345, SpiritElixir.ElixirOfLesserSpirit), stats: [Stat.StatSpirit] },
	{ config: consumable(250344, SpiritElixir.ElixirOfMinorSpirit), stats: [Stat.StatSpirit] },
];

export const makeIntellectConsumeInput = makeConsumeInputFactory({ consumesFieldName: 'intellectElixir' });

///////////////////////////////////////////////////////////////////////////
//                                 SCROLLS
///////////////////////////////////////////////////////////////////////////

// The Scrolls of Agility, Strength and Protection are choices in the elixir slot of their stat.
// The Scrolls of Stamina, Intellect and Spirit are raid buffs in the sim, because it compares
// them with Fortitude, Arcane Intellect and Divine Spirit.
//
// We still show each of those three scrolls in one slot with its stat's elixirs, like the other
// scrolls. The slot's value is the elixir, or SCROLL_VALUE for the scroll. Picking one clears the
// other, because a scroll and an elixir of the same stat don't stack.
export const SCROLL_VALUE = 1000;

export interface ScrollSlotArgs {
	scrollId: number;
	scrollField: 'scrollOfStamina' | 'scrollOfIntellect' | 'scrollOfSpirit';
	showScroll: boolean;
	// The stat's elixirs and the Consumes field that holds them, when it has any (Intellect and
	// Spirit do).
	elixirs?: ConsumableStatOption<number>[];
	elixirField?: 'intellectElixir' | 'spiritElixir';
}

export function makeScrollSlotInput(args: ScrollSlotArgs): InputHelpers.TypedIconEnumPickerConfig<Player<any>, number> {
	const elixirValues = (args.elixirs ?? []).map(option => ({
		actionId: option.config.actionId,
		value: option.config.value as number,
		showWhen: (player: Player<any>) => !option.config.showWhen || option.config.showWhen(player),
	}));
	const scrollValues = args.showScroll ? [{ actionId: () => ActionId.fromItemId(args.scrollId), value: SCROLL_VALUE }] : [];

	return {
		type: 'iconEnum',
		numColumns: 4,
		values: [{ value: 0 } as IconEnumValueConfig<Player<any>, number>, ...elixirValues, ...scrollValues],
		equals: (a: number, b: number) => a == b,
		zeroValue: 0,
		changedEvent: (player: Player<any>) =>
			TypedEvent.onAny([player.consumesChangeEmitter, player.getRaid()!.buffsChangeEmitter, player.sim.rulesetChangeEmitter]),
		getValue: (player: Player<any>) => {
			const elixir = args.elixirField ? player.getConsumes()[args.elixirField] : 0;
			if (elixir) return elixir;
			return player.getRaid()!.getBuffs()[args.scrollField] ? SCROLL_VALUE : 0;
		},
		setValue: (eventID: EventID, player: Player<any>, newValue: number) => {
			TypedEvent.freezeAllAndDo(() => {
				if (args.elixirField) {
					const consumes = player.getConsumes();
					(consumes[args.elixirField] as number) = newValue == SCROLL_VALUE ? 0 : newValue;
					player.setConsumes(eventID, consumes);
				}
				const buffs = player.getRaid()!.getBuffs();
				buffs[args.scrollField] = newValue == SCROLL_VALUE;
				player.getRaid()!.setBuffs(eventID, buffs);
			});
		},
	};
}

///////////////////////////////////////////////////////////////////////////
//                                 Weapon Imbues
///////////////////////////////////////////////////////////////////////////

// Other Imbues

// Wizard Oils
export const BrilliantWizardOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(20749),
		value: WeaponImbue.BrilliantWizardOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};
export const WizardOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(20750),
		value: WeaponImbue.WizardOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};
export const LesserWizardOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(20746),
		value: WeaponImbue.LesserWizardOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};
export const MinorWizardOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(20744),
		value: WeaponImbue.MinorWizardOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};
export const BlessedWizardOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(23123),
		value: WeaponImbue.BlessedWizardOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};

// Mana Oils
// Original lvl 45 but not obtainable in Phase 3
export const BrilliantManaOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(20748),
		value: WeaponImbue.BrilliantManaOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};
export const LesserManaOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(20747),
		value: WeaponImbue.LesserManaOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};
export const MinorManaOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(20745),
		value: WeaponImbue.MinorManaOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};

// Sharpening Stones
export const ConsecratedSharpeningStone = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(23122),
		value: WeaponImbue.ConsecratedSharpeningStone,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return !weapon || isWeapon(weapon.item.weaponType);
		},
	};
};
// A cat fights with its paws, so its weapon takes no stone or oil, except under Forever, where
// "Weapon enchantments and procs now all work while shapeshifted, including effects like
// weightstones" (Blizzard's World of Warcraft: Forever class deep dive, Druid).
const weaponImbuesWork = (player: Player<any>) => !player.isSpec(Spec.SpecFeralDruid) || player.sim.getRuleset() === Ruleset.RulesetForever;

export const ElementalSharpeningStone = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(18262),
		value: WeaponImbue.ElementalSharpeningStone,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return (!weapon || isWeapon(weapon.item.weaponType)) && weaponImbuesWork(player);
		},
	};
};
export const DenseSharpeningStone = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(12404),
		value: WeaponImbue.DenseSharpeningStone,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return (!weapon || isSharpWeaponType(weapon.item.weaponType)) && weaponImbuesWork(player);
		},
	};
};
export const SolidSharpeningStone = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(7964),
		value: WeaponImbue.SolidSharpeningStone,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return (!weapon || isSharpWeaponType(weapon.item.weaponType)) && weaponImbuesWork(player);
		},
	};
};

// Weightstones
export const DenseWeightstone = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(12643),
		value: WeaponImbue.DenseWeightstone,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return (!weapon || isBluntWeaponType(weapon.item.weaponType)) && weaponImbuesWork(player);
		},
	};
};
export const SolidWeightstone = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(7965),
		value: WeaponImbue.SolidWeightstone,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return (!weapon || isBluntWeaponType(weapon.item.weaponType)) && weaponImbuesWork(player);
		},
	};
};

// Spell Oils
export const ShadowOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(3824),
		value: WeaponImbue.ShadowOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return (!weapon || isWeapon(weapon.item.weaponType)) && weaponImbuesWork(player);
		},
	};
};
export const FrostOil = (slot: ItemSlot): ConsumableInputConfig<WeaponImbue> => {
	return {
		actionId: () => ActionId.fromItemId(3829),
		value: WeaponImbue.FrostOil,
		showWhen: player => {
			const weapon = player.getEquippedItem(slot);
			return (!weapon || isWeapon(weapon.item.weaponType)) && weaponImbuesWork(player);
		},
	};
};

const ROGUE_IMBUES: ConsumableStatOption<WeaponImbue>[] = [
	{ config: InstantPoisonWeaponImbue, stats: [] },
	{ config: DeadlyPoisonWeaponImbue, stats: [] },
	{ config: WoundPoisonWeaponImbue, stats: [] },
];

// Forever's imbue scrolls go on one weapon type each, a staff, a dagger or a sword.
const scrollImbue = (slot: ItemSlot, itemId: number, value: WeaponImbue, weaponType: WeaponType): ConsumableInputConfig<WeaponImbue> =>
	notSimulated(['mainHandImbue', 'offHandImbue'], itemId, value, player => player.getEquippedItem(slot)?.item.weaponType == weaponType);

const SCROLL_IMBUES = (slot: ItemSlot): ConsumableStatOption<WeaponImbue>[] => {
	const staff = (itemId: number, value: WeaponImbue) => scrollImbue(slot, itemId, value, WeaponType.WeaponTypeStaff);
	const dagger = (itemId: number, value: WeaponImbue) => scrollImbue(slot, itemId, value, WeaponType.WeaponTypeDagger);
	return [
		{ config: staff(277500, WeaponImbue.ScrollOfImbueGreaterFlame), stats: [Stat.StatFirePower] },
		{ config: staff(277497, WeaponImbue.ScrollOfImbueFlame), stats: [Stat.StatFirePower] },
		{ config: staff(274947, WeaponImbue.ScrollOfImbueLesserFlame), stats: [Stat.StatFirePower] },
		{ config: staff(277503, WeaponImbue.ScrollOfImbueSpellbreak), stats: [Stat.StatFirePower] },
		{ config: staff(277501, WeaponImbue.ScrollOfImbueGreaterFrost), stats: [Stat.StatFrostPower] },
		{ config: staff(277485, WeaponImbue.ScrollOfImbueFrost), stats: [Stat.StatFrostPower] },
		{ config: staff(277502, WeaponImbue.ScrollOfImbuePrecision), stats: [Stat.StatSpellCrit] },
		{ config: staff(277494, WeaponImbue.ScrollOfImbueAccuracy), stats: [Stat.StatSpellHit] },
		{ config: staff(277487, WeaponImbue.ScrollOfImbueBaleflame), stats: [Stat.StatFirePower] },
		{ config: staff(277496, WeaponImbue.ScrollOfImbueBalefrost), stats: [Stat.StatFrostPower] },
		{ config: staff(277486, WeaponImbue.ScrollOfImbueStriking), stats: [Stat.StatSpellPower] },
		{ config: staff(277495, WeaponImbue.ScrollOfImbueQuickening), stats: [Stat.StatSpellPower] },
		{ config: dagger(277498, WeaponImbue.ScrollOfImbueManablade), stats: [Stat.StatMP5] },
		{ config: dagger(277488, WeaponImbue.ScrollOfImbueIceknife), stats: [] },
		{ config: dagger(275067, WeaponImbue.ScrollOfImbueChillknife), stats: [] },
		{ config: scrollImbue(slot, 277489, WeaponImbue.ScrollOfImbueSpark, WeaponType.WeaponTypeSword), stats: [Stat.StatFirePower] },
	];
};

const CONSUMABLES_IMBUES = (slot: ItemSlot): ConsumableStatOption<WeaponImbue>[] => [
	{ config: BrilliantWizardOil(slot), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: WizardOil(slot), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: LesserWizardOil(slot), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: MinorWizardOil(slot), stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
	{ config: BlessedWizardOil(slot), stats: [Stat.StatHealingPower, Stat.StatSpellPower, Stat.StatSpellDamage] },

	{ config: BrilliantManaOil(slot), stats: [Stat.StatMP5, Stat.StatHealingPower] },
	{ config: LesserManaOil(slot), stats: [Stat.StatMP5] },
	{ config: MinorManaOil(slot), stats: [Stat.StatMP5] },

	{ config: ConsecratedSharpeningStone(slot), stats: [Stat.StatAttackPower] },
	{ config: ElementalSharpeningStone(slot), stats: [Stat.StatAttackPower] },
	{ config: DenseSharpeningStone(slot), stats: [Stat.StatAttackPower] },
	{ config: SolidSharpeningStone(slot), stats: [Stat.StatAttackPower] },

	{ config: DenseWeightstone(slot), stats: [Stat.StatAttackPower] },
	{ config: SolidWeightstone(slot), stats: [Stat.StatAttackPower] },

	{ config: ShadowOil(slot), stats: [Stat.StatAttackPower] },
	{ config: FrostOil(slot), stats: [Stat.StatAttackPower] },
];

export const WEAPON_IMBUES_OH_CONFIG: ConsumableStatOption<WeaponImbue>[] = [
	...ROGUE_IMBUES,
	...CONSUMABLES_IMBUES(ItemSlot.ItemSlotOffHand),
	...SCROLL_IMBUES(ItemSlot.ItemSlotOffHand),
];

export const WEAPON_IMBUES_MH_CONFIG: ConsumableStatOption<WeaponImbue>[] = [
	...ROGUE_IMBUES,
	...CONSUMABLES_IMBUES(ItemSlot.ItemSlotMainHand),
	...SCROLL_IMBUES(ItemSlot.ItemSlotMainHand),
];

export const makeMainHandImbuesInput = makeConsumeInputFactory({
	consumesFieldName: 'mainHandImbue',
	showWhen: player => !!player.getGear().getEquippedItem(ItemSlot.ItemSlotMainHand),
});
export const makeOffHandImbuesInput = makeConsumeInputFactory({
	consumesFieldName: 'offHandImbue',
	showWhen: player => !!player.getGear().getEquippedItem(ItemSlot.ItemSlotOffHand),
});
