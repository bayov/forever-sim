import { Phase } from '../core/constants/other.js';
import * as PresetUtils from '../core/preset_utils.js';
import {
	Conjured,
	Consumes,
	Debuffs,
	Encounter,
	FirePowerBuff,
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
	ShadowPowerBuff,
	SpellPowerBuff,
	SpiritElixir,
	Stat,
	SunderRamp,
	TristateEffect,
	WeaponImbue,
	ZanzaBuff,
} from '../core/proto/common.js';
import { ShadowPriest_Options as Options, ShadowPriest_Options_Armor as Armor } from '../core/proto/priest.js';
import { SavedTalents } from '../core/proto/ui.js';
import { Stats } from '../core/proto_utils/stats.js';
import Level60APL from './apls/level60.apl.json';
import Level60SmiteAPL from './apls/level60_smite.apl.json';
import Level60Phase1SmiteGear from './gear_sets/level60_phase1_synthetic_smite.gear.json';
import Level60Phase1SyntheticGear from './gear_sets/level60_phase1_synthetic.gear.json';

// Preset options for this spec.
// Eventually we will import these values for the raid sim too, so its good to
// keep them in a separate file.

///////////////////////////////////////////////////////////////////////////
//                                 Gear Presets
///////////////////////////////////////////////////////////////////////////

// A guess at Phase 1 BiS under Forever, made of the synthetic items in
// tools/database/forever_synthetic_items_priest.go (ids from 995000, not in the game).
//
// Forever's level 60 gear in the client is not tuned yet, and Molten Core and Onyxia have no
// Forever data, so a gear search on real items ends up in Classic gear. The synthetic items
// take the place of the Era Phase 1 shadow BiS (the Molten Core tier, Choker of the Fire Lord,
// Mana Igniting Cord, the Molten Core rings) by the cross-class standard
// (orchestration/standards.md): one item level table (66 for the tier slots, 71 for neck, back,
// wrist, waist, rings and wand) on Forever's caster budget (standards 1b: spell power at 0.86,
// each armor piece's linear total set by its slot and item level, four stat lines a piece by the
// 1.7-norm shape check), in the fair stat mix from Season of Discovery's level 60 shadow priest
// BiS (standards 5a: 16% Stamina, 15% Intellect, 10% Spirit, 37% spell power, 11% hit, 10% crit,
// the hit going to the cap first; the file has the table and every piece's numbers). Totals:
// armor 710.9, the staff 194.2 (Forever's caster staff rate, item level 76), the wand 21.2. The
// staff with Forever's Enchant 2H Weapon - Spellblasting (+65 spell power) is 28.8 ahead of the
// sword and off hand (149.1 + 43.4) with Mighty Intellect at 180 sec. The set has 398 spell
// power with the staff, 7% crit from items and 10% hit, which with Shadow Focus and the 2 piece
// bonus is the 16% a level 63 boss needs. Only the head and shoulders carry Raiments of
// Conviction, Forever's Tier 1 shadow set, so only its 2 piece (1% hit) is live. Its 4 and 5
// piece (21 spell power against Undead, Devouring Plague without a cooldown) would add 40.2 DPS
// at 180 sec (4.7%).
//
// The trinkets are synthetic (standards 1b and 8a): Forever has none of the old dungeon
// trinkets, Talisman of Ephemeral Power is a Molten Core drop, and the sim does not have
// Forever's launch trinkets. A stat trinket (36 spell power, 15 crit rating, 45.9 linear) and an
// on-use trinket (140 spell power for 20 sec every 2 min on the shared trinket cooldown, about
// 27 weighted points over 180 sec), the same pair for both specs. The bundled gear round
// (2026-10-13: the 1b budget and the trinkets) moved the Level 60 build from 844.8 to 853.7 at
// 180 sec.
//
// The enchants are the best that Phase 1 has outside the raids (7.5 ahead of the earlier
// picks): Lesser Arcanum of Voracity (Intellect) on the head, Forever's Enchant Necklace - Spell
// Power, the Mystic Rugged Armor Kit (6 spell power) on chest, hands, legs and feet, Enchant
// Bracer - Greater Spellpower (16) and Spellblasting on the staff. Forever's Revelation is not
// used: its proc model is a guess made for shaman shocks. No Phase 1 shoulder or cloak enchant
// does anything for a caster outside the raids.
export const GearLevel60Phase1Synthetic = PresetUtils.makePresetGear('Shadow', Level60Phase1SyntheticGear, {
	tooltip: 'A guess at Phase 1 BiS under Forever, made of synthetic items that are not in the game.',
	group: 'Synthetic',
});

