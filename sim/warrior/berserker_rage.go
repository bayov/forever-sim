package warrior

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

// ForeverBerserkerRageHitTakenRage is the Rage Berserker Rage adds to each landed Physical melee
// hit taken under Forever (registerBerserkerRageSpell).
const ForeverBerserkerRageHitTakenRage = 0.4

func (warrior *Warrior) registerBerserkerRageSpell() {
	// Forever trains it at 30 (Classic 32).
	if !warrior.KnowsRank(18499, core.TernaryInt32(warrior.Env.IsForever(), 30, 32)) {
		return
	}

	actionID := core.ActionID{SpellID: 18499}
	rageMetrics := warrior.NewRageMetrics(actionID)
	instantRage := 5 * float64(warrior.Talents.ImprovedBerserkerRage) // client 70338: 5 and 10

	// Under Forever it gives no double Rage from damage taken (user ruling 2026-12-26; Forever's
	// logs: a white swing taken reads 1.008 of the same mob's unbuffed Rage, 95% 1.00 to 1.025 over
	// 485 hits on 63 players, spells 1.002 and ticks 1.00; wowsims/forever doubles it, a TODO).
	// Instead each landed Physical melee hit taken while it is up gives about 0.4 Rage more, on
	// its own: 93% of buffed swings against 23% are followed by a gain, median 0.4 (0.4 to 0.5)
	// over 93 hits on 37 players, flat from 50 to 1,400 damage and across level, stance and
	// Improved Berserker Rage; Warcraft Logs pairs +0.40. Spells and ticks give none. A blocked
	// or crushing hit counts like any landed hit, since the gain doesn't scale with the damage
	// (unchecked, as are the mobs' Physical specials). It makes no threat, like Rage from hits
	// taken.
	if warrior.Env.IsForever() {
		hitTakenMetrics := warrior.NewRageMetrics(actionID.WithTag(1))
		hitTakenMetrics.NoThreat = true
		warrior.BerserkerRageAura = warrior.RegisterAura(core.Aura{
			Label:    "Berserker Rage",
			ActionID: actionID,
			Duration: time.Second * 10,
			OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskMelee) || spell.SpellSchool != core.SpellSchoolPhysical {
					return
				}
				warrior.AddRage(sim, ForeverBerserkerRageHitTakenRage, hitTakenMetrics)
			},
		})
	} else {
		warrior.BerserkerRageAura = warrior.registerClassicBerserkerRageAura(actionID, rageMetrics)
	}

	warrior.BerserkerRage = warrior.RegisterSpell(BerserkerStance, core.SpellConfig{
		ActionID: actionID,

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    warrior.NewTimer(),
				Duration: time.Second * 30,
			},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			if instantRage > 0 {
				warrior.AddRage(sim, instantRage, rageMetrics)
			}
			warrior.BerserkerRageAura.Activate(sim)
		},
	})

	warrior.AddMajorCooldown(core.MajorCooldown{
		Spell: warrior.BerserkerRage.Spell,
		Type:  core.CooldownTypeSurvival,
	})
}

func (warrior *Warrior) registerClassicBerserkerRageAura(actionID core.ActionID, rageMetrics *core.ResourceMetrics) *core.Aura {
	return warrior.RegisterAura(core.Aura{
		Label:    "Berserker Rage",
		ActionID: actionID,
		Duration: time.Second * 10,

		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || result.Damage <= 0 {
				return
			}

			if spell.ProcMask.Matches(core.ProcMaskMeleeOrRanged) {
				// For melee attacks we find that it gives around 2.0 extra rage regardless of attacker level
				// This may give less rage for fast attacks, but we default to 2.0 for now
				warrior.AddRage(sim, 2.0, rageMetrics)
			} else if spell.ProcMask.Matches(core.ProcMaskSpellDamage) {
				// Spell attacks generally give 1 - 2 times unmodified damage as additional rage.
				rageConversionDamageTaken := core.GetRageConversion(spell.Unit.Level)
				generatedRage := result.RawDamage() * 2.5 / rageConversionDamageTaken
				generatedRage *= 1.0 // Using 1.0 because we don't know why it gives more sometimes
				warrior.AddRage(sim, generatedRage, rageMetrics)
			}
		},
	})
}
