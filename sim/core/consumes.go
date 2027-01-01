package core

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Registers all consume-related effects to the Agent.
// TODO: Classic Consumes
func applyConsumeEffects(agent Agent, raidBuffs *proto.RaidBuffs) {
	character := agent.GetCharacter()
	consumes := character.Consumes

	if consumes == nil {
		return
	}

	applyFlaskConsumes(character, consumes)
	applyWeaponImbueConsumes(character, consumes)
	applyFoodConsumes(character, consumes)
	applyDefensiveBuffConsumes(character, consumes)
	applyPhysicalBuffConsumes(character, consumes)
	applySpellBuffConsumes(character, consumes, raidBuffs)
	applyZanzaBuffConsumes(character, consumes)
	applyForeverElixirCrit(character, consumes)
	applyHitConsumableConsumes(character, consumes)
	applyMiscConsumes(character, consumes.MiscConsumes)
	applyForceElixir(character, consumes)

	registerPotionCD(agent, consumes)
	registerConjuredCD(agent, consumes)
	registerExplosivesCD(agent, consumes)
	registerOilOfImmolationCD(agent, consumes)
}

// Under Forever pets take no consumables: the pet scrolls' spells (Scroll of Agility IV's 12174,
// Scroll of Strength IV's 12179) carry SPELL_ATTR3_ONLY_TARGET_PLAYERS (Attributes[3] 0x100),
// and the client has no pet food item (wowsims/forever a1d94ad2f0, abbf9e3a6f).
func ApplyPetConsumeEffects(pet *Character, ownerConsumes *proto.Consumes) {
	if pet.Env.IsForever() {
		return
	}
	pet.AddStat(stats.AttackPower, []float64{0, 40}[ownerConsumes.PetAttackPowerConsumable])
	pet.AddStat(stats.Agility, []float64{0, 17, 13, 9, 5}[ownerConsumes.PetAgilityConsumable])
	pet.AddStat(stats.Strength, []float64{0, 30, 17, 13, 9, 5}[ownerConsumes.PetStrengthConsumable])
}

///////////////////////////////////////////////////////////////////////////
//                             Flasks
///////////////////////////////////////////////////////////////////////////

func applyFlaskConsumes(character *Character, consumes *proto.Consumes) {
	if consumes.Flask == proto.Flask_FlaskUnknown {
		return
	}

	switch consumes.Flask {
	case proto.Flask_FlaskOfDistilledWisdom:
		character.AddStats(stats.Stats{
			stats.Mana: 2000,
		})
	case proto.Flask_FlaskOfSupremePower:
		// Spell damage only: its spell 17628 has a single effect, aura 13 (MOD_DAMAGE_DONE) 150,
		// and no aura 135 for healing (client 1.60.1.71346, the same in 1.12). stats.SpellPower is
		// damage and healing.
		character.AddStats(stats.Stats{
			stats.SpellDamage: 150,
		})
	case proto.Flask_FlaskOfTheTitans:
		character.AddStats(stats.Stats{
			stats.Health: 1200,
		})
	case proto.Flask_FlaskOfChromaticResistance:
		character.AddResistances(25)
	case proto.Flask_FlaskOfNaturalAccuracy, proto.Flask_FlaskOfNaturalAggression,
		proto.Flask_FlaskOfNaturalPrecision, proto.Flask_FlaskOfNaturalSwiftness:
		applyNaturalFlask(character, consumes.Flask)
	}
}

// Forever's Flasks of Natural Accuracy, Aggression, Precision and Swiftness (items 274273 to
// 274276, spells 1293740 to 1293743) give 30 Stamina anywhere. Their second effect, an A_DUMMY,
// is the bonus the tooltip grants in Mount Hyjal, Hyjal Summit and the Barrow Deeps, and the
// auras after it name what that bonus is (wowsims/forever's consumables_natural_flasks.go):
//   - Accuracy: 2% melee and ranged hit (A_MOD_HIT_CHANCE) and 2% spell hit.
//   - Aggression: 2% crit (A_MOD_CRIT_PCT), melee, ranged and spell.
//   - Precision: 2% expertise (A_MOD_EXPERTISE), 2% off the target's dodge and parry.
//   - Swiftness: 2% melee and ranged attack speed (A_MOD_MELEE_RANGED_HASTE_2) and 2% casting
//     speed (A_MOD_CASTING_SPEED_NOT_STACK).
//
// Client 1.60.1.70862 halved them (a server hotfix before it): effect 0's Stamina 60 -> 30 and
// effect 1's zone bonus 5 / 4 / 5 / 5 -> 2 for all four (SpellEffect 1314691/2, 1314695/6,
// 1314699/700, 1314703/4).
//
// The zone bonus applies only when the encounter says the fight is in one of those zones.
func applyNaturalFlask(character *Character, flask proto.Flask) {
	character.AddStat(stats.Stamina, 30)
	if !character.Env.Encounter.NaturalFlaskZone {
		return
	}
	switch flask {
	case proto.Flask_FlaskOfNaturalAccuracy:
		character.AddStats(stats.Stats{
			stats.MeleeHit: 2 * MeleeHitRatingPerHitChance,
			stats.SpellHit: 2 * SpellHitRatingPerHitChance,
		})
	case proto.Flask_FlaskOfNaturalAggression:
		character.AddStats(stats.Stats{
			stats.MeleeCrit: 2 * CritRatingPerCritChance,
			stats.SpellCrit: 2 * SpellCritRatingPerCritChance,
		})
	case proto.Flask_FlaskOfNaturalPrecision:
		character.AddStat(stats.Expertise, 2*ExpertiseRatingPerExpertiseChance)
	case proto.Flask_FlaskOfNaturalSwiftness:
		character.PseudoStats.MeleeSpeedMultiplier *= 1.02
		character.PseudoStats.RangedSpeedMultiplier *= 1.02
		character.PseudoStats.CastSpeedMultiplier *= 1.02 // aura 65, multiplies with the rest (Unit.MultiplyCastSpeed)
	}
}

///////////////////////////////////////////////////////////////////////////
//                             Weapon Imbues
///////////////////////////////////////////////////////////////////////////

func applyWeaponImbueConsumes(character *Character, consumes *proto.Consumes) {
	// There must be a nicer way to do this...
	shadowOilIcd := Cooldown{
		Timer:    character.NewTimer(),
		Duration: time.Second * 10,
	}

	if character.HasMHWeapon() && character.imbueFits(consumes.MainHandImbue, character.MainHand(), "main hand") {
		character.MainHand().Imbue = consumes.MainHandImbue
		addImbueStats(character, consumes.MainHandImbue, true, shadowOilIcd)
	}
	if character.OffHand() != nil && character.imbueFits(consumes.OffHandImbue, character.OffHand(), "off hand") {
		character.OffHand().Imbue = consumes.OffHandImbue
		addImbueStats(character, consumes.OffHandImbue, false, shadowOilIcd)
	}
	applySwapSetImbues(character, consumes, shadowOilIcd)
}

// applySwapSetImbues puts the main set's stone or oil of each hand on the swap set's weapon in
// that hand too, when it fits. Each weapon keeps its own: an oil's timer keeps running in the
// bags (the user, 2026-12-01), and its proc goes only on the hits of a weapon that carries it.
func applySwapSetImbues(character *Character, consumes *proto.Consumes, shadowOilIcd Cooldown) {
	if !character.ItemSwap.IsEnabled() {
		return
	}
	for i, imbue := range []proto.WeaponImbue{consumes.MainHandImbue, consumes.OffHandImbue} {
		slot := proto.ItemSlot_ItemSlotMainHand + proto.ItemSlot(i)
		isMh := i == 0
		item := character.ItemSwap.GetItem(slot)
		if item.ID == 0 || imbue == proto.WeaponImbue_WeaponImbueUnknown || item.ID == character.Equipment[slot].ID {
			continue
		}
		if !ImbueFitsWeapon(imbue, item.WeaponType) {
			continue
		}
		item.Imbue = imbue
		item.weaponBonusDamage += imbueWeaponDamage(character, isMh, imbue)
		if character.Equipment[slot].Imbue == imbue {
			continue
		}
		// The main set's weapon doesn't carry it, so its proc or its effect isn't there yet.
		switch {
		case imbue == proto.WeaponImbue_ShadowOil && character.weaponEffectsWork():
			registerShadowOil(character, isMh, shadowOilIcd)
		case imbue == proto.WeaponImbue_FrostOil && character.weaponEffectsWork():
			registerFrostOil(character, isMh)
		case imbueStats(character.Env, imbue) != stats.Stats{}, imbueWeaponDamage(character, isMh, imbue) != 0:
			// The swap adds its stats or its damage.
		default:
			character.SetupWarnings = append(character.SetupWarnings, fmt.Sprintf(
				"%s on the swap set's %s isn't modeled, only on the main set's weapon.", imbueName(imbue), item.Name))
		}
	}
}

// The weapons a stone, oil or scroll goes on, as its spell's SpellEquippedItems states them (the
// same in Era 1.15.9.69722 and Forever 1.60.1.70707): Solid and Dense Sharpening Stone on an
// edged weapon (subclass mask 33219), Solid and Dense Weightstone on a blunt one (9264), and
// Elemental and Consecrated Sharpening Stone, Shadow and Frost Oil and the wizard and mana oils
// on any melee weapon (42483, 1097203, 173555 and inventory types 6430720). Forever's imbue
// scrolls name one type each. A shield or an off-hand frill takes none. The UI offers only the
// ones that fit (ui/core/components/inputs/consumables.ts); a saved setting can still carry one.
var edgedWeaponTypes = []proto.WeaponType{proto.WeaponType_WeaponTypeAxe, proto.WeaponType_WeaponTypeDagger, proto.WeaponType_WeaponTypePolearm, proto.WeaponType_WeaponTypeSword}
var bluntWeaponTypes = []proto.WeaponType{proto.WeaponType_WeaponTypeFist, proto.WeaponType_WeaponTypeMace, proto.WeaponType_WeaponTypeStaff}

func ImbueFitsWeapon(imbue proto.WeaponImbue, weaponType proto.WeaponType) bool {
	edged, blunt := slices.Contains(edgedWeaponTypes, weaponType), slices.Contains(bluntWeaponTypes, weaponType)
	switch imbue {
	case proto.WeaponImbue_WeaponImbueUnknown,
		// A shaman's weapon imbues are spells on the shaman's own weapon, and Windfury here is
		// another shaman's totem.
		proto.WeaponImbue_RockbiterWeapon, proto.WeaponImbue_FlametongueWeapon, proto.WeaponImbue_FrostbrandWeapon,
		proto.WeaponImbue_WindfuryWeapon, proto.WeaponImbue_Windfury:
		return true
	case proto.WeaponImbue_SolidSharpeningStone, proto.WeaponImbue_DenseSharpeningStone:
		return edged
	case proto.WeaponImbue_SolidWeightstone, proto.WeaponImbue_DenseWeightstone:
		return blunt
	case proto.WeaponImbue_ScrollOfImbueSpark:
		return weaponType == proto.WeaponType_WeaponTypeSword
	case proto.WeaponImbue_ScrollOfImbueManablade, proto.WeaponImbue_ScrollOfImbueIceknife, proto.WeaponImbue_ScrollOfImbueChillknife:
		return weaponType == proto.WeaponType_WeaponTypeDagger
	case proto.WeaponImbue_ScrollOfImbueLesserFlame, proto.WeaponImbue_ScrollOfImbueFrost, proto.WeaponImbue_ScrollOfImbueStriking,
		proto.WeaponImbue_ScrollOfImbueBaleflame, proto.WeaponImbue_ScrollOfImbueAccuracy, proto.WeaponImbue_ScrollOfImbueQuickening,
		proto.WeaponImbue_ScrollOfImbueBalefrost, proto.WeaponImbue_ScrollOfImbueFlame, proto.WeaponImbue_ScrollOfImbueGreaterFlame,
		proto.WeaponImbue_ScrollOfImbueGreaterFrost, proto.WeaponImbue_ScrollOfImbuePrecision, proto.WeaponImbue_ScrollOfImbueSpellbreak:
		return weaponType == proto.WeaponType_WeaponTypeStaff
	default:
		return edged || blunt
	}
}

// imbueFits says whether the imbue goes on the hand's weapon. One that doesn't does nothing, as
// in game, and leaves a warning. An empty hand takes none and gets no warning: a two-hander's
// presets often share their consumes with a dual wielder's.
func (character *Character) imbueFits(imbue proto.WeaponImbue, weapon *Item, hand string) bool {
	if weapon.ID == 0 {
		return false
	}
	if ImbueFitsWeapon(imbue, weapon.WeaponType) {
		return true
	}
	weaponType := strings.ToLower(strings.TrimPrefix(weapon.WeaponType.String(), "WeaponType"))
	character.SetupWarnings = append(character.SetupWarnings, fmt.Sprintf("The %s imbue %s can't go on %s (%s), so it does nothing.",
		hand, imbueName(imbue), weapon.Name, weaponType))
	return false
}

// "DenseSharpeningStone" as "Dense Sharpening Stone".
func imbueName(imbue proto.WeaponImbue) string {
	return strings.TrimSpace(regexp.MustCompile(`([A-Z])`).ReplaceAllString(imbue.String(), " $1"))
}

