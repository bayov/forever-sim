import { Phase } from '../core/constants/other.js';
import * as PresetUtils from '../core/preset_utils.js';
import {
	AgilityElixir,
	Alcohol,
	ArmorElixir,
	AttackPowerBuff,
	Consumes,
	Debuffs,
	Encounter,
	FirePowerBuff,
	Flask,
	Food,
	HealingModel,
	HealthElixir,
	IndividualBuffs,
	MobType,
	ManaRegenElixir,
	Potions,
	Profession,
	Race,
	RaidBuffs,
	SapperExplosive,
	SpellPowerBuff,
	Stat,
	StrengthBuff,
	SunderRamp,
	TotemWeaponBuff,
	TristateEffect,
	UnitReference,
	UnitReference_Type,
	WeaponImbue,
	ZanzaBuff,
} from '../core/proto/common.js';
import { PaladinAura, PaladinOptions as ProtectionPaladinOptions, PaladinSeal } from '../core/proto/paladin.js';
import { SavedTalents } from '../core/proto/ui.js';
import { Stats } from '../core/proto_utils/stats.js';
import APLBasicProtectionJson from './apls/basic_prot.apl.json';
import APLP5ProtJson from './apls/p5prot.apl.json';
import Level60BalancedAPLJson from './apls/level60_balanced.apl.json';
import Level60MaxSurvivalAPLJson from './apls/level60_max_survival.apl.json';
import Level60MaxThreatAPLJson from './apls/level60_max_threat.apl.json';
import BlankGear from './gear_sets/blank.gear.json';
import Level60Phase1SyntheticGear from './gear_sets/level60_phase1_synthetic.gear.json';
import Level60Phase1SyntheticMaxSurvivalGear from './gear_sets/level60_phase1_synthetic_max_survival.gear.json';
import Level60Phase1SyntheticMaxThreatGear from './gear_sets/level60_phase1_synthetic_max_threat.gear.json';

// Preset options for this spec.
// Eventually we will import these values for the raid sim too, so its good to
// keep them in a separate file.

///////////////////////////////////////////////////////////////////////////
//                                 Gear Presets
///////////////////////////////////////////////////////////////////////////

export const GearBlank = PresetUtils.makePresetGear('Blank', BlankGear);

// Greater Agility (+7) on the boots for every preset since round 5 (docs/tank_paladin.md): on the round 4 consumables it
// beats Greater Stamina at all three weights on two disjoint seeds (round 3 took it at Max threat only).
// Head, legs, neck, wrists and gloves per weight since tank_fairness-20261112-2 (10,000 iterations, seeds 1 / 2, against
// Voracity Stamina, Necklace Strength, Superior Deflection and Gloves Superior Strength): every weight wears Voracity Agility
// on the head and legs and Gloves Holy Power (+20 holy damage, a non-raid formula).
// Balanced (this set): Necklace Spell Power, Superior Deflection on the wrists, +53.5 / +53.3.
export const GearLevel60Synthetic = PresetUtils.makePresetGear('Level 60 Phase 1 (Synthetic)', Level60Phase1SyntheticGear);
// Max threat: Necklace Spell Power and Bracer Greater Spellpower (+16), +70.5 / +71.2; then the Mystic Rugged Armor Kit
// (+6 spell power, +40 armor) on the chest over Greater Stats, +4.3 / +3.8.
export const GearLevel60SyntheticMaxThreat = PresetUtils.makePresetGear('Level 60 Phase 1 (Synthetic, Max threat)', Level60Phase1SyntheticMaxThreatGear);
// Max survival: Necklace Agility, Superior Deflection on the wrists, +75.2 / +76.7 (Gloves Greater Agility in place of Holy
// Power is +3.1 / -14.5 / +1.3 / -8.7 against it on seeds 1 to 4).
export const GearLevel60SyntheticMaxSurvival = PresetUtils.makePresetGear('Level 60 Phase 1 (Synthetic, Max survival)', Level60Phase1SyntheticMaxSurvivalGear);

export const GearPresets = {
	[Phase.Phase1]: [GearLevel60Synthetic, GearLevel60SyntheticMaxThreat, GearLevel60SyntheticMaxSurvival, GearBlank],
};

export const DefaultGear = GearBlank;

///////////////////////////////////////////////////////////////////////////
//                                 APL Presets
///////////////////////////////////////////////////////////////////////////

export const APLP5Prot = PresetUtils.makePresetAPLRotation('P5 Prot', APLP5ProtJson);
export const APLBasicProt = PresetUtils.makePresetAPLRotation('Basic Prot', APLBasicProtectionJson);

