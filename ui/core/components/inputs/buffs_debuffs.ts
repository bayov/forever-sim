import { Player } from '../../player';
import { Ruleset } from '../../proto/api';
import {
	Class,
	Debuffs,
	Faction,
	IndividualBuffs,
	RaidBuffs,
	SaygesFortune,
	Spec,
	Stat,
	SunderRamp,
	TotemWeaponBuff,
	TristateEffect,
} from '../../proto/common';
import { ActionId } from '../../proto_utils/action_id';
import { EventID, TypedEvent } from '../../typed_event';
import {
	makeBooleanDebuffInput,
	makeBooleanIndividualBuffInput,
	makeBooleanRaidBuffInput,
	makeEnumIndividualBuffInput,
	makeMultistateIndividualBuffInput,
	makeMultistatePartyBuffInput,
	makeMultistateRaidBuffInput,
	makeTristateDebuffInput,
	makeTristateIndividualBuffInput,
	makeTristateRaidBuffInput,
	withLabel,
} from '../icon_inputs';
import { DebuffToggleField, ExclusiveDebuffRowConfig, ExclusiveIconRowConfig, isDebuffOn, setDebuffOn } from '../exclusive_debuff_row';
import { IconPicker, IconPickerConfig, IconPickerDirection } from '../icon_picker';
import * as InputHelpers from '../input_helpers';
import { ItemStatOption, PickerStatOptions } from './stat_options';

///////////////////////////////////////////////////////////////////////////
//                                 RAID BUFFS
///////////////////////////////////////////////////////////////////////////

const notForever = (player: Player<any>) => player.sim.getRuleset() !== Ruleset.RulesetForever;
const isForever = (player: Player<any>) => !notForever(player);

// The Classic one of two icons on the same field, where Forever shows a plain on or off icon in
// its place, like Battle Shout without its improved state. When we hide it under Forever, we
// keep the value for the Forever icon.
function classicTwin<T extends object>(config: T): T {
	(config as Pick<IconPickerConfig<Player<any>, unknown>, 'keepValueWhenHidden'>).keepValueWhenHidden = isForever;
	return config;
}

// The Forever one of the two. When we hide it outside Forever, we keep the value for the
// Classic icon.
function foreverTwin<T extends object>(config: T): T {
	(config as Pick<IconPickerConfig<Player<any>, unknown>, 'keepValueWhenHidden'>).keepValueWhenHidden = notForever;
	return config;
}

export const AllStatsBuff = classicTwin(
	withLabel(
		makeTristateRaidBuffInput({
			actionId: () => ActionId.fromSpellId(9885),
			impId: ActionId.fromSpellId(17055),
			fieldName: 'giftOfTheWild',
			showWhen: notForever,
		}),
		'Mark of the Wild',
	),
);

// Forever has no Improved Mark of the Wild, so it's plain on or off there.
export const AllStatsBuffForever = withLabel(makeForeverPlainBuffInput(9885, 'giftOfTheWild'), 'Mark of the Wild');

// Separate Strength buffs allow us to use a boolean pickers for Horde specifically
export const BlessingOfKings = withLabel(
	makeBooleanIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(20217),
		fieldName: 'blessingOfKings',
		showWhen: player => player.hasFactionBuffs(Faction.Alliance),
	}),
	'Blessing of Kings',
);

export const ArmorBuff = withLabel(
	makeTristateRaidBuffInput({
		actionId: () => ActionId.fromSpellId(10293),
		impId: ActionId.fromSpellId(20142),
		showWhen: player => player.hasFactionBuffs(Faction.Alliance),
		fieldName: 'devotionAura',
	}),
	'Devotion Aura',
);

export const PhysDamReductionBuff = withLabel(
	makeTristateRaidBuffInput({
		actionId: () => ActionId.fromSpellId(10408),
		impId: ActionId.fromSpellId(16293),
		showWhen: player => player.hasFactionBuffs(Faction.Horde),
		fieldName: 'stoneskinTotem',
	}),
	'Stoneskin',
);

//export const DamageReductionPercentBuff = withLabel(
//	makeBooleanIndividualBuffInput({
//		actionId: player =>
//			player.getMatchingSpellActionId([
//				{ id: 20911, minLevel: 30, maxLevel: 39 },
//				{ id: 20912, minLevel: 40, maxLevel: 49 },
//				{ id: 20913, minLevel: 50, maxLevel: 59 },
//				{ id: 20914, minLevel: 60 },
//			]),
//		showWhen: player => player.hasFactionBuffs(Faction.Alliance),
//		fieldName: 'blessingOfSanctuary',
//	}),
//	'Blessing of Sanctuary',
//);

type ExclusiveBuffField =
	| 'leaderOfThePack'
	| 'moonkinAura'
	| 'shadowProtection'
	| 'shadowResistanceAura'
	| 'natureResistanceTotem'
	| 'aspectOfTheWild'
	| 'fireResistanceAura'
	| 'fireResistanceTotem'
	| 'frostResistanceAura'
	| 'frostResistanceTotem';

// A buff that doesn't stack with another, like the two resistance buffs of a school, so turning
// one on turns the other off. When exclusiveWhen says they stack after all, each works on its own.
function makeExclusiveBuff(
	spellId: number,
	fieldName: ExclusiveBuffField,
	other: ExclusiveBuffField,
	faction?: Faction,
	exclusiveWhen: (player: Player<any>) => boolean = () => true,
) {
	return InputHelpers.makeBooleanIconInput<any, RaidBuffs, Player<any>>(
		{
			getModObject: (player: Player<any>) => player,
			showWhen: (player: Player<any>) => !faction || player.hasFactionBuffs(faction),
			getValue: (player: Player<any>) => player.getRaid()!.getBuffs(),
			setValue: (eventID: EventID, player: Player<any>, newVal: RaidBuffs) => player.getRaid()!.setBuffs(eventID, newVal),
			changeEmitter: (player: Player<any>) =>
				TypedEvent.onAny([player.getRaid()!.buffsChangeEmitter, player.raceChangeEmitter, player.sim.rulesetChangeEmitter]),
			setFieldValue: (eventID: EventID, player: Player<any>, newValue: boolean) => {
				const buffs = player.getRaid()!.getBuffs();
				buffs[fieldName] = newValue;
				if (newValue && exclusiveWhen(player)) buffs[other] = false;
				player.getRaid()!.setBuffs(eventID, buffs);
			},
		},
		() => ActionId.fromSpellId(spellId),
		fieldName,
	);
}

