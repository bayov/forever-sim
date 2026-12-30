package core

import (
	"github.com/wowsims/classic/sim/core/proto"
)

// Struct for handling unit references, to account for values that can
// change dynamically (e.g. CurrentTarget).
type UnitReference struct {
	fixedUnit       *Unit
	curTargetSource *Unit
	// The leveling session's Pull Target, which comes and goes.
	pullTargetOf *Encounter
	// A heal target (heal_targets.go): Most Hurt or Lowest Health among healer's assignment.
	healPick proto.UnitReference_Type
	healer   *Unit
}

func (ur UnitReference) Get() *Unit {
	if ur.fixedUnit != nil {
		return ur.fixedUnit
	} else if ur.curTargetSource != nil {
		return ur.curTargetSource.CurrentTarget
	} else if ur.pullTargetOf != nil {
		return ur.pullTargetOf.LevelingPullTarget()
	} else if ur.healer != nil {
		return ur.healer.pickHealTarget(ur.healPick)
	} else {
		return nil
	}
}

// IsDynamic is whether the reference can be empty for a while, so an action on it waits
// rather than being dropped from the rotation.
func (ur UnitReference) IsDynamic() bool {
	return ur.pullTargetOf != nil || ur.healer != nil
}

// IsHealTarget is whether the reference is Most Hurt or Lowest Health, which is empty when
// nobody is hurt.
func (ur UnitReference) IsHealTarget() bool {
	return ur.healer != nil
}

func (ur *UnitReference) String() string {
	if unit := ur.Get(); unit != nil {
		return unit.Label
	}
	return "none"
}

func NewUnitReference(ref *proto.UnitReference, contextUnit *Unit) UnitReference {
	if ref == nil || ref.Type == proto.UnitReference_Unknown {
		return UnitReference{}
	} else if ref.Type == proto.UnitReference_CurrentTarget {
		return UnitReference{
			curTargetSource: contextUnit,
		}
	} else if ref.Type == proto.UnitReference_PullTarget {
		return UnitReference{
			pullTargetOf: &contextUnit.Env.Encounter,
		}
	} else if ref.Type == proto.UnitReference_MostHurt || ref.Type == proto.UnitReference_LowestHealth {
		return UnitReference{
			healPick: ref.Type,
			healer:   contextUnit,
		}
	} else {
		return UnitReference{
			fixedUnit: contextUnit.GetUnit(ref),
		}
	}
}

func (rot *APLRotation) getUnit(ref *proto.UnitReference, defaultRef *proto.UnitReference) UnitReference {
	if ref == nil || ref.Type == proto.UnitReference_Unknown {
		return NewUnitReference(defaultRef, rot.unit)
	} else {
		unitRef := NewUnitReference(ref, rot.unit)
		if unitRef.IsHealTarget() {
			rot.usesHealTargets = true
		}
		if unitRef.Get() == nil && !unitRef.IsDynamic() {
			rot.ValidationWarning("No unit found matching reference: %s", ref)
		}
		return unitRef
	}
}
func (rot *APLRotation) GetSourceUnit(ref *proto.UnitReference) UnitReference {
	return rot.getUnit(ref, &proto.UnitReference{Type: proto.UnitReference_Self})
}
func (rot *APLRotation) GetTargetUnit(ref *proto.UnitReference) UnitReference {
	return rot.getUnit(ref, &proto.UnitReference{Type: proto.UnitReference_CurrentTarget})
}

type AuraReference struct {
	fixedAura *Aura

	curTargetSource *Unit
	curTargetAuras  AuraArray
}

func (ar *AuraReference) Get() *Aura {
	if ar.fixedAura != nil {
		return ar.fixedAura
	} else if ar.curTargetSource != nil {
		return ar.curTargetAuras.Get(ar.curTargetSource.CurrentTarget)
	} else {
		return nil
	}
}

func (ar *AuraReference) String() string {
	return ar.Get().ActionID.String()
}

func newAuraReferenceHelper(sourceUnit UnitReference, auraId *proto.ActionID, auraGetter func(*Unit, ActionID) *Aura) AuraReference {
	if sourceUnit.Get() == nil {
		return AuraReference{}
	} else if sourceUnit.fixedUnit != nil {
		return AuraReference{
			fixedAura: auraGetter(sourceUnit.fixedUnit, ProtoToActionID(auraId)),
		}
	} else {
		auras := make([]*Aura, len(sourceUnit.Get().Env.AllUnits))
		for _, unit := range sourceUnit.Get().Env.AllUnits {
			auras[unit.UnitIndex] = auraGetter(unit, ProtoToActionID(auraId))
		}
		return AuraReference{
			curTargetSource: sourceUnit.curTargetSource,
			curTargetAuras:  auras,
		}
	}
}

