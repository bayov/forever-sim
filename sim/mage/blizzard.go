package mage

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
)

const BlizzardRanks = 6

var BlizzardSpellId = [BlizzardRanks + 1]int32{0, 10, 6141, 8427, 10185, 10186, 10187}

// The whole channel's damage, from the Forever tooltips (1.60.1.70338): rank 6 is 1168 (Classic 1192).
// The ticks are the area trigger's own spells (1279976 to 1279980 and 1279949), each with a 4.2%
// coefficient (33.6% for the channel). The 3% on Blizzard itself is only on its dummy effect.
var BlizzardBaseDamage = [BlizzardRanks + 1]float64{0, 200, 344, 504, 712, 928, 1168}
var BlizzardManaCost = [BlizzardRanks + 1]float64{0, 320, 520, 720, 935, 1160, 1400}

const BlizzardTickCoeff = .042

var BlizzardLevel = [BlizzardRanks + 1]int{0, 20, 28, 36, 44, 52, 60}

func (mage *Mage) registerBlizzardSpell() {
	mage.Blizzard = make([]*core.Spell, BlizzardRanks+1)

	for rank := 1; rank <= BlizzardRanks; rank++ {
		config := mage.newBlizzardSpellConfig(rank)

		if config.RequiredLevel <= int(mage.Level) {
			mage.Blizzard[rank] = mage.GetOrRegisterSpell(config)
		}
	}
}

func (mage *Mage) newBlizzardSpellConfig(rank int) core.SpellConfig {
	numTicks := int32(8)
	tickLength := time.Second * 1

	spellId := BlizzardSpellId[rank]
	baseDamage := BlizzardBaseDamage[rank] / float64(numTicks)
	manaCost := BlizzardManaCost[rank]
	level := BlizzardLevel[rank]

	spellCoeff := BlizzardTickCoeff

	var improvedBlizzardProcApplication *core.Spell
	// Improved Blizzard's chill matters for Fingers of Frost.
	if mage.Talents.ImprovedBlizzard > 0 {
		impId := []int32{0, 11185, 12487, 12488}[mage.Talents.ImprovedBlizzard]
		auras := mage.NewEnemyAuraArray(func(unit *core.Unit) *core.Aura {
			return unit.GetOrRegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: impId},
				Label:    "Improved Blizzard",
				Duration: time.Millisecond * 1500,
			})
		})
		improvedBlizzardProcApplication = mage.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{SpellID: impId},
			ProcMask: core.ProcMaskSpellProc,
			Flags:    SpellFlagMage | core.SpellFlagNoLogs | SpellFlagChillSpell,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				auras.Get(target).Activate(sim)
				if !sim.IsForever() {
					mage.procFingersOfFrost(sim, spell)
				}
			},
		})
	}

	return core.SpellConfig{
		ActionID:    core.ActionID{SpellID: spellId},
		SpellSchool: core.SpellSchoolFrost,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,
		Flags:       SpellFlagMage | core.SpellFlagChanneled | core.SpellFlagAPL,
		SpellCode:   SpellCode_MageBlizzard,

		RequiredLevel: level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
		},

		Dot: core.DotConfig{
			IsAOE: true,
			Aura: core.Aura{
				Label: fmt.Sprintf("Blizzard (Rank %d)", rank),
			},
			NumberOfTicks: numTicks,
			TickLength:    tickLength,
			// Under Forever cast speed shortens the waves and Blizzard keeps its 8 s, gaining the waves
			// that fit, as Hurricane does (user ruling 2026-12-22; our logs with Warchief's Blessing's
			// 15% cast speed: 60 of 78 channels wave about every 0.86 s, 9 waves and 10 in a few, against
			// 7 of 628 without it). wowsims/forever leaves it at 1 s. Before that it was unhasted.
			AffectedByCastSpeed: mage.Env.IsForever(),
			BonusCoefficient:    spellCoeff,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, baseDamage, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					// No Shatter crit from Fingers of Frost's charges (EV-0029: five mages whose direct
					// spells crit 38.8% with charges up and 7.5% without; their ticks 6.7% and 6.6%).
					dot.CalcAndDealPeriodicSnapshotDamage(sim, aoeTarget, dot.OutcomeTick)

					if improvedBlizzardProcApplication != nil {
						improvedBlizzardProcApplication.Cast(sim, aoeTarget)
					}
				}
				// Under Forever the chill rolls Fingers of Frost once a wave, however many targets it
				// strikes: Blizzard's "WoW Forever Hotfixes - December 1, 2026" (t/2403040), "Fingers of
				// Frost no longer rolls 1 time for every target struck by an Area of Effect. It now rolls
				// 1 time per wave of Blizzard."
				if improvedBlizzardProcApplication != nil && sim.IsForever() && len(sim.Encounter.ActiveTargetUnits) > 0 {
					mage.procFingersOfFrost(sim, improvedBlizzardProcApplication)
				}
			},
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.AOEDot().Apply(sim)
			core.AreaChannelCastHits(sim, spell)
		},
	}
}
