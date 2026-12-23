package warlock

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
)

// Forever splits the warlock's curses in two. Bane of Agony, Bane of Doom and Bane of Havoc
// are banes, and only one bane per warlock can be on a target. Curse of the Elements,
// Recklessness, Weakness, Tongues and Exhaustion stay curses, one per warlock. A target can
// have one of each (the client's tooltips: "Only one Bane per Warlock can be active on any
// one target"). Curse of Shadow is gone, Curse of the Elements covers every magic school.

// activateBane puts a bane on the target and takes off the warlock's other bane.
func (warlock *Warlock) activateBane(sim *core.Simulation, target *core.Unit, aura *core.Aura) {
	if active := warlock.ActiveBaneAura.Get(target); active != nil && active != aura {
		active.Deactivate(sim)
	}
	warlock.ActiveBaneAura[target.UnitIndex] = aura
}

// activateCurse does the same for curses.
func (warlock *Warlock) activateCurse(sim *core.Simulation, target *core.Unit, aura *core.Aura) {
	if active := warlock.ActiveCurseAura.Get(target); active != nil && active != aura {
		active.Deactivate(sim)
	}
	warlock.ActiveCurseAura[target.UnitIndex] = aura
}

func (warlock *Warlock) getBaneOfAgonyBaseConfig(rank int) core.SpellConfig {
	data := baneOfAgonyRanks[rank]
	numTicks := int32(12)
	tickLength := time.Second * 2

	// The client's points are the average tick.
	baseDamage := data.damageAt(warlock.Level)
	snapshotBaseDmgNoBonus := 0.0
	// Under Forever, each target's bane's average tick base and its spell power part, as cast.
	isForever := warlock.Env.IsForever()
	rampBase := map[int32]float64{}
	spellPowerPart := map[int32]float64{}

	return core.SpellConfig{
		SpellCode:   SpellCode_WarlockBaneOfAgony,
		ActionID:    core.ActionID{SpellID: data.SpellID},
		SpellSchool: core.SpellSchoolShadow,
		DefenseType: core.DefenseTypeMagic,
		// EV-0142: binary on the live realms (its row's aura beside the damage), 0 of 439 ticks partly
		// resisted against 149 expected, and no Spell Piercing bonus on its ticks.
		Flags:         core.SpellFlagAPL | core.SpellFlagResetAttackSwing | core.SpellFlagPureDot | WarlockFlagAffliction | core.BinaryUnderForever(warlock.Env),
		ProcMask:      core.ProcMaskSpellDamage,
		RequiredLevel: data.Level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: data.Cost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label: "Bane of Agony-" + warlock.Label + strconv.Itoa(rank),
			},
			NumberOfTicks:    numTicks,
			TickLength:       tickLength,
			BonusCoefficient: data.Coef,
			// Under Forever the bane keeps its cast's spell power and damage multipliers, where the
			// other damage over time spells read them at each tick (user ruling 2026-12-22). Our raw
			// logs, Nov 5 to Dec 13: with a buff gained or lost between two ticks, Corruption's next
			// tick changes in 90 to 97% of pairs (Blood Fury gained 140, faded 179, Prayer of Spirit
			// removed 62, Master Demonologist lost 40) and the bane's in 3 to 10%, near the 4.8% its
			// ramp steps alone give.
			KeepsSnapshot: true,

			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				baseDmg := baseDamage

				if warlock.AmplifyCurseAura != nil && warlock.AmplifyCurseAura.IsActive() {
					baseDmg *= 1.5
					warlock.AmplifyCurseAura.Deactivate(sim)
				}

				// The bane starts at half its average tick, the spell power part is not
				// ramped. Every 4 ticks (Forever: every third of its duration, see OnTick) the
				// base damage is added again, so the last third does 150% of it.
				snapshotBaseDmgNoBonus = baseDmg * 0.5

				dot.Snapshot(target, snapshotBaseDmgNoBonus, isRollover)
				if !isRollover {
					rampBase[target.UnitIndex] = baseDmg * dot.Spell.BaseDamageMultiplierAdditive
					spellPowerPart[target.UnitIndex] = dot.SnapshotBaseDamage - 0.5*rampBase[target.UnitIndex]
				}
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				if isForever {
					// Under Forever the ramp steps by the time since the bane landed, in thirds of its
					// duration, not by tick number, so Wrack's added ticks do not move it faster: up to
					// 8 s 50%, up to 16 s 100%, then 150% (user ruling 2026-12-23; Forever's Warcraft
					// Logs, 9,181 ticks of 547 full banes from 12 warlocks: a tick at 8 s is still low and
					// at 9 s mid, the second step at 16/17 s, and on the 2,698 ticks where the two rules
					// differ time fits all and tick count none; wowsims/forever's baneOfAgonyRamp). A
					// recast restarts it, as the application restarts the aura.
					ramp := baneOfAgonyRamp(sim.CurrentTime-dot.StartedAt(), dot.Duration)
					dot.SnapshotBaseDamage = spellPowerPart[target.UnitIndex] + ramp*rampBase[target.UnitIndex]
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
					return
				}
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				if dot.TickCount%4 == 0 && dot.TickCount < 12 {
					dot.SnapshotBaseDamage += snapshotBaseDmgNoBonus
				}
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
			if result.Landed() {
				dot := spell.Dot(target)
				warlock.activateBane(sim, target, dot.Aura)
				dot.Apply(sim)
			}
			spell.DealOutcome(sim, result)
		},
	}
}