export const ShadowResistanceBuffs: ExclusiveIconRowConfig = {
	options: [makeExclusiveBuff(10958, 'shadowProtection', 'shadowResistanceAura'), makeExclusiveBuff(19896, 'shadowResistanceAura', 'shadowProtection')],
};

export const NatureResistanceBuffs: ExclusiveIconRowConfig = {
	options: [
		makeExclusiveBuff(10601, 'natureResistanceTotem', 'aspectOfTheWild', Faction.Horde),
		makeExclusiveBuff(20190, 'aspectOfTheWild', 'natureResistanceTotem'),
	],
};

export const FireResistanceBuffs: ExclusiveIconRowConfig = {
	options: [
		makeExclusiveBuff(19900, 'fireResistanceAura', 'fireResistanceTotem', Faction.Alliance),
		makeExclusiveBuff(10538, 'fireResistanceTotem', 'fireResistanceAura', Faction.Horde),
	],
};

export const FrostResistanceBuffs: ExclusiveIconRowConfig = {
	options: [
		makeExclusiveBuff(19898, 'frostResistanceAura', 'frostResistanceTotem', Faction.Alliance),
		makeExclusiveBuff(10479, 'frostResistanceTotem', 'frostResistanceAura', Faction.Horde),
	],
};

// The Scrolls of Stamina, Intellect and Spirit are with the consumables, see ScrollOfStamina.
export const StaminaBuff = classicTwin(
	withLabel(
		makeTristateRaidBuffInput({
			actionId: () => ActionId.fromSpellId(10938),
			impId: ActionId.fromSpellId(14767),
			fieldName: 'powerWordFortitude',
			showWhen: notForever,
		}),
		'Power Word: Fortitude',
	),
);

// Forever has no Improved Power Word: Fortitude, but its 30% is baseline, so it's plain on or
// off there.
export const StaminaBuffForever = withLabel(makeForeverPlainBuffInput(10938, 'powerWordFortitude'), 'Power Word: Fortitude');

export const BloodPactBuff = classicTwin(
	withLabel(
		makeTristateRaidBuffInput({
			actionId: () => ActionId.fromSpellId(11767),
			impId: ActionId.fromSpellId(18696),
			fieldName: 'bloodPact',
			showWhen: player => player.sim.getRuleset() !== Ruleset.RulesetForever,
		}),
		'Blood Pact',
	),
);

export const BlessingOfMight = classicTwin(
	withLabel(
		makeTristateIndividualBuffInput({
			actionId: () => ActionId.fromSpellId(25291),
			impId: ActionId.fromSpellId(20048),
			fieldName: 'blessingOfMight',
			showWhen: player => player.hasFactionBuffs(Faction.Alliance) && notForever(player),
		}),
		'Blessing of Might',
	),
);

export const StrengthBuffHorde = classicTwin(
	withLabel(
		makeTristateRaidBuffInput({
			actionId: () => ActionId.fromSpellId(25361),
			impId: ActionId.fromSpellId(16295),
			fieldName: 'strengthOfEarthTotem',
			showWhen: player => player.hasFactionBuffs(Faction.Horde) && player.sim.getRuleset() !== Ruleset.RulesetForever,
		}),
		'Strength',
	),
);

export const GraceOfAir = classicTwin(
	withLabel(
		makeTristateRaidBuffInput({
			actionId: () => ActionId.fromSpellId(25359),
			impId: ActionId.fromSpellId(16295),
			fieldName: 'graceOfAirTotem',
			showWhen: player => player.hasFactionBuffs(Faction.Horde) && player.sim.getRuleset() !== Ruleset.RulesetForever,
		}),
		'Agility',
	),
);

// Some improved buffs are not in Forever's trees, so under Forever we show these buffs as on or
// off. An improved value from an older saved setup counts as on, and the sim treats it as the
// regular buff.
//
// The improved Strength of Earth and Grace of Air come from Enhancing Totems, which is gone.
// Forever's Improved Imp no longer raises Blood Pact. Improved Battle Shout is out of the Fury
// tree.
function makeForeverPlainBuffInput(
	spellId: number,
	fieldName: 'giftOfTheWild' | 'powerWordFortitude' | 'strengthOfEarthTotem' | 'graceOfAirTotem' | 'bloodPact' | 'battleShout',
	showWhen: (player: Player<any>) => boolean = () => true,
) {
	return foreverTwin(
		InputHelpers.makeBooleanIconInput<any, RaidBuffs, Player<any>>(
			{
				getModObject: (player: Player<any>) => player,
				showWhen: (player: Player<any>) => showWhen(player) && isForever(player),
				getValue: (player: Player<any>) => player.getRaid()!.getBuffs(),
				setValue: (eventID: EventID, player: Player<any>, newVal: RaidBuffs) => player.getRaid()!.setBuffs(eventID, newVal),
				changeEmitter: (player: Player<any>) =>
					TypedEvent.onAny([player.getRaid()!.buffsChangeEmitter, player.raceChangeEmitter, player.sim.rulesetChangeEmitter]),
				getFieldValue: (player: Player<any>) => player.getRaid()!.getBuffs()[fieldName] !== TristateEffect.TristateEffectMissing,
				setFieldValue: (eventID: EventID, player: Player<any>, newValue: boolean) => {
					const buffs = player.getRaid()!.getBuffs();
					buffs[fieldName] = newValue ? TristateEffect.TristateEffectRegular : TristateEffect.TristateEffectMissing;
					player.getRaid()!.setBuffs(eventID, buffs);
				},
			},
			() => ActionId.fromSpellId(spellId),
			fieldName,
		),
	);
}

const isHorde = (player: Player<any>) => player.hasFactionBuffs(Faction.Horde);

export const StrengthBuffHordeForever = withLabel(makeForeverPlainBuffInput(25361, 'strengthOfEarthTotem', isHorde), 'Strength');

export const BloodPactBuffForever = withLabel(makeForeverPlainBuffInput(11767, 'bloodPact'), 'Blood Pact');