// The same set for the Smite build without hit rating: Holy Precision gives Smite, Holy Fire and
// Penance 18%, so it has its own pieces in the Smite stat mix (SoD's shadow proportions without
// hit: 16.6% Stamina, 17.8% Intellect, 10% Spirit, 43.5% spell power, 12.2% crit; armor 708.2,
// staff 194.0, wand 21.5) and the same two trinkets. The staff is 29.8 ahead of the sword and
// off hand, and the bundled gear round moved Smite from 711.1 to 708.1 at 180 sec. Its hands
// take Forever's Enchant Gloves - Holy Power (+20 Holy damage, 5.1 ahead of the armor kit). Its
// head and shoulders carry Vestments of Conviction, Forever's Tier 1 Discipline and Holy set, so
// only its 2 piece (10 Spirit) is live; the 4 and 5 piece (9 spell damage, Penance 1 sec
// shorter) would add 4.7.
export const GearLevel60Phase1Smite = PresetUtils.makePresetGear('Smite', Level60Phase1SmiteGear, {
	tooltip: 'The synthetic Phase 1 set with the Discipline and Holy Tier 1 bonuses, for the Smite build.',
	group: 'Synthetic',
});

export const GearPresets = {
	[Phase.Phase1]: [GearLevel60Phase1Synthetic, GearLevel60Phase1Smite],
};

export const DefaultGear = GearPresets[Phase.Phase1][0];

///////////////////////////////////////////////////////////////////////////
//                                 APL Presets
///////////////////////////////////////////////////////////////////////////

// The tools/rotopt priest_shadow template after a knob search on the Level 60 build (3000
// iterations a candidate, 20000 to confirm, at 120, 180 and 300 sec, 2026-10-12). Shadowform
// 3 sec before the pull and a Mind Blast 1.5 sec before it that lands at 0 (+7.4), Shadow Word:
// Pain and Devouring Plague whenever they are down and off cooldown, Inner Focus on Mind Blast, Mind Blast and
// Shadow Word: Death on cooldown, Mind Flay to fill. All three lengths agree on it.
// - Mind Flay is not clipped for Mind Blast. Mind Blast's 5.5 sec cooldown against back to back
//   3 sec channels rarely comes up mid channel, so clipping gives up ticks for half a Mind Blast
//   more a fight: 10.6 behind after the first tick at 180 sec.
//   At 120 sec clipping it after its second tick is 2.5 ahead; the rotation keeps the 180 sec
//   answer, which 300 sec agrees with.
// - Mind Flay is clipped after its second tick when Shadow Word: Pain or Devouring Plague fell
//   off during it, so the damage over time spell goes back up sooner (+3.6 at 180 sec). Without
//   it a 3 sec channel left either one down for up to 3 sec.
// - Vampiric Embrace is left out. It heals the party and deals no damage, and keeping it up costs
//   17.6 DPS at 180 sec in GCDs. A raid that wants its healing can turn the knob on.
// - Shadow Word: Death above Mind Blast since client 70425 (18 sec cooldown, 200% crits in
//   Shadowform): +1.5 / +1.8 / +1.7 at 120 / 180 / 300 sec. Inner Focus still waits for Mind
//   Blast.
// - Starshards (Night Elf) and Chastise (Dwarf) are left out. In Shadowform a Starshards tick
//   hits no harder than a Mind Flay tick and the 6 sec channel holds up Mind Blast, 30 DPS
//   lost at any length. Chastise loses 4.7 to the Mind Flay GCD it takes.
// - Dark Sacrifice (Undead) under 10% mana. Level 60 never gets that low (about 13 min to
//   empty); Shadow + Holy does since 70425, and casts it only when it must (+2.9 / +5.8 / +2.1
//   against 40%).
// - Troll: Shadowguard 3 sec before the pull, with Shadowform at -4.5 sec for it, and again
//   before Mind Flay once its 3 charges are spent with 60 sec or more left and above 40% mana.
//   The raid's 2 hits a minute fire its strikes at the boss: +10.6 / +8.9 / +7.2 at 120 / 180
//   / 300 sec for a Troll (2026-10-23). The other races only warn on its lines.
// - The on-use trinket and the Major Spellblasting Potion go at -0.1 sec so the pre-cast Mind
//   Blast landing at 0 gets them (rotation auditor, 2026-10-13): +1.0 / +0.7 / +0.4 at 120 / 180
//   / 300 sec, the same for Shadow + Holy. The trinket the line names is Chained Essence of
//   Eranikus, whose cloud doesn't reach the boss from range since 2027-01-01. The line still
//   holds the other trinket back 20 sec, and without it both builds lose 0.2 to 0.9, so it stays
//   until the sets drop that trinket.
//
// Client 70425 (2026-10-16): Devouring Plague's cooldown is 24 sec, as long as its damage over
// time, so it stays up all fight. The knob search on the new talents, with the raid hits,
// keeps the rest of the rotation: 921.4 / 924.9 / 921.9 at 120 / 180 / 300 sec as an Undead.
// Inner Focus right before Devouring Plague (now free under it) is no better.
//
// A hand audit of the timeline on the final build (2026-10-12): Shadowform holds all fight,
// Shadow Weaving reaches 5 stacks 6 sec in and stays there, Inner Focus goes on the first Mind
// Blast and again after its 3 min, Shadow Word: Pain and Devouring Plague go back up within a GCD
// of falling off, no GCD is idle, and mana stays above 6000.
//
// The knob search on the 2026-10-23 sim keeps every knob at 120 / 180 / 300 sec. For Shadow +
// Holy, Shadow Word: Death below Mind Blast is +2.2 at 300 sec but -1.0 at 180, so it stays.
//
// Wand Shoot (2026-10-23, forever-wiki/sim-status.md): from 10% mana to 20% with a minute or
// more to go, and when nothing else can be cast. The Shadow build never runs that low; Shadow +
// Holy goes from 916.0 / 918.9 / 829.7 / 711.6 to 916.0 / 918.9 / 859.3 / 786.4 at 120 / 180 /
// 300 / 480 sec.
export const APLLevel60 = PresetUtils.makePresetAPLRotation('Shadow', Level60APL, {
	tooltip: "The optimizer's best level 60 rotation: both damage over time spells up, Mind Blast and Shadow Word: Death on cooldown, Mind Flay to fill.",
	group: 'Synthetic',
});