// The three Level 60 tank rotations (tools/rotopt -template paladin_tank, docs/tank_paladin.md). Every weight kept
// the template's defaults, so the three are the same rotation today; each keeps its own file for the next search.
export const APLLevel60MaxThreat = PresetUtils.makePresetAPLRotation('Level 60 Max threat', Level60MaxThreatAPLJson);
export const APLLevel60Balanced = PresetUtils.makePresetAPLRotation('Level 60 Balanced', Level60BalancedAPLJson);
export const APLLevel60MaxSurvival = PresetUtils.makePresetAPLRotation('Level 60 Max survival', Level60MaxSurvivalAPLJson);

export const APLPresets = {
	[Phase.Phase1]: [APLLevel60Balanced, APLLevel60MaxThreat, APLLevel60MaxSurvival],
	[Phase.Phase2]: [],
	[Phase.Phase3]: [],
	[Phase.Phase4]: [APLBasicProt, APLP5Prot],
	[Phase.Phase5]: [APLP5Prot, APLP5Prot],
};

export const DefaultAPL = APLPresets[Phase.Phase5][0];

///////////////////////////////////////////////////////////////////////////
//                                 Talent presets
///////////////////////////////////////////////////////////////////////////

// Default talents. Uses the wowhead calculator format, make the talents on
// https://wowhead.com/classic/talent-calc and copy the numbers in the url.

export const P4ProtTalents = {
	name: 'P4 Prot',
	data: SavedTalents.create({
		talentsString: '-55302102513521531-052',
	}),
};

export const P5ProtTalents = {
	name: 'P5 Prot',
	data: SavedTalents.create({
		talentsString: '-55302102513521531-052',
	}),
};

// Max threat's string since its re-search on the final tank objective (2026-12-14: Shield Specialization 2 over
// Anticipation 2; docs/tank_paladin.md). Max survival wore it too until the wave 4 re-search (2026-12-21).
export const TalentsLevel60 = {
	name: 'Level 60 Protection (Max threat)',
	data: SavedTalents.create({
		talentsString: '05005-25300102413001531-5023',
	}),
};

// Max survival's string since the wave 4 re-search (2026-12-21, docs/tank_paladin.md): with raid bosses critting,
// Anticipation 5 (20 Defense) for Improved Seals 5, a point of Toughness and Sanctified Judgement 3 for Divine Strength 4.
export const TalentsLevel60MaxSurvival = {
	name: 'Level 60 Protection (Max survival)',
	data: SavedTalents.create({
		talentsString: '01-25300102513501531-50233',
	}),
};

// Balanced's string (docs/tank_paladin.md, the 2026-12-04 class tuning round; its 2026-12-14 talent search gained
// nothing significant).
export const TalentsLevel60Balanced = {
	name: 'Level 60 Protection (Balanced)',
	data: SavedTalents.create({
		talentsString: '05005-25300100413201531-5023',
	}),
};

export const TalentPresets = {
	[Phase.Phase1]: [TalentsLevel60, TalentsLevel60Balanced, TalentsLevel60MaxSurvival],
	[Phase.Phase2]: [],
	[Phase.Phase3]: [],
	[Phase.Phase4]: [P4ProtTalents],
	[Phase.Phase5]: [P5ProtTalents],
};

export const DefaultTalents = TalentPresets[Phase.Phase5][0];

///////////////////////////////////////////////////////////////////////////
//                                 Options
///////////////////////////////////////////////////////////////////////////

export const DefaultOptions = ProtectionPaladinOptions.create({
	// The tank presets' options (the bench's): Seal of Fury, Righteous Fury, Devotion Aura.
	aura: PaladinAura.DevotionAura,
	primarySeal: PaladinSeal.Fury,
	righteousFury: true,
});

// Round 4 (2026-11-04, orchestration/tank_handoff/paladin/round4, docs/tank_paladin.md "Round 4 consumables"): the full
// raid consumable set (orchestration/standards.md item 11), searched per preset. Balanced is the default: Spirit of
// Zanza, Rumsey Rum Black Label and the Goblin Sapper Charge (Engineering) on the standard set.
export const BalancedConsumes = Consumes.create({
	agilityElixir: AgilityElixir.ElixirOfTheMongoose,
	alcohol: Alcohol.AlcoholRumseyRumBlackLabel,
	armorElixir: ArmorElixir.ElixirOfThePhalanx,
	attackPowerBuff: AttackPowerBuff.JujuMight,
	defaultPotion: Potions.MajorManaPotion,
	dragonBreathChili: true,
	// Forever's Elixir of Holy Power (the Greater Firepower's item, +40 Holy) on top of the Greater Arcane Elixir: +18 at
	// Balanced, +29 at Max survival (wave 4 re-search, 2026-12-21, docs/tank_paladin.md).
	firePowerBuff: FirePowerBuff.ElixirOfGreaterFirepower,
	flask: Flask.FlaskOfSupremePower,
	food: Food.FoodNightfinSoup,
	healthElixir: HealthElixir.ElixirOfGreaterFortitude,
	// Brilliant Wizard Oil is +4.5 to +13 over Wizard Oil, which beats the Elemental Sharpening Stone (2026-12-28,
	// 3,000 iterations; raid-made consumables count when other players can sell them).
	mainHandImbue: WeaponImbue.BrilliantWizardOil,
	// +3.2 at Balanced; level at Max survival, -0.3 at Max threat.
	manaRegenElixir: ManaRegenElixir.GreaterMagebloodElixir,
	sapperExplosive: SapperExplosive.SapperGoblinSapper,
	spellPowerBuff: SpellPowerBuff.GreaterArcaneElixir,
	strengthBuff: StrengthBuff.JujuPower,
	zanzaBuff: ZanzaBuff.SpiritOfZanza,
});

