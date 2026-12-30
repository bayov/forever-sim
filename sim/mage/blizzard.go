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
			// Cast speed doesn't shorten the waves, as wowsims/forever has it (user ruling 2026-12-30). In
			// Forever's Warcraft Logs of Dec 19 and 24, 13 channels by 2 mages whose casts were hasted
			// (Scorch 1.30 s, Warchief's Blessing) waved about 0.98 s apart. Our logs up to Dec 10 had
			// all 49 such channels wave about every 0.852 s, so the Dec 17 hotfix that stopped Rain of
			// Fire's channel benefiting from haste likely did this too (it doesn't name Blizzard). From
			// 2026-12-22 to 30 ours hasted the waves under Forever, Blizzard keeping its 8 s.
			AffectedByCastSpeed: false,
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