// The tools/rotopt priest_smite template after a knob search on the Smite talents (3000
// iterations a candidate, 20000 to confirm, at 120, 180 and 300 sec, 2026-10-12): Power
// Infusion on cooldown after a Smite 2 sec before the pull that lands at 0 (+6.0), Holy Fire
// whenever its damage over time is down (Power in Light gives
// Smite 10% while it is up), Shadow Word: Pain, Devouring Plague above 60% mana, Chastise for a
// Dwarf, Inner Focus on cooldown for the next Smite, then rank 8 Smite while the mana lasts the fight
// at 35 mana a second and rank 7 Smite after. Forever's downranking penalty (Blizzard's
// development notes, 2026-10-01; foreverchanges.pro/downranking's measured size, see notes.md)
// leaves rank 7 (level 46) its full coefficient at 60 and the earlier rank 4 fallback none: the
// old rotation would fall to 701.4 / 545.0 at 180 / 300 sec, this one is 706.5 / 643.8.
// The search drops the spells that give the least damage for their mana: Mind Blast, Shadow
// Word: Death and even Penance (385 mana for three 92 damage bolts). Shadow Word: Death comes
// back once, when a Smite would no longer land before the fight ends: 725.5 / 716.5 / 645.7
// against 719.7 / 713.5 / 644.5 at 120 / 180 / 300 sec (rotation audit 19b, 2026-10-15). A timeline shows Smite
// every 2 sec (Divine Fury) and Holy Fire back up within a cast of falling off.
//
// Client 70425 (2026-10-16) cut Devouring Plague's cooldown to 24 sec, which would spend
// Smite's mana: the 40% floor fell to 733.2 / 709.5 / 617.9 at 120 / 180 / 300 sec. Above 60%
// with Inner Focus on cooldown it is 727.8 / 714.6 / 642.2 on the old talents; at 300 sec
// leaving it out is better still (+16), at 120 sec the 40% floor (+5). Devouring Plague is
// free under Inner Focus (its fourth class mask word), but Inner Focus on it is behind.
//
// Power in Light also counts Shadow Word: Pain since 70425 (update ledger PRI-70425-03), so
// Holy Fire's damage over time is no longer needed for it, and its mana goes to Smite:
// 744.0 / 724.6 / 639.7 at 120 / 180 / 300 sec against 729.3 / 716.8 / 646.6 with it, with
// Devouring Plague now above 80% mana (2026-10-16). The notes above are from before.
//
// The knob search on the 2026-10-23 sim (seeds 1 and 1000003) finds nothing positive at all three
// lengths: Devouring Plague above 50% mana is +4.5 at 120 sec and -7.3 at 180, Holy Fire -21.8 /
// -10.6 / +9.5, and floors on mana per second of fight left for either lose at 180 sec.
//
// Wand Shoot (2026-10-23, forever-wiki/sim-status.md): from 10% mana to 20% with a minute or
// more to go, and when nothing else can be cast: 785.6 / 765.4 / 675.3 / 580.4 to 785.7 /
// 765.7 / 689.6 / 619.4 at 120 / 180 / 300 / 480 sec.
export const APLLevel60Smite = PresetUtils.makePresetAPLRotation('Smite', Level60SmiteAPL, {
	tooltip: "The optimizer's best rotation for the Smite talents: Shadow Word: Pain up for Power in Light, Smite to fill, a lower rank once mana runs short.",
	group: 'Synthetic',
});

