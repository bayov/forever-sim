import { IndividualLinkImporter } from './components/individual_sim_ui/importers';
import Toast, { ToastOptions } from './components/toast';
import * as Tooltips from './constants/tooltips.js';
import { Player } from './player.js';
import { APLRotation, APLRotation_Type as APLRotationType } from './proto/apl.js';
import {
	Consumes,
	Debuffs,
	Encounter as EncounterProto,
	EquipmentSpec,
	Faction,
	HealingModel,
	IndividualBuffs,
	PartyBuffs,
	Profession,
	Race,
	RaidBuffs,
	Spec,
	UnitReference,
} from './proto/common.js';
import { LevelingPlanSettings, SavedRotation, SavedTalents } from './proto/ui.js';
import { Stats } from './proto_utils/stats.js';
import { SpecOptions, SpecRotation, specTypeFunctions } from './proto_utils/utils.js';

interface PresetBase {
	name: string;
	tooltip?: string;
	// The folder the preset is listed in, like 'Level 30 PvP'. Left out means the top level.
	group?: string;
	enableWhen?: (obj: Player<any>) => boolean;
	onLoad?: (player: Player<any>) => void;
}

interface PresetOptionsBase extends Pick<PresetBase, 'onLoad' | 'group'> {
	customCondition?: (player: Player<any>) => boolean;
}

export interface PresetGear extends PresetBase {
	name: string;
	gear: EquipmentSpec;
	tooltip?: string;
	enableWhen?: (obj: Player<any>) => boolean;
}
export interface PresetGearOptions extends PresetOptionsBase, Pick<PresetBase, 'tooltip'> {
	talentTree?: number;
	talentTrees?: Array<number>;
	faction?: Faction;
	customCondition?: (player: Player<any>) => boolean;
}

export interface PresetTalents extends Pick<PresetBase, 'group' | 'tooltip'> {
	name: string;
	data: SavedTalents;
	enableWhen?: (obj: Player<any>) => boolean;
}
export interface PresetTalentsOptions extends Pick<PresetBase, 'group' | 'tooltip'> {
	customCondition?: (player: Player<any>) => boolean;
}

export interface PresetRotation extends PresetBase {
	name: string;
	rotation: SavedRotation;
	tooltip?: string;
	enableWhen?: (obj: Player<any>) => boolean;
}
export interface PresetRotationOptions extends Pick<PresetOptionsBase, 'onLoad' | 'group'>, Pick<PresetBase, 'tooltip'> {
	talentTree?: number;
	customCondition?: (player: Player<any>) => boolean;
}

export interface PresetEpWeights extends PresetBase {
	epWeights: Stats;
}
export interface PresetEpWeightsOptions extends PresetOptionsBase, Pick<PresetBase, 'tooltip'> {}

export interface PresetEncounter extends PresetBase {
	encounter?: EncounterProto;
	healingModel?: HealingModel;
	tanks?: UnitReference[];
	raidBuffs?: RaidBuffs;
	// The buffs of our party, like another shaman's Mana Tide Totem. Left out means the
	// encounter does not touch them.
	partyBuffs?: PartyBuffs;
	debuffs?: Debuffs;
	buffs?: IndividualBuffs;
	consumes?: Consumes;
	// Whether we attack from in front of the target, where it can parry and block. Left
	// out means the encounter does not touch the setting.
	inFrontOfTarget?: boolean;
}
// The buffs and consumes can be given directly instead of through an exported link.
export interface PresetEncounterOptions
	extends PresetOptionsBase,
		Pick<PresetEncounter, 'healingModel' | 'tanks' | 'raidBuffs' | 'partyBuffs' | 'debuffs' | 'buffs' | 'consumes' | 'inFrontOfTarget'> {}

export interface PresetBuild {
	name: string;
	group?: string;
	// A short line about the build, shown when we hover it.
	tooltip?: string;
	gear?: PresetGear;
	talents?: PresetTalents;
	rotation?: PresetRotation;
	rotationType?: APLRotationType;
	epWeights?: PresetEpWeights;
	encounter?: PresetEncounter;
	race?: Race;
	// Character level for a low level build (the level 20 rogue sets for example). Left
	// out for a level 60 build so applying it does not touch the level.
	level?: number;
	// Talent points beyond what the level grants, see Player.bonus_talent_points. Left out
	// means the build does not touch the setting.
	bonusTalentPoints?: number;
	// The two professions, because some of the gear and consumes need them (Engineering
	// goggles, Goblin Sapper Charge). Left out means the build does not touch them.
	professions?: [Profession, Profession];
	// Yards from the target, for a build whose rotation reaches less or farther than the spec's
	// default distance (standards 33). Left out means the build does not touch it.
	distanceFromTarget?: number;
	options?: Partial<SpecOptions<any>>;
	// The Leveling mode's plan: its levels, talent builds and rotations. The gear plan stays as
	// it is, like with the Leveling Plan tab's Spec's plan button.
	levelingPlan?: LevelingPlanSettings;
}

