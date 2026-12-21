package druid

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

// The bear's attacks under Forever (bear.go has the sources). None of them states a threat effect
// in the client, and their tooltips' "high amount of threat" (Lacerate, Primal Bite) isn't a number
// anywhere, so each threatens for its damage times the form's threat multiplier: 2.15 under Forever
// (the November 2 notes' 115% form bonus, bearFormThreatMultiplierNov2; 1.5 in the client). Lacerate
// took 10/3 and Primal Bite 3 on top, as wowsims/forever's logs measured (EV-0034, EV-0037). Blizzard
// 2026-12-04 class tuning (t/2438971), live Dec 7, sets them under Forever: Maul 1.2 (was 1.75, a
// multiplier the sim never had), Lacerate's hit 1.5 and its ticks 2.3 (were 3.33), Primal Bite 2.1
// (was 3). Swipe has none beyond the form's.

// Maul ranks: level and the flat damage on top of the weapon's (client 9881 rank 7 at 58: 128).
var maulRanks = []struct {
	level   int32
	spellID int32
	damage  float64
}{
	{10, 6807, 18}, {18, 6808, 27}, {26, 6809, 37}, {34, 8972, 49}, {42, 9745, 71}, {50, 9880, 101}, {58, 9881, 128},
}

// registerMaulSpell is Maul, the bear's next swing: the weapon's damage plus the rank's, 15 Rage
// (Ferocity 1 a point less, Idol of Brutality 2 less), queued like a warrior's Heroic Strike and
// struck in the swing's place. Clearcasting makes it free (16870's class mask takes in Maul's 0x800):
// the swing pays no Rage, and Maul uses the proc up as it lands.
func (druid *Druid) registerMaulSpell() {
	rank := maulRanks[0]
	for _, r := range maulRanks {
		if druid.Level >= r.level {
			rank = r
		}
	}
	actionID := core.ActionID{SpellID: rank.spellID}

	maul := druid.RegisterSpell(Bear, core.SpellConfig{
		ActionID:    actionID.WithTag(1),
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete | SpellFlagOmen,

		RageCost: core.RageCostOptions{
			Cost:   15 - float64(druid.Talents.Ferocity) - druid.brutalityRage(),
			Refund: 0.8,
		},

		DamageMultiplier: 1,
		ThreatMultiplier: core.TernaryFloat64(druid.Env.IsForever(), maulThreatMultiplier, 1),

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if druid.MaulQueueAura != nil {
				druid.MaulQueueAura.Deactivate(sim)
			}
			// Maul skips the cast hooks (it's the swing), so it uses up the Clearcasting that made
			// it free here.
			if druid.ClearcastingAura != nil && druid.ClearcastingAura.IsActive() {
				druid.ClearcastingAura.Deactivate(sim)
			}
			damage := (rank.damage + spell.Unit.MHWeaponDamage(sim, spell.MeleeAttackPower(target))) *
				druid.RendAndTearMultiplier(target)
			result := spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
			if !result.Landed() {
				spell.IssueRefund(sim)
			}
		},
	})
	druid.Maul = maul

	realismICD := &core.Cooldown{Timer: druid.NewTimer(), Duration: time.Millisecond * 50}
	queued := false
	druid.MaulQueueAura = druid.RegisterAura(core.Aura{
		Label:    "Maul Queue",
		ActionID: actionID,
		Duration: core.NeverExpires,
		OnReset: func(_ *core.Aura, _ *core.Simulation) {
			queued = false
		},
	})
	druid.MaulQueueSpell = druid.RegisterSpell(Bear, core.SpellConfig{
		ActionID: actionID,
		Flags:    core.SpellFlagMeleeMetrics | core.SpellFlagAPL | core.SpellFlagCastTimeNoGCD,
		ExtraCastCondition: func(sim *core.Simulation, _ *core.Unit) bool {
			return !druid.MaulQueueAura.IsActive() && !queued &&
				druid.CurrentRage() >= maul.Cost.GetCurrentCost() && realismICD.IsReady(sim)
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			queued = true
			realismICD.Use(sim)
			sim.AddPendingAction(&core.PendingAction{
				NextActionAt: sim.CurrentTime + realismICD.Duration,
				OnAction: func(sim *core.Simulation) {
					queued = false
					if druid.InForm(Bear) {
						druid.MaulQueueAura.Activate(sim)
					}
				},
			})
		},
	})
}