export const APLPresets = {
	[Phase.Phase1]: [APLLevel60, APLLevel60Smite],
};

export const DefaultAPL = APLPresets[Phase.Phase1][0];

///////////////////////////////////////////////////////////////////////////
//                                 Talent Presets
///////////////////////////////////////////////////////////////////////////

// Talent searches (tools/rotopt -talent-search, 3000 iterations a move, 20000 to confirm) on
// the synthetic Phase 1 set at 180 sec, then again at 300 sec and after every knob search,
// from deep Shadow with Discipline, deep Shadow with Holy, and 31 Discipline (Power Infusion)
// with 20 Shadow. On 2026-10-13 (the bundled gear round, searches rerun) the build is 853.5 / 854.4 / 851.7 at
// 120 / 180 / 300 sec as an Undead.
//
// Client 70425 (2026-10-16) removed Shadow Affinity, added Dark Inspiration, moved Mental
// Strength up and cut it to 2% a rank, made Improved Mind Flay grow tick by tick, widened Twin
// Disciplines to Mind Flay and Shadow Word: Death, and the raid hits made pushback count. The
// search from the carried over build (Shadow Affinity's points in Dark Inspiration) trades
// Holy Precision (hit for Holy spells only) and Martyrdom for Twilight Focus 3 (70% chance to
// ignore pushback on Mind Blast and Mind Flay) and Early Demise 2: 914.1 / 917.5 / 914.6 to
// 919.9 / 923.1 / 920.2 as an Undead, 924.6 / 928.6 / 926.0 as a Human. The notes below are
// from before 70425.
// - Shadow 31: Shadow Focus 5, Improved Shadow Word: Pain, Improved Mind Blast 5, Mind Flay
//   and Improved Mind Flay 2, Shadow Weaving 3, Devouring Contagion 2, Darkness 5, Shadowform.
//   Shadow Affinity and a point of Shadow Reach only fill the rows (threat and range).
// - Discipline 15: Twin Disciplines 5 (13 DPS), Mental Strength (5 before Silent Resolve, now 4),
//   Inner Focus (about 1). These were measured on the first synthetic set (more spell power),
//   the searches on the final set end on the same build.
//   Meditation and the row 2 points fill the rows (Mental Agility went for Silent Resolve).
// - Early Demise 2 in place of 2 Mental Strength is 0.7 behind.
// - The Power Infusion build loses Shadowform and is out of mana 107 sec in: 601 at 180 sec.
// - Silent Resolve 3 is a must-take (standards 26, 2026-10-23: threat, since Forever removed Shadow
//   Affinity). The talent search with it pinned (`tools/rotopt -require silentResolve`, scored at
//   120, 180 and 300 sec from two starts) pays for it with Mental Agility, a point of Mental
//   Strength and a point of Meditation: 959.8 / 962.7 / 959.0 to 958.7 / 961.8 / 958.0 at 120 /
//   180 / 300 sec (20000 iterations, seeds 1 and 1000003 within 0.4), a cost of 1.1 / 0.9 / 1.0.
//   Taking all 3 points from Meditation instead costs 61 at 300 sec (mana), and the 180 sec search's
//   Meditation 1 build costs 9.
export const TalentsLevel60 = PresetUtils.makePresetTalents('Shadow', SavedTalents.create({ talentsString: '02530100103-3-50042201231302251' }), {
	tooltip:
		'Level 60 talents from the talent search: deep Shadow with Twin Disciplines, Silent Resolve (threat), Wand Specialization 2, Mental Strength 1, Meditation 1, Inner Focus and Twilight Focus.',
	group: 'Synthetic',
});

// Client 70425 (2026-10-16): the Shadow points follow Level 60's (Early Demise 2 from Holy Reach,
// which only adds range), so it keeps 18 Holy points: 874.8 / 878.7 / 863.5 to 878.1 / 881.7 /
// 866.5 as an Undead, 882.0 / 886.4 / 802.9 as a Human, 4.5% behind Level 60 at 180 sec. An
// unconstrained search leaves Holy for the Level 60 build (923.4). The notes below are from
// before 70425.
// The same Shadow points with 20 in Holy instead of Discipline (Twilight Focus, Spell Warding,
// Inspiration, Improved Healing and the rest of the healing utility a raid may ask for). None of
// the Holy talents adds Shadow damage, so it gives up Twin Disciplines and Mental Strength:
// 834.8 / 832.7 / 830.9 at 120 / 180 / 300 sec as an Undead on its own consumes (see the build),
// 2.5% behind at 180 sec. A talent search from it trades Holy points for Twin Disciplines and
// Shadow (+9.8 with 13 Holy), which defeats the build's purpose, so it keeps its 20 Holy. With
// Dark Sacrifice left out of the rotation it would gain 5.1 (837.1).
export const TalentsLevel60Holy = PresetUtils.makePresetTalents('Shadow + Holy', SavedTalents.create({ talentsString: '-3025011303-50052101231302251' }), {
	tooltip: 'The Shadow points with 18 Holy points for healing utility, about 42 DPS behind.',
	group: 'Synthetic',
});

