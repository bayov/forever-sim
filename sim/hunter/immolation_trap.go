package hunter

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// Forever's traps can be set in combat and have a 30 sec cooldown (Classic 15), one for every trap
// since client 1.60.1.70753 (hunter.go). The trap itself is Classic's: 690 over 15 sec at rank 5, a tick every 3 sec
// (client 14301, build 1.60.1.70338).
//
// Report assumption hunter_trap_ap: the 15 October dev notes say "The Hunter's Fire traps now
// correctly scale with Attack Power", but the client gives the trap's damage spell no attack power
// coefficient (14301, builds 70338 and 70425; the scaling is the server's) and Blizzard published no
// number. Low 0 (no scaling, the client's data); Expected Wrath's Immolation Trap, 2% of ranged
// attack power a tick, 10% over the five ticks (rank 8, 49056: "[(Ranged Attack Power * (2 / 100) +
// 377) * 5] Fire damage", the 10% Burning Crusade's patch 2.3.0 added); High twice that. The sim
// takes Expected, read when the trap goes off. Under Forever only.
//
// Warcraft Logs, 2026-12-21 (272 level 60 ticks, 6 players): a tick is 138 + 1.65% of the log's
// attackPower, but that field is not the ranged attack power itself. It moves one for one with it
// (Aspect of the Hawk +110, Trueshot Aura 90, Agility 2 a point), yet Auto Shot's damage and the
// gear and buffs both put the ranged attack power near 0.7 of it, where the share would be up to
// about 2.6%. So the logs bound the share at 1.65 to 2.6% and 2% stays.
const ImmolationTrapRAPPerTick = 0.02

func (hunter *Hunter) getImmolationTrapConfig(rank int, timer *core.Timer) core.SpellConfig {
	spellId := [6]int32{0, 13795, 14302, 14303, 14304, 14305}[rank]
	dotDamage := [6]float64{0, 105, 215, 340, 510, 690}[rank]
	manaCost := [6]float64{0, 50, 90, 135, 190, 245}[rank]
	level := [6]int{0, 16, 26, 36, 46, 56}[rank]
	rapPerTick := core.Assume("hunter_trap_ap", ImmolationTrapRAPPerTick) // DPS Report assumption knob

	return core.SpellConfig{
		SpellCode:     SpellCode_HunterImmolationTrap,
		ActionID:      core.ActionID{SpellID: spellId},
		SpellSchool:   core.SpellSchoolFire,
		DefenseType:   core.DefenseTypeMagic,
		ProcMask:      core.ProcMaskSpellDamage,
		Flags:         core.SpellFlagAPL | core.SpellFlagPassiveSpell | SpellFlagTrap,
		Rank:          rank,
		RequiredLevel: level,
		MissileSpeed:  24,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    timer,
				Duration: time.Second * 30,
			},
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true, // Hunter GCD is locked at 1.5s
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label: "ImmolationTrap" + hunter.Label + strconv.Itoa(rank),
				Tag:   "ImmolationTrap",
			},
			NumberOfTicks: 5,
			TickLength:    time.Second * 3,

			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				tickDamage := dotDamage / float64(dot.NumberOfTicks)
				if sim.IsForever() {
					tickDamage += rapPerTick * dot.Spell.RangedAttackPower(target, false)
				}
				dot.Snapshot(target, tickDamage, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if hunter.DistanceFromTarget > 5 {
				return
			}
			// Classic's traps gain no benefit from hit bonuses except for the Trap Mastery talent, since
			// this is a unique interaction this is my workaround. Forever's roll with the hunter's spell
			// hit, Survival Tactics' trap hit on top (wowsims/forever's traps.go).
			spellHit := 0.0
			if !hunter.Env.IsForever() {
				spellHit = spell.Unit.GetStat(stats.SpellHit) + target.PseudoStats.BonusSpellHitRatingTaken
			}
			if spellHit != 0 {
				spell.Unit.AddStatDynamic(sim, stats.SpellHit, -spellHit)
			}
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
			if spellHit != 0 {
				spell.Unit.AddStatDynamic(sim, stats.SpellHit, spellHit)
			}
			spell.WaitTravelTime(sim, func(s *core.Simulation) {
				spell.DealOutcome(sim, result)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
			})
		},
	}
}

func (hunter *Hunter) registerImmolationTrapSpell(timer *core.Timer) {
	maxRank := 5
	for i := 1; i <= maxRank; i++ {
		config := hunter.getImmolationTrapConfig(i, timer)

		if config.RequiredLevel <= int(hunter.Level) {
			hunter.ImmolationTrap = hunter.GetOrRegisterSpell(config)
		}
	}
}