// TryMaul strikes the queued Maul in the swing's place when it can, else the swing.
func (druid *Druid) TryMaul(sim *core.Simulation, mhSwingSpell *core.Spell) *core.Spell {
	if druid.MaulQueueAura == nil || !druid.MaulQueueAura.IsActive() {
		return mhSwingSpell
	}
	if !druid.Maul.CanCast(sim, druid.CurrentTarget) {
		druid.MaulQueueAura.Deactivate(sim)
		return mhSwingSpell
	}
	return druid.Maul.Spell
}

// Lacerate (Feral row 4 talent; client 1.60.1.70753, ranks 1328617 at 25, 1328616 at 34, 414644 at
// 42, 1235826 at 50 and 1235827 at 58, a tick of 4, 6, 10, 12 and 15): 15 Rage (Shredding Attacks 1
// a point less), a bleed of the rank's tick a stack every 3 sec for 15 sec, up to 5 stacks, and a hit
// of 10% of weapon damage for each stack on the target after the cast: the tree says "plus 10% weapon
// damage per existing application", but in game the hits grow 1:2:3:4:5 with the stacks the cast
// leaves, so the first one hits for 10% and a refresh at 5 stacks for 50% (wowsims/forever EV-0040,
// an in-game test of rank 1: 15 landed hits, 7.80 and 8.57 a stack against 7.84 and 8.61 predicted). Rend and Tear raises the ticks as it
// does Rake's and Rip's (wowsims/forever has the same). Idol of the Ursine Twins: a Lacerate that
// lands resets Primal Bite's cooldown 10% of the time (1306483, ProcChance 10).
//
// Under Forever a boss never blocks Lacerate's hit, from the front either, but dodges and parries
// it as he does Maul (Forever measurement, Warcraft Logs, 13 bear kills of Hyjal bosses, 2026-12-21:
// 0 blocks in 461 Lacerates, 235 of them while the bear tanked, where his 5% block from the front
// gives 12 on those alone; the same bears' Maul was blocked 16 times in 376, Primal Bite 4 in 207).
func (druid *Druid) registerLacerateSpell() {
	if !druid.Talents.Lacerate {
		return
	}
	type lacerateRank struct {
		level   int32
		spellID int32
		tick    float64
	}
	ranks := []lacerateRank{{25, 1328617, 4}, {34, 1328616, 6}, {42, 414644, 10}, {50, 1235826, 12}, {58, 1235827, 15}}
	if druid.Level < ranks[0].level {
		return
	}
	rank := ranks[0]
	for _, r := range ranks {
		if druid.Level >= r.level {
			rank = r
		}
	}

	// Weapon damage a stack: 10%, 20% under Forever from Dec 7 (Blizzard 2026-12-04 class tuning
	// (t/2438971)). The ticks' threat multiplier, swapped in for each tick.
	perStack := core.TernaryFloat64(druid.Env.IsForever(), lacerateWeaponPerStackDec7, 0.1)
	tickThreat := core.TernaryFloat64(druid.Env.IsForever(), lacerateTickThreatMultiplier, 1)

	druid.Lacerate = druid.RegisterSpell(Bear, core.SpellConfig{
		ActionID:    core.ActionID{SpellID: rank.spellID},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagAPL | SpellFlagOmen,

		RageCost: core.RageCostOptions{
			Cost:   15 - float64(druid.Talents.ShreddingAttacks),
			Refund: 0.8,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{GCD: core.GCDDefault},
			IgnoreHaste: true,
		},

		DamageMultiplier: 1,
		// EV-0034, EV-0037: the hit and each tick threatened for 10/3 of their damage, with no flat
		// part, before the form's multiplier (rank 2 in Bear Form 3.335 on the hit and 3.330 on
		// ticks; ranks 3 to 5 in Dire Bear Form fit 10/3, none 1x or 3x). From Dec 7 the hit is 1.5
		// and the ticks 2.3 (OnTick swaps the multiplier in).
		ThreatMultiplier: core.TernaryFloat64(druid.Env.IsForever(), lacerateHitThreatMultiplier, 1),

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label:     "Lacerate",
				MaxStacks: 5,
			},
			NumberOfTicks: 5,
			TickLength:    time.Second * 3,
			OnSnapshot: func(_ *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
				attackTable := dot.Spell.Unit.AttackTables[target.UnitIndex][dot.Spell.CastType]
				dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(attackTable, true)
				dot.SnapshotBaseDamage = rank.tick * float64(dot.GetStacks()) * druid.RendAndTearMultiplier(target)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				hitThreat := dot.Spell.ThreatMultiplier
				dot.Spell.ThreatMultiplier = tickThreat
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				dot.Spell.ThreatMultiplier = hitThreat
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			dot := spell.Dot(target)
			existing := int32(0)
			if dot.IsActive() {
				existing = dot.GetStacks()
			}
			weapon := spell.Unit.MHWeaponDamage(sim, spell.MeleeAttackPower(target))
			damage := perStack * float64(min(existing+1, 5)) * weapon * druid.RendAndTearMultiplier(target)
			outcome := spell.OutcomeMeleeWeaponSpecialHitAndCrit
			if druid.Env.IsForever() {
				outcome = spell.OutcomeMeleeWeaponSpecialHitAndCritNoBlock
			}
			result := spell.CalcAndDealDamage(sim, target, damage, outcome)
			if !result.Landed() {
				spell.IssueRefund(sim)
				return
			}
			dot.ApplyOrRefresh(sim)
			if dot.GetStacks() < dot.MaxStacks {
				dot.AddStack(sim)
			}
			dot.TakeSnapshot(sim, true)
			if druid.ursineTwins && druid.PrimalBite != nil && sim.Proc(0.1, "Idol of the Ursine Twins") {
				druid.PrimalBite.CD.Reset()
			}
		},
	})
}