// weaponEffectsWork says whether weapon imbues apply. A feral druid fights with its paws, so
// outside Forever its weapon's stones, oils and totem imbues do nothing. Forever makes them
// work in form: "Weapon enchantments and procs now all work while shapeshifted, including
// effects like weightstones, Crusader enchant, and Windfury Totem" (Blizzard's World of
// Warcraft: Forever class deep dive, Druid).
func (character *Character) weaponEffectsWork() bool {
	return !character.PseudoStats.FeralCombatEnabled || character.Env.IsForever()
}

// addImbueWeaponDamage adds a sharpening stone's or weightstone's flat damage to a weapon. A
// Forever cat takes it on its paw whole, like a weapon enchant's (sim/druid/forms.go,
// GetCatWeapon).
func addImbueWeaponDamage(character *Character, isMh bool, imbue proto.WeaponImbue) {
	amount := imbueWeaponDamage(character, isMh, imbue)
	if amount == 0 {
		return
	}
	weapon, item := character.AutoAttacks.MH(), character.MainHand()
	if !isMh {
		weapon, item = character.AutoAttacks.OH(), character.OffHand()
	}
	weapon.BaseDamageMin += amount
	weapon.BaseDamageMax += amount
	item.weaponBonusDamage += amount
}

// imbueWeaponDamage is the flat damage a sharpening stone or weightstone adds to the weapon.
func imbueWeaponDamage(character *Character, isMh bool, imbue proto.WeaponImbue) float64 {
	if character.PseudoStats.FeralCombatEnabled && !(character.Env.IsForever() && isMh) {
		return 0
	}
	switch imbue {
	case proto.WeaponImbue_SolidSharpeningStone, proto.WeaponImbue_SolidWeightstone:
		return 6
	case proto.WeaponImbue_DenseSharpeningStone, proto.WeaponImbue_DenseWeightstone:
		return 8
	}
	return 0
}

// imbueStats are the stats a wizard oil or mana oil adds. Forever's add healing too, and give
// more mana.
//
// A wizard oil gives N spell damage, and under Forever N healing once: its equip spell (25109,
// 25110, 25111, 25113 for Minor, Lesser, Wizard, Brilliant) carries aura 13 (MOD_DAMAGE_DONE) N
// and aura 135 (MOD_HEALING_DONE) N, Brilliant also aura 57 +1% spell crit (client 1.60.1.71346).
// So SpellDamage + HealingPower, not SpellPower, which is damage and healing already.
func imbueStats(env *Environment, imbue proto.WeaponImbue) stats.Stats {
	forever := env.IsForever()
	switch imbue {
	case proto.WeaponImbue_MinorWizardOil:
		return stats.Stats{stats.SpellDamage: 8, stats.HealingPower: TernaryFloat64(forever, 8, 0)}
	case proto.WeaponImbue_LesserWizardOil:
		return stats.Stats{stats.SpellDamage: 16, stats.HealingPower: TernaryFloat64(forever, 16, 0)}
	case proto.WeaponImbue_WizardOil:
		return stats.Stats{stats.SpellDamage: 24, stats.HealingPower: TernaryFloat64(forever, 24, 0)}
	case proto.WeaponImbue_BrilliantWizardOil:
		return stats.Stats{stats.SpellDamage: 36, stats.SpellCrit: 1 * SpellCritRatingPerCritChance, stats.HealingPower: TernaryFloat64(forever, 36, 0)}
	case proto.WeaponImbue_MinorManaOil:
		if forever {
			return stats.Stats{stats.MP5: 5, stats.HealingPower: 10}
		}
		return stats.Stats{stats.MP5: 4}
	case proto.WeaponImbue_LesserManaOil:
		if forever {
			return stats.Stats{stats.MP5: 10, stats.HealingPower: 20}
		}
		return stats.Stats{stats.MP5: 8}
	case proto.WeaponImbue_BrilliantManaOil:
		if forever {
			return stats.Stats{stats.MP5: 15, stats.HealingPower: 30}
		}
		return stats.Stats{stats.MP5: 12, stats.HealingPower: 25}
	}
	return stats.Stats{}
}

// addForeverWeaponCrit is Forever's Elemental Sharpening Stone, Critical Weapon +2 (22755): each
// stone adds its crit to the attacks of both hands, whichever weapon it is on, so two stones give
// 4%, and it reaches neither ranged attacks nor spells (user ruling 2026-12-27; Forever's Warcraft
// Logs, hands told apart by their damage: main-hand-only minus off-hand-only stone crit +0.4 points
// (95% -2.9 to +3.3) where a stone for its own hand only predicts -5.6; wowsims/forever EV-0310, the
// sheet's melee crit +2% from an off-hand stone, +4% from two). Before, it reached only the attacks
// of its own weapon (wowsims/forever 90a276c26a, 002fddc3f2). It goes on the sheet's melee crit and
// is taken back off the ranged attacks.
func addForeverWeaponCrit(character *Character, crit float64) {
	bonus := crit * CritRatingPerCritChance
	character.AddStat(stats.MeleeCrit, bonus)
	character.OnSpellRegistered(func(spell *Spell) {
		if spell.CastType == proto.CastType_CastTypeRanged || spell.ProcMask.Matches(ProcMaskRanged) {
			spell.BonusCritRating -= bonus
		}
	})
}

func addImbueStats(character *Character, imbue proto.WeaponImbue, isMh bool, shadowOilIcd Cooldown) {
	character.AddStats(imbueStats(character.Env, imbue))
	if imbue != proto.WeaponImbue_WeaponImbueUnknown {
		switch imbue {
		// Forever's Blessed Wizard Oil is 58 spell damage against Undead (wowsims/forever's client
		// store 28890, "Increase Spell Dam Undead 58").
		case proto.WeaponImbue_BlessedWizardOil:
			bonus := TernaryFloat64(character.Env.IsForever(), 58, 60)
			character.Env.RegisterPostFinalizeEffect(func() {
				for _, target := range character.Env.Encounter.TargetUnits {
					if target.MobType != proto.MobType_MobTypeUndead {
						continue
					}

					for _, at := range character.AttackTables[target.UnitIndex] {
						at.BonusSpellDamageTaken += bonus
					}
				}
			})

		// Sharpening Stones
		case proto.WeaponImbue_SolidSharpeningStone:
			addImbueWeaponDamage(character, isMh, imbue)
		case proto.WeaponImbue_DenseSharpeningStone:
			addImbueWeaponDamage(character, isMh, imbue)
		case proto.WeaponImbue_ElementalSharpeningStone:
			if character.Env.IsForever() {
				addForeverWeaponCrit(character, 2)
			} else if character.weaponEffectsWork() {
				character.AddStats(stats.Stats{
					stats.MeleeCrit: 2 * CritRatingPerCritChance,
				})
				character.AddBonusRangedCritRating(-2.0)
			}
		// Forever's Consecrated Sharpening Stone is 99 attack power against Undead, once per hand
		// it is on (wowsims/forever's client store 28893, "Undead Slayer 99", and fcf802739d).
		case proto.WeaponImbue_ConsecratedSharpeningStone:
			bonus := TernaryFloat64(character.Env.IsForever(), 99, 100)
			character.Env.RegisterPostFinalizeEffect(func() {
				for _, target := range character.Env.Encounter.TargetUnits {
					if target.MobType != proto.MobType_MobTypeUndead {
						continue
					}

					for _, at := range character.AttackTables[target.UnitIndex] {
						at.BonusAttackPowerTaken += bonus
					}
				}
			})

		// Weightstones
		case proto.WeaponImbue_SolidWeightstone:
			addImbueWeaponDamage(character, isMh, imbue)
		case proto.WeaponImbue_DenseWeightstone:
			addImbueWeaponDamage(character, isMh, imbue)
		// Windfury Totem from another shaman. It used to take the main hand imbue slot, and
		// old settings still carry it there. It is the raid buffs' totem weapon buff now.
		case proto.WeaponImbue_Windfury:
			if character.weaponEffectsWork() {
				applyRaidTotemWeaponBuff(character, proto.TotemWeaponBuff_TotemWeaponBuffWindfury)
			}
		case proto.WeaponImbue_ShadowOil:
			if character.weaponEffectsWork() {
				registerShadowOil(character, isMh, shadowOilIcd)
			}
		case proto.WeaponImbue_FrostOil:
			if character.weaponEffectsWork() {
				registerFrostOil(character, isMh)
			}
		}
	}
}

// Forever's oil procs, Shadow Bolt (350026) and Frostbolt (350025) in client 1.60.1.70338,
// scale with the wielder's level up to their SpellLevels MaxLevel, 17 and 12. Every Forever
// sim is above that, so the range is the same at level 20 and 60. The proc chances in
// SpellItemEnchantment (15 and 10) are unchanged from Classic.
func shadowOilDamageRange(env *Environment) (float64, float64) {
	if env.IsForever() {
		return 63, 71
	}
	return 52, 61
}

func frostOilDamageRange(env *Environment) (float64, float64) {
	if env.IsForever() {
		return 39, 43
	}
	return 33, 38
}

func registerShadowOil(character *Character, isMh bool, icd Cooldown) {
	procChance := 0.15
	minDamage, maxDamage := shadowOilDamageRange(character.Env)

	// Forever's oil casts its own Shadow Bolt (350026), and the log shows that ID. Frost Oil's
	// Frostbolt is 350025 the same way.
	spellID := Ternary(character.Env.IsForever(), int32(350026), int32(1382))
	procSpell := character.GetOrRegisterSpell(SpellConfig{
		ActionID:    ActionID{SpellID: spellID},
		SpellSchool: SpellSchoolShadow,
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskEmpty,
		Flags:       SpellFlagNoOnCastComplete | SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		// Under Forever the bolt gains no spell power since the Dec 22 hotfix (client 71542,
		// wowsims/forever fc562e6d15 drops its 0.56; user ruling 2026-12-27, Forever's Warcraft
		// Logs: from Dec 23 on, 384 hits fit a slope of 0.004 [-0.001, 0.024] on spell power,
		// all in 63 to 71). Before it the coefficient was 0.56, as Classic keeps it (676 hits
		// from 10 players with slopes of 0.40 to 0.57, and the user's own 1679 hits of 11/11
		// to 11/21 at 0.53 to 0.57).
		BonusCoefficient: Ternary(character.Env.IsForever(), 0.0, 0.56),

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			damage := sim.Roll(minDamage, maxDamage)
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
		},
	})

	label := " MH"
	procMask := ProcMaskMeleeMH
	if !isMh {
		label = " OH"
		procMask = ProcMaskMeleeOH
	}

	MakePermanent(character.GetOrRegisterAura(Aura{
		Label: "Shadow Oil" + label,
		OnSpellHitDealt: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if !result.Landed() || !weaponCarries(character, isMh, proto.WeaponImbue_ShadowOil) {
				return
			}

			if !spell.ProcMask.Matches(procMask) {
				return
			}

			if !icd.IsReady(sim) {
				return
			}

			if sim.RandomFloat("Shadow Oil") < procChance {
				icd.Use(sim)
				procSpell.Cast(sim, result.Target)
			}
		},
	}))
}

func registerFrostOil(character *Character, isMh bool) {
	procChance := 0.10
	minDamage, maxDamage := frostOilDamageRange(character.Env)

	procSpell := character.GetOrRegisterSpell(SpellConfig{
		ActionID:    ActionID{SpellID: Ternary(character.Env.IsForever(), int32(350025), int32(1191))},
		SpellSchool: SpellSchoolFrost,
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskEmpty,
		Flags:       SpellFlagNoOnCastComplete | SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		// Under Forever the bolt gains no spell power since the Dec 22 hotfix (client 71542,
		// wowsims/forever fc562e6d15 drops its 0.269; user ruling 2026-12-27). That rests on the
		// hotfix's client file alone: Forever's Warcraft Logs have no Frost Oil hits after it.
		// Before it the bolt scaled (one paladin's hits 56 to 128 against a flat 39 to 43).
		BonusCoefficient: Ternary(character.Env.IsForever(), 0.0, 0.269),

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			damage := sim.Roll(minDamage, maxDamage)
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
		},
	})

	label := " MH"
	procMask := ProcMaskMeleeMHAuto
	if !isMh {
		label = " OH"
		procMask = ProcMaskMeleeOHAuto
	}

	MakePermanent(character.GetOrRegisterAura(Aura{
		Label: "Frost Oil" + label,
		OnSpellHitDealt: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if !result.Landed() || !weaponCarries(character, isMh, proto.WeaponImbue_FrostOil) {
				return
			}

			if !spell.ProcMask.Matches(procMask) {
				return
			}

			if sim.RandomFloat("Frost Oil") < procChance {
				procSpell.Cast(sim, result.Target)
			}
		},
	}))
}

///////////////////////////////////////////////////////////////////////////
//                             Food
///////////////////////////////////////////////////////////////////////////