// baneOfAgonyRamp is the share of its average tick base a Forever Bane of Agony tick deals, by the
// third of the duration its time since the bane landed falls in; a tick on a third's end deals that
// third's share.
func baneOfAgonyRamp(elapsed time.Duration, duration time.Duration) float64 {
	switch {
	case 3*elapsed <= duration:
		return 0.5
	case 3*elapsed <= 2*duration:
		return 1
	default:
		return 1.5
	}
}

func (warlock *Warlock) registerBaneOfAgonySpell() {
	warlock.BaneOfAgony = make([]*core.Spell, 0)
	for rank := 1; rank < len(baneOfAgonyRanks); rank++ {
		config := warlock.getBaneOfAgonyBaseConfig(rank)

		if config.RequiredLevel <= int(warlock.Level) {
			warlock.BaneOfAgony = append(warlock.BaneOfAgony, warlock.GetOrRegisterSpell(config))
		}
	}
}

// Curse of Recklessness under Forever only takes armor (505 at rank 4, client 11717) and
// shares the minor armor slot with Faerie Fire, see core.CurseOfRecklessnessAura.
var curseOfRecklessnessRanks = []struct {
	spellID int32
	level   int
	cost    float64
}{{}, {704, 14, 35}, {7658, 28, 60}, {7659, 42, 90}, {11717, 56, 115}}

func (warlock *Warlock) registerCurseOfRecklessnessSpell() {
	rank := 0
	for r := 1; r < len(curseOfRecklessnessRanks); r++ {
		if curseOfRecklessnessRanks[r].level <= int(warlock.Level) {
			rank = r
		}
	}
	if rank == 0 {
		return
	}
	data := curseOfRecklessnessRanks[rank]

	warlock.CurseOfRecklessnessAuras = warlock.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		if target.Env.IsForever() {
			return core.ForeverCurseOfRecklessnessAura(target, warlock.Level)
		}
		return core.CurseOfRecklessnessAura(target)
	})

	warlock.CurseOfRecklessness = warlock.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: data.spellID},
		SpellSchool: core.SpellSchoolShadow,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagAPL | WarlockFlagAffliction,
		Rank:        rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: data.cost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
		},

		ThreatMultiplier: 1,
		FlatThreatBonus:  156,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
			if result.Landed() {
				aura := warlock.CurseOfRecklessnessAuras.Get(target)
				warlock.activateCurse(sim, target, aura)
				aura.Activate(sim)
			}
		},

		RelatedAuras: []core.AuraArray{warlock.CurseOfRecklessnessAuras},
	})
}