export const GraceOfAirForever = withLabel(makeForeverPlainBuffInput(25359, 'graceOfAirTotem', isHorde), 'Agility');

// The same for a blessing, which is a buff on us alone. Forever has no Improved Blessing of
// Might or Improved Blessing of Wisdom any more.
function makeForeverPlainBlessingInput(spellId: number, fieldName: 'blessingOfMight' | 'blessingOfWisdom') {
	return foreverTwin(
		InputHelpers.makeBooleanIconInput<any, IndividualBuffs, Player<any>>(
			{
				getModObject: (player: Player<any>) => player,
				showWhen: (player: Player<any>) => player.hasFactionBuffs(Faction.Alliance) && isForever(player),
				getValue: (player: Player<any>) => player.getBuffs(),
				setValue: (eventID: EventID, player: Player<any>, newVal: IndividualBuffs) => player.setBuffs(eventID, newVal),
				changeEmitter: (player: Player<any>) =>
					TypedEvent.onAny([player.buffsChangeEmitter, player.raceChangeEmitter, player.sim.rulesetChangeEmitter]),
				getFieldValue: (player: Player<any>) => player.getBuffs()[fieldName] !== TristateEffect.TristateEffectMissing,
				setFieldValue: (eventID: EventID, player: Player<any>, newValue: boolean) => {
					const buffs = player.getBuffs();
					buffs[fieldName] = newValue ? TristateEffect.TristateEffectRegular : TristateEffect.TristateEffectMissing;
					player.setBuffs(eventID, buffs);
				},
			},
			() => ActionId.fromSpellId(spellId),
			fieldName,
		),
	);
}

export const BlessingOfMightForever = withLabel(makeForeverPlainBlessingInput(25291, 'blessingOfMight'), 'Blessing of Might');

export const BlessingOfWisdomForever = withLabel(makeForeverPlainBlessingInput(25290, 'blessingOfWisdom'), 'Blessing of Wisdom');

// Another shaman's Windfury or Flametongue Totem. Under Forever its buff has a weapon slot
// of its own, so it works next to a shaman imbue and an oil or stone. Only one of the two
// totems works at a time.
export const TotemWeaponBuffs: ExclusiveIconRowConfig = {
	options: [
		makeBooleanRaidBuffInput({
			actionId: () => ActionId.fromSpellId(10614),
			fieldName: 'totemWeaponBuff',
			value: TotemWeaponBuff.TotemWeaponBuffWindfury,
			showWhen: player => player.hasFactionBuffs(Faction.Horde),
		}),
		makeBooleanRaidBuffInput({
			actionId: () => ActionId.fromSpellId(16387),
			fieldName: 'totemWeaponBuff',
			value: TotemWeaponBuff.TotemWeaponBuffFlametongue,
			showWhen: player => player.hasFactionBuffs(Faction.Horde),
		}),
	],
};

export const IntellectBuff = withLabel(
	makeBooleanRaidBuffInput({
		actionId: () => ActionId.fromSpellId(10157),
		fieldName: 'arcaneBrilliance',
	}),
	'Arcane Intellect',
);

export const SpiritBuff = withLabel(
	makeBooleanRaidBuffInput({
		actionId: () => ActionId.fromSpellId(27841),
		fieldName: 'divineSpirit',
	}),
	'Divine Spirit',
);

export const BattleShoutBuff = classicTwin(
	withLabel(
		makeTristateRaidBuffInput({
			actionId: () => ActionId.fromSpellId(25289),
			impId: ActionId.fromSpellId(12861),
			fieldName: 'battleShout',
			showWhen: player => player.sim.getRuleset() !== Ruleset.RulesetForever,
		}),
		'Battle Shout',
	),
);

export const BattleShoutBuffForever = withLabel(makeForeverPlainBuffInput(25289, 'battleShout'), 'Battle Shout');

export const TrueshotAuraBuff = withLabel(
	makeBooleanRaidBuffInput({
		actionId: () => ActionId.fromSpellId(20906),
		fieldName: 'trueshotAura',
	}),
	'Trueshot Aura',
);

export const BlessingOfWisdom = classicTwin(
	withLabel(
		makeTristateIndividualBuffInput({
			actionId: () => ActionId.fromSpellId(25290),
			impId: ActionId.fromSpellId(20245),
			fieldName: 'blessingOfWisdom',
			showWhen: player => player.hasFactionBuffs(Faction.Alliance) && notForever(player),
		}),
		'Blessing of Wisdom',
	),
);
export const ManaSpringTotem = withLabel(
	makeTristateRaidBuffInput({
		actionId: () => ActionId.fromSpellId(10497),
		// Restorative Totems. wowhead Forever only knows its first rank.
		impId: ActionId.fromSpellId(16187),
		fieldName: 'manaSpringTotem',
		showWhen: player => player.hasFactionBuffs(Faction.Horde),
	}),
	'Mana Spring Totem',
);

export const MeleeCritBuff = withLabel(
	makeBooleanRaidBuffInput({ actionId: () => ActionId.fromSpellId(24932), fieldName: 'leaderOfThePack' }),
	'Leader of the Pack',
);

export const SpellCritBuff = withLabel(makeBooleanRaidBuffInput({ actionId: () => ActionId.fromSpellId(24907), fieldName: 'moonkinAura' }), 'Moonkin Aura');

// Leader of the Pack gives physical crit and Moonkin Aura spell crit, so both can be on. Forever
// client 1.60.1.70425 split them that way too (sim/core/buffs.go); in 70338 both gave 3% crit to
// everything and only one counted.
export const CritAuraBuffs: ExclusiveIconRowConfig = {
	options: [
		makeExclusiveBuff(24932, 'leaderOfThePack', 'moonkinAura', undefined, () => false),
		makeExclusiveBuff(24907, 'moonkinAura', 'leaderOfThePack', undefined, () => false),
	],
};