func applyFoodConsumes(character *Character, consumes *proto.Consumes) {
	if character.Env.IsForever() && applyForeverFood(character, consumes.Food) {
		// Forever changed this food, so we skip its Classic stats below.
	} else if consumes.Food != proto.Food_FoodUnknown {
		switch consumes.Food {
		case proto.Food_FoodHotWolfRibs:
			character.AddStats(stats.Stats{
				stats.Stamina: 8,
				stats.Spirit:  8,
			})
		case proto.Food_FoodSmokedSagefish:
			character.AddStats(stats.Stats{
				stats.MP5: 3,
			})
		case proto.Food_FoodSagefishDelight:
			character.AddStats(stats.Stats{
				stats.MP5: 6,
			})
		case proto.Food_FoodTenderWolfSteak:
			character.AddStats(stats.Stats{
				stats.Stamina: 12,
				stats.Spirit:  12,
			})
		case proto.Food_FoodGrilledSquid:
			character.AddStats(stats.Stats{
				stats.Agility: 10,
			})
		case proto.Food_FoodSmokedDesertDumpling:
			character.AddStats(stats.Stats{
				stats.Strength: 20,
			})
		case proto.Food_FoodNightfinSoup:
			character.AddStats(stats.Stats{
				stats.MP5: 8,
			})
		case proto.Food_FoodRunnTumTuberSurprise:
			character.AddStats(stats.Stats{
				stats.Intellect: 10,
			})
		case proto.Food_FoodDirgesKickChimaerokChops:
			character.AddStats(stats.Stats{
				stats.Stamina: 25,
			})
		case proto.Food_FoodBlessedSunfruitJuice:
			character.AddStats(stats.Stats{
				stats.Spirit: 10,
			})
		case proto.Food_FoodBlessSunfruit:
			character.AddStats(stats.Stats{
				stats.Strength: 10,
			})
		case proto.Food_FoodBarbecuedBuzzardWing:
			character.AddStats(stats.Stats{
				stats.Intellect: 10,
			})
		case proto.Food_FoodMithrilHeadTrout:
			character.AddStats(stats.Stats{
				stats.AttackPower:       20,
				stats.RangedAttackPower: 20,
			})
		case proto.Food_FoodBearBrisket:
			character.AddStats(stats.Stats{
				stats.Strength: 10,
			})
		case proto.Food_FoodTastyLionSteak:
			character.AddStats(stats.Stats{
				stats.Agility: 10,
			})
		case proto.Food_FoodBrinySeafoodStew:
			character.AddStats(stats.Stats{
				stats.SpellDamage: 14,
			})
		}
	}

	if consumes.Alcohol != proto.Alcohol_AlcoholUnknown {
		switch consumes.Alcohol {
		case proto.Alcohol_AlcoholRumseyRumBlackLabel:
			character.AddStats(stats.Stats{
				stats.Stamina: 15,
			})
		case proto.Alcohol_AlcoholGordokGreenGrog:
			character.AddStats(stats.Stats{
				stats.Stamina: 10,
			})
		case proto.Alcohol_AlcoholRumseyRumDark:
			character.AddStats(stats.Stats{
				stats.Stamina: 10,
			})
		case proto.Alcohol_AlcoholRumseyRumLight:
			character.AddStats(stats.Stats{
				stats.Stamina: 5,
			})
		case proto.Alcohol_AlcoholKreegsStoutBeatdown:
			character.AddStats(stats.Stats{
				stats.Spirit:    25,
				stats.Intellect: -5,
			})
		}
	}

	if consumes.DragonBreathChili {
		MakePermanent(DragonBreathChiliAura(character))
	}
}

// Forever gives each well fed food one stat. Returns whether Forever changed the food, so the caller
// skips its Classic stats. The other foods are the same in Forever. The values are the Well Fed
// aura's amount in client 1.60.1.70338 (SpellEffect, aura 227 on the food's spell).
func applyForeverFood(character *Character, food proto.Food) bool {
	if bonus, ok := foreverFoodStats[food]; ok {
		character.AddStats(bonus)
		return true
	}
	switch food {
	case proto.Food_FoodHotWolfRibs:
		character.AddStat(stats.Agility, 10)
	case proto.Food_FoodTenderWolfSteak:
		character.AddStat(stats.Agility, 15)
	case proto.Food_FoodRunnTumTuberSurprise:
		character.AddStat(stats.Intellect, 15)
	case proto.Food_FoodSmokedSagefish:
		character.AddStat(stats.SpellDamage, 4)
	case proto.Food_FoodSagefishDelight:
		character.AddStat(stats.SpellDamage, 7)
	case proto.Food_FoodNightfinSoup:
		character.AddStat(stats.SpellDamage, 22)
	case proto.Food_FoodGrilledSquid:
		character.AddStats(stats.Stats{
			stats.MeleeCrit: 1 * CritRatingPerCritChance,
			stats.SpellCrit: 1 * SpellCritRatingPerCritChance,
		})
	default:
		return false
	}
	return true
}

func meleeAndRangedAP(ap float64) stats.Stats {
	return stats.Stats{stats.AttackPower: ap, stats.RangedAttackPower: ap}
}

// The Forever foods that Classic doesn't have, or that Classic gives something else.
var foreverFoodStats = map[proto.Food]stats.Stats{
	// Strength
	proto.Food_FoodSavoryStagSliders: {stats.Strength: 15},
	proto.Food_FoodSucculentPorkRibs: {stats.Strength: 5},
	proto.Food_FoodGoretuskLiverPie:  {stats.Strength: 3},
	proto.Food_FoodRoastedBoarMeat:   {stats.Strength: 1},
	// Agility
	proto.Food_FoodFlankAuPoivre:     {stats.Agility: 20},
	proto.Food_FoodSeasonedWolfKabob: {stats.Agility: 5},
	proto.Food_FoodCoyoteSteak:       {stats.Agility: 3},
	proto.Food_FoodSpicedWolfMeat:    {stats.Agility: 1},
	// Attack power, melee and ranged
	proto.Food_FoodMightfishSteak:        meleeAndRangedAP(40),
	proto.Food_FoodCookedGlossyMightfish: meleeAndRangedAP(30),
	proto.Food_FoodLongjawMudSnapper:     meleeAndRangedAP(10),
	proto.Food_FoodSlitherskinMackerel:   meleeAndRangedAP(6),
	proto.Food_FoodBrilliantSmallfish:    meleeAndRangedAP(2),
	// Spell damage, all schools
	proto.Food_FoodLobsterStew:        {stats.SpellDamage: 28},
	proto.Food_FoodRainbowFinAlbacore: {stats.SpellDamage: 1},
	// Intellect
	proto.Food_FoodPrehistoricPulledRaptor: {stats.Intellect: 20},
	proto.Food_FoodRoastRaptor:             {stats.Intellect: 5},
	proto.Food_FoodTwiceSpicedRaptorSlice:  {stats.Intellect: 3},
	proto.Food_FoodTastyRaptorBites:        {stats.Intellect: 1},
	// Spirit
	proto.Food_FoodWickedSmoothie:    {stats.Spirit: 20},
	proto.Food_FoodSpicySmoothie:     {stats.Spirit: 15},
	proto.Food_FoodCalcifiedSmoothie: {stats.Spirit: 10},
	proto.Food_FoodMrrgglSmrrthle:    {stats.Spirit: 5},
	proto.Food_FoodSlimySmoothie:     {stats.Spirit: 3},
	proto.Food_FoodVenomousSmoothie:  {stats.Spirit: 1},
	// Stamina
	proto.Food_FoodSavoryTurtleStew:     {stats.Stamina: 20},
	proto.Food_FoodSpiderSausage:        {stats.Stamina: 15},
	proto.Food_FoodGiantScrambledEggs:   {stats.Stamina: 10},
	proto.Food_FoodCuriouslyTastyOmelet: {stats.Stamina: 5},
	proto.Food_FoodBreakfastOmelette:    {stats.Stamina: 3},
	proto.Food_FoodSkywallSouffle:       {stats.Stamina: 1},
	// Healing
	proto.Food_FoodSagesTea:  {stats.HealingPower: 44},
	proto.Food_FoodSunnyTea:  {stats.HealingPower: 33},
	proto.Food_FoodTriageTea: {stats.HealingPower: 22},
	proto.Food_FoodRootTea:   {stats.HealingPower: 11},
	proto.Food_FoodRoyalTea:  {stats.HealingPower: 7},
	proto.Food_FoodPeaceTea:  {stats.HealingPower: 2},
	// Armor
	proto.Food_FoodPlatedArmorfish: {stats.BonusArmor: 150},
}

// Classic's Dragonbreath Chili (15851) does a flat 60. Forever's does 65 with a variance of
// 0.123 (client 1.60.1.70338), so it rolls 61 to 69.
func dragonbreathChiliDamage(sim *Simulation) float64 {
	if sim.IsForever() {
		return sim.Roll(61, 69)
	}
	return 60
}

func DragonBreathChiliAura(character *Character) *Aura {
	procChance := .05
	icd := Cooldown{
		Timer:    character.NewTimer(),
		Duration: time.Second * 10,
	}

	procSpell := character.RegisterSpell(SpellConfig{
		ActionID:    ActionID{SpellID: 15851},
		SpellSchool: SpellSchoolFire,
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskSpellDamageProc | ProcMaskSpellProc,
		Flags:       SpellFlagNoOnCastComplete | SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		// Under Forever the chili gains no spell power since the Dec 22 hotfix (client 71542,
		// wowsims/forever fc562e6d15 drops its 1; user ruling 2026-12-27, Forever's Warcraft
		// Logs: from Dec 23 on, 742 hits fit a slope of -0.003 on spell power, median 65, all
		// in 60 to 69). The logs before the hotfix fit about 1 (one paladin, a slope of 1.19
		// within the player), as Classic keeps it.
		BonusCoefficient: Ternary(character.Env.IsForever(), 0.0, 1.0),

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			for _, aoeTarget := range sim.Encounter.TargetsNear(sim, nil, levelingAreaReach) {
				spell.CalcAndDealDamage(sim, aoeTarget, dragonbreathChiliDamage(sim), spell.OutcomeMagicHitAndCrit)
			}
		},
	})

	aura := character.GetOrRegisterAura(Aura{
		Label:    "Dragonbreath Chili",
		ActionID: ActionID{SpellID: 15852},
		Duration: NeverExpires,
		OnSpellHitDealt: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if !result.Landed() || !spell.ProcMask.Matches(ProcMaskMelee) {
				return
			}
			// Under Forever only a hit that deals damage rolls it, so Sunder Armor or a bleed's
			// landing doesn't (user ruling 2026-12-27, as Hand of Justice and Heart of Wyrmthalak;
			// wowsims/forever decodes its proc the same way). A lean: the logs don't show the buff,
			// and 0 chilis followed 655 lone landings that deal no damage, against 1.4 due.
			if sim.IsForever() && result.Damage <= 0 {
				return
			}
			// Under Forever an item's chance on hit strike doesn't roll it. Assumed from the
			// pattern of Maelstrom Weapon, Flurry and Judgement of Wisdom, which such hits don't
			// set off either (user ruling 2026-12-07). Forever's Warcraft Logs lean to it
			// (2026-12-23: 15 player-logs, 568 strike clusters, 32 chilis with a strike against
			// 28.9 due if it doesn't roll and about 55 if it does; notes.md).
			if sim.IsForever() && spell.Flags.Matches(SpellFlagItemProcHit) {
				return
			}
			// Nor does a Seal of Righteousness or Seal of Fury proc (SpellFlagNoDragonbreathChili),
			// where the Seal of Command proc, Holy Strike and Judgement of Command do (user rulings
			// 2026-12-23, Forever's Warcraft Logs: 0 of 319 eligible Seal of Righteousness hits
			// against 10 of 337 Seal of Command hits, Fisher p about 0.001; Seal of Fury 0 of 2,931
			// hits from 48 paladins, 45 to 90 due; wowsims/forever has both the same).
			if sim.IsForever() && spell.Flags.Matches(SpellFlagNoDragonbreathChili) {
				return
			}
			if icd.IsReady(sim) && sim.RandomFloat("Dragonbreath Chili") < procChance {
				icd.Use(sim)
				procSpell.Cast(sim, result.Target)
			}
		},
	})
	return aura
}

///////////////////////////////////////////////////////////////////////////
//                             Defensive Buff Consumes
///////////////////////////////////////////////////////////////////////////

func applyDefensiveBuffConsumes(character *Character, consumes *proto.Consumes) {
	if consumes.ArmorElixir != proto.ArmorElixir_ArmorElixirUnknown {
		switch consumes.ArmorElixir {
		case proto.ArmorElixir_ElixirOfSuperiorDefense:
			character.AddStats(stats.Stats{
				stats.BonusArmor: 450,
			})
		case proto.ArmorElixir_ElixirOfGreaterDefense:
			character.AddStats(stats.Stats{
				stats.BonusArmor: 250,
			})
		case proto.ArmorElixir_ElixirOfDefense:
			character.AddStats(stats.Stats{
				stats.BonusArmor: 150,
			})
		case proto.ArmorElixir_ElixirOfMinorDefense:
			character.AddStats(stats.Stats{
				stats.BonusArmor: 50,
			})
		case proto.ArmorElixir_ScrollOfProtection:
			character.AddStat(stats.BonusArmor, scrollOfProtection[HighestRankAt(character.Level, scrollOfProtectionLevel[:])])
		case proto.ArmorElixir_ElixirOfThePhalanx:
			character.AddStat(stats.BonusArmor, 500)
		}
	}

	// Elixir of the Phalanx's 400 Health and a Health elixir's count only the stronger, as two elixirs
	// of one stat do (the user's ruling of 2026-12-01, see applyPhysicalBuffConsumes).
	var health float64
	if consumes.ArmorElixir == proto.ArmorElixir_ElixirOfThePhalanx {
		health = 400
	}
	switch consumes.HealthElixir {
	case proto.HealthElixir_ElixirOfFortitude:
		health = max(health, 120)
	case proto.HealthElixir_ElixirOfMinorFortitude:
		health = max(health, 27)
	case proto.HealthElixir_ElixirOfFortitudeForever:
		health = max(health, 200)
	case proto.HealthElixir_ElixirOfGreaterFortitude:
		health = max(health, 400)
	}
	character.AddStat(stats.Health, health)
}

