package itemhelpers

import (
	"fmt"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Create a simple weapon proc that deals damage.
func CreateWeaponProcDamage(itemId int32, itemName string, ppm float64, spellId int32, school core.SpellSchool,
	dmgMin float64, dmgRange float64, bonusCoef float64, defType core.DefenseType, spellFlagExclude core.SpellFlag) {

	proc := WeaponProc{PPM: ppm, SpellID: spellId, DmgMin: dmgMin, DmgRange: dmgRange}
	createWeaponProcDamage(itemId, itemName, school, func(*core.Character) WeaponProc { return proc },
		bonusCoef, defType, spellFlagExclude)
}

// WeaponProc is a damage proc's rate, spell and damage, DmgMin to DmgMin + DmgRange. A non-zero
// ExecuteMultiplier multiplies the damage on a target below 25% health. With NoSelfProc, the
// proc's own melee hit can't trigger it again. With NoSpellPower, spell power adds nothing to
// it, whatever bonus coefficient the item's other ruleset uses (a client EffectBonusCoefficient
// of 0).
type WeaponProc struct {
	PPM               float64
	SpellID           int32
	DmgMin            float64
	DmgRange          float64
	ExecuteMultiplier float64
	NoSelfProc        bool
	NoSpellPower      bool
}

// ProcCastType is the attack table that a proc spell of that defense type rolls on. Under Forever a
// ranged one takes the ranged weapon's, with the wearer's ranged hit and crit (scopes included),
// as Hurricane's Frost Arrow does (user ruling 2027-01-02, Forever's Warcraft Logs; wowsims/forever
// does the same). Before, and in Classic, it took the main hand's. It goes by the spell's row, not by
// the weapon's slot: Whipfang's Skinsearer and Jom-jom's Gabbar are daggers whose Fire Blast (1316039)
// and Bolder'ok Boulder (1295736) have the ranged DefenseType (3), so they roll it too. No log has
// shown those two.
func ProcCastType(character *core.Character, defenseType core.DefenseType) proto.CastType {
	if defenseType == core.DefenseTypeRanged && character.Env.IsForever() {
		return proto.CastType_CastTypeRanged
	}
	return proto.CastType_CastTypeMainHand
}

// Creates a "Chance on Hit" weapon proc whose damage the Forever client changed: classic and
// forever are each {min, range}.
func CreateWeaponCoHProcDamageByRuleset(itemId int32, itemName string, ppm float64, spellId int32, school core.SpellSchool,
	classic [2]float64, forever [2]float64, bonusCoef float64, defType core.DefenseType) {

	CreateWeaponCoHProcByRuleset(itemId, itemName, school,
		WeaponProc{PPM: ppm, SpellID: spellId, DmgMin: classic[0], DmgRange: classic[1]},
		WeaponProc{PPM: ppm, SpellID: spellId, DmgMin: forever[0], DmgRange: forever[1]},
		bonusCoef, defType)
}

// Creates a "Chance on Hit" weapon proc whose rate, spell or damage the Forever client changed.
// A rate of 0 leaves that ruleset without the proc, for an effect only the Forever client gives.
func CreateWeaponCoHProcByRuleset(itemId int32, itemName string, school core.SpellSchool,
	classic WeaponProc, forever WeaponProc, bonusCoef float64, defType core.DefenseType) {

	createWeaponProcDamage(itemId, itemName, school, func(character *core.Character) WeaponProc {
		if character.Env.IsForever() {
			return forever
		}
		return classic
	}, bonusCoef, defType, core.SpellFlagSuppressWeaponProcs)
}

func createWeaponProcDamage(itemId int32, itemName string, school core.SpellSchool,
	procFor func(*core.Character) WeaponProc, bonusCoef float64, defType core.DefenseType, spellFlagExclude core.SpellFlag) {

	core.NewItemEffect(itemId, func(agent core.Agent) {
		character := agent.GetCharacter()
		proc := procFor(character)
		if proc.PPM == 0 {
			return
		}
		ppm, spellId, dmgMin, dmgRange := proc.PPM, proc.SpellID, proc.DmgMin, proc.DmgRange
		if proc.NoSpellPower {
			bonusCoef = 0
		}
		rollDamage := func(sim *core.Simulation) float64 {
			dmg := dmgMin + core.TernaryFloat64(dmgRange > 0, sim.RandomFloat(itemName)*dmgRange, 0)
			if proc.ExecuteMultiplier > 0 && sim.IsExecutePhase25() {
				dmg *= proc.ExecuteMultiplier
			}
			return dmg
		}

		sc := core.SpellConfig{
			ActionID:    core.ActionID{SpellID: spellId},
			SpellSchool: school,
			DefenseType: defType,
			CastType:    ProcCastType(character, defType),
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			BonusCoefficient: bonusCoef,
		}

		switch defType {
		case core.DefenseTypeNone:
			sc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				dmg := rollDamage(sim)
				spell.CalcAndDealDamage(sim, target, dmg, spell.OutcomeAlwaysHit)
			}
		case core.DefenseTypeMagic:
			sc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				dmg := rollDamage(sim)
				spell.CalcAndDealDamage(sim, target, dmg, spell.OutcomeMagicHitAndCrit)
			}
		case core.DefenseTypeMelee:
			// "Phantom Strike Procs"
			// Can proc itself (Only for CoH proc), can't proc equip effects (in SoD at least - Tested), Weapon Enchants (confirmed - procs fiery), can proc imbues (oils),
			// WildStrikes/Windfury (Wound/ Phantom Strike can't proc WF/WS in SoD, Tested for both, Appear to behave like equip affects in SoD)
			sc.ProcMask = core.ProcMaskMeleeSpecial
			sc.Flags = core.SpellFlagSuppressEquipProcs | core.SpellFlagItemProcHit

			sc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				dmg := rollDamage(sim)
				spell.CalcAndDealDamage(sim, target, dmg, spell.OutcomeMeleeSpecialHitAndCrit)
			}
		case core.DefenseTypeRanged:
			sc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				dmg := rollDamage(sim)
				spell.CalcAndDealDamage(sim, target, dmg, spell.OutcomeRangedHitAndCrit)
			}
		}

		procSpell := character.RegisterSpell(sc)
		ppmm := character.NewItemPPMManager(itemId, ppm)

		character.GetOrRegisterAura(core.Aura{
			Label:    fmt.Sprintf("%s Proc Aura", itemName),
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.Flags.Matches(spellFlagExclude) { // This check is needed because it doesn't use aura_helpers ApplyProcTriggerCallback
					return
				}
				if proc.NoSelfProc && spell == procSpell {
					return
				}
				if !result.Landed() {
					return
				}
				for i := core.WeaponProcRolls(spell); i > 0; i-- {
					if ppmm.Proc(sim, spell.ProcMask, aura.Label) {
						CastWeaponProcSpell(sim, character, procSpell, spell, result.Target)
					}
				}
			},
		})
	})
}