// Misc Buffs
export const AtieshMageBuff = makeMultistatePartyBuffInput({
	actionId: () => ActionId.fromSpellId(28142),
	fieldName: 'atieshMage',
	numStates: 5,
});
export const AtieshWarlockBuff = makeMultistatePartyBuffInput({
	actionId: () => ActionId.fromSpellId(28143),
	fieldName: 'atieshWarlock',
	numStates: 5,
});
export const AtieshPriestBuff = makeMultistatePartyBuffInput({
	actionId: () => ActionId.fromSpellId(28144),
	fieldName: 'atieshPriest',
	numStates: 5,
});
export const AtieshDruidBuff = makeMultistatePartyBuffInput({
	actionId: () => ActionId.fromSpellId(28145),
	fieldName: 'atieshDruid',
	numStates: 5,
});

export const RetributionAura = makeTristateRaidBuffInput({
	actionId: () => ActionId.fromSpellId(10301),
	impId: ActionId.fromSpellId(20092),
	fieldName: 'retributionAura',
	showWhen: player => player.hasFactionBuffs(Faction.Alliance),
});

// Sanctity Aura is not in Forever's Retribution tree, the sim ignores it there.
export const SanctityAura = makeBooleanRaidBuffInput({
	actionId: () => ActionId.fromSpellId(20218),
	fieldName: 'sanctityAura',
	showWhen: player => player.hasFactionBuffs(Faction.Alliance) && player.sim.getRuleset() !== Ruleset.RulesetForever,
});

// Forever's Salvation (client 1.60.1.70425) is a raid buff that no longer takes a Blessing slot.
// It lowers threat by 30%, so it changes TPS but not DPS.
export const Salvation = withLabel(
	makeBooleanRaidBuffInput({
		actionId: () => ActionId.fromSpellId(1038),
		fieldName: 'salvation',
		showWhen: player => player.sim.getRuleset() === Ruleset.RulesetForever,
	}),
	'Salvation',
);

export const Thorns = makeTristateRaidBuffInput({
	actionId: () => ActionId.fromSpellId(9910),
	impId: ActionId.fromSpellId(16840),
	fieldName: 'thorns',
});

export const Innervate = withLabel(
	makeMultistateIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(29166),
		numStates: 11,
		fieldName: 'innervates',
	}),
	'Innervate',
);

export const PowerInfusion = withLabel(
	makeMultistateIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(10060),
		numStates: 11,
		fieldName: 'powerInfusions',
	}),
	'Power Infusion',
);

export const BattleSquawkBuff = makeMultistateRaidBuffInput({
	actionId: () => ActionId.fromSpellId(23060),
	numStates: 6,
	fieldName: 'battleSquawk',
});

///////////////////////////////////////////////////////////////////////////
//                                 WORLD BUFFS
///////////////////////////////////////////////////////////////////////////

export const RallyingCryOfTheDragonslayer = withLabel(
	makeBooleanIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(22888),
		fieldName: 'rallyingCryOfTheDragonslayer',
	}),
	'Rallying Cry Of The Dragonslayer',
);
export const SpiritOfZandalar = withLabel(
	makeBooleanIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(24425),
		fieldName: 'spiritOfZandalar',
	}),
	'Spirit of Zandalar',
);
export const SongflowerSerenade = withLabel(
	makeBooleanIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(15366),
		fieldName: 'songflowerSerenade',
	}),
	'Songflower Serenade',
);
export const WarchiefsBlessing = withLabel(
	makeBooleanIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(16609),
		fieldName: 'warchiefsBlessing',
		// showWhen: player => player.hasFactionBuffs(Faction.Horde),
	}),
	`Warchief's Blessing`,
);

export const SaygesDarkFortune = (inputs: ItemStatOption<SaygesFortune>[]) =>
	makeEnumIndividualBuffInput({
		direction: IconPickerDirection.Horizontal,
		values: [
			{ iconUrl: 'https://wow.zamimg.com/images/wow/icons/large/inv_misc_orb_02.jpg', value: SaygesFortune.SaygesUnknown, text: `Sayge's Dark Fortune` },
			...inputs.map(input => input.config),
		],
		fieldName: 'saygesFortune',
	});

export const SaygesDamage = { actionId: () => ActionId.fromSpellId(23768), value: SaygesFortune.SaygesDamage, text: `Sayge's Damage` };
export const SaygesAgility = { actionId: () => ActionId.fromSpellId(23736), value: SaygesFortune.SaygesAgility, text: `Sayge's Agility` };
export const SaygesIntellect = { actionId: () => ActionId.fromSpellId(23766), value: SaygesFortune.SaygesIntellect, text: `Sayge's Intellect` };
export const SaygesSpirit = { actionId: () => ActionId.fromSpellId(23738), value: SaygesFortune.SaygesSpirit, text: `Sayge's Spirit` };
export const SaygesStamina = { actionId: () => ActionId.fromSpellId(23737), value: SaygesFortune.SaygesStamina, text: `Sayge's Stamina` };

// Dire Maul Buffs
export const FengusFerocity = withLabel(
	makeBooleanIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(22817),
		fieldName: 'fengusFerocity',
	}),
	`Fengus' Ferocity`,
);
export const MoldarsMoxie = withLabel(
	makeBooleanIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(22818),
		fieldName: 'moldarsMoxie',
	}),
	`Moldar's Moxie`,
);
export const SlipKiksSavvy = withLabel(
	makeBooleanIndividualBuffInput({
		actionId: () => ActionId.fromSpellId(22820),
		fieldName: 'slipkiksSavvy',
	}),
	`Slip'kik's Savvy`,
);

///////////////////////////////////////////////////////////////////////////
//                                 DEBUFFS
///////////////////////////////////////////////////////////////////////////

// A debuff we turn on or off with one icon, even when its field is a tristate. An improved value
// from an older saved setup counts as on, and the sim treats it as the regular debuff.
function makeDebuffToggle(
	spellId: number,
	fieldName: DebuffToggleField,
	options: {
		showWhen?: (player: Player<any>) => boolean;
		// Runs on the debuffs when we turn this one on, before we save them.
		onTurnOn?: (debuffs: Debuffs, player: Player<any>) => void;
	} = {},
) {
	return InputHelpers.makeBooleanIconInput<any, Debuffs, Player<any>>(
		{
			getModObject: (player: Player<any>) => player,
			showWhen: (player: Player<any>) => !options.showWhen || options.showWhen(player),
			getValue: (player: Player<any>) => player.getRaid()!.getDebuffs(),
			setValue: (eventID: EventID, player: Player<any>, newVal: Debuffs) => player.getRaid()!.setDebuffs(eventID, newVal),
			changeEmitter: (player: Player<any>) =>
				TypedEvent.onAny([player.getRaid()!.debuffsChangeEmitter, player.raceChangeEmitter, player.sim.rulesetChangeEmitter]),
			getFieldValue: (player: Player<any>) => isDebuffOn(player.getRaid()!.getDebuffs(), fieldName),
			setFieldValue: (eventID: EventID, player: Player<any>, newValue: boolean) => {
				const debuffs = player.getRaid()!.getDebuffs();
				setDebuffOn(debuffs, fieldName, newValue);
				if (newValue) options.onTurnOn?.(debuffs, player);
				player.getRaid()!.setDebuffs(eventID, debuffs);
			},
		},
		() => ActionId.fromSpellId(spellId),
		fieldName,
	);
}