///////////////////////////////////////////////////////////////////////////
//                             Physical Buff Consumes
///////////////////////////////////////////////////////////////////////////

func applyPhysicalBuffConsumes(character *Character, consumes *proto.Consumes) {
	if consumes.AttackPowerBuff != proto.AttackPowerBuff_AttackPowerBuffUnknown {
		switch consumes.AttackPowerBuff {
		case proto.AttackPowerBuff_JujuMight:
			character.AddStats(stats.Stats{
				stats.AttackPower:       40,
				stats.RangedAttackPower: 40,
			})
		case proto.AttackPowerBuff_WinterfallFirewater, proto.AttackPowerBuff_DistilledFirewater:
			character.AddStats(stats.Stats{
				stats.AttackPower: 35,
			})
		}
	}

	// Each stat the elixirs grant counts only its strongest elixir's amount: Elixir of Ferocity's 18
	// Agility adds nothing beside Elixir of the Mongoose's 25, while its 18 Strength still counts. The
	// user's ruling of 2026-12-01, like wowsims/forever's R-0054 (their EV-0185: the owner's statement
	// that Mongoose overwrites Ferocity's Agility, and Juju Power or Greater Strength its Strength).
	// Before it ours added Ferocity's Agility on top, 18 Agility too many for every build drinking both.
	var agility, strength float64
	switch consumes.AgilityElixir {
	case proto.AgilityElixir_ElixirOfTheMongoose:
		agility = 25
		// Forever's Mongoose (17538) is all crit (aura 290), like the other +2% elixirs.
		// The crit is applyForeverElixirCrit's.
		if !character.Env.IsForever() {
			character.AddStat(stats.MeleeCrit, 2*CritRatingPerCritChance)
		}
	case proto.AgilityElixir_ElixirOfGreaterAgility:
		agility = 25
	case proto.AgilityElixir_ElixirOfAgility:
		agility = 15
	case proto.AgilityElixir_ElixirOfLesserAgility:
		agility = 8
	case proto.AgilityElixir_ScrollOfAgility:
		agility = scrollValue(character.Level)
	case proto.AgilityElixir_ElixirOfCunning:
		// Its 25 Intellect is added with the Intellect elixirs (applySpellBuffConsumes).
		agility = 25
	}

	switch consumes.StrengthBuff {
	case proto.StrengthBuff_JujuPower:
		strength = 30
	case proto.StrengthBuff_ElixirOfGiants:
		strength = 25
	case proto.StrengthBuff_ElixirOfOgresStrength:
		strength = 8
	case proto.StrengthBuff_ScrollOfStrength:
		strength = scrollValue(character.Level)
	case proto.StrengthBuff_ElixirOfGiantGrowth:
		strength = 8
	case proto.StrengthBuff_ElixirOfStrength:
		strength = 10
	case proto.StrengthBuff_ElixirOfTheGrizzly:
		strength = 25
	case proto.StrengthBuff_ElixirOfFerocity:
		strength = 18
		agility = max(agility, 18)
	}
	character.AddStats(stats.Stats{stats.Agility: agility, stats.Strength: strength})
}

// Forever's best elixirs add 2% critical strike chance (client aura 290, all crit), which is both
// melee and spell crit under Forever's single crit chance.
var foreverElixirCrit = stats.Stats{
	stats.MeleeCrit: 2 * CritRatingPerCritChance,
	stats.SpellCrit: 2 * SpellCritRatingPerCritChance,
}

// Five elixirs state 2% crit beside their own stat: Forever's Elixir of the Mongoose (Agility),
// Grizzly (Strength), Owl (Intellect), and Sages and Whale (Spirit). Each sits in its own stat's
// slot, so the stats stack, but only one elixir's crit counts: the game files carry no stacking
// table that lets four of them add 8%, and that much free crit is not plausible in game
// (wowsims/forever 2c0fd57e68, one ElixirCrit category where only the strongest applies).
func applyForeverElixirCrit(character *Character, consumes *proto.Consumes) {
	mongoose := consumes.AgilityElixir == proto.AgilityElixir_ElixirOfTheMongoose && character.Env.IsForever()
	if mongoose ||
		consumes.StrengthBuff == proto.StrengthBuff_ElixirOfTheGrizzly ||
		consumes.IntellectElixir == proto.IntellectElixir_ElixirOfTheOwl ||
		consumes.SpiritElixir == proto.SpiritElixir_ElixirOfSages ||
		consumes.SpiritElixir == proto.SpiritElixir_ElixirOfTheWhale {
		character.AddStats(foreverElixirCrit)
	}
}

// Scrolls of Agility and Strength give 5 / 9 / 13 / 17 at ranks I to IV, which need
// level 10, 25, 40 and 55. We use the best rank the character can read, so a level 30
// character gets Scroll of Strength II's 9 rather than rank IV's 17.
var scrollLevel = [...]int{0, 10, 25, 40, 55}
var scrollStat = [...]float64{0, 5, 9, 13, 17}

func scrollValue(level int32) float64 {
	return scrollStat[HighestRankAt(level, scrollLevel[:])]
}

// Scrolls of Protection give 60 / 120 / 180 / 240 armor and need level 1, 15, 30 and 45.
var scrollOfProtectionLevel = [...]int{0, 1, 15, 30, 45}
var scrollOfProtection = [...]float64{0, 60, 120, 180, 240}

///////////////////////////////////////////////////////////////////////////
//                             Spell Buff Consumes
///////////////////////////////////////////////////////////////////////////

func applySpellBuffConsumes(character *Character, consumes *proto.Consumes, raidBuffs *proto.RaidBuffs) {
	if consumes.SpellPowerBuff != proto.SpellPowerBuff_SpellPowerBuffUnknown {
		switch consumes.SpellPowerBuff {
		case proto.SpellPowerBuff_ArcaneElixir:
			character.AddStats(stats.Stats{
				stats.SpellDamage: 20,
			})
		case proto.SpellPowerBuff_GreaterArcaneElixir:
			character.AddStats(stats.Stats{
				stats.SpellDamage: 35,
			})
		case proto.SpellPowerBuff_LesserArcaneElixir:
			character.AddStats(stats.Stats{
				stats.SpellDamage: 15,
			})
		case proto.SpellPowerBuff_MinorArcaneElixir:
			character.AddStat(stats.SpellDamage, 5)
		}
	}

	if consumes.FirePowerBuff != proto.FirePowerBuff_FirePowerBuffUnknown {
		switch consumes.FirePowerBuff {
		case proto.FirePowerBuff_ElixirOfFirepower:
			character.AddStats(stats.Stats{
				stats.FirePower: 10,
			})
		case proto.FirePowerBuff_ElixirOfGreaterFirepower:
			// Forever made it the Elixir of Holy Power, +40 Holy instead of Fire.
			if character.Env.IsForever() {
				character.AddStat(stats.HolyPower, 40)
			} else {
				character.AddStat(stats.FirePower, 40)
			}
		}
	}

	if consumes.NaturePowerBuff == proto.NaturePowerBuff_ElixirOfNaturePower {
		character.AddStat(stats.NaturePower, 40)
	}

	switch consumes.HealingPowerBuff {
	case proto.HealingPowerBuff_GreaterClericsElixir:
		character.AddStat(stats.HealingPower, 40)
	case proto.HealingPowerBuff_ClericsElixir:
		character.AddStat(stats.HealingPower, 30)
	case proto.HealingPowerBuff_LesserClericsElixir:
		character.AddStat(stats.HealingPower, 20)
	case proto.HealingPowerBuff_MinorClericsElixir:
		character.AddStat(stats.HealingPower, 10)
	}

	if consumes.ShadowPowerBuff != proto.ShadowPowerBuff_ShadowPowerBuffUnknown {
		switch consumes.ShadowPowerBuff {
		case proto.ShadowPowerBuff_ElixirOfShadowPower:
			character.AddStats(stats.Stats{
				stats.ShadowPower: 40,
			})
		}
	}

	if consumes.FrostPowerBuff != proto.FrostPowerBuff_FrostPowerBuffUnknown {
		switch consumes.FrostPowerBuff {
		case proto.FrostPowerBuff_ElixirOfFrostPower:
			character.AddStats(stats.Stats{
				stats.FrostPower: 15,
			})
		}
	}

	if consumes.ManaRegenElixir != proto.ManaRegenElixir_ManaRegenElixirUnknown {
		switch consumes.ManaRegenElixir {
		case proto.ManaRegenElixir_MagebloodPotion:
			character.AddStats(stats.Stats{
				stats.MP5: 12,
			})
		case proto.ManaRegenElixir_LesserMagebloodElixir:
			character.AddStats(stats.Stats{
				stats.MP5: 6,
			})
		case proto.ManaRegenElixir_GreaterMagebloodElixir:
			character.AddStat(stats.MP5, 20)
		case proto.ManaRegenElixir_MinorMagebloodElixir:
			character.AddStat(stats.MP5, 3)
		case proto.ManaRegenElixir_ElixirOfWickedRegeneration:
			// It also gives 9 health every 5 sec, which the sim doesn't model.
			character.AddStat(stats.MP5, 10)
		}
	}

	// A stat elixir does not stack with the Scroll of the same stat, nor under Forever with
	// Arcane Intellect or Divine Spirit. Only the higher one counts, so with a Scroll of
	// Intellect II (8) already on, the elixir's 6 adds nothing, and under Arcane Brilliance's
	// 31 neither does Elixir of Greater Intellect's 25. The buffs went on before the consumes,
	// so each elixir adds only what it gives above the buff.
	//
	// Elixir of Cunning's 25 Intellect and an Intellect elixir's count only the stronger, as two
	// elixirs of one stat do (the user's ruling of 2026-12-01, see applyPhysicalBuffConsumes).
	intellectOver, spiritOver := elixirStatsOverwritten(character, raidBuffs)
	elixirIntellect := intellectElixirs[consumes.IntellectElixir]
	if consumes.AgilityElixir == proto.AgilityElixir_ElixirOfCunning {
		elixirIntellect = max(elixirIntellect, 25)
	}
	if elixirIntellect > intellectOver {
		character.AddStat(stats.Intellect, elixirIntellect-intellectOver)
	}
	if elixir := spiritElixirs[consumes.SpiritElixir]; elixir > spiritOver {
		character.AddStat(stats.Spirit, elixir-spiritOver)
	}
}

// The Intellect and Spirit the raid buffs (applyBuffEffects) already gave that an elixir of the
// stat doesn't stack with.
//
// Under Forever, Arcane Intellect overwrites the elixirs' Intellect and Divine Spirit their Spirit:
// wowsims/forever's EV-0185 (an in-game check relayed on 2026-11-23, build 1.60.1.71037, their
// PR #1185) read the character sheet with one buff added at a time. Under Arcane Intellect and
// Divine Spirit, Elixir of Sages left the sheet at 245 Spirit, its tooltip reading "Your spirit is
// increased by 0", and Elixir of Cunning left it at 262 Intellect though its tooltip still read 25.
// Mark of the Wild stacks with the elixirs. Before 2026-11-25 ours stacked them, worth about 17 DPS
// to Marksmanship through mana.
func elixirStatsOverwritten(character *Character, raidBuffs *proto.RaidBuffs) (intellect, spirit float64) {
	forever := character.Env != nil && character.Env.IsForever()
	if raidBuffs.GetArcaneBrilliance() {
		if forever {
			intellect = foreverArcaneIntellect[HighestRankAt(character.Level, foreverArcaneIntellectLevel[:])]
		}
	} else if raidBuffs.GetScrollOfIntellect() {
		intellect = scrollOfIntellect[HighestRankAt(character.Level, scrollOfIntellectLevel[:])]
	}
	if raidBuffs.GetDivineSpirit() {
		if forever {
			spirit = foreverDivineSpirit[HighestRankAt(character.Level, foreverDivineSpiritLevel[:])]
		}
	} else if raidBuffs.GetScrollOfSpirit() {
		spirit = scrollOfSpirit[HighestRankAt(character.Level, scrollOfSpiritLevel[:])]
	}
	return intellect, spirit
}

// The Intellect and Spirit each elixir gives, from client 1.60.1.70338 (Elixir of Wisdom's spell 3166
// from 1.60.1.70707, which cut it from 6 to 3). The familiar scrolls summon a pet, which the sim
// doesn't model.
var intellectElixirs = map[proto.IntellectElixir]float64{
	proto.IntellectElixir_ElixirOfWisdom:           3,
	proto.IntellectElixir_ElixirOfLesserIntellect:  6,
	proto.IntellectElixir_ElixirOfIntellect:        10,
	proto.IntellectElixir_ElixirOfTheOwl:           25,
	proto.IntellectElixir_ElixirOfGreaterIntellect: 25,
}

var spiritElixirs = map[proto.SpiritElixir]float64{
	proto.SpiritElixir_ElixirOfMinorSpirit:   3,
	proto.SpiritElixir_ElixirOfLesserSpirit:  6,
	proto.SpiritElixir_ElixirOfSpirit:        10,
	proto.SpiritElixir_ElixirOfGreaterSpirit: 18,
	proto.SpiritElixir_ElixirOfSages:         25,
	proto.SpiritElixir_ElixirOfTheWhale:      25,
}

///////////////////////////////////////////////////////////////////////////
//                             Zanza-esque Consumes
///////////////////////////////////////////////////////////////////////////

