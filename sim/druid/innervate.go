package druid

import (
	"github.com/wowsims/classic/sim/core"
)

// Returns the time to wait before the next action, or 0 if innervate is on CD
// or disabled.
func (druid *Druid) registerInnervateCD() {
	innervateTarget := druid.GetUnit(druid.SelfBuffs.InnervateTarget)
	if innervateTarget == nil {
		return
	}
	innervateTargetChar := druid.Env.Raid.GetPlayerFromUnit(innervateTarget).GetCharacter()

	// The tag tells several druids' Innervates on one target apart. One on ourselves needs none, so a
	// rotation names it by its spell ID alone, wherever we stand in the raid.
	actionID := core.ActionID{SpellID: 29166, Tag: druid.Index}
	if innervateTarget == &druid.Unit {
		actionID.Tag = 0
	}

	innervateCD := core.InnervateCD

	innervateAura := core.InnervateAura(innervateTargetChar, actionID.Tag)
	var dreamstateAura *core.Aura
	if innervateTarget != &druid.Unit {
		dreamstateAura = druid.registerDreamstateAura()
	}
	var innervateManaThreshold float64

	druid.RegisterResetEffect(func(sim *core.Simulation) {
		if innervateTarget == &druid.Unit {
			if druid.StartingForm.Matches(Cat) {
				// double shift + innervate cost.
				// Prevents not having enough mana to shift back into form if more powershift are executed
				innervateManaThreshold = druid.CatForm.DefaultCast.Cost*2 + druid.Innervate.DefaultCast.Cost
			} else {
				// Threshold can be lower when casting on self because its never mid-cast.
				innervateManaThreshold = 500
			}
		} else {
			innervateManaThreshold = core.InnervateManaThreshold(innervateTargetChar)
		}
	})

	druid.Innervate = druid.RegisterSpell(Humanoid|Moonkin, core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagMagicGCD, // Nature in the client: a spell's hasted GCD

		ManaCost: core.ManaCostOptions{
			BaseCost: 0.05,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: core.Cooldown{
				Timer:    druid.NewTimer(),
				Duration: innervateCD,
			},
		},

		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			// If target already has another innervate, don't cast.
			return !innervateTarget.HasActiveAuraWithTag(core.InnervateAuraTag)
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			innervateAura.Activate(sim)
			if dreamstateAura != nil {
				dreamstateAura.Activate(sim)
			}
		},
	})

	druid.AddMajorCooldown(core.MajorCooldown{
		Spell: druid.Innervate.Spell,
		Type:  core.CooldownTypeMana,
		ShouldActivate: func(sim *core.Simulation, character *core.Character) bool {
			// Innervate needs to be activated as late as possible to maximize DPS. The issue is that
			// innervate gives so much mana that it can cause Super Mana Potion or Dark Rune usages
			// to be delayed, if they come off CD soon after innervate. This delay is minimized by
			// activating innervate from the smallest amount of mana possible.
			return innervateTarget.CurrentMana() <= innervateManaThreshold && !druid.form.Matches(Cat|Bear)
		},
		// Mana only goes up as time passes, and we only change forms with a cast.
		ShouldActivateNeedsEvent: true,
	})
}

// Dreamstate (408258), on Moonfury's square since hotfix push 114344: "When you cast Innervate on a
// target other than yourself, you gain $s1% of the effect as well", 20% a point (the talent's curve
// 85335: 20, 40, 60, 80, 100; wago.tools hotfixes, build 71139). The druid gets that share of each
// part of Innervate (core.InnervateAura): of its 400% more Spirit regeneration, of the 400% more MP5
// Forever's Innervate gives (EV-0114), and of its 100% regeneration while casting.
func (druid *Druid) registerDreamstateAura() *core.Aura {
	if druid.Talents.Dreamstate == 0 {
		return nil
	}
	share := 0.2 * float64(druid.Talents.Dreamstate)
	mp5 := 0.0
	if druid.Env.IsForever() {
		mp5 = 4 * share
	}
	druid.DreamstateAura = druid.RegisterAura(core.Aura{
		Label:    "Dreamstate",
		ActionID: core.ActionID{SpellID: 408258},
		Duration: core.InnervateDuration,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			druid.PseudoStats.SpiritRegenMultiplier += 4 * share
			druid.PseudoStats.MP5RegenMultiplier += mp5
			druid.PseudoStats.SpiritRegenRateCasting += share
			druid.UpdateManaRegenRates()
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			druid.PseudoStats.SpiritRegenMultiplier -= 4 * share
			druid.PseudoStats.MP5RegenMultiplier -= mp5
			druid.PseudoStats.SpiritRegenRateCasting -= share
			druid.UpdateManaRegenRates()
		},
	})
	return druid.DreamstateAura
}