// A row of debuffs that don't stack, see ExclusiveDebuffRow. The improved versions are left
// out, because Forever has none of them and the sim's Expose Armor is the same either way.
function makeExclusiveDebuffRow(
	options: Array<{ spellId: number; fieldName: DebuffToggleField }>,
	exclusiveWhen: (player: Player<any>) => boolean = () => true,
	onTurnOn?: (debuffs: Debuffs) => void,
): ExclusiveDebuffRowConfig {
	const fields = options.map(option => option.fieldName);
	return {
		fields,
		exclusiveWhen,
		options: options.map(option =>
			makeDebuffToggle(option.spellId, option.fieldName, {
				onTurnOn: (debuffs, player) => {
					if (!exclusiveWhen(player)) return;
					fields.filter(field => field !== option.fieldName).forEach(field => setDebuffOn(debuffs, field, false));
					onTurnOn?.(debuffs);
				},
			}),
		),
	};
}

// The raid's Sunder Armor as it builds up from the pull (standard 32): a warrior tank adds a stack
// every GCD and keeps it at 5, and each other warrior casts one on its first GCD. The counter is
// the raid's warriors besides you, the tank among them: 2 is the typical raid's tank and DPS
// warrior, 5 stacks in 3 to 4 GCDs. A warrior's own pull Sunder adds its stack too, so a warrior's
// typical raid is 1.
const sunderRampWarriors = (debuffs: Debuffs): number => {
	const ramp = debuffs.sunderRamp;
	return ramp?.tank ? 1 + ramp.pullSunders : 0;
};
const SunderArmorRamp: InputHelpers.TypedIconPickerConfig<Player<any>, number> = {
	type: 'icon',
	actionId: () => ActionId.fromSpellId(11597),
	states: 5,
	changedEvent: (player: Player<any>) => TypedEvent.onAny([player.getRaid()!.debuffsChangeEmitter, player.sim.rulesetChangeEmitter]),
	getValue: (player: Player<any>) => sunderRampWarriors(player.getRaid()!.getDebuffs()),
	setValue: (eventID: EventID, player: Player<any>, warriors: number) => {
		const debuffs = player.getRaid()!.getDebuffs();
		debuffs.sunderRamp = warriors > 0 ? SunderRamp.create({ tank: true, pullSunders: warriors - 1 }) : undefined;
		if (warriors > 0) {
			setDebuffOn(debuffs, 'sunderArmor', false);
			setDebuffOn(debuffs, 'exposeArmor', false);
		}
		player.getRaid()!.setDebuffs(eventID, debuffs);
	},
};

const majorArmorRow = makeExclusiveDebuffRow(
	[
		{ spellId: 11597, fieldName: 'sunderArmor' },
		{ spellId: 11198, fieldName: 'exposeArmor' },
	],
	() => true,
	debuffs => (debuffs.sunderRamp = undefined),
);
// Sunder Armor in full from the pull, Sunder Armor building up (the counter), or Expose Armor.
export const MajorArmorDebuff: ExclusiveDebuffRowConfig = {
	...majorArmorRow,
	options: [majorArmorRow.options[0], SunderArmorRamp as any, majorArmorRow.options[1]],
};

// Faerie Fire and Curse of Recklessness stack in Classic but not in Forever.
export const MinorArmorDebuff = makeExclusiveDebuffRow(
	[
		{ spellId: 11717, fieldName: 'curseOfRecklessness' },
		{ spellId: 9907, fieldName: 'faerieFire' },
	],
	player => !notForever(player),
);

export const CrystalYield = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(15235),
	fieldName: 'crystalYield',
});

// Forever gave Curse of the Elements new spell IDs and a fourth rank (1311680 at level 50).
// wowhead Forever doesn't know the Classic ID, so its tooltip says the spell isn't found.
export const CurseOfElements = makeBooleanDebuffInput({
	actionId: player => ActionId.fromSpellId(notForever(player) ? 11722 : 1311680),
	fieldName: 'curseOfElements',
});

// Forever has no Curse of Shadow. Its Curse of the Elements covers every Magic school.
export const CurseOfShadow = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(17937),
	fieldName: 'curseOfShadow',
	showWhen: notForever,
});

// Under Forever Improved Shadow Bolt, Improved Scorch, Winter's Chill, Shadow Weaving and
// Stormstrike only help the player who applies them, so the sim ignores another player's there.
export const SpellISBDebuff = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(17803),
	fieldName: 'improvedShadowBolt',
	showWhen: notForever,
});

export const SpellScorchDebuff = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(12873),
	fieldName: 'improvedScorch',
	showWhen: notForever,
});

export const SpellWintersChillDebuff = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(28595),
	fieldName: 'wintersChill',
	showWhen: notForever,
});

export const SpellStormstrikeDebuff = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(17364),
	fieldName: 'stormstrike',
	showWhen: notForever,
});

export const SpellShadowWeavingDebuff = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(15334),
	fieldName: 'shadowWeaving',
	showWhen: notForever,
});

// Under Forever Improved Seal of the Crusader and Improved Hunter's Mark are out of the trees,
// so these two are on or off there.
export const JudgementOfTheCrusader = classicTwin(
	makeTristateDebuffInput({
		actionId: () => ActionId.fromSpellId(20303),
		impId: ActionId.fromSpellId(20337),
		fieldName: 'judgementOfTheCrusader',
		showWhen: player => player.hasFactionBuffs(Faction.Alliance) && notForever(player),
	}),
);
export const JudgementOfTheCrusaderForever = foreverTwin(
	makeDebuffToggle(20303, 'judgementOfTheCrusader', {
		showWhen: player => player.hasFactionBuffs(Faction.Alliance) && isForever(player),
	}),
);

