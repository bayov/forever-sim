package warlock

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// The Infernal of Inferno (1122), summoned before the pull with WarlockOptions.infernal. Inferno
// has a 1 hour cooldown, so the report's main presets don't take it, only their "with Infernal"
// variants (tools/dps_report/req/warlock__<spec>-cd-inferno.json; user ruling 2026-12-30: cooldowns
// of 30 min or more go only in separate presets).
//
// Calibrated on Forever's Warcraft Logs, Hyjal, Ancient of Decay (encounter 3344), top Affliction
// parses of 2026-12 (reports KNhXLmHdwpYtqyZF fight 10, A3FznWQ1JdYTvVcL fight 9), and checked by a
// second, independent audit of the same logs:
//   - It is out before the pull and stays under control for 5 min (Inferno's tooltip). Its first
//     swing lands 1.4 to 3.7 sec into the fight (median about 2.5), as it walks to the boss.
//   - It is level 60 and nothing about it scales with the warlock: its hits are the same whatever
//     the warlock's gear, so it takes no owner stats.
//   - Melee every 2.86 sec, about 377 before armor (324 to 429). Against a level 63 boss it glances
//     36 to 40% of swings at about 0.66 damage, misses about 9.5%, is dodged about 5.6% and crits
//     1.9% for double damage. The sim's attack table gives the glancing (40% at 0.55 to 0.75) and
//     the miss and dodge (8% and 4.6%, a player's against a level 63 boss under Forever, 2.5
//     points fewer than the logs' in all, about 2 DPS); its crit is set to the logs'.
//   - Immolation (20153) every 2.0 sec for a flat 55 Fire to every enemy, which never crits and
//     misses about 17.5% (a level 63 boss's spell miss); Curse of the Elements makes it 60 to 61.
//
// It is a guardian, not the warlock's demon: it is never warlock.ActivePet or one of BasePets, so
// Demonic Sacrifice, Soul Link, Master Demonologist, Demonic Pact and the Orc's Command leave it
// alone, and the demon of the Summon option stays out beside it. The raid buffs it one target at a
// time (core.Pet.TakesSingleTargetBuffs): Blessing of Might and Kings and Mark of the Wild.
type InfernalPet struct {
	core.Pet
	immolation *core.Spell
}

const (
	infernalControlTime   = time.Minute * 5
	infernalFirstSwingMin = time.Millisecond * 1400
	infernalFirstSwingMax = time.Millisecond * 3700
	infernalImmolationGap = time.Second * 2
)

func (warlock *Warlock) registerInfernal() {
	if !warlock.Options.Infernal {
		return
	}
	infernal := &InfernalPet{
		Pet: core.NewPet("Infernal", &warlock.Character, stats.Stats{
			// The logs' 1.9% crit against a level 63 boss, which takes 4.8% off a level 60's melee
			// crit (core's MeleeCritSuppression).
			stats.MeleeCrit: (1.9 + 4.8) * core.CritRatingPerCritChance,
		}, func(stats.Stats) stats.Stats { return stats.Stats{} }, true, true),
	}
	infernal.Level = 60
	infernal.TakesSingleTargetBuffs = true
	// A monster's 2 attack power a point of Strength, for Mark of the Wild's.
	infernal.AddStatDependency(stats.Strength, stats.AttackPower, 2)
	infernal.EnableAutoAttacks(infernal, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin: 324,
			BaseDamageMax: 429,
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
		// It walks to the boss from where it landed before the pull: the first swing comes 1.4 to
		// 3.7 sec in. The auto attacks start at the pull, from this swing time.
		firstSwing := core.DurationFromSeconds(sim.RollWithLabel(infernalFirstSwingMin.Seconds(), infernalFirstSwingMax.Seconds(), "Infernal First Swing"))
		infernal.AutoAttacks.DelayMeleeBy(sim, firstSwing-max(0, sim.CurrentTime))

		// Immolation's 2 sec pulses run on the Infernal's own clock, so the first one lands
		// anywhere in the first 2 sec of the fight.
		sim.AddPendingAction(&core.PendingAction{
			NextActionAt: max(0, sim.CurrentTime) + core.DurationFromSeconds(sim.RandomFloat("Infernal Immolation")*infernalImmolationGap.Seconds()),
			OnAction: func(sim *core.Simulation) {
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:          infernalImmolationGap,
					TickImmediately: true,
					OnAction: func(sim *core.Simulation) {
						if infernal.IsEnabled() {
							infernal.immolation.Cast(sim, infernal.CurrentTarget)
						}
					},
				})
			},
		})

		// Out of control after 5 min: the warlock lets it go.
		sim.AddPendingAction(&core.PendingAction{
			NextActionAt: max(0, sim.CurrentTime) + infernalControlTime,
			OnAction: func(sim *core.Simulation) {
				infernal.Disable(sim)
			},
		})
	}
}

func (infernal *InfernalPet) ExecuteCustomRotation(sim *core.Simulation) {
	infernal.WaitUntil(sim, infernal.AutoAttacks.NextAttackAt()-1)
}

func (infernal *InfernalPet) Reset(_ *core.Simulation) {}

func (infernal *InfernalPet) OnPetDisable(_ *core.Simulation) {}