// A Holy damage priest: Smite, Holy Fire and Penance instead of Shadowform. Forever's
// Discipline tree is built for it (Power in Light, Twin Disciplines, Penance, Holy Precision),
// so it is its own spec here. Talent searches from 31 Discipline with 20 Holy, 31 Holy with 20
// Discipline and 31 Discipline with 20 Shadow (3000 iterations a move, 20000 to confirm, 180
// sec) end on 31 Discipline (Power in Light 5, Twin Disciplines 5, Holy Precision 3, Mental
// Agility 3, Inner Focus, Meditation 3, Mental Strength 5, Penance, Power Infusion) and 17 Holy
// (Holy Specialization 5, Divine Fury 5, Searing Light 2) with 3 points of Shadow Focus for
// Shadow Word: Pain's hit. The deep Holy start ends at 608.9.
//
// On its own set with its own consumes (see the build) it is 712.4 / 706.5 / 643.8 at 120 / 180
// / 300 sec as an Undead, whose Dark Sacrifice comes when the mana runs low. Client 70425 (2026-10-16,
// with the raid hits): Twilight Focus 3 in place of Inspiration (70% chance to ignore pushback
// on Smite and Holy Fire), 712.7 / 700.9 / 637.2 to 723.2 / 710.6 / 641.0, 23% behind Shadow
// at 180 sec. That is 17% behind
// Shadow at 180 sec and 24% at 300: Smite is a mana hungry filler and nothing in the tree halves its cost the way
// Shadowform does for Shadow spells.
// Round 70753 exploration (2026-11-03): a talent search from 26 Discipline (Penance) with 25 Holy (Spiritual
// Guidance 5) gives up Penance and Power Infusion for Spiritual Guidance (8% of Spirit as spell damage), Holy
// Reach and 7 Shadow points (Shadow Focus 5, Improved Shadow Word: Pain 2, which keep Power in Light's Shadow
// Word: Pain landing and up): 19 Discipline / 25 Holy / 7 Shadow, 790.5 / 781.0 / 713.5 at 120 / 180 / 300 sec
// against the Power Infusion build's 777.8 / 762.0 / 687.9 (20000 iterations, seeds 1 and 1000003 within 0.3).
// The rotation is unchanged (its Power Infusion line is inert without the talent). A 20 Discipline / 31 Shadow
// build casting Smite in Shadowform in place of Mind Flay reaches 801.9 / 804.7 / 795.9 but is a weaker Shadow
// priest (15% behind it), so it is not a preset (user ruling 2026-11-03).
export const TalentsLevel60Smite = PresetUtils.makePresetTalents('Smite', SavedTalents.create({ talentsString: '50203203103-305051102120005-50002' }), {
	tooltip: 'Holy damage talents: 19 Discipline (Power in Light, Holy Precision, Inner Focus), 25 Holy (Divine Fury, Searing Light, Spiritual Guidance) and 7 Shadow for Shadow Word: Pain.',
	group: 'Synthetic',
});

export const TalentPresets = {
	[Phase.Phase1]: [TalentsLevel60, TalentsLevel60Holy, TalentsLevel60Smite],
};

export const DefaultTalents = TalentPresets[Phase.Phase1][0];

///////////////////////////////////////////////////////////////////////////
//                                 Options
///////////////////////////////////////////////////////////////////////////

export const DefaultOptions = Options.create({
	armor: Armor.InnerFire,
});