// Primal Bite (Feral row 7 talent, bear only; client 1.60.1.70753 SkillLineAbility: 407995 at 40,
// 1238069 at 50, 1238070 at 60, plus 42, 62 and 77): 100% weapon damage plus the rank's, 20 Rage
// (Ferocity 1 a point less), 6 sec cooldown. 1238073 (77 at 60) is in the spell tables but no
// trainer or talent teaches it.
func (druid *Druid) registerPrimalBiteSpell() {
	if !druid.Talents.PrimalBite {
		return
	}
	ranks := []struct {
		level   int32
		spellID int32
		damage  float64
	}{{40, 407995, 42}, {50, 1238069, 62}, {60, 1238070, 77}}
	if druid.Level < ranks[0].level {
		return
	}
	rank := ranks[0]
	for _, r := range ranks {
		if druid.Level >= r.level {
			rank = r
		}
	}

	druid.PrimalBite = druid.RegisterSpell(Bear, core.SpellConfig{
		ActionID:    core.ActionID{SpellID: rank.spellID},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagAPL | SpellFlagOmen,

		RageCost: core.RageCostOptions{
			Cost:   20 - float64(druid.Talents.Ferocity),
			Refund: 0.8,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{GCD: core.GCDDefault},
			IgnoreHaste: true,
			CD:          core.Cooldown{Timer: druid.NewTimer(), Duration: time.Second * 6},
		},

		DamageMultiplier: 1,
		ThreatMultiplier: core.TernaryFloat64(druid.Env.IsForever(), primalBiteThreatMultiplier, 1),

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := (rank.damage + spell.Unit.MHWeaponDamage(sim, spell.MeleeAttackPower(target))) *
				druid.RendAndTearMultiplier(target)
			result := spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
			if !result.Landed() {
				spell.IssueRefund(sim)
			}
		},
	})
}

// The bear's threat multipliers under Forever, Blizzard 2026-12-04 class tuning (t/2438971), live
// Dec 7; the form's 2.15x multiplies each as usual. None is in a client row (no THREAT effect).
const (
	// Maul: 1.2 (the post's "was 1.75"; the sim had none).
	maulThreatMultiplier = 1.2
	// Lacerate's hit 1.5 and its ticks 2.3, both 10/3 before (EV-0034, EV-0037).
	lacerateHitThreatMultiplier  = 1.5
	lacerateTickThreatMultiplier = 2.3
	// Primal Bite: 2.1, 3 before (EV-0034 on its first two ranks; the 2026-10-01 notes' "roughly
	// doubled").
	primalBiteThreatMultiplier = 2.1
)

// lacerateWeaponPerStackDec7 is Lacerate's hit, weapon damage a stack, from Dec 7 (was 10%).
const lacerateWeaponPerStackDec7 = 0.2