func applyZanzaBuffConsumes(character *Character, consumes *proto.Consumes) {
	if consumes.ZanzaBuff == proto.ZanzaBuff_ZanzaBuffUnknown {
		return
	}

	switch consumes.ZanzaBuff {
	case proto.ZanzaBuff_SpiritOfZanza:
		character.AddStats(stats.Stats{
			stats.Stamina: 50,
			stats.Spirit:  50,
		})
	case proto.ZanzaBuff_ROIDS:
		character.AddStats(stats.Stats{
			stats.Strength: 25,
		})
	case proto.ZanzaBuff_GroundScorpokAssay:
		character.AddStats(stats.Stats{
			stats.Agility: 25,
		})
	case proto.ZanzaBuff_CerebralCortexCompound:
		character.AddStats(stats.Stats{
			stats.Intellect: 25,
		})
	case proto.ZanzaBuff_GizzardGum:
		character.AddStats(stats.Stats{
			stats.Spirit: 25,
		})
	case proto.ZanzaBuff_LungJuiceCocktail:
		character.AddStats(stats.Stats{
			stats.Stamina: 25,
		})
	case proto.ZanzaBuff_DarnassusGiftCollection:
		character.AddStats(stats.Stats{
			stats.Agility: 30,
		})
	}
}

///////////////////////////////////////////////////////////////////////////
//                             Hit Consumables
///////////////////////////////////////////////////////////////////////////

func applyHitConsumableConsumes(character *Character, consumes *proto.Consumes) {
	if consumes.HitConsumable == proto.HitConsumable_HitConsumableUnknown {
		return
	}

	switch consumes.HitConsumable {
	case proto.HitConsumable_FireToastedBun:
		character.AddStats(stats.Stats{
			stats.MeleeHit: 2 * MeleeHitRatingPerHitChance,
		})
	case proto.HitConsumable_DarkDesire:
		character.AddStats(stats.Stats{
			stats.MeleeHit: 2 * MeleeHitRatingPerHitChance,
		})
	}
}

///////////////////////////////////////////////////////////////////////////
//                             Misc Consumes
///////////////////////////////////////////////////////////////////////////

// Forever's Elixir of Minor Force (item 247755, spell 1245249) adds 1 to each physical hit for
// 30 min, the same aura as Bogling Root's Fury of the Bogling (spell 5665, 10 min). They don't
// stack (user, 2026-12-11, in game), so with Bogling Root on the elixir adds nothing.
func applyForceElixir(character *Character, consumes *proto.Consumes) {
	if consumes.ForceElixir != proto.ForceElixir_ElixirOfMinorForce {
		return
	}
	if consumes.MiscConsumes != nil && consumes.MiscConsumes.BoglingRoot {
		return
	}
	character.PseudoStats.BonusPhysicalDamage += 1
}

func applyMiscConsumes(character *Character, miscConsumes *proto.MiscConsumes) {
	if miscConsumes == nil {
		return
	}

	if miscConsumes.BoglingRoot {
		character.PseudoStats.BonusPhysicalDamage += 1
	}

	if miscConsumes.RaptorPunch {
		character.AddStats(stats.Stats{
			stats.Intellect: 4,
			stats.Stamina:   -5,
		})
	}

	if miscConsumes.JujuEmber {
		character.AddStat(stats.FireResistance, 15)
	}

	if miscConsumes.JujuChill {
		character.AddStat(stats.FrostResistance, 15)
	}

	// Juju Flurry needs a character that swings in melee.
	//
	// We check AutoSwingMelee and not AutoAttacks.enabled, because auto attacks only turn on when
	// the fight starts. Here enabled is always false.
	if miscConsumes.JujuFlurry && character.AutoAttacks.AutoSwingMelee {
		actionID := ActionID{SpellID: 16322}
		// In Vanilla Juju Flurry was bugged to act like Seal of the Crusader where it gave attack speed but also reduced damage done.
		jujuFlurryAura := character.RegisterAura(Aura{
			Label:    "Juju Flurry",
			ActionID: actionID,
			Duration: time.Second * 20,
			OnGain: func(aura *Aura, sim *Simulation) {
				aura.Unit.MultiplyMeleeSpeed(sim, 1.03)
				aura.Unit.AutoAttacks.MHAuto().DamageMultiplier /= 1.03
				aura.Unit.AutoAttacks.OHAuto().DamageMultiplier /= 1.03
			},
			OnExpire: func(aura *Aura, sim *Simulation) {
				aura.Unit.MultiplyMeleeSpeed(sim, 1/1.03)
				aura.Unit.AutoAttacks.MHAuto().DamageMultiplier *= 1.03
				aura.Unit.AutoAttacks.OHAuto().DamageMultiplier *= 1.03
			},
		})
		jujuFlurrySpell := character.RegisterSpell(SpellConfig{
			ActionID: actionID,
			ProcMask: ProcMaskEmpty,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute,
				},
				SharedCD: Cooldown{
					Timer:    character.GetAttackSpeedBuffCD(),
					Duration: time.Second * 10,
				},
			},
			ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
				jujuFlurryAura.Activate(sim)
			},
		})
		character.AddMajorCooldown(MajorCooldown{
			Spell:    jujuFlurrySpell,
			Type:     CooldownTypeDPS,
			Priority: CooldownPriorityDefault,
		})
	}

	if miscConsumes.JujuEscape {
		actionID := ActionID{SpellID: 16321}
		jujuEscapeAura := character.RegisterAura(Aura{
			Label:    "Juju Escape",
			ActionID: actionID,
			Duration: time.Second * 10,
			OnGain: func(aura *Aura, sim *Simulation) {
				aura.Unit.AddStatDynamic(sim, stats.Dodge, 5*DodgeRatingPerDodgeChance)
			},
			OnExpire: func(aura *Aura, sim *Simulation) {
				aura.Unit.AddStatDynamic(sim, stats.Dodge, -5*DodgeRatingPerDodgeChance)
			},
		})
		jujuEscapeSpell := character.RegisterSpell(SpellConfig{
			ActionID: actionID,
			ProcMask: ProcMaskEmpty,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    character.NewTimer(),
					Duration: time.Minute,
				},
			},
			ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
				jujuEscapeAura.Activate(sim)
			},
		})
		character.AddMajorCooldown(MajorCooldown{
			Spell:    jujuEscapeSpell,
			Type:     CooldownTypeSurvival,
			Priority: CooldownPriorityDefault,
		})
	}
}

///////////////////////////////////////////////////////////////////////////
//                             Engineering Explosives
///////////////////////////////////////////////////////////////////////////

var SapperActionID = ActionID{ItemID: 10646}
var SolidDynamiteActionID = ActionID{ItemID: 10507}
var DenseDynamiteActionID = ActionID{ItemID: 18641}
var ThoriumGrenadeActionID = ActionID{ItemID: 15993}
var GoblinLandMineActionID = ActionID{ItemID: 4395}
var EZThroDarkBombActionID = ActionID{ItemID: 260817}
var EZThroThoriumGrenadeActionID = ActionID{ItemID: 260816}
var HolyHandGrenadeActionID = ActionID{ItemID: 284868}
var SAFTCleverDynamiteActionID = ActionID{ItemID: 260814}

// Forever's explosives that need no profession, on the 60 sec category (24) every explosive
// shares. Each casts in 1 sec, like the Engineering ones, and needs its item's level:
//   - EZ-Thro Dark Bomb 260817 (1269334): 450 Fire ±50% (Variance 1), 225 to 675, level 60.
//   - EZ-Thro Thorium Grenade 260816 (1269330): 400 Fire ±25% (Variance 0.5), 300 to 500, level 57.
//   - Holy Hand Grenade of Alterac 284868 (1317268): 400 Holy ±25%, 300 to 500, level 52.
//   - SAF-T Clever Dynamite 260814 (1269282): 400 Fire ±15% (Variance 0.3), 340 to 460, level 50.
//     It's Dense Dynamite (23063) without Engineering, and states no mechanic, so it hits bosses.
//
// Whether a druid can throw these without leaving its form is in explosiveUsableInForm.
type openExplosive struct {
	actionID      ActionID
	school        SpellSchool
	min, max      float64
	requiredLevel int32
}

var openExplosives = map[proto.Explosive]openExplosive{
	proto.Explosive_ExplosiveEZThroDarkBomb:       {EZThroDarkBombActionID, SpellSchoolFire, 225, 675, 60},
	proto.Explosive_ExplosiveEZThroThoriumGrenade: {EZThroThoriumGrenadeActionID, SpellSchoolFire, 300, 500, 57},
	proto.Explosive_ExplosiveHolyHandGrenade:      {HolyHandGrenadeActionID, SpellSchoolHoly, 300, 500, 52},
	proto.Explosive_ExplosiveSAFTCleverDynamite:   {SAFTCleverDynamiteActionID, SpellSchoolFire, 340, 460, 50},
}

// The explosives a druid uses without leaving its form. The sim has no spell attributes, so this
// lists them from client 1.60.1.70790+hf: their SpellMisc rows have Attributes[0] 0x0, without
// SPELL_ATTR0_NOT_SHAPESHIFTED (0x10000), and no SpellShapeshift row, and Cat, Bear and Dire Bear
// Form (SpellShapeshiftForm 1, 5, 8) carry CanUseItems (0x80). Goblin Sapper Charge 13241, Goblin
// Land Mine 4100, EZ-Thro Dark Bomb 1269334, EZ-Thro Thorium Grenade 1269330 and SAF-T Clever
// Dynamite 1269282 (client 1.60.1.71346) lack the flag.
// Solid Dynamite 12419, Dense Dynamite 23063, Iron Grenade 4068, Thorium Grenade 19769 and Holy
// Hand Grenade of Alterac 1317268 carry it, so using one leaves the form (tank_mechanics-15).
var explosivesUsableInForm = map[int32]bool{
	SapperActionID.ItemID:               true,
	GoblinLandMineActionID.ItemID:       true,
	EZThroDarkBombActionID.ItemID:       true,
	EZThroThoriumGrenadeActionID.ItemID: true,
	SAFTCleverDynamiteActionID.ItemID:   true,
}

// explosiveUsableInForm says whether the explosive can be used without leaving a form: one whose
// row lacks NOT_SHAPESHIFTED, in an environment whose forms allow items (canUseItemsInForm).
func (character *Character) explosiveUsableInForm(actionID ActionID) bool {
	return explosivesUsableInForm[actionID.ItemID] && character.canUseItemsInForm()
}

func registerExplosivesCD(agent Agent, consumes *proto.Consumes) {
	character := agent.GetCharacter()
	hasFiller := consumes.FillerExplosive != proto.Explosive_ExplosiveUnknown
	hasSapper := consumes.SapperExplosive != proto.SapperExplosive_SapperUnknown

	if !hasSapper && !hasFiller {
		return
	}
	sharedTimer := character.NewTimer()

	if hasSapper && character.HasProfession(proto.Profession_Engineering) {
		var filler *Spell
		switch consumes.SapperExplosive {
		case proto.SapperExplosive_SapperGoblinSapper:
			filler = character.newSapperSpell(sharedTimer)
		}
		character.AddMajorCooldown(MajorCooldown{
			Spell:    filler,
			Type:     CooldownTypeDPS | CooldownTypeExplosive,
			Priority: CooldownPriorityLow + 30,
			ShouldActivate: func(s *Simulation, c *Character) bool {
				return character.explosiveUsableInForm(SapperActionID) || !character.IsShapeshifted()
			},
		})
	}

	if explosive, ok := openExplosives[consumes.FillerExplosive]; ok {
		if character.Level < explosive.requiredLevel {
			return
		}
		config := character.newBasicExplosiveSpellConfig(sharedTimer, explosive.actionID, explosive.school, explosive.min, explosive.max, Cooldown{}, 0, 0)
		character.AddMajorCooldown(MajorCooldown{
			Spell:    character.GetOrRegisterSpell(config),
			Type:     CooldownTypeDPS | CooldownTypeExplosive,
			Priority: CooldownPriorityLow + 10,
			ShouldActivate: func(s *Simulation, c *Character) bool {
				return character.explosiveUsableInForm(explosive.actionID) || !character.IsShapeshifted()
			},
		})
		return
	}

	if hasFiller {
		if !character.HasProfession(proto.Profession_Engineering) {
			return
		}

		var filler *Spell
		switch consumes.FillerExplosive {
		case proto.Explosive_ExplosiveSolidDynamite:
			filler = character.newSolidDynamiteSpell(sharedTimer)
		case proto.Explosive_ExplosiveDenseDynamite:
			filler = character.newDenseDynamiteSpell(sharedTimer)
		case proto.Explosive_ExplosiveThoriumGrenade:
			filler = character.newThoriumGrenadeSpell(sharedTimer)
		case proto.Explosive_ExplosiveGoblinLandMine:
			filler = character.newGoblinLandMineSpell(sharedTimer)
		}

		character.AddMajorCooldown(MajorCooldown{
			Spell:    filler,
			Type:     CooldownTypeDPS | CooldownTypeExplosive,
			Priority: CooldownPriorityLow + 10,
			ShouldActivate: func(s *Simulation, c *Character) bool {
				return character.explosiveUsableInForm(filler.ActionID) || !character.IsShapeshifted()
			},
		})
	}
}

// How close to the target the explosives that aren't thrown must be used. Goblin Sapper Charge
// (13241) hits every enemy within 10 yd of the user (effect 0, radius 10 around the caster). The
// Goblin Land Mine (4100) puts the mine down at the user's feet, and its Detonation (4043) hits
// every enemy within 10 yd of the mine. The mine goes off once its fuse has run and an enemy is near
// (goblinLandMineFuse), so the sim takes the blast's reach. Thrown explosives reach any target in range.
const explosiveBlastRadius = 10

