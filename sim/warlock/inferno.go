package warlock

import (
	"os"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// PROTOTYPE (branch claude/aff-inferno, not for master): the Infernal of Inferno (1122), summoned
// before the pull, as Forever's Warcraft Logs show it, to estimate what Inferno is worth. It is on
// only with FOREVER_INFERNAL=1 in the environment. wowsims/forever does not model Inferno, so this
// stays off master until a second audit (user ruling 2026-12-30).
//
// Calibrated on Hyjal, Ancient of Decay (encounter 3344), top Affliction parses of 2026-12
// (reports KNhXLmHdwpYtqyZF fight 10, A3FznWQ1JdYTvVcL fight 9): the Infernal's first swing lands
// 2.4 to 2.9 sec into the fight (so it was summoned before the pull and lives through it: Inferno's
// Infernal is controlled for 5 min, 1 hour cooldown, an Infernal Stone), melee every 2.86 sec for a
// median 360 to 406 before armor, with glancing blows, and Immolation (20153) every 2.0 sec for 55
// Fire (60 to 61 under Curse of the Elements), a few of them resisted. 107 to 113 DPS in all.
// Neither its level nor whether it scales with the warlock is known, so it takes no owner stats.
type InfernalPet struct {
	core.Pet
	immolation *core.Spell
}

func (warlock *Warlock) registerInfernal() {
	if os.Getenv("FOREVER_INFERNAL") != "1" {
		return
	}
	infernal := &InfernalPet{
		Pet: core.NewPet("Infernal", &warlock.Character, stats.Stats{}, func(stats.Stats) stats.Stats { return stats.Stats{} }, true, true),
	}
	infernal.Level = 60
	infernal.EnableAutoAttacks(infernal, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin: 340,
			BaseDamageMax: 420,
			SwingSpeed:    2.86,
			SpellSchool:   core.SpellSchoolPhysical,
		},
		AutoSwingMelee: true,
	})
	warlock.AddPet(infernal)
}

func (infernal *InfernalPet) GetPet() *core.Pet { return &infernal.Pet }

func (infernal *InfernalPet) Initialize() {
	infernal.immolation = infernal.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 20153},
		SpellSchool:      core.SpellSchoolFire,
		DefenseType:      core.DefenseTypeMagic,
		ProcMask:         core.ProcMaskSpellDamage,
		Flags:            core.SpellFlagNoOnCastComplete,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			for _, aoeTarget := range sim.Encounter.TargetUnits {
				spell.CalcAndDealDamage(sim, aoeTarget, 55, spell.OutcomeMagicHit)
			}
		},
	})
	infernal.OnPetEnable = func(sim *core.Simulation) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: time.Second * 2,
			OnAction: func(sim *core.Simulation) {
				if infernal.IsEnabled() {
					infernal.immolation.Cast(sim, infernal.CurrentTarget)
				}
			},
		})
	}
}

func (infernal *InfernalPet) ExecuteCustomRotation(sim *core.Simulation) {
	infernal.WaitUntil(sim, infernal.AutoAttacks.NextAttackAt()-1)
}

func (infernal *InfernalPet) Reset(_ *core.Simulation) {}

func (infernal *InfernalPet) OnPetDisable(_ *core.Simulation) {}