export const HuntersMark = classicTwin(
	makeTristateDebuffInput({
		actionId: () => ActionId.fromSpellId(14325),
		impId: ActionId.fromSpellId(19425),
		fieldName: 'huntersMark',
		showWhen: notForever,
	}),
);
export const HuntersMarkForever = foreverTwin(makeDebuffToggle(14325, 'huntersMark', { showWhen: isForever }));

export const JudgementOfWisdom = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(20355),
	fieldName: 'judgementOfWisdom',
	showWhen: player => player.hasFactionBuffs(Faction.Alliance),
});

export const GiftOfArthas = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(11374),
	fieldName: 'giftOfArthas',
});

// Defensive debuffs

export const AttackPowerDebuff = makeExclusiveDebuffRow([
	{ spellId: 11556, fieldName: 'demoralizingShout' },
	{ spellId: 9898, fieldName: 'demoralizingRoar' },
]);

export const MeleeAttackSpeedDebuff = makeExclusiveDebuffRow([
	{ spellId: 6343, fieldName: 'thunderClap' },
	{ spellId: 21992, fieldName: 'thunderfury' },
]);

export const MeleeHitDebuff = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(24977),
	fieldName: 'insectSwarm',
});

export const ScorpidSting = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(3043),
	fieldName: 'scorpidSting',
});

// A hunter keeping Serpent Sting up. It deals none of our damage: under Forever a rogue's Mutilate
// does 50% more to a poisoned target, and any poison on the target counts, a hunter's Serpent Sting
// too (user ruling 2026-12-23). So only a Forever rogue sees it.
export const SerpentSting = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(25295),
	fieldName: 'serpentSting',
	showWhen: player => isForever(player) && player.getClass() === Class.ClassRogue,
});

export const curseOfWeaknessDebuff = makeTristateDebuffInput({
	actionId: () => ActionId.fromSpellId(11708),
	impId: ActionId.fromSpellId(18181),
	fieldName: 'curseOfWeakness',
});

// Judgement of Light heals the players who hit the target, so it only matters for the damage we
// take.
export const JudgementOfLight = makeBooleanDebuffInput({
	actionId: () => ActionId.fromSpellId(20346),
	fieldName: 'judgementOfLight',
	showWhen: player => player.hasFactionBuffs(Faction.Alliance),
});

///////////////////////////////////////////////////////////////////////////
//                                 CONFIGS
///////////////////////////////////////////////////////////////////////////

export const RAID_BUFFS_CONFIG = [
	// Core Stat Buffs
	{
		config: AllStatsBuff,
		picker: IconPicker,
		stats: [],
	},
	{
		config: AllStatsBuffForever,
		picker: IconPicker,
		stats: [],
	},
	{
		config: BlessingOfKings,
		picker: IconPicker,
		stats: [],
	},
	{
		config: StaminaBuff,
		picker: IconPicker,
		stats: [],
	},
	{
		config: StaminaBuffForever,
		picker: IconPicker,
		stats: [],
	},
	{
		config: BloodPactBuff,
		picker: IconPicker,
		stats: [],
	},
	{
		config: BloodPactBuffForever,
		picker: IconPicker,
		stats: [],
	},
	{
		config: IntellectBuff,
		picker: IconPicker,
		stats: [Stat.StatIntellect],
	},
	{
		config: SpiritBuff,
		picker: IconPicker,
		stats: [Stat.StatSpirit],
	},

	// Tank-related Buffs
	{
		config: ArmorBuff,
		picker: IconPicker,
		stats: [Stat.StatArmor],
	},
	{
		config: PhysDamReductionBuff,
		picker: IconPicker,
		stats: [Stat.StatArmor],
	},
	// {
	// 	config: DamageReductionPercentBuff,
	// 	picker: IconPicker,
	// 	stats: [Stat.StatArmor],
	// },

	// Physical Damage Buffs
	{
		config: BlessingOfMight,
		picker: IconPicker,
		stats: [Stat.StatAttackPower, Stat.StatStrength, Stat.StatAgility],
	},
	{
		config: BlessingOfMightForever,
		picker: IconPicker,
		stats: [Stat.StatAttackPower, Stat.StatStrength, Stat.StatAgility],
	},
	{
		config: StrengthBuffHorde,
		picker: IconPicker,
		stats: [Stat.StatStrength],
	},
	{
		config: StrengthBuffHordeForever,
		picker: IconPicker,
		stats: [Stat.StatStrength],
	},
	{
		config: BattleShoutBuff,
		picker: IconPicker,
		stats: [Stat.StatAttackPower],
	},
	{
		config: BattleShoutBuffForever,
		picker: IconPicker,
		stats: [Stat.StatAttackPower],
	},
	{
		config: GraceOfAir,
		picker: IconPicker,
		stats: [Stat.StatAgility],
	},
	{
		config: GraceOfAirForever,
		picker: IconPicker,
		stats: [Stat.StatAgility],
	},
	{
		config: TrueshotAuraBuff,
		picker: IconPicker,
		stats: [Stat.StatRangedAttackPower, Stat.StatAttackPower],
	},
	{
		config: MeleeCritBuff,
		picker: IconPicker,
		stats: [Stat.StatMeleeCrit],
	},
	// Threat Buffs

	// Spell Damage Buffs
	{
		config: SpellCritBuff,
		picker: IconPicker,
		stats: [Stat.StatSpellCrit],
	},
	{
		config: BlessingOfWisdom,
		picker: IconPicker,
		stats: [Stat.StatMP5],
	},
	{
		config: BlessingOfWisdomForever,
		picker: IconPicker,
		stats: [Stat.StatMP5],
	},
	{
		config: ManaSpringTotem,
		picker: IconPicker,
		stats: [Stat.StatMP5],
	},
] as PickerStatOptions[];