// Max threat takes Balanced's consumables. On the Phase 0 set the Spirit of Zanza beats the Ground Scorpok Assay by
// +21.5 / +12.3 (3,000 iterations, seeds 1 / 2, paladin Phase 0 notes 2026-11-26).
export const MaxThreatConsumes = Consumes.create({
	...BalancedConsumes,
	manaRegenElixir: ManaRegenElixir.ManaRegenElixirUnknown,
});

// Max survival eats Dirge's Kickin' Chimaerok Chops (25 Stamina). It took the Flask of the Titans on the Phase 0 set
// (tank_fairness-20261126-1); with raid bosses critting and Templar's Bulwark pressed at low health, Supreme Power leads
// the Titans by +42 on the Phase 1 set (wave 4 re-search, 2026-12-21, docs/tank_paladin.md), as at the other presets.
export const MaxSurvivalConsumes = Consumes.create({
	...BalancedConsumes,
	food: Food.FoodDirgesKickChimaerokChops,
	manaRegenElixir: ManaRegenElixir.ManaRegenElixirUnknown,
});

export const DefaultConsumes = BalancedConsumes;

// The tank bench's buffs and debuffs (tools/tankbench/req/paladin_protection_*.json; tank_fairness-20261104-6):
// loading a preset gives the build the bench ranks.
export const DefaultIndividualBuffs = IndividualBuffs.create({
	blessingOfKings: true,
	blessingOfMight: TristateEffect.TristateEffectImproved,
	fengusFerocity: false,
	moldarsMoxie: false,
	rallyingCryOfTheDragonslayer: false,
	slipkiksSavvy: false,
	songflowerSerenade: false,
	spiritOfZandalar: false,
});

export const DefaultRaidBuffs = RaidBuffs.create({
	giftOfTheWild: TristateEffect.TristateEffectImproved,
	powerWordFortitude: TristateEffect.TristateEffectImproved,
	bloodPact: TristateEffect.TristateEffectImproved,
	strengthOfEarthTotem: TristateEffect.TristateEffectRegular,
	graceOfAirTotem: TristateEffect.TristateEffectRegular,
	arcaneBrilliance: true,
	divineSpirit: true,
	battleShout: TristateEffect.TristateEffectImproved,
	trueshotAura: true,
	leaderOfThePack: true,
	moonkinAura: true,
	shadowProtection: true,
	frostResistanceAura: true,
	fireResistanceAura: true,
	thorns: TristateEffect.TristateEffectImproved,
	devotionAura: TristateEffect.TristateEffectImproved,
	retributionAura: TristateEffect.TristateEffectImproved,
	totemWeaponBuff: TotemWeaponBuff.TotemWeaponBuffWindfury,
});

export const DefaultDebuffs = Debuffs.create({
	judgementOfWisdom: true,
	judgementOfLight: true,
	judgementOfTheCrusader: TristateEffect.TristateEffectImproved,
	faerieFire: true,
	curseOfElements: true,
	sunderRamp: SunderRamp.create({ tank: true }),
	curseOfWeakness: TristateEffect.TristateEffectImproved,
	curseOfRecklessness: true,
	demoralizingRoar: TristateEffect.TristateEffectImproved,
	demoralizingShout: TristateEffect.TristateEffectImproved,
	thunderClap: TristateEffect.TristateEffectImproved,
	insectSwarm: true,
	scorpidSting: true,
});

export const OtherDefaults = {
	// A tank faces the boss: the boss parries and blocks its attacks, and its parries haste the boss's swing.
	inFrontOfTarget: true,
	distanceFromTarget: 5, // Max melee range
	profession1: Profession.Engineering,
	profession2: Profession.Blacksmithing,
};

///////////////////////////////////////////////////////////////////////////
//                                Encounter
///////////////////////////////////////////////////////////////////////////