// Curse of the Elements is a trainer spell from 20 under Forever, 4 ranks (440892, 1311676,
// 1311677, 1311680 in the client): 30 / 45 / 60 / 75 resistance and 4 / 6 / 8 / 10% more
// damage taken from every magic school, for 50 / 100 / 150 / 200 mana.
var curseOfElementsSpellIDs = []int32{0, 440892, 1311676, 1311677, 1311680}
var curseOfElementsCost = []float64{0, 50, 100, 150, 200}

func (warlock *Warlock) registerCurseOfElementsSpell() {
	rank := core.ForeverCurseOfElementsRankAt(warlock.Level)
	if rank == 0 {
		return
	}

	warlock.CurseOfElementsAuras = warlock.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return core.ForeverCurseOfElementsAura(target, rank)
	})

	warlock.CurseOfElements = warlock.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: curseOfElementsSpellIDs[rank]},
		SpellSchool: core.SpellSchoolShadow,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagAPL | WarlockFlagAffliction,
		Rank:        rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: curseOfElementsCost[rank],
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
		},

		ThreatMultiplier: 1,
		FlatThreatBonus:  156,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
			if result.Landed() {
				aura := warlock.CurseOfElementsAuras.Get(target)
				warlock.activateCurse(sim, target, aura)
				aura.Activate(sim)
			}
		},

		RelatedAuras: []core.AuraArray{warlock.CurseOfElementsAuras},
	})
}

func (warlock *Warlock) registerAmplifyCurseSpell() {
	if !warlock.Talents.AmplifyCurse {
		return
	}

	actionID := core.ActionID{SpellID: 18288}

	warlock.AmplifyCurseAura = warlock.GetOrRegisterAura(core.Aura{
		Label:    "Amplify Curse",
		ActionID: actionID,
		Duration: time.Second * 30,
	})

	warlock.AmplifyCurse = warlock.GetOrRegisterSpell(core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolShadow,
		Flags:       core.SpellFlagAPL | WarlockFlagAffliction,

		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    warlock.NewTimer(),
				Duration: 3 * time.Minute,
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			warlock.AmplifyCurseAura.Activate(sim)
		},
	})
}

// Bane of Doom (603): 1742 Shadow damage after 1 min, with a 400% spell power coefficient
// (Classic's Curse of Doom was 3200 and 100%). 300 mana, 1 min cooldown, learned at 60. Warcraft
// Logs ticks confirm the 400% (notes.md, 2026-12-21).
func (warlock *Warlock) registerBaneOfDoomSpell() {
	if warlock.Level < 60 {
		return
	}

	warlock.BaneOfDoom = warlock.RegisterSpell(core.SpellConfig{
		SpellCode:   SpellCode_WarlockBaneOfDoom,
		ActionID:    core.ActionID{SpellID: 603},
		SpellSchool: core.SpellSchoolShadow,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,
		Flags:       core.SpellFlagAPL | core.SpellFlagPureDot | WarlockFlagAffliction,

		RequiredLevel: 60,

		ManaCost: core.ManaCostOptions{
			FlatCost: 300,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: core.Cooldown{
				Timer:    warlock.NewTimer(),
				Duration: time.Second * 60,
			},
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		FlatThreatBonus:  160,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label: "Bane of Doom",
			},
			NumberOfTicks:    1,
			TickLength:       time.Minute,
			BonusCoefficient: core.Assume("lock_bod_coef", 4), // DPS Report assumption knob
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, 1742, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
			if result.Landed() {
				dot := spell.Dot(target)
				warlock.activateBane(sim, target, dot.Aura)
				dot.Apply(sim)
			}
			spell.DealOutcome(sim, result)
		},
	})
}