// The level 60 consumes, tried in and out of the set on the Level 60 talents (180 sec, 20000
// iterations, 2026-10-12, before Inner Focus joined the build):
// - Lobster Stew (28 spell damage under Forever) is 2.8 ahead of Nightfin Soup (22), which is
//   7.9 ahead of Runn Tum Tuber Surprise and 3.1 ahead of Grilled Squid.
// - Goblin Sapper Charge +3.7 at 5 yd. A filler explosive takes a GCD and costs 4. Rechecked
//   2026-10-23 (standards 11, 5000 iterations at 180 sec): the sapper was +4.6 on Shadow and +4.1
//   on Shadow + Holy, and every filler explosive cost them 5 to 8. Since 2026-11-01 the priest
//   stands at range (22 yd for Shadow since 2026-11-02, OtherDefaults), out of the Sapper's 10 yd
//   reach, so it takes no explosive (the EZ-Thro Dark Bomb lost 5.6 to 6.7 at 25 yd).
// - Elixir of the Owl (25 Intellect, 2% crit) +16.4 over the Elixir of Wisdom, the Elixir of
//   Greater Intellect only +2.8 (Arcane Brilliance is on). A character takes one of the five 2%
//   crit elixirs (Mongoose, Grizzly, Owl, Sages, Whale); the Elixir of Sages on top of the Owl
//   would add 13.9. Spirit adds nothing, so the Spirit elixir slot stays empty. Greater Arcane Elixir is worth 16.0, Elixir of Shadow Power 18.3.
// - Major Spellblasting Potion (47 spell damage for 30 sec) +8.2 over the Major Mana Potion.
// - Wizard Oil +11. Brilliant Wizard Oil would be 12.5 ahead, but Forever's Phase 1 doesn't have it (standards 8a).
//   Shadow Oil and Dragonbreath Chili add nothing.
// - Flask of Supreme Power is 68 ahead of the Flask of Distilled Wisdom.
// - Cerebral Cortex Compound (25 Intellect, a Blasted Lands quest) +3.2 at 120 / 180 / 300 sec.
// - Mana never runs out (about 25 min to empty), so Mageblood adds nothing and is left out.
//   The rune is kept for longer fights.
export const DefaultConsumes = Consumes.create({
	defaultConjured: Conjured.ConjuredDemonicRune,
	defaultPotion: Potions.MajorSpellblastingPotion,
	// The fight is in a natural flask zone (standards 11), but the best natural flask, Aggression, is 54
	// / 52 / 69 behind the Flask of Supreme Power on Shadow / Shadow + Holy / Smite at 180 sec.
	flask: Flask.FlaskOfSupremePower,
	food: Food.FoodLobsterStew,
	intellectElixir: IntellectElixir.ElixirOfTheOwl,
	mainHandImbue: WeaponImbue.WizardOil,
	shadowPowerBuff: ShadowPowerBuff.ElixirOfShadowPower,
	spellPowerBuff: SpellPowerBuff.GreaterArcaneElixir,
	zanzaBuff: ZanzaBuff.CerebralCortexCompound,
});

// The shared level 60 raid of tools/rotopt/mksettings for a caster: both paladin blessings but
// Wisdom in place of Might, Arcane Brilliance, Mana Spring from a shaman in the group, and every
// debuff. Forever has no Curse of Shadow, its Curse of the Elements raises Shadow damage
// (10%), and Shadow Weaving is the priest's own talent under Forever.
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

export const DefaultIndividualBuffs = IndividualBuffs.create({
	blessingOfKings: true,
	blessingOfWisdom: TristateEffect.TristateEffectImproved,
	fengusFerocity: false,
	moldarsMoxie: false,
	rallyingCryOfTheDragonslayer: false,
	slipkiksSavvy: false,
	songflowerSerenade: false,
	spiritOfZandalar: false,
	warchiefsBlessing: false,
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
	// The raid's Sunder Armor builds up from the pull (standard 32): a warrior tank stacks it and a DPS warrior casts one on its first GCD.
	sunderRamp: SunderRamp.create({ tank: true, pullSunders: 1 }),
	thunderClap: TristateEffect.TristateEffectImproved,
});

// Engineering was for the Goblin Sapper Charge. Tailoring is the priest's crafting, nothing in the
// presets needs it. Each build casts from the longest range every spell of its rotation reaches
// (standards 33; 25 yd from 2026-11-01, 5 yd before): Shadow and Shadow + Holy from Mind Flay's 20
// yd, 22 with Shadow Reach 1/2, Smite from 30.
export const DistanceShadow = 22;
export const DistanceSmite = 30;
export const OtherDefaults = {
	// The gap from a channel's end to the next cast. The client queues a spell behind a hard cast but not behind a
	// channel, so even the top players wait: Warcraft Logs, 24 top-ranked Shadow priests, 660 full Mind Flays, median
	// 116 ms [101, 129] (90th-percentile ranks 190, the fastest quarter 72), while the same players chain hard casts at
	// a 1 ms median. 115 ms is the user's ruling of 2026-12-27; it was 50. wowsims/forever draws 100-250 ms (EV-0255).
	channelClipDelay: 115,
	distanceFromTarget: DistanceShadow,
	profession1: Profession.Engineering,
	profession2: Profession.Tailoring,
	race: Race.RaceUndead,
};

///////////////////////////////////////////////////////////////////////////
//                                 Builds
///////////////////////////////////////////////////////////////////////////

// The level 60 raid setup: the sim's default boss (level 63, 3731 armor, type Unknown: a generic boss), a 2:50
// fight, and the default buffs, debuffs and consumes, like the enhancement shaman's.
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