// The tank bench's boss (docs/tank_sim.md, The bench): the shared Level 60 boss (level 63, 805 attack power, a 2.0 sec
// swing) on the paladin, with the stand-in healer at 600 HPS every 2 sec (1 to 3), a 3 minute fight. The presets were
// searched on the Anniversary encounters (tools/encounters), which the UI doesn't load; this is the bench's own default
// fight. The player's reaction time is the UI default, 200 ms, as the requests have.
const bench_encounter = (name: string, consumes: Consumes) =>
	PresetUtils.makePresetEncounter(
		name,
		Encounter.create({
			duration: 180,
			durationVariation: 20,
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
			tanks: [UnitReference.create({ type: UnitReference_Type.Player, index: 0 })],
			healingModel: HealingModel.create({ hps: 600, cadenceSeconds: 2, cadenceVariation: 1 }),
			raidBuffs: DefaultRaidBuffs,
			debuffs: DefaultDebuffs,
			buffs: DefaultIndividualBuffs,
			consumes,
			inFrontOfTarget: true,
		},
	);
export const EncounterLevel60Tank = bench_encounter('Generic boss, tanking', BalancedConsumes);
export const EncounterLevel60TankMaxThreat = bench_encounter('Generic boss, tanking (Max threat)', MaxThreatConsumes);
export const EncounterLevel60TankMaxSurvival = bench_encounter('Generic boss, tanking (Max survival)', MaxSurvivalConsumes);

///////////////////////////////////////////////////////////////////////////
//                                 Builds
///////////////////////////////////////////////////////////////////////////

// The three Level 60 tank presets (the user's ruling: threat against survival as weights, Balanced the default;
// docs/tank_sim.md). Undead sims best of the paladin's races at every weight: Touch of the Grave's drain heals and makes threat.
// All three seal Fury for its absorb. One seal on every boss, the one that wins the most bosses (user ruling
// 2026-12-05, tank_rotations-20261205-2): Max threat sealed Righteousness after Righteous Fury's 80% all threat
// (Blizzard 2026-12-04 class tuning, t/2438971), until the 2026-12-14 re-tune on the final tank objective, where Fury
// wins three of the four Hyjal bosses (it loses Gharalis).
const Level60TankOptions = { primarySeal: PaladinSeal.Fury, righteousFury: true, aura: PaladinAura.DevotionAura };

export const PresetBuildLevel60MaxThreat = PresetUtils.makePresetBuild('Level 60 Max threat', {
	tooltip:
		"Scored with survival weighed at 1/3 (docs/tank_sim.md). Seal of Fury, put back under 3 sec left; Shield Specialization 2 over Anticipation; Templar's Bulwark under 25% health. Consumables: Flask of Supreme Power, Greater Arcane Elixir and Elixir of Holy Power, Nightfin Soup, Wizard Oil.",
	gear: GearLevel60SyntheticMaxThreat,
	talents: TalentsLevel60,
	rotation: APLLevel60MaxThreat,
	race: Race.RaceUndead,
	professions: [Profession.Engineering, Profession.Blacksmithing],
	options: Level60TankOptions,
	encounter: EncounterLevel60TankMaxThreat,
});
export const PresetBuildLevel60Balanced = PresetUtils.makePresetBuild('Level 60 Balanced', {
	tooltip: "Scored with survival weighed at 1 (docs/tank_sim.md). Max threat's gear and Consecration at any mana, with Seal of Fury put back under 2 sec left and Templar's Bulwark under 25% health; the 2026-12-04 talents (Anticipation 2). Consumables: Flask of Supreme Power, Greater Arcane Elixir and Elixir of Holy Power, Nightfin Soup, Wizard Oil.",
	gear: GearLevel60SyntheticMaxThreat,
	talents: TalentsLevel60Balanced,
	rotation: APLLevel60Balanced,
	race: Race.RaceUndead,
	professions: [Profession.Engineering, Profession.Blacksmithing],
	options: Level60TankOptions,
	encounter: EncounterLevel60Tank,
});
export const PresetBuildLevel60MaxSurvival = PresetUtils.makePresetBuild('Level 60 Max survival', {
	tooltip: "Scored with survival weighed at 3 (docs/tank_sim.md). Seal of Fury (its absorb) and Consecration above 60% mana; Templar's Bulwark under 25% health; Anticipation 5 and Sanctified Judgement 3 since the 2026-12-21 re-search; its own enchants (Necklace Agility); Dirge's Kickin' Chimaerok Chops for the soup (Flask of Supreme Power, Greater Arcane Elixir and Elixir of Holy Power, Wizard Oil).",
	gear: GearLevel60SyntheticMaxSurvival,
	talents: TalentsLevel60MaxSurvival,
	rotation: APLLevel60MaxSurvival,
	race: Race.RaceUndead,
	professions: [Profession.Engineering, Profession.Blacksmithing],
	options: Level60TankOptions,
	encounter: EncounterLevel60TankMaxSurvival,
});