// NewAuraReference finds the aura for owner's rotation. With several casters' auras of the
// same spell on a unit, it takes owner's own (see Aura.Owner), then one from the settings,
// then another caster's.
func NewAuraReference(sourceUnit UnitReference, auraId *proto.ActionID, owner *Unit) AuraReference {
	return newAuraReferenceHelper(sourceUnit, auraId, func(unit *Unit, actionID ActionID) *Aura {
		if aura := unit.getAuraByIDFor(actionID, owner); aura != nil && (aura.Owner == nil || aura.Owner == owner) {
			return aura
		}
		if aura := unit.getAuraByRankFamilyFor(actionID, owner); aura != nil {
			return aura
		}
		if aura := unit.GetAuraByID(actionID); aura != nil {
			return aura
		}
		return unit.getAuraByRankFamily(actionID)
	})
}
func NewIcdAuraReference(sourceUnit UnitReference, auraId *proto.ActionID) AuraReference {
	return newAuraReferenceHelper(sourceUnit, auraId, func(unit *Unit, actionID ActionID) *Aura { return unit.GetIcdAuraByID(actionID) })
}

func (rot *APLRotation) GetAPLAura(sourceUnit UnitReference, auraId *proto.ActionID) AuraReference {
	if sourceUnit.Get() == nil {
		return AuraReference{}
	}

	if rot.useSwitchedOff(ProtoToActionID(auraId)) {
		return AuraReference{}
	}

	aura := NewAuraReference(sourceUnit, auraId, rot.unit)
	if aura.Get() == nil {
		rot.ValidationWarning("No aura found on %s for: %s", sourceUnit.Get().Label, ProtoToActionID(auraId))
	}
	return aura
}

func (rot *APLRotation) GetAPLICDAura(sourceUnit UnitReference, auraId *proto.ActionID) AuraReference {
	if sourceUnit.Get() == nil {
		return AuraReference{}
	}

	aura := NewIcdAuraReference(sourceUnit, auraId)
	if aura.Get() == nil {
		rot.ValidationWarning("No aura found on %s for: %s", sourceUnit.Get().Label, ProtoToActionID(auraId))
	}
	return aura
}

// useSwitchedOff is whether the action is the use of an item in Player.item_uses_off. The rotation
// then reads it as the use of an item we don't wear, so a line that holds something for it holds
// nothing. The use never goes on cooldown, and Enhancement's Rage of the Farseer waited for
// Chained Essence of Eranikus the whole fight, at 155 of 170 seconds and not at the pull. That put
// about 18 DPS on what the trinket's use was worth (2026-12-30).
func (rot *APLRotation) useSwitchedOff(actionID ActionID) bool {
	player := rot.unit.Env.Raid.GetPlayerFromUnit(rot.unit)
	if player == nil {
		return false
	}
	for item := range player.GetCharacter().itemUsesOff {
		if use, ok := ItemUseActionID(item); actionID.ItemID == item || ok && use.SameAction(actionID) {
			return true
		}
	}
	return false
}

func (rot *APLRotation) GetAPLSpell(spellId *proto.ActionID) *Spell {
	actionID := ProtoToActionID(spellId)
	if rot.useSwitchedOff(actionID) {
		return nil
	}
	var spell *Spell

	if actionID.IsOtherAction(proto.OtherAction_OtherActionPotion) {
		for _, s := range rot.unit.Spellbook {
			if s.Flags.Matches(SpellFlagPotion) {
				spell = s
				break
			}
		}
	} else if actionID.IsOtherAction(proto.OtherAction_OtherActionOffensiveEquip) {
		for _, s := range rot.unit.Spellbook {
			if s.Flags.Matches(SpellFlagMCD) && s.Flags.Matches(SpellFlagOffensiveEquipment) {
				spell = s
				break
			}
		}
	} else if actionID.IsOtherAction(proto.OtherAction_OtherActionDefensiveEquip) {
		for _, s := range rot.unit.Spellbook {
			if s.Flags.Matches(SpellFlagMCD) && s.Flags.Matches(SpellFlagDefensiveEquipment) {
				spell = s
				break
			}
		}
	} else {
		spell = rot.unit.GetSpell(actionID)
		if spell == nil {
			spell = rot.unit.getSpellByRankFamily(actionID)
		}
	}

	if spell == nil {
		rot.ValidationWarning("%s does not know spell %s", rot.unit.Label, actionID)
	}
	return spell
}

func (rot *APLRotation) GetAPLDot(targetUnit UnitReference, spellId *proto.ActionID) *Dot {
	spell := rot.GetAPLSpell(spellId)

	if spell == nil {
		return nil
	} else if spell.AOEDot() != nil {
		return spell.AOEDot()
	} else {
		// A HoT at Most Hurt or Lowest Health: nobody is hurt as the rotation is built, so a full
		// player stands in to find the HoT (the value reads the target of the moment).
		target := targetUnit.HealthUnit()
		if target != nil {
			return spell.Dot(target)
		} else {
			return spell.CurDot()
		}
	}
}

func (rot *APLRotation) GetAPLMultidotSpell(spellId *proto.ActionID) *Spell {
	spell := rot.GetAPLSpell(spellId)
	if spell == nil {
		return nil
	} else if spell.CurDot() == nil {
		rot.ValidationWarning("Spell %s does not have an associated DoT", ProtoToActionID(spellId))
		return nil
	}
	return spell
}

func (rot *APLRotation) GetAPLMultishieldSpell(spellId *proto.ActionID) *Spell {
	spell := rot.GetAPLSpell(spellId)
	if spell == nil {
		return nil
	} else if spell.Shield(spell.Unit) == nil {
		rot.ValidationWarning("Spell %s does not have an associated Shield", ProtoToActionID(spellId))
		return nil
	}
	return spell
}