export const MISC_BUFFS_CONFIG = [
	{
		config: AtieshMageBuff,
		picker: IconPicker,
		stats: [Stat.StatSpellCrit],
	},
	{
		config: AtieshWarlockBuff,
		picker: IconPicker,
		stats: [Stat.StatSpellPower, Stat.StatSpellDamage],
	},
	{
		config: AtieshPriestBuff,
		picker: IconPicker,
		stats: [Stat.StatHealingPower],
	},
	{
		config: AtieshDruidBuff,
		picker: IconPicker,
		stats: [Stat.StatMP5],
	},
	{
		config: Thorns,
		picker: IconPicker,
		stats: [Stat.StatArmor],
	},
	{
		config: RetributionAura,
		picker: IconPicker,
		stats: [Stat.StatArmor],
	},
	{
		config: SanctityAura,
		picker: IconPicker,
		stats: [Stat.StatHolyPower],
	},
	{
		config: Innervate,
		picker: IconPicker,
		stats: [Stat.StatMP5],
	},
	{
		config: PowerInfusion,
		picker: IconPicker,
		stats: [Stat.StatMP5, Stat.StatSpellPower, Stat.StatSpellDamage],
	},
	{
		config: BattleSquawkBuff,
		picker: IconPicker,
		stats: [Stat.StatMeleeHit],
	},
] as PickerStatOptions[];

export const WORLD_BUFFS_CONFIG = [
	{
		config: RallyingCryOfTheDragonslayer,
		picker: IconPicker,
		stats: [Stat.StatMeleeCrit, Stat.StatSpellCrit, Stat.StatAttackPower],
	},
	{
		config: SongflowerSerenade,
		picker: IconPicker,
		stats: [],
	},
	{
		config: SpiritOfZandalar,
		picker: IconPicker,
		stats: [],
	},
	{
		config: WarchiefsBlessing,
		picker: IconPicker,
		stats: [],
	},
	{
		config: FengusFerocity,
		picker: IconPicker,
		stats: [Stat.StatAttackPower],
	},
	{
		config: MoldarsMoxie,
		picker: IconPicker,
		stats: [Stat.StatStamina],
	},
	{
		config: SlipKiksSavvy,
		picker: IconPicker,
		stats: [Stat.StatSpellCrit],
	},
] as PickerStatOptions[];

export const SAYGES_CONFIG = [
	{
		config: SaygesDamage,
		stats: [],
	},
	{
		config: SaygesAgility,
		stats: [Stat.StatAgility],
	},
	{
		config: SaygesIntellect,
		stats: [Stat.StatIntellect],
	},
	{
		config: SaygesSpirit,
		stats: [Stat.StatSpirit, Stat.StatMP5],
	},
	{
		config: SaygesStamina,
		stats: [Stat.StatStamina],
	},
] as ItemStatOption<SaygesFortune>[];

// A buff or debuff in a subsection of the Settings tab: an icon, or a row of icons that don't
// stack. We leave out the ones that raise no stat the spec cares about, like for the other
// inputs.
export interface IconSubsectionItem {
	config: IconPickerConfig<Player<any>, any> | ExclusiveIconRowConfig;
	stats: Array<Stat>;
	// Why the buff doesn't stack with another one that's on, see markUnstacked. Nothing while
	// it's fine.
	unstackedNote?: (player: Player<any>) => string | undefined;
}

export interface IconSubsection {
	// A label can follow the player, like the totems a shaman gets from the other shamans.
	label: string | ((player: Player<any>) => string);
	items: Array<IconSubsectionItem>;
}

// Grace of Air and Windfury Totem stack under Forever since client 1.60.1.70425 (development
// notes, 2026-10-15: "Grace of Air Totem is no longer exclusive with Windfury Totem and
// Flametongue Totem"), so Grace of Air carries no unstacked note.

// A buff from RAID_BUFFS_CONFIG or MISC_BUFFS_CONFIG, with the stats it has there.
function buffItem(config: unknown): IconSubsectionItem {
	const option = [...RAID_BUFFS_CONFIG, ...MISC_BUFFS_CONFIG].find(option => option.config === config)!;
	return { config: option.config as IconPickerConfig<Player<any>, any>, stats: option.stats };
}

// Shows a buff or a row of buffs only under one ruleset, on top of its own showWhen. A
// subsection whose items are all hidden hides its label too (see the settings tab).
function onlyWhen(item: IconSubsectionItem, when: (player: Player<any>) => boolean): IconSubsectionItem {
	const gate = <C extends { showWhen?: (player: Player<any>) => boolean }>(config: C): C => ({
		...config,
		showWhen: (player: Player<any>) => when(player) && (config.showWhen?.(player) ?? true),
	});
	const config = 'options' in item.config ? { options: item.config.options.map(gate) } : gate(item.config);
	return { ...item, config };
}

// Whether a subsection item shows for this player: its own showWhen, or for a row, any of its
// icons'.
export function iconSubsectionItemShows(item: IconSubsectionItem, player: Player<any>): boolean {
	const shows = (config: { showWhen?: (player: Player<any>) => boolean }) => config.showWhen?.(player) ?? true;
	return 'options' in item.config ? item.config.options.some(shows) : shows(item.config);
}

const totemsLabel = (player: Player<any>) => (player.getClass() === Class.ClassShaman ? 'Other Shaman Totems' : 'Totems');

// The buffs that reach the whole raid under Forever but only the caster's party in Classic.
// Client 1.60.1.70425 turned them from party auras into raid auras (wago.tools SpellEffect,
// 70374 to 70425): Battle Shout's ImplicitTarget 20 (party) to 56 (raid) on every rank; Effect
// 35 (party area aura) to 65 (raid area aura) on Trueshot Aura, the Strength of Earth, Grace of
// Air, Windfury and Flametongue Totem auras, Leader of the Pack and Moonkin Aura. The
// resistance totems and auras and Aspect of the Wild were raid area auras before it.
const attackPowerItems = [BattleShoutBuff, BattleShoutBuffForever, TrueshotAuraBuff].map(buffItem);
const totemWeaponItem: IconSubsectionItem = { config: TotemWeaponBuffs, stats: [Stat.StatAttackPower] };
const critAuraItem: IconSubsectionItem = { config: CritAuraBuffs, stats: [Stat.StatMeleeCrit, Stat.StatSpellCrit] };
const resistanceItems: Array<IconSubsectionItem> = [
	{ config: ShadowResistanceBuffs, stats: [Stat.StatShadowResistance] },
	{ config: NatureResistanceBuffs, stats: [Stat.StatNatureResistance] },
	{ config: FireResistanceBuffs, stats: [Stat.StatFireResistance] },
	{ config: FrostResistanceBuffs, stats: [Stat.StatFrostResistance] },
];

