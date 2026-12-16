package warrior

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Spearing Strike (spell 1310222): 15 Rage, 20 sec cooldown, 75% of normalized weapon damage, and
// 75% more on top against Giants and Dragonkin. Hotfix push 113539 (2026-11-03): SpellEffect 1339573
// (effect 1, weapon %) 40 -> 75 and 1339768 (effect 2, the creature-type bonus's multiplier) 2 -> 1,
// so the bonus goes from 80% to 75% (client 70755 still 40 / 80). ForeverChanges says it needs
// Battle Stance since the 1 October build.
//
// The 2026-12-15 tuning (core.ForeverDec15Tuning; Kaivax, us.forums.blizzard.com t/2447984, second
// post of 2026-12-12): "Spearing Strike now generates 15 Rage (was a 15 Rage cost)", and hotfix push
// 114967 of 2026-12-15 puts its cooldown at 15 sec (SpellCooldowns 101004, RecoveryTime 20000 ->
// 15000; foreverchanges.pro lists it too, the post doesn't) and its Rage cost at 0 (SpellPower
// 314497). The Rage comes with the cast, so a miss gets it too and there is nothing to refund. The
// post's other line, the bonus damage "against targets that have an active Physical damage Absorb",
// changes nothing here: our bosses never have one.
func (warrior *Warrior) registerSpearingStrikeSpell() {
	if !warrior.Talents.SpearingStrike {
		return
	}

	dec15 := core.ForeverChangeLive(core.ForeverDec15Tuning)
	rageCost := core.RageCostOptions{Cost: 15, Refund: 0.8}
	cooldown := time.Second * 20
	var rageMetrics *core.ResourceMetrics
	if dec15 {
		rageCost = core.RageCostOptions{}
		cooldown = time.Second * 15
		rageMetrics = warrior.NewRageMetrics(core.ActionID{SpellID: 1310222})
	}

	warrior.SpearingStrike = warrior.RegisterSpell(BattleStance, core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 1310222},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagAPL | SpellFlagOffensive,

		RageCost: rageCost,
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    warrior.NewTimer(),
				Duration: cooldown,
			},
		},

		CritDamageBonus: warrior.impale(),

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if rageMetrics != nil {
				warrior.AddRage(sim, 15, rageMetrics)
			}
			weaponPercent := 0.75
			if target.MobType == proto.MobType_MobTypeGiant || target.MobType == proto.MobType_MobTypeDragonkin {
				weaponPercent += 0.75
			}
			baseDamage := weaponPercent * spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))
			result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
			if !result.Landed() && rageMetrics == nil {
				spell.IssueRefund(sim)
			}
		},
	})
}