// How long after we lay it a Goblin Land Mine goes off. Laying it is instant and off the GCD
// (4100, cast time index 1), and it summons the mine (creature 7527) for 60 sec. No client row has
// the fuse. On Forever's Warcraft Logs (2026-12-30) the same mine, laid by Weegli in Zul'Farrak
// (21688), went off 13.40 sec after the summon (median of 25; 17 between 13.17 and 13.43), never
// before 12.55, and later when no enemy was near. Mobs hitting it earlier didn't set it off. We found
// no player's mine in those logs, so its fuse and its crits are still to check in game (notes.md).
const goblinLandMineFuse = 13400 * time.Millisecond

// The explosives whose client row states the stun mechanic (Mechanic 12 in client 70425): Thorium
// Grenade 19769, EZ-Thro Thorium Grenade 1269330 and EZ-Thro Dark Bomb 1269334. Under Forever a
// stun-immune target, a raid boss, is immune to the whole throw, its damage included (wowsims/forever
// EV-0088: Thorium Grenade 7 of 7 immune with no damage on bosses, Iron and Thorium Grenade 5 of 5 on
// stun-immune Naxxramas mobs). Dynamite, the Land Mine's Detonation, the Sapper and the Holy Hand
// Grenade state no mechanic and hit them.
var stunExplosives = map[int32]bool{
	ThoriumGrenadeActionID.ItemID:       true,
	EZThroThoriumGrenadeActionID.ItemID: true,
	EZThroDarkBombActionID.ItemID:       true,
}

// Creates a spell object for the common explosive case.
//
// Under Forever throwing one leaves the melee swing timer running (SpellFlagKeepsSwingTimer), though
// no row states Do Not Reset Combat Timers: the next swing lands on its old schedule and a swing due
// during the 1 sec cast lands in it (wowsims/forever EV-0088: 21 throws in five Forever logs, the
// next swing within 0.08 sec of its old schedule on 17 and 0.6 to 1.0 sec late on 4, never reset). From 2026-10-23 to
// 2026-11-25 a cast explosive reset the swing; the user's ruling of 2026-11-25 replaced that with
// EV-0088's log.
func (character *Character) newBasicExplosiveSpellConfig(sharedTimer *Timer, actionID ActionID, school SpellSchool, minDamage float64, maxDamage float64, cooldown Cooldown, selfMinDamage float64, selfMaxDamage float64) SpellConfig {
	isSapper := actionID.SameAction(SapperActionID)
	isStun := stunExplosives[actionID.ItemID]
	var nearOnly CanCastCondition
	if isSapper || actionID.SameAction(GoblinLandMineActionID) {
		nearOnly = func(_ *Simulation, _ *Unit) bool {
			return character.DistanceFromTarget <= explosiveBlastRadius
		}
	}

	var defaultCast Cast
	if !isSapper {
		defaultCast = Cast{
			CastTime: time.Second,
		}
	}

	return SpellConfig{
		ActionID:    actionID,
		SpellSchool: school,
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskEmpty,
		Flags:       SpellFlagCastTimeNoGCD | SpellFlagKeepsSwingTimer,

		Cast: CastConfig{
			DefaultCast: defaultCast,
			CD:          cooldown,
			IgnoreHaste: true,
			SharedCD: Cooldown{
				Timer:    sharedTimer,
				Duration: time.Minute,
			},
			ModifyCast: func(sim *Simulation, _ *Spell, _ *Cast) {
				if !character.explosiveUsableInForm(actionID) {
					character.CancelShapeshift(sim)
				}
			},
		},

		ExtraCastCondition: nearOnly,

		// In Classic explosives always have 1% resist chance, so just give them hit cap.
		//
		// Under Forever they roll our spell hit like any other spell. We counted it on Warcraft
		// Logs (2026-12-13, 110 Forever raid reports): on bosses the Goblin Sapper Charge missed 98
		// of 1,410 hits (7.0%), Dense Dynamite 92 of 1,376 (6.7%), Ez-Thro Dynamite 12 of 163 and
		// SAF-T Clever Dynamite 10 of 170. Flame Lash, an item proc on the plain spell table, missed
		// 6.4% of 60,585 hits on the same bosses. Bosses resisted no part of any hit.
		BonusHitRating: TernaryFloat64(character.Env.IsForever(), 0, 100*SpellHitRatingPerHitChance),

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			center := target
			if isSapper {
				center = nil
			}
			for _, aoeTarget := range sim.Encounter.TargetsNear(sim, center, explosiveBlastRadius) {
				if isStun && aoeTarget.StunImmune && sim.IsForever() {
					spell.CalcAndDealOutcome(sim, aoeTarget, spell.OutcomeAlwaysMiss)
					continue
				}
				baseDamage := sim.Roll(minDamage, maxDamage) * sim.Encounter.AOECapMultiplier()
				spell.CalcAndDealDamage(sim, aoeTarget, baseDamage, spell.OutcomeMagicHitAndCrit)
			}

			if isSapper {
				baseDamage := sim.Roll(selfMinDamage, selfMaxDamage)
				spell.CalcAndDealDamage(sim, &character.Unit, baseDamage, spell.OutcomeMagicHitAndCrit)
			}
		},
	}
}
func (character *Character) newSapperSpell(sharedTimer *Timer) *Spell {
	return character.GetOrRegisterSpell(character.newBasicExplosiveSpellConfig(sharedTimer, SapperActionID, SpellSchoolFire, 450, 750, Cooldown{Timer: character.NewTimer(), Duration: time.Minute * 5}, 375, 625))
}

func (character *Character) newSolidDynamiteSpell(sharedTimer *Timer) *Spell {
	return character.GetOrRegisterSpell(character.newBasicExplosiveSpellConfig(sharedTimer, SolidDynamiteActionID, SpellSchoolFire, 213, 287, Cooldown{}, 0, 0))
}
func (character *Character) newDenseDynamiteSpell(sharedTimer *Timer) *Spell {
	return character.GetOrRegisterSpell(character.newBasicExplosiveSpellConfig(sharedTimer, DenseDynamiteActionID, SpellSchoolFire, 340, 460, Cooldown{}, 0, 0))
}
func (character *Character) newThoriumGrenadeSpell(sharedTimer *Timer) *Spell {
	return character.GetOrRegisterSpell(character.newBasicExplosiveSpellConfig(sharedTimer, ThoriumGrenadeActionID, SpellSchoolFire, 300, 500, Cooldown{}, 0, 0))
}
func (character *Character) newGoblinLandMineSpell(sharedTimer *Timer) *Spell {
	config := character.newBasicExplosiveSpellConfig(sharedTimer, GoblinLandMineActionID, SpellSchoolFire, 394, 506, Cooldown{}, 0, 0)
	config.Cast.DefaultCast.CastTime = 0
	detonate := config.ApplyEffects
	config.ApplyEffects = func(sim *Simulation, target *Unit, spell *Spell) {
		StartDelayedAction(sim, DelayedActionOptions{
			DoAt:     sim.CurrentTime + goblinLandMineFuse,
			OnAction: func(sim *Simulation) { detonate(sim, target, spell) },
		})
	}
	return character.GetOrRegisterSpell(config)
}

///////////////////////////////////////////////////////////////////////////
//                             Oil of Immolation
///////////////////////////////////////////////////////////////////////////

var OilOfImmolationActionID = ActionID{ItemID: 8956}

// oilOfImmolationRadius is how close to the target we must stand for Fire Shield's hits to reach
// it (11351's effect radius, index 8).
const oilOfImmolationRadius = 5

// registerOilOfImmolationCD keeps Oil of Immolation (item 8956) up the whole fight.
//
// The oil puts Fire Shield (11350) on us for 15 sec. Every 3 sec the aura triggers 11351, which
// deals 50 Fire to every enemy within 5 yd of us. So one use hits each enemy in reach 5 times.
// The hit has no variance and no spell power coefficient (client 1.60.1.71346).
//
// The use is instant and off the GCD: 11350 has no StartRecoveryCategory and no SpellCooldowns
// row. The item's own 3 sec cooldown is in category 79 ("Item - Potion (Non-Combat)"), so it
// shares nothing with the potions or the explosives. The item needs level 31.
//
// We use it again when Fire Shield ends, and not earlier. Using it while the aura is up starts the
// aura and its 3 sec tick timer over, so the tick that was due is lost.
//
// Like the explosives, its hits take the target's fire resistance and our fire damage modifiers,
// and can crit (11351 has no Can't Crit).
//
// Like the explosives under Forever, its hits roll our spell hit, so they miss 17% of the time on a
// level 63 boss less our hit. We counted it on Warcraft Logs (2026-12-13): in 59 Forever raid reports
// rogues, paladins and warriors landed 336 ticks on bosses and 25 missed (7.4%). Those players have
// a lot of gear hit, which counts for spells under Forever. Their other spell hits on the same
// bosses (Flame Lash, Dragonbreath Chili, poisons and other item procs) missed at rates that predict
// 21.9 misses (standard deviation 4.5). Their yellow melee attacks never missed. So the oil rolls
// the plain spell table, like any other spell. Bosses never resisted part of a tick, but adds did.
// Crits were 19.6% of the landed ticks, at 1.5x.
//
// Under Forever the use restarts the melee swing timer, the main hand a full swing and the off hand
// half of one (user ruling 2026-12-27; Forever's Warcraft Logs, 13 of 13 uses restarted it;
// wowsims/forever EV-0334, 2,993 of 3,005). So in melee we use it right after a main-hand swing,
// when the restart costs the main hand nothing, and not the moment Fire Shield ends.
func registerOilOfImmolationCD(agent Agent, consumes *proto.Consumes) {
	character := agent.GetCharacter()
	if consumes.MiscConsumes == nil || !consumes.MiscConsumes.OilOfImmolation || character.Level < 31 {
		return
	}

	fireShieldHit := character.RegisterSpell(SpellConfig{
		ActionID:    ActionID{SpellID: 11351},
		SpellSchool: SpellSchoolFire,
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskEmpty,
		Flags:       SpellFlagPassiveSpell | SpellFlagNoOnCastComplete,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) {
			// In a raid fight every enemy stands at the target, DistanceFromTarget from us. In a
			// leveling session TargetsNear measures each mob's distance itself.
			if sim.Encounter.leveling == nil && character.DistanceFromTarget > oilOfImmolationRadius {
				return
			}
			for _, aoeTarget := range sim.Encounter.TargetsNear(sim, nil, oilOfImmolationRadius) {
				spell.CalcAndDealDamage(sim, aoeTarget, 50*sim.Encounter.AOECapMultiplier(), spell.OutcomeMagicHitAndCrit)
			}
		},
	})

	forever := character.Env.IsForever()
	oil := character.RegisterSpell(SpellConfig{
		ActionID: OilOfImmolationActionID,
		Flags:    SpellFlagNoOnCastComplete | Ternary(forever, SpellFlagResetAttackSwing, 0),
		ProcMask: ProcMaskEmpty,

		Cast: CastConfig{
			CD: Cooldown{
				Timer:    character.NewTimer(),
				Duration: time.Second * 3,
			},
		},

		Dot: DotConfig{
			IsAOE: true,
			Aura: Aura{
				Label: "Fire Shield",
			},
			NumberOfTicks: 5,
			TickLength:    time.Second * 3,
			OnTick: func(sim *Simulation, _ *Unit, _ *Dot) {
				fireShieldHit.Cast(sim, character.CurrentTarget)
			},
		},

		ApplyEffects: func(sim *Simulation, _ *Unit, spell *Spell) {
			spell.AOEDot().Apply(sim)
		},
	})

	aa := &character.AutoAttacks
	// A white hit lands a batch after its swing (attack.go), and the swing's timer started then.
	justSwung := func(sim *Simulation) bool {
		return sim.CurrentTime-aa.mh.lastSwingAt <= SpellBatchWindow
	}
	character.AddMajorCooldown(MajorCooldown{
		Spell: oil,
		Type:  CooldownTypeDPS,
		ShouldActivate: func(sim *Simulation, character *Character) bool {
			if oil.AOEDot().IsActive() || !character.canUseItemsInForm() {
				return false
			}
			return !forever || !aa.meleeSwinging() || justSwung(sim)
		},
		// Fire Shield ends, forms change and the main hand swings only with events.
		ShouldActivateNeedsEvent: true,
	})

	if !forever {
		return
	}
	// The rotation may not look at its cooldowns right after a swing, so the swing asks for the
	// oil itself, once its hit is done. A rotation that casts the oil itself, or no cooldowns,
	// keeps it.
	autocasts := false
	queued := false
	character.RegisterResetEffect(func(_ *Simulation) {
		queued = false
		autocasts = character.Rotation != nil && character.Rotation.autocastsCooldowns()
	})
	useAfterSwing := func(sim *Simulation) {
		queued = false
		if mcd := character.GetMajorCooldown(OilOfImmolationActionID); mcd != nil && mcd.tryActivateInternal(sim, character) {
			character.UpdateMajorCooldowns()
		}
	}
	MakePermanent(character.RegisterAura(Aura{
		Label: "Oil of Immolation After Swing",
		OnSpellHitDealt: func(_ *Aura, sim *Simulation, spell *Spell, _ *SpellResult) {
			if !autocasts || queued || !spell.ProcMask.Matches(ProcMaskMeleeMH) || !justSwung(sim) ||
				oil.AOEDot().IsActive() || !oil.IsReady(sim) {
				return
			}
			queued = true
			StartDelayedAction(sim, DelayedActionOptions{DoAt: sim.CurrentTime, OnAction: useAfterSwing})
		},
	}))
}