// The buffs anyone in the raid can give us, like Mark of the Wild or Fortitude. It's about who
// casts it, not who it reaches, so Innervate is a raid buff even though it lands on us alone.
// The Blessings go here too, even for a paladin, because another paladin in the raid gives
// them. Under Forever the raid-wide auras, shouts and totems above join them.
//
// Salvation goes under Other: client 70425 made it a raid buff that no longer takes a Blessing
// slot (spells 1038 and 25895).
export const RAID_BUFF_SUBSECTIONS: Array<IconSubsection> = [
	{ label: 'Stats', items: [AllStatsBuff, AllStatsBuffForever, StaminaBuff, StaminaBuffForever, IntellectBuff, SpiritBuff].map(buffItem) },
	{ label: 'Blessings', items: [BlessingOfKings, BlessingOfMight, BlessingOfMightForever, BlessingOfWisdom, BlessingOfWisdomForever].map(buffItem) },
	{ label: 'Attack Power', items: attackPowerItems.map(item => onlyWhen(item, isForever)) },
	{
		label: totemsLabel,
		items: [...[StrengthBuffHordeForever, GraceOfAirForever].map(buffItem), totemWeaponItem].map(item => onlyWhen(item, isForever)),
	},
	{ label: 'Crit', items: [onlyWhen(critAuraItem, isForever)] },
	{ label: 'Resistances', items: resistanceItems.map(item => onlyWhen(item, isForever)) },
	{ label: 'Mana', items: [Innervate].map(buffItem) },
	{ label: 'Other', items: [{ config: Salvation as IconPickerConfig<Player<any>, any>, stats: [] }, ...[PowerInfusion, Thorns].map(buffItem)] },
];

// The buffs only the members of our party give us. The protos keep them with the raid buffs,
// but only our party's shaman, paladin or warlock gives them to us: Mana Spring and Stoneskin
// Totem, Devotion, Retribution and Sanctity Aura, Blood Pact. In Classic Battle Shout, Trueshot
// Aura, the other totems, the crit auras and the resistances are party buffs too; under Forever
// they're raid buffs (see above). We leave out Atiesh's Power of the Guardian.
//
// A shaman puts down its own totems (see the starting totems in its Class Settings and the
// rotation), so for a shaman the totems here are the ones the other shamans in the party give.
export const PARTY_BUFF_SUBSECTIONS: Array<IconSubsection> = [
	{ label: 'Attack Power', items: attackPowerItems.map(item => onlyWhen(item, notForever)) },
	{
		label: totemsLabel,
		items: [
			...[StrengthBuffHorde, GraceOfAir].map(buffItem),
			...[ManaSpringTotem, PhysDamReductionBuff].map(buffItem),
			onlyWhen(totemWeaponItem, notForever),
		],
	},
	{ label: 'Crit', items: [onlyWhen(critAuraItem, notForever)] },
	{ label: 'Defense', items: [ArmorBuff, RetributionAura].map(buffItem) },
	{ label: 'Resistances', items: resistanceItems.map(item => onlyWhen(item, notForever)) },
	{
		label: 'Other',
		items: [BloodPactBuff, BloodPactBuffForever, SanctityAura, BattleSquawkBuff].map(buffItem),
	},
];

// The debuffs that raise our damage.
export const OFFENSIVE_DEBUFF_SUBSECTIONS: Array<IconSubsection> = [
	{ label: 'Sunder / Expose', items: [{ config: MajorArmorDebuff, stats: [Stat.StatAttackPower] }] },
	{ label: 'CoR / FF', items: [{ config: MinorArmorDebuff, stats: [Stat.StatAttackPower] }] },
	{ label: 'CoE', items: [{ config: CurseOfElements, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] }] },
	{
		label: 'Other',
		items: [
			{ config: CrystalYield, stats: [Stat.StatAttackPower, Stat.StatRangedAttackPower] },
			{ config: CurseOfShadow, stats: [Stat.StatSpellPower, Stat.StatSpellDamage] },
			{ config: SpellISBDebuff, stats: [Stat.StatShadowPower] },
			{ config: SpellScorchDebuff, stats: [Stat.StatFirePower] },
			{ config: SpellWintersChillDebuff, stats: [Stat.StatFrostPower] },
			{ config: SpellStormstrikeDebuff, stats: [Stat.StatNaturePower] },
			{ config: SpellShadowWeavingDebuff, stats: [Stat.StatShadowPower] },
			{ config: JudgementOfTheCrusader, stats: [Stat.StatHolyPower] },
			{ config: JudgementOfTheCrusaderForever, stats: [Stat.StatHolyPower] },
			{ config: GiftOfArthas, stats: [Stat.StatAttackPower, Stat.StatRangedAttackPower] },
			{ config: SerpentSting, stats: [] },
			{ config: HuntersMark, stats: [Stat.StatRangedAttackPower] },
			{ config: HuntersMarkForever, stats: [Stat.StatRangedAttackPower] },
			{ config: JudgementOfWisdom, stats: [Stat.StatMP5, Stat.StatIntellect] },
		],
	},
];

// The debuffs that lower the damage the target does. They're off for now, see
// normalizeDebuffs.
export const DEFENSIVE_DEBUFF_SUBSECTIONS: Array<IconSubsection> = [
	{ label: 'Attack Power', items: [{ config: AttackPowerDebuff, stats: [Stat.StatArmor] }] },
	{ label: 'Attack Speed', items: [{ config: MeleeAttackSpeedDebuff, stats: [Stat.StatArmor] }] },
	{
		label: 'Chance to Hit',
		items: [
			{ config: MeleeHitDebuff, stats: [Stat.StatDodge] },
			{ config: ScorpidSting, stats: [Stat.StatDodge] },
		],
	},
	{
		label: 'Other',
		items: [
			{ config: curseOfWeaknessDebuff, stats: [Stat.StatArmor] },
			{ config: JudgementOfLight, stats: [Stat.StatStamina] },
		],
	},
];