export interface PresetBuildOptions extends Omit<PresetBuild, 'name'> {}

export function makePresetGear(name: string, gearJson: any, options?: PresetGearOptions): PresetGear {
	const gear = EquipmentSpec.fromJson(gearJson);
	return makePresetGearHelper(name, gear, options || {});
}

function makePresetGearHelper(name: string, gear: EquipmentSpec, options: PresetGearOptions): PresetGear {
	const conditions: Array<(player: Player<any>) => boolean> = [];
	if (options.talentTree != undefined) {
		conditions.push((player: Player<any>) => player.getTalentTree() == options.talentTree);
	}
	if (options.talentTrees != undefined) {
		conditions.push((player: Player<any>) => (options.talentTrees || []).includes(player.getTalentTree()));
	}
	if (options.faction != undefined) {
		conditions.push((player: Player<any>) => player.getFaction() == options.faction);
	}
	if (options.customCondition != undefined) {
		conditions.push(options.customCondition);
	}

	return {
		name: name,
		tooltip: options.tooltip || Tooltips.BASIC_BIS_DISCLAIMER,
		group: options.group,
		gear: gear,
		enableWhen: conditions.length > 0 ? (player: Player<any>) => conditions.every(cond => cond(player)) : undefined,
		onLoad: options?.onLoad,
	};
}

export function makePresetTalents(name: string, data: SavedTalents, options?: PresetTalentsOptions): PresetTalents {
	const conditions: Array<(player: Player<any>) => boolean> = [];
	if (options && options.customCondition) {
		conditions.push(options.customCondition);
	}

	return {
		name,
		group: options?.group,
		tooltip: options?.tooltip,
		data,
		enableWhen: conditions.length > 0 ? (player: Player<any>) => conditions.every(cond => cond(player)) : undefined,
	};
}

export const makePresetEpWeights = (name: string, epWeights: Stats, options?: PresetEpWeightsOptions): PresetEpWeights => {
	return makePresetEpWeightHelper(name, epWeights, options || {});
};

const makePresetEpWeightHelper = (name: string, epWeights: Stats, options?: PresetEpWeightsOptions): PresetEpWeights => {
	const conditions: Array<(player: Player<any>) => boolean> = [];
	if (options?.customCondition !== undefined) {
		conditions.push(options.customCondition);
	}

	return {
		name,
		tooltip: options?.tooltip,
		group: options?.group,
		epWeights,
		enableWhen: !!conditions.length ? (player: Player<any>) => conditions.every(cond => cond(player)) : undefined,
		onLoad: options?.onLoad,
	};
};

export function makePresetAPLRotation(name: string, rotationJson: any, options?: PresetRotationOptions): PresetRotation {
	const rotation = SavedRotation.create({
		rotation: APLRotation.fromJson(rotationJson),
	});
	return makePresetRotationHelper(name, rotation, options);
}

export function makePresetSimpleRotation<SpecType extends Spec>(
	name: string,
	spec: SpecType,
	simpleRotation: SpecRotation<SpecType>,
	options?: PresetRotationOptions,
): PresetRotation {
	const rotation = SavedRotation.create({
		rotation: {
			type: APLRotationType.TypeSimple,
			simple: {
				specRotationJson: JSON.stringify(specTypeFunctions[spec].rotationToJson(simpleRotation)),
			},
		},
	});
	return makePresetRotationHelper(name, rotation, options);
}

function makePresetRotationHelper(name: string, rotation: SavedRotation, options?: PresetRotationOptions): PresetRotation {
	const conditions: Array<(player: Player<any>) => boolean> = [];
	if (options?.talentTree != undefined) {
		conditions.push((player: Player<any>) => player.getTalentTree() == options.talentTree);
	}
	if (options?.customCondition != undefined) {
		conditions.push(options.customCondition);
	}

	return {
		name: name,
		group: options?.group,
		tooltip: options?.tooltip,
		rotation: rotation,
		enableWhen: conditions.length > 0 ? (player: Player<any>) => conditions.every(cond => cond(player)) : undefined,
		onLoad: options?.onLoad,
	};
}