// Every race a priest can be under Forever, on the Level 60 build (20000 iterations, standard
// error 0.2 or less, seeds 1 and 1000003 within 0.4 of each other; the numbers are seed 1), at
// 120 / 180 / 300 sec (2026-10-23, the wowsims/forever alignment round: natural flask zone,
// wand, Troll Shadowguard):
//   Human     959.8 / 962.7 / 959.0  (best overall and Alliance)
//   Dwarf     954.5 / 957.2 / 953.6
//   Troll     954.3 / 955.5 / 950.2  (best Horde, Shadowguard; 0.9 ahead of the Undead at 180 sec on both seed sets)
//   Night Elf 953.2 / 954.6 / 950.8
//   Undead    951.8 / 954.6 / 950.9
//   Gnome     949.4 / 952.4 / 948.4
// The table is from before Silent Resolve (below), which costs every race about 1 DPS (Human
// 958.7 / 961.8 / 958.0), so the order holds.
// The talent and knob searches on this round's sim keep the build and the rotation. Client 70425 made Human's Ruthless 2% crit with any weapon (and spell), which puts Human ahead
// of Undead's Touch of the Grave. Troll's Berserking only speeds up Mind Blast's cast, channels
// and the GCD do not speed up, so it is worth nothing. Starshards and Chastise lose DPS (see the
// rotation).
// Race re-pick (2026-10-27, standards 29 and 16, after dev notes post 8: Orc Blood Fury 2 min, Troll
// Berserking 15 sec, Undead Touch of the Grave 15 sec): Level 60 and Level 60 + Holy move to the Undead.
// At 180 sec (verify.py, 20000 iterations, seed 1): Level 60 952.8 against the Human's 949.2, Level 60 +
// Holy 910.5 against 906.8.
// Round 70753 (2026-11-03, client 1.60.1.70753 and the 2026-11-02 notes, Classic race base stats): the
// talent and knob searches keep every build and rotation, and the Undead stays best. At 180 sec (20000
// iterations, seed 1; seed 1000003 within 0.3), each race on its own rotation and gear (req/races):
//   Level 60:        Undead 948.7, Troll 945.5, Human 944.8, Night Elf 944.5, Dwarf 941.9, Gnome 941.5
//   Level 60 + Holy: Undead 906.6, Troll 903.2, Human 902.4, Night Elf 902.1, Dwarf 899.7, Gnome 899.4
// Level 60 at 120 / 180 / 300 sec: 944.7 / 948.7 / 946.0; Level 60 + Holy 902.3 / 906.6 / 873.9.
export const PresetBuildLevel60 = PresetUtils.makePresetBuild('Shadow', {
	group: 'Synthetic',
	tooltip: 'Level 60 Undead on the synthetic Phase 1 gear with the Shadow rotation, in a 2:50 raid fight.',
	gear: GearLevel60Phase1Synthetic,
	talents: TalentsLevel60,
	rotation: APLLevel60,
	encounter: EncounterLevel60,
	race: Race.RaceUndead,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	distanceFromTarget: DistanceShadow,
	options: DefaultOptions,
});
// Without Twin Disciplines and Mental Strength the Holy build runs low on a long fight, so it
// adds the Greater Mageblood Elixir. With it the Major Spellblasting Potion beat the Major Mana
// Potion at every length on the earlier gear (rotation audit, 2026-10-12). Every race on it
// (2026-10-23, the alignment round, 20000 iterations, seeds 1 and 1000003 within 0.3, 120 / 180 / 300 sec):
//   Human     915.5 / 918.9 / 858.8  (best at 180 sec, and best Alliance)
//   Dwarf     909.7 / 913.2 / 852.6
//   Troll     910.2 / 912.0 / 845.7  (best Horde at 180 sec, 0.7 ahead of the Undead on both seed sets)
//   Undead    908.2 / 911.3 / 876.9  (best at 300 sec)
//   Night Elf 909.0 / 911.1 / 851.2
//   Gnome     905.4 / 909.0 / 859.8
// Devouring Plague every 24 sec (client 70425) empties the mana before 300 sec. Undead's Dark
// Sacrifice keeps it going (876.9 at 300 sec); the wand carries the rest. The Major Mana Potion
// is 10.0 behind the Major Spellblasting Potion at 180 sec and 47.6 ahead at 300 (906.4). The preset follows
// the 180 sec fight like the others and takes the Human.
export const ConsumesHoly = Consumes.create({
	...DefaultConsumes,
	manaRegenElixir: ManaRegenElixir.GreaterMagebloodElixir,
});

export const EncounterLevel60Holy = PresetUtils.makePresetEncounter('Shadow + Holy', EncounterLevel60.encounter, {
	tanks: [],
	raidBuffs: DefaultRaidBuffs,
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: ConsumesHoly,
});