///////////////////////////////////////////////////////////////////////////
//                             Potions
///////////////////////////////////////////////////////////////////////////

func registerPotionCD(agent Agent, consumes *proto.Consumes) {
	character := agent.GetCharacter()
	defaultPotion := consumes.DefaultPotion

	potionCD := character.NewTimer()

	if defaultPotion == proto.Potions_UnknownPotion {
		return
	}

	defaultMCD := makePotionActivation(defaultPotion, character, potionCD)

	if defaultMCD.Spell != nil {
		character.AddMajorCooldown(defaultMCD)
	}
}

func makePotionActivation(potionType proto.Potions, character *Character, potionCD *Timer) MajorCooldown {
	mcd := makePotionActivationInternal(potionType, character, potionCD)
	if mcd.Spell != nil {
		// Mark as 'Encounter Only' so that users are forced to select the generic Potion
		// placeholder action instead of specific potion spells, in APL prepull. This
		// prevents a mismatch between Consumes and Rotation settings.
		mcd.Spell.Flags |= SpellFlagEncounterOnly | SpellFlagPotion | SpellFlagCastTimeNoGCD
		oldApplyEffects := mcd.Spell.ApplyEffects
		mcd.Spell.ApplyEffects = func(sim *Simulation, target *Unit, spell *Spell) {
			oldApplyEffects(sim, target, spell)
			if sim.CurrentTime < 0 {
				potionCD.Set(sim.CurrentTime + 2*time.Minute)
				character.UpdateMajorCooldowns()
			}
		}
	}
	return mcd
}

// replenishCategoryCD is the 60 s spell category cooldown (30) a Healthstone or Demonic Rune shares
// with the mana gems (Character.GetReplenishCategoryCD); none for a potion. Robe of the Archmage
// doesn't share it in game (user ruling 2026-12-25).
func replenishCategoryCD(character *Character, itemId int32) Cooldown {
	switch itemId {
	case 5509, 5510, 9421, 12662:
		return Cooldown{Timer: character.GetReplenishCategoryCD(), Duration: time.Minute}
	}
	return Cooldown{}
}

func makeHealthConsumableMCD(itemId int32, character *Character, cdTimer *Timer) MajorCooldown {
	// Using min values for healthstones as locks generally don't spec into improved
	minRoll := map[int32]float64{
		858:   140,
		929:   280,
		1710:  455,
		3928:  700,
		5509:  500,
		5510:  800,
		9421:  1200,
		13446: 1050,
	}[itemId]

	maxRoll := map[int32]float64{
		858:   180,
		929:   360,
		1710:  585,
		3928:  900,
		5509:  500,
		5510:  800,
		9421:  1200,
		13446: 1750,
	}[itemId]

	// Forever's healthstones restore 20% more, and a quarter more on top since Blizzard's hotfixes of
	// 2026-12-08 (t/2403040 post 21): "All ranks of Healthstone healing increased by 25%."
	if character.Env.IsForever() {
		if forever, ok := map[int32]float64{5509: 600, 5510: 960, 9421: 1440}[itemId]; ok {
			minRoll, maxRoll = forever*1.25, forever*1.25
		}
		// The healing potions restore a quarter more: Blizzard's "WoW Forever Hotfixes - December 1,
		// 2026" (t/2403040), "Health granted by bandages, food, and healing potions (including
		// rejuvenation and discolored potions) increased by 25%." Server push 114504 (wago.tools,
		// build 1.60.1.71139) has the same: 440 160 -> 200, 441 320 -> 400, 2024 520 -> 650, 4042
		// 800 -> 1000, 17534 1400 -> 1750. Healthstones aren't named.
		switch itemId {
		case 858, 929, 1710, 3928, 13446:
			minRoll, maxRoll = minRoll*1.25, maxRoll*1.25
		}
	}

	cdDuration := time.Minute * 2

	// Under Forever a healing potion restarts the melee swing timer, the main hand a full swing and
	// the off hand half of one, while a Healthstone keeps it (user ruling 2026-12-27; Forever's
	// Warcraft Logs, every rank: about 130 of 131 uses restarted it; wowsims/forever EV-0334, Healing
	// Potion 17534 616 of 618, Major Healthstone 5 of 199). Mana and rage potions keep it too.
	var resetsSwing SpellFlag
	if character.Env.IsForever() {
		switch itemId {
		case 858, 929, 1710, 3928, 13446:
			resetsSwing = SpellFlagResetAttackSwing
		}
	}

	actionID := ActionID{ItemID: itemId}
	healthMetrics := character.NewHealthMetrics(actionID)

	return MajorCooldown{
		Type: CooldownTypeSurvival,
		ShouldActivate: func(sim *Simulation, character *Character) bool {
			// Only pop if we have less than the max mana provided by the potion minus 1mp5 tick.
			return (character.MaxHealth()-(character.CurrentHealth()) >= maxRoll) && character.canUseItemsInForm()
		},
		Spell: character.GetOrRegisterSpell(SpellConfig{
			ActionID: actionID,
			Flags:    SpellFlagNoOnCastComplete | resetsSwing,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    cdTimer,
					Duration: cdDuration,
				},
				SharedCD: replenishCategoryCD(character, itemId),
				ModifyCast: func(sim *Simulation, _ *Spell, _ *Cast) {
					if !character.Env.IsForever() {
						character.CancelShapeshift(sim)
					}
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				healthGain := sim.RollWithLabel(minRoll, maxRoll, "Health Consumable")
				character.GainHealth(sim, healthGain, healthMetrics)
			},
		}),
	}
}

// demonicRuneHealthFloor is the share of our max health a Demonic Rune's top cost must leave.
const demonicRuneHealthFloor = 0.5

// The life a Demonic Rune costs, see makeManaConsumableMCD.
const demonicRuneLifeMin, demonicRuneLifeMax = 600.0, 1000.0

var DemonicRuneActionID = ActionID{ItemID: 12662}

// paysDemonicRuneLife is whether a Demonic Rune costs us health: only where the sim keeps it.
func (character *Character) paysDemonicRuneLife() bool {
	return character.HasHealthBar() && (character.Env.Encounter.TrackHealth || character.IsTanking())
}

// HasHealthForDemonicRune is whether a careful player would take a Demonic Rune now: only when its
// top cost still leaves half their health. A tank score's replay may not read health: it takes the
// tank as topped up, and the replay pays the cost itself.
func (character *Character) HasHealthForDemonicRune() bool {
	return !character.paysDemonicRuneLife() || character.readsNoHealth() ||
		character.CurrentHealth()-demonicRuneLifeMax >= demonicRuneHealthFloor*character.MaxHealth()
}

func makeManaConsumableMCD(itemId int32, character *Character, cdTimer *Timer) MajorCooldown {
	minRoll := map[int32]float64{
		3385:  280.0,
		3827:  455.0,
		6149:  700.0,
		4381:  150.0,
		12662: 900.0,
		13443: 900.0,
		13444: 1350.0,
	}[itemId]

	maxRoll := map[int32]float64{
		3385:  360.0,
		3827:  585.0,
		6149:  900.0,
		4381:  250.0,
		12662: 1500.0,
		13443: 1500.0,
		13444: 2250.0,
	}[itemId]

	cdDuration := time.Minute * 2
	if itemId == 4381 {
		// Minor Recombobulator is a trinket with a 5 min cooldown. Forever cut its mana to
		// 96 to 160 (wowhead Forever).
		cdDuration = time.Minute * 5
		if character.Env.IsForever() {
			minRoll, maxRoll = 96, 160
		}
	}

	actionID := ActionID{ItemID: itemId}
	manaMetrics := character.NewManaMetrics(actionID)

	// The Demonic Rune's life cost: its spell 16666 has effect 2 (SCHOOL_DAMAGE, shadow) on the
	// caster, base points 800 with variance 0.5, so 600 to 1000 life, beside the 900 to 1500 mana
	// (client 1.60.1.71346; the tooltip's "at the cost of 600 to 1000 life"). It's paid as a
	// health cost (PayHealthCost), unmitigated, and only where the sim keeps our health: when we
	// tank or every player's health is tracked (a healing fight). A DPS sim heals nobody, so there
	// the cost would only run health down, and leaving its roll out keeps those results as they were.
	isRune := actionID.SameAction(DemonicRuneActionID)

	return MajorCooldown{
		Type: CooldownTypeMana,
		ShouldActivate: func(sim *Simulation, character *Character) bool {
			// Only pop if we have less than the max mana provided by the potion minus 1mp5 tick.
			totalRegen := character.ManaRegenPerSecondWhileCasting() * 2
			if !((character.MaxMana()-(character.CurrentMana()+totalRegen) >= maxRoll) && character.canUseItemsInForm()) {
				return false
			}
			return !isRune || character.HasHealthForDemonicRune()
		},
		// Regen only adds mana, so we only come to miss enough of it when we spend some.
		ShouldActivateNeedsEvent: true,
		Spell: character.GetOrRegisterSpell(SpellConfig{
			ActionID: actionID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    cdTimer,
					Duration: cdDuration,
				},
				SharedCD: replenishCategoryCD(character, itemId),
				ModifyCast: func(sim *Simulation, _ *Spell, _ *Cast) {
					if !character.Env.IsForever() {
						character.CancelShapeshift(sim)
					}
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				manaGain := sim.RollWithLabel(minRoll, maxRoll, "Mana Consumable")
				character.AddMana(sim, manaGain, manaMetrics)
				if isRune && character.paysDemonicRuneLife() {
					character.PayHealthCost(sim, sim.RollWithLabel(demonicRuneLifeMin, demonicRuneLifeMax, "Demonic Rune Life Cost"))
					if character.CurrentHealth() <= 0 {
						character.died(sim)
					}
				}
			},
		}),
	}
}

func makeArmorConsumableMCD(itemId int32, character *Character, cdTimer *Timer) MajorCooldown {
	actionID := ActionID{ItemID: itemId}
	cdDuration := time.Minute * 2
	lesserStoneshieldAura := character.NewTemporaryStatsAura("Lesser Stoneshield Potion", actionID, stats.Stats{stats.BonusArmor: 1000}, time.Second*90)
	greaterStoneshieldAura := character.NewTemporaryStatsAura("Greater Stoneshield Potion", actionID, stats.Stats{stats.BonusArmor: 2000}, time.Second*120)

	return MajorCooldown{
		Type: CooldownTypeSurvival,
		Spell: character.GetOrRegisterSpell(SpellConfig{
			ActionID: actionID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    cdTimer,
					Duration: cdDuration,
				},
				ModifyCast: func(sim *Simulation, _ *Spell, _ *Cast) {
					if !character.Env.IsForever() {
						character.CancelShapeshift(sim)
					}
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				switch itemId {
				case 4623:
					lesserStoneshieldAura.Activate(sim)
				case 13455:

					greaterStoneshieldAura.Activate(sim)
				}
			},
		}),
	}
}

func makeMagicResistancePotionMCD(character *Character, cdTimer *Timer) MajorCooldown {
	actionID := ActionID{ItemID: 4623}
	cdDuration := time.Minute * 2

	stats := stats.Stats{
		stats.ArcaneResistance: 50,
		stats.FireResistance:   50,
		stats.FrostResistance:  50,
		stats.NatureResistance: 50,
		stats.ShadowResistance: 50,
	}

	// Since many people will keep this rolling as a substitute for capping Fire Resistance, show the stats as a baseline
	aura := character.NewTemporaryStatsAura("Magic Resistance Potion", actionID, stats, time.Minute*3)
	aura.BuildPhase = CharacterBuildPhaseConsumes

	return MajorCooldown{
		Type: CooldownTypeSurvival,
		Spell: character.GetOrRegisterSpell(SpellConfig{
			ActionID: actionID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    cdTimer,
					Duration: cdDuration,
				},
				ModifyCast: func(sim *Simulation, _ *Spell, _ *Cast) {
					if !character.Env.IsForever() {
						character.CancelShapeshift(sim)
					}
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				aura.Activate(sim)
			},
		}),
	}
}

// makeRageConsumableMCD is a Rage Potion, Great Rage Potion or Mighty Rage Potion.
//
// A class without a rage bar can't use them (a shaman, or a Balance druid), so for those we
// register nothing.
func makeRageConsumableMCD(itemId int32, character *Character, cdTimer *Timer) MajorCooldown {
	if !character.HasRageBar() {
		return MajorCooldown{}
	}

	minRoll := map[int32]float64{
		5631:  20.0,
		5633:  30.0,
		13442: 45.0,
	}[itemId]

	maxRoll := map[int32]float64{
		5631:  40.0,
		5633:  60.0,
		13442: 75.0,
	}[itemId]

	cdDuration := time.Minute * 2

	actionID := ActionID{ItemID: itemId}
	rageMetrics := character.NewRageMetrics(actionID)
	aura := character.NewTemporaryStatsAura("Mighty Rage Potion", actionID, stats.Stats{stats.Strength: 60}, time.Second*20)
	return MajorCooldown{
		Type: CooldownTypeDPS,
		ShouldActivate: func(sim *Simulation, character *Character) bool {
			return character.canUseItemsInForm()
		},
		Spell: character.GetOrRegisterSpell(SpellConfig{
			ActionID: actionID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    cdTimer,
					Duration: cdDuration,
				},
				ModifyCast: func(sim *Simulation, _ *Spell, _ *Cast) {
					if !character.Env.IsForever() {
						character.CancelShapeshift(sim)
					}
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				rageGain := sim.RollWithLabel(minRoll, maxRoll, "Rage Consumable")
				character.AddRage(sim, rageGain, rageMetrics)
				if itemId == 13442 {
					aura.Activate(sim)
				}
			},
		}),
	}
}