// The raid damage on a DPS player in every level 60 preset's encounter (standards 24): 2 direct
// hits a minute at random times, 2400 damage each. The boss is on the tank, and these stand in
// for the raid-wide spells, cleaves and volleys that still reach the raid. Since 2027-01-01 (user
// ruling) the damage is Forever's Warcraft Logs': over 144 boss kills by DPS warriors in 24 reports,
// 2.3 [2.0, 2.9] hits a minute could proc Enrage, and the hits gave 64.5 Rage a minute, which is 2
// hits of 2400 [2190, 2890]. About 1.8 hits a minute push back a caster, so the rate stays at 2.
// It was 1500 before, from Season of Discovery boss timers. Only a warrior's Rage reads the damage.
// tools/rotopt/mksettings has a copy, and its test checks that copy and every request against this.
export const LEVEL_60_RAID_DAMAGE = { raidDamageHitsPerMinute: 2, raidDamagePerHit: 2400 };

// The length of every level 60 DPS preset's fight, the DPS Report's too (tools/dps_report/dashpaths.py
// MAIN_SECS): 2:50 since 2026-12-21 (the user's ruling). Hyjal was nerfed about 2026-12-16, and the
// median kill on Warcraft Logs went down to 2:47. It was 180 before, which the presets' notes were
// measured at. The tank presets keep the tank bench's own 180.
export const LEVEL_60_FIGHT = { duration: 170, durationVariation: 20 };

// Every level 60 preset's fight is in Hyjal Summit or the Barrow Deeps (the user's ruling
// 2026-10-23), where Forever's natural flasks give their bonus beyond Stamina.
export const LEVEL_60_ZONE = { naturalFlaskZone: true };

export const makePresetEncounter = (name: string, encounter?: PresetEncounter['encounter'] | string, options?: PresetEncounterOptions): PresetEncounter => {
	let healingModel: PresetEncounter['healingModel'] = undefined;
	let tanks: PresetEncounter['tanks'] = undefined;
	let raidBuffs: PresetEncounter['raidBuffs'] = undefined;
	let debuffs: PresetEncounter['debuffs'] = undefined;
	let buffs: PresetEncounter['buffs'] = undefined;
	let consumes: PresetEncounter['consumes'] = undefined;
	if (typeof encounter === 'string') {
		const parsedUrl = IndividualLinkImporter.tryParseUrlLocation(new URL(encounter));
		const settings = parsedUrl?.settings;
		encounter = settings?.encounter;
		healingModel = settings?.player?.healingModel;
		tanks = settings?.tanks;
		raidBuffs = settings?.raidBuffs;
		debuffs = settings?.debuffs;
		buffs = settings?.player?.buffs;
		consumes = settings?.player?.consumes;
	}

	return {
		name,
		encounter,
		tanks,
		healingModel,
		raidBuffs,
		debuffs,
		buffs,
		consumes,
		...options,
	};
};

export const makePresetBuild = (
	name: string,
	{
		group,
		tooltip,
		gear,
		talents,
		rotation,
		epWeights,
		encounter,
		race,
		level,
		bonusTalentPoints,
		professions,
		distanceFromTarget,
		options,
		levelingPlan,
	}: PresetBuildOptions,
): PresetBuild => {
	return {
		name,
		group,
		tooltip,
		gear,
		talents,
		rotation,
		epWeights,
		encounter,
		race,
		level,
		bonusTalentPoints,
		professions,
		distanceFromTarget,
		options,
		levelingPlan,
	};
};

export type SpecCheckWarning = {
	condition: (player: Player<any>) => boolean;
	message: string;
};

export const makeSpecChangeWarningToast = (checks: SpecCheckWarning[], player: Player<any>, options?: Partial<ToastOptions>) => {
	const messages: string[] = checks.map(({ condition, message }) => condition(player) && message).filter((m): m is string => !!m);
	if (messages.length)
		new Toast({
			variant: 'warning',
			body: (
				<>
					{messages.map(message => (
						<p>{message}</p>
					))}
				</>
			),
			delay: 5000 * messages.length,
			...options,
		});
};
