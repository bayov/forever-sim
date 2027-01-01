package mage

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

func (mage *Mage) registerEvocationCD() {
	actionID := core.ActionID{SpellID: 12051}
	channelTime := time.Second * 8
	cooldown := time.Minute * 8

	tickLength := time.Millisecond * 250
	maxTicks := int32(channelTime / tickLength)

	// Evocation is aura 110 (MOD_POWER_REGEN_PERCENT), like Innervate. Under Forever it multiplies the
	// mana per 5 sec of gear and flat auras as well as the Spirit regen, and the periodic energizes
	// (Blessing of Wisdom, Mana Spring) tick the same as outside it (user ruling 2027-01-01, Forever's
	// Warcraft Logs: 15.99 [15.98, 16.02] times the regen over 65 channels of 32 mages, the gear's MP5
	// at 0.99 [0.96, 1.02] of its full share; 544 energize ticks unchanged). wowsims/forever scales the
	// Spirit regen only, and so did ours before.
	const regenBonus = 15
	mp5Bonus := core.TernaryFloat64(mage.Env.IsForever(), regenBonus, 0)

	manaRegenAura := mage.RegisterAura(core.Aura{
		Label:    core.EvocationRegenLabel,
		ActionID: actionID,
		Duration: core.NeverExpires,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			mage.PseudoStats.SpiritRegenMultiplier += regenBonus
			mage.PseudoStats.MP5RegenMultiplier += mp5Bonus
			mage.PseudoStats.ForceFullSpiritRegen = true
			mage.UpdateManaRegenRates()
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			mage.PseudoStats.SpiritRegenMultiplier -= regenBonus
			mage.PseudoStats.MP5RegenMultiplier -= mp5Bonus
			// An Innervate still running keeps its full regen.
			mage.PseudoStats.ForceFullSpiritRegen = mage.GetActiveAuraWithTag(core.InnervateAuraTag) != nil
			mage.UpdateManaRegenRates()
		},
	})

	mage.Evocation = mage.GetOrRegisterSpell(core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagHelpful | core.SpellFlagChanneled | core.SpellFlagAPL | core.SpellFlagMagicGCD, // Arcane in the client (12051): a spell's hasted GCD

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: core.Cooldown{
				Timer:    mage.NewTimer(),
				Duration: cooldown,
			},
		},

		Hot: core.DotConfig{
			SelfOnly: true,
			Aura: core.Aura{
				Label: "Evocation",
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					manaRegenAura.Activate(sim)
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					manaRegenAura.Deactivate(sim)
				},
			},
			NumberOfTicks: maxTicks,
			TickLength:    tickLength,
			OnTick:        func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {},
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			spell.SelfHot().Apply(sim)
		},
	})

	mage.AddMajorCooldown(core.MajorCooldown{
		Spell: mage.Evocation,
		Type:  core.CooldownTypeMana,
		ShouldActivate: func(sim *core.Simulation, character *core.Character) bool {
			return false // Require APL usage
		},
	})
}