// Creates a weapon proc for "Chance on Hit" weapon effects
func CreateWeaponCoHProcDamage(itemId int32, itemName string, ppm float64, spellId int32, school core.SpellSchool,
	dmgMin float64, dmgRange float64, bonusCoef float64, defType core.DefenseType) {

	CreateWeaponProcDamage(itemId, itemName, ppm, spellId, school, dmgMin, dmgRange, bonusCoef, defType, core.SpellFlagSuppressWeaponProcs)
}

// Creates a weapon proc for "Equip" weapon effects
func CreateWeaponEquipProcDamage(itemId int32, itemName string, ppm float64, spellId int32, school core.SpellSchool,
	dmgMin float64, dmgRange float64, bonusCoef float64, defType core.DefenseType) {

	CreateWeaponProcDamage(itemId, itemName, ppm, spellId, school, dmgMin, dmgRange, bonusCoef, defType, core.SpellFlagSuppressEquipProcs)
}

// CastWeaponProcSpell casts a weapon proc's spell off the hit (trigger) that rolled it.
//
// Under Forever a weapon proc's melee strike is heard by weapon procs, combat enchants and oils,
// its own weapon included, only when a main-hand white swing cast it. One cast by an ability, a
// seal's strike, a Windfury Totem hit, an off-hand swing, a druid's paw in a form or another
// strike rolls none of them, so a white swing's strike rolls its weapon once more and the strike
// that roll casts rolls nothing (EV-0145, R-0040: Mutilator's Lacerations follows 52 of 259 first
// strikes off white swings with a second and never a third, and none of 214 off Holy Strike,
// Cleave, Overpower, seal strikes and Windfury Totem hits; 22 more weapons read the same).
// Classic lets every strike roll them.
func CastWeaponProcSpell(sim *core.Simulation, character *core.Character, procSpell *core.Spell, trigger *core.Spell, target *core.Unit) {
	if !sim.IsForever() || !procSpell.ProcMask.Matches(core.ProcMaskMeleeSpecial) || procSpell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
		procSpell.Cast(sim, target)
		return
	}
	// EV-0145: only a main-hand white swing's strike rolls weapon procs again.
	if trigger.ProcMask.Matches(core.ProcMaskMeleeMHAuto) && !character.AutoAttacks.IsWindfuryTotemAttack() && !character.IsShapeshifted() {
		procSpell.Cast(sim, target)
		return
	}
	procSpell.Flags |= core.SpellFlagSuppressWeaponProcs
	procSpell.Cast(sim, target)
	procSpell.Flags &^= core.SpellFlagSuppressWeaponProcs
}