// makeStatBuffPotionMCD is one of Forever's potions that raise a stat for 30 sec.
//
// Their tooltips list no cooldown, but we assume they share the 2 min potion cooldown
// with every other potion, the way Classic's potions do.
func makeStatBuffPotionMCD(itemId int32, label string, buff stats.Stats, character *Character, cdTimer *Timer) MajorCooldown {
	actionID := ActionID{ItemID: itemId}
	aura := character.NewTemporaryStatsAura(label, actionID, buff, time.Second*30)
	return MajorCooldown{
		Type: CooldownTypeDPS,
		ShouldActivate: func(sim *Simulation, character *Character) bool {
			return character.canUseItemsInForm()
		},
		Spell: character.GetOrRegisterSpell(SpellConfig{
			ActionID: actionID,
			Flags:    SpellFlagNoOnCastComplete,
			Cast: CastConfig{
				CD: Cooldown{
					Timer:    cdTimer,
					Duration: time.Minute * 2,
				},
				ModifyCast: func(sim *Simulation, _ *Spell, _ *Cast) {
					if !character.Env.IsForever() {
						character.CancelShapeshift(sim)
					}
				},
			},
			ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
				aura.Activate(sim)
			},
		}),
	}
}

// makeDragonfirePotionMCD is Forever's Dragonfire Potion 250953 (1252554, category 4 with the
// other potions, 2 min): 280 Fire to every enemy in a 12 yd cone, and 35 Fire every 2 sec for 8
// sec on each. The row states Fixed Travel Time at Speed 1, so the fire lands 1 sec after use
// from any distance, Always Hit, so it rolls no miss, and Can't Crit (Attributes[2] 0x20000000),
// so neither the hit nor the ticks crit (wowsims/forever reads the flag). It has no spell power
// coefficient. It reaches only as far as the cone's radius.
func makeDragonfirePotionMCD(character *Character, cdTimer *Timer) MajorCooldown {
	const coneRadius = 12
	actionID := ActionID{ItemID: 250953}
	var spell *Spell
	spell = character.GetOrRegisterSpell(SpellConfig{
		ActionID:    actionID,
		SpellSchool: SpellSchoolFire,
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskEmpty,
		Flags:       SpellFlagNoOnCastComplete | SpellFlagNoPeriodicCrit,
		Cast: CastConfig{
			CD: Cooldown{
				Timer:    cdTimer,
				Duration: time.Minute * 2,
			},
		},
		ExtraCastCondition: func(_ *Simulation, _ *Unit) bool {
			return character.DistanceFromTarget <= coneRadius
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Dot: DotConfig{
			Aura: Aura{
				Label: "Dragonfire Potion",
			},
			NumberOfTicks: 4,
			TickLength:    time.Second * 2,
			OnTick: func(sim *Simulation, target *Unit, dot *Dot) {
				dot.Spell.CalcAndDealPeriodicDamage(sim, target, 35, dot.OutcomeTick)
			},
		},

		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			StartDelayedAction(sim, DelayedActionOptions{
				DoAt: sim.CurrentTime + time.Second,
				OnAction: func(sim *Simulation) {
					for _, aoeTarget := range sim.Encounter.TargetsNear(sim, nil, coneRadius) {
						spell.CalcAndDealDamage(sim, aoeTarget, 280*sim.Encounter.AOECapMultiplier(), spell.OutcomeAlwaysHit)
						spell.Dot(aoeTarget).Apply(sim)
					}
				},
			})
		},
	})
	return MajorCooldown{
		Type: CooldownTypeDPS,
		ShouldActivate: func(sim *Simulation, character *Character) bool {
			return character.canUseItemsInForm()
		},
		Spell: spell,
	}
}

// makeCausticSmogPotionMCD is Forever's Caustic Smog Potion 250951 (category 4 with the other
// potions, 2 min). Its 1252525 is a missile, range 20, at 10 yd/sec for no less than 1.5 sec,
// that leaves the cloud 1252526 for 12 sec, which puts 1252543 on every enemy inside it: 33
// Nature a second, rolled each tick from 31 to 35 (Variance 0.1). 1252543 states Always Hit, so
// no tick misses (wowsims/forever 5b8a1fbc24), and Can't Crit (Attributes[2] 0x20000000), so no
// tick crits. It has no spell power coefficient.
func makeCausticSmogPotionMCD(character *Character, cdTimer *Timer) MajorCooldown {
	const maxRange = 20
	actionID := ActionID{ItemID: 250951}
	var spell *Spell
	spell = character.GetOrRegisterSpell(SpellConfig{
		ActionID:     actionID,
		SpellSchool:  SpellSchoolNature,
		DefenseType:  DefenseTypeMagic,
		ProcMask:     ProcMaskEmpty,
		Flags:        SpellFlagNoOnCastComplete | SpellFlagNoPeriodicCrit,
		MissileSpeed: 10,
		Cast: CastConfig{
			CD: Cooldown{
				Timer:    cdTimer,
				Duration: time.Minute * 2,
			},
		},
		ExtraCastCondition: func(_ *Simulation, _ *Unit) bool {
			return character.DistanceFromTarget <= maxRange
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Dot: DotConfig{
			Aura: Aura{
				Label: "Caustic Smog Potion",
			},
			NumberOfTicks: 12,
			TickLength:    time.Second,
			OnTick: func(sim *Simulation, target *Unit, dot *Dot) {
				dot.Spell.CalcAndDealPeriodicDamage(sim, target, sim.Roll(31, 35), dot.OutcomeTick)
			},
		},

		ApplyEffects: func(sim *Simulation, target *Unit, _ *Spell) {
			StartDelayedAction(sim, DelayedActionOptions{
				DoAt: sim.CurrentTime + max(spell.TravelTime(), time.Millisecond*1500),
				OnAction: func(sim *Simulation) {
					for _, aoeTarget := range sim.Encounter.TargetsNear(sim, target, explosiveBlastRadius) {
						spell.Dot(aoeTarget).Apply(sim)
					}
				},
			})
		},
	})
	return MajorCooldown{
		Type: CooldownTypeDPS,
		ShouldActivate: func(sim *Simulation, character *Character) bool {
			return character.canUseItemsInForm()
		},
		Spell: spell,
	}
}

func makePotionActivationInternal(potionType proto.Potions, character *Character, potionCD *Timer) MajorCooldown {
	if potionType == proto.Potions_UnknownPotion {
		return MajorCooldown{}
	}

	switch potionType {
	case proto.Potions_LesserHealingPotion:
		return makeHealthConsumableMCD(858, character, potionCD)
	case proto.Potions_HealingPotion:
		return makeHealthConsumableMCD(929, character, potionCD)
	case proto.Potions_GreaterHealingPotion:
		return makeHealthConsumableMCD(1710, character, potionCD)
	case proto.Potions_SuperiorHealingPotion:
		return makeHealthConsumableMCD(3928, character, potionCD)
	case proto.Potions_MajorHealingPotion:
		return makeHealthConsumableMCD(13446, character, potionCD)

	case proto.Potions_LesserManaPotion:
		return makeManaConsumableMCD(3385, character, potionCD)
	case proto.Potions_ManaPotion:
		return makeManaConsumableMCD(3827, character, potionCD)
	case proto.Potions_GreaterManaPotion:
		return makeManaConsumableMCD(6149, character, potionCD)
	case proto.Potions_SuperiorManaPotion:
		return makeManaConsumableMCD(13443, character, potionCD)
	case proto.Potions_MajorManaPotion:
		return makeManaConsumableMCD(13444, character, potionCD)

	case proto.Potions_RagePotion:
		return makeRageConsumableMCD(5631, character, potionCD)
	case proto.Potions_GreatRagePotion:
		return makeRageConsumableMCD(5633, character, potionCD)
	case proto.Potions_MightyRagePotion:
		return makeRageConsumableMCD(13442, character, potionCD)

	case proto.Potions_LesserStoneshieldPotion:
		return makeArmorConsumableMCD(4623, character, potionCD)
	case proto.Potions_GreaterStoneshieldPotion:
		return makeArmorConsumableMCD(13455, character, potionCD)

	case proto.Potions_MagicResistancePotion:
		return makeMagicResistancePotionMCD(character, potionCD)

	case proto.Potions_MinorFrenzyPotion:
		return makeStatBuffPotionMCD(250938, "Minor Frenzy Potion", meleeAndRangedAP(12), character, potionCD)
	case proto.Potions_LesserFrenzyPotion:
		return makeStatBuffPotionMCD(250939, "Lesser Frenzy Potion", meleeAndRangedAP(18), character, potionCD)
	case proto.Potions_FrenzyPotion:
		return makeStatBuffPotionMCD(250940, "Frenzy Potion", meleeAndRangedAP(28), character, potionCD)
	case proto.Potions_GreaterFrenzyPotion:
		return makeStatBuffPotionMCD(250941, "Greater Frenzy Potion", meleeAndRangedAP(40), character, potionCD)
	case proto.Potions_SuperiorFrenzyPotion:
		return makeStatBuffPotionMCD(250942, "Superior Frenzy Potion", meleeAndRangedAP(56), character, potionCD)
	case proto.Potions_MajorFrenzyPotion:
		return makeStatBuffPotionMCD(250943, "Major Frenzy Potion", meleeAndRangedAP(80), character, potionCD)
	case proto.Potions_MinorSpellblastingPotion:
		return makeStatBuffPotionMCD(250932, "Minor Spellblasting Potion", stats.Stats{stats.SpellDamage: 7}, character, potionCD)
	case proto.Potions_LesserSpellblastingPotion:
		return makeStatBuffPotionMCD(250933, "Lesser Spellblasting Potion", stats.Stats{stats.SpellDamage: 11}, character, potionCD)
	case proto.Potions_SpellblastingPotion:
		return makeStatBuffPotionMCD(250934, "Spellblasting Potion", stats.Stats{stats.SpellDamage: 16}, character, potionCD)
	case proto.Potions_GreaterSpellblastingPotion:
		return makeStatBuffPotionMCD(250935, "Greater Spellblasting Potion", stats.Stats{stats.SpellDamage: 23}, character, potionCD)
	case proto.Potions_SuperiorSpellblastingPotion:
		return makeStatBuffPotionMCD(250936, "Superior Spellblasting Potion", stats.Stats{stats.SpellDamage: 33}, character, potionCD)
	case proto.Potions_MajorSpellblastingPotion:
		return makeStatBuffPotionMCD(250937, "Major Spellblasting Potion", stats.Stats{stats.SpellDamage: 47}, character, potionCD)
	case proto.Potions_DragonfirePotion:
		return makeDragonfirePotionMCD(character, potionCD)
	case proto.Potions_CausticSmogPotion:
		return makeCausticSmogPotionMCD(character, potionCD)
	// case proto.Potions_GreaterArcaneProtectionPotion:
	// 	return makeSchoolProtectionConsumableMCD(13461, character, potionCD)
	// case proto.Potions_GreaterFireProtectionPotion:
	// 	return makeSchoolProtectionConsumableMCD(13457, character, potionCD)
	// case proto.Potions_GreaterFrostProtectionPotion:
	// 	return makeSchoolProtectionConsumableMCD(13456, character, potionCD)
	// case proto.Potions_GreaterFrostProtectionPotion:
	// 	return makeSchoolProtectionConsumableMCD(13460, character, potionCD)
	// case proto.Potions_GreaterFrostProtectionPotion:
	// 	return makeSchoolProtectionConsumableMCD(13458, character, potionCD)
	// case proto.Potions_GreaterFrostProtectionPotion:
	// 	return makeSchoolProtectionConsumableMCD(13459, character, potionCD)
	default:
		return MajorCooldown{}
	}
}

func registerConjuredCD(agent Agent, consumes *proto.Consumes) {
	character := agent.GetCharacter()
	conjuredType := consumes.DefaultConjured

	if conjuredType == proto.Conjured_ConjuredUnknown {
		return
	}

	timer := character.GetConjuredCD()

	var mcd MajorCooldown
	switch conjuredType {
	case proto.Conjured_ConjuredHealthstone:
		mcd = makeHealthConsumableMCD(5509, character, timer)
	case proto.Conjured_ConjuredGreaterHealthstone:
		mcd = makeHealthConsumableMCD(5510, character, timer)
	case proto.Conjured_ConjuredMajorHealthstone:
		mcd = makeHealthConsumableMCD(9421, character, timer)
	case proto.Conjured_ConjuredDemonicRune:
		mcd = makeManaConsumableMCD(12662, character, timer)
	case proto.Conjured_ConjuredMinorRecombobulator:
		mcd = makeManaConsumableMCD(4381, character, timer)
	// Handled in the rogue package
	// case proto.Conjured_ConjuredRogueThistleTea:
	default:
		return
	}

	character.AddMajorCooldown(mcd)
}

// weaponCarries says whether the weapon we wear in the hand carries the imbue. Only an item swap
// changes it.
func weaponCarries(character *Character, isMh bool, imbue proto.WeaponImbue) bool {
	if isMh {
		return character.MainHand().Imbue == imbue
	}
	return character.OffHand().Imbue == imbue
}