export const PresetBuildLevel60Holy = PresetUtils.makePresetBuild('Shadow + Holy', {
	group: 'Synthetic',
	tooltip:
		'Level 60 Undead with the Holy sub tree talents and Greater Mageblood, 42 DPS behind Shadow. Dark Sacrifice holds it at 865.1 at 300 sec, where a Human runs out of mana (802.9).',
	gear: GearLevel60Phase1Synthetic,
	talents: TalentsLevel60Holy,
	rotation: APLLevel60,
	encounter: EncounterLevel60Holy,
	race: Race.RaceUndead,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	distanceFromTarget: DistanceShadow,
	options: DefaultOptions,
});

// The Smite build is short of mana, so its consumes keep the Major Mana Potion (the Major
// Spellblasting Potion is 49.7 behind at 180 sec in the 2026-10-23 round, the Dragonfire Potion 51.8) and add the Greater Mageblood Elixir. Forever
// turns the Elixir of Greater Firepower into the Elixir of Holy Power (40 Holy damage) for Smite
// and Holy Fire: +15.8 at 180 sec. The Elixir of Greater Spirit adds 0.2 (1.1 at 300 sec), the
// Elixir of Sages would add 6.4 but is a second crit elixir. Kreeg's Stout Beatdown is a Dire
// Maul item, which the presets leave out like the full Arcanums; it would add -0.2 / +0.2 /
// +0.9 at 120 / 180 / 300 sec. The Flask of Distilled Wisdom is 71 behind the Flask of Supreme
// Power even here. From range (25 yd from 2026-11-01, 30 since 2026-11-02) the Goblin Sapper Charge and the Goblin Land Mine are
// out of their 10 yd reach, and the EZ-Thro Dark Bomb ties no explosive (+0.4 at 180 sec, 3000
// iterations), so Smite takes none (standards 11).
export const ConsumesSmite = Consumes.create({
	...DefaultConsumes,
	defaultPotion: Potions.MajorManaPotion,
	firePowerBuff: FirePowerBuff.ElixirOfGreaterFirepower,
	manaRegenElixir: ManaRegenElixir.GreaterMagebloodElixir,
	spiritElixir: SpiritElixir.ElixirOfGreaterSpirit,
});

export const EncounterLevel60Smite = PresetUtils.makePresetEncounter('Smite', EncounterLevel60.encounter, {
	tanks: [],
	raidBuffs: DefaultRaidBuffs,
	debuffs: DefaultDebuffs,
	buffs: DefaultIndividualBuffs,
	consumes: ConsumesSmite,
});

// Smite as every race on its set and consumes (20000 iterations, 120 / 180 / 300 sec,
// 2026-10-23, the alignment round, seeds 1 and 1000003 within 0.6):
//   Undead    786.1 / 765.7 / 689.7  (best overall and Horde)
//   Gnome     781.2 / 742.8 / 664.6  (best Alliance)
//   Human     777.3 / 737.5 / 662.0
//   Dwarf     773.3 / 731.9 / 655.6  (the generic boss is no Humanoid, so no Chastise)
//   Night Elf 773.0 / 731.1 / 654.8
//   Troll     773.0 / 730.4 / 654.5
// Undead's Dark Sacrifice and Gnome's larger mana pool and cheaper Eureka! casts are worth the
// most once the mana runs out.
// Round 70753 (2026-11-03, Classic race base stats): Undead 762.0, Gnome 741.0, Human 737.7, Night Elf
// 734.7, Troll 732.9, Dwarf 730.1 at 180 sec (seed 1; seed 1000003 within 0.4); the Undead at 120 / 180 /
// 300 sec: 777.8 / 762.0 / 687.9. The talent and knob searches keep the build and the rotation.
// With the Spiritual Guidance talents (round 70753 exploration, 2026-11-03), each race on its own rotation
// (req/races, searched again on the new talents): Undead 781.0 (best overall and Horde), Gnome 762.2 (best
// Alliance), Human 757.6, Troll 752.9, Night Elf 749.5, Dwarf 746.7 at 180 sec (20000 iterations, seed 1); the
// Undead at 120 / 180 / 300 sec: 790.5 / 781.0 / 713.5.
export const PresetBuildLevel60Smite = PresetUtils.makePresetBuild('Smite', {
	group: 'Synthetic',
	tooltip: 'Level 60 Undead Holy damage priest (Smite, Power Infusion) on the synthetic Phase 1 gear, 22% behind Shadow.',
	gear: GearLevel60Phase1Smite,
	talents: TalentsLevel60Smite,
	rotation: APLLevel60Smite,
	encounter: EncounterLevel60Smite,
	race: Race.RaceUndead,
	level: 60,
	bonusTalentPoints: 0,
	professions: [OtherDefaults.profession1, OtherDefaults.profession2],
	distanceFromTarget: DistanceSmite,
	options: DefaultOptions,
});