// Create a weapon proc using a custom spell.
func CreateWeaponProcSpell(itemId int32, itemName string, ppm float64, procSpellGenerator func(character *core.Character) *core.Spell) {
	CreateWeaponProcSpellByRuleset(itemId, itemName, ppm, ppm, procSpellGenerator)
}

// Create a weapon proc using a custom spell, whose rate the Forever client changed. A rate of 0
// leaves that ruleset without the proc.
func CreateWeaponProcSpellByRuleset(itemId int32, itemName string, classicPPM float64, foreverPPM float64, procSpellGenerator func(character *core.Character) *core.Spell) {
	core.NewItemEffect(itemId, func(agent core.Agent) {
		character := agent.GetCharacter()
		ppm := core.TernaryFloat64(character.Env.IsForever(), foreverPPM, classicPPM)
		if ppm == 0 {
			return
		}

		procSpell := procSpellGenerator(character)
		procSpell.Flags |= core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell

		ppmm := character.NewItemPPMManager(itemId, ppm)
		procLabel := itemName + " Proc"

		core.MakePermanent(character.GetOrRegisterAura(core.Aura{
			Label: itemName + " Proc Aura",
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
					return
				}
				if !result.Landed() {
					return
				}
				for i := core.WeaponProcRolls(spell); i > 0; i-- {
					if ppmm.Proc(sim, spell.ProcMask, procLabel) {
						CastWeaponProcSpell(sim, character, procSpell, spell, result.Target)
					}
				}
			},
		}))
	})
}

// Create a weapon proc for a custom aura.
func CreateWeaponProcAura(itemId int32, itemName string, ppm float64, procAuraGenerator func(character *core.Character) *core.Aura) {
	CreateWeaponProcAuraByRuleset(itemId, itemName, ppm, ppm, procAuraGenerator)
}

// Create a weapon proc for a custom aura whose rate the Forever client changed. A rate of 0 leaves
// that ruleset without the proc.
func CreateWeaponProcAuraByRuleset(itemId int32, itemName string, classicPPM float64, foreverPPM float64, procAuraGenerator func(character *core.Character) *core.Aura) {
	core.NewItemEffect(itemId, func(agent core.Agent) {
		character := agent.GetCharacter()
		ppm := core.TernaryFloat64(character.Env.IsForever(), foreverPPM, classicPPM)
		if ppm == 0 {
			return
		}

		procAura := procAuraGenerator(character)

		ppmm := character.NewItemPPMManager(itemId, ppm)
		procLabel := itemName + " Proc"

		core.MakePermanent(character.GetOrRegisterAura(core.Aura{
			Label:    itemName + " Proc Aura",
			Duration: core.NeverExpires,
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
					return
				}
				if !result.Landed() {
					return
				}
				for i := core.WeaponProcRolls(spell); i > 0; i-- {
					if ppmm.Proc(sim, spell.ProcMask, procLabel) {
						procAura.Activate(sim)
					}
				}
			},
		}))
	})
}
