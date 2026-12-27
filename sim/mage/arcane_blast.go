package mage

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

const ArcaneBlastRanks = 5

var ArcaneBlastSpellId = [ArcaneBlastRanks + 1]int32{0, 400574, 1239696, 1239697, 1239699, 1239700}

// Arcane Blast is a talent under Forever (Arcane, row 3), with trainer ranks behind it. Damage at
// each rank's cap (or at 60) and its growth per level up to there are the Forever client's
// (1.60.1.71542): base points plus 15.1% variance, so rank 5 is 249 to 289 at 60, with a 42.9%
// coefficient (1.60.1.70425). Every rank costs 15% of base mana and casts in 1.5 sec (2.5 sec and
// 71.4% before 70425). The Dec 22 hotfix (71542, live with each region's weekly reset) raised the
// damage of every rank and its growth per level: rank 5 was 218 to 254, and 36 reports (about 48k
// non-crit mage hits) matched the old values before it and these after (user ruling 2026-12-27,
// Forever's Warcraft Logs: 236 -> 268.4 at 60).
var ArcaneBlastBaseDamage = [ArcaneBlastRanks + 1][]float64{{0}, {37.72, 43.88}, {88.94, 103.46}, {114.45, 133.15}, {188.6, 219.4}, {248.69, 289.31}}
var ArcaneBlastScaling = [ArcaneBlastRanks + 1]core.RankScaling{{}, {28, 0.6}, {38, 0.9}, {48, 1.1}, {58, 1.5}, {}}
var ArcaneBlastLevel = [ArcaneBlastRanks + 1]int{0, 20, 30, 40, 50, 60}

// Each Arcane Blast puts a stack of 400573 on the mage, up to 4: 12% of Intellect as spell
// damage (all schools) and 100% more mana on Arcane Blast per stack, for 18 sec from its first
// stack. More stacks don't refresh it, and other spells don't end it (the client gives it no
// charges and no proc flags since 70425). The 10% damage bonus on other spells is gone.
// The launch realms' hotfix to the October 30 build (foreverchanges.pro/patch-notes, first seen
// 2026-10-30, not in Blizzard's notes) changed it from 15% of Intellect, 175% mana and 15 sec;
// client 1.60.1.70707 still has the old values.
const ArcaneBlastIntellectPerStack = 0.12
const ArcaneBlastCostPercentPerStack = 100
const ArcaneBlastDuration = time.Second * 18
const ArcaneBlastMaxStacks = 4

func (mage *Mage) registerArcaneBlastSpell() {
	if !mage.Talents.ArcaneBlast {
		return
	}

	mage.ArcaneBlast = make([]*core.Spell, ArcaneBlastRanks+1)

	spellPowerDeps := make([]*stats.StatDependency, ArcaneBlastMaxStacks+1)
	for stacks := 1; stacks <= ArcaneBlastMaxStacks; stacks++ {
		spellPowerDeps[stacks] = mage.NewDynamicStatDependency(stats.Intellect, stats.SpellPower, ArcaneBlastIntellectPerStack*float64(stacks))
	}

	mage.ArcaneBlastAura = mage.RegisterAura(core.Aura{
		Label:     "Arcane Blast",
		ActionID:  core.ActionID{SpellID: 400573},
		Duration:  ArcaneBlastDuration,
		MaxStacks: ArcaneBlastMaxStacks,
		// The mage's own casts give the stacks, so the rotation knows them at once.
		NoReaction: true,
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks int32, newStacks int32) {
			if oldStacks > 0 {
				mage.DisableDynamicStatDep(sim, spellPowerDeps[oldStacks])
			}
			if newStacks > 0 {
				mage.EnableDynamicStatDep(sim, spellPowerDeps[newStacks])
			}
			// One cost row of 100% a stack, which multiplies Arcane Power's under Forever.
			for _, spell := range mage.ArcaneBlast {
				if spell != nil {
					mage.changeCostPercent(spell, ArcaneBlastCostPercentPerStack*oldStacks, false)
					mage.changeCostPercent(spell, ArcaneBlastCostPercentPerStack*newStacks, true)
				}
			}
		},
	})

	for rank := 1; rank <= ArcaneBlastRanks; rank++ {
		if ArcaneBlastLevel[rank] <= int(mage.Level) {
			mage.ArcaneBlast[rank] = mage.RegisterSpell(mage.newArcaneBlastSpellConfig(rank))
		}
	}
}

func (mage *Mage) newArcaneBlastSpellConfig(rank int) core.SpellConfig {
	baseDamageLow := ArcaneBlastScaling[rank].At(ArcaneBlastBaseDamage[rank][0], mage.Level)
	baseDamageHigh := ArcaneBlastScaling[rank].At(ArcaneBlastBaseDamage[rank][1], mage.Level)

	return core.SpellConfig{
		ActionID:    core.ActionID{SpellID: ArcaneBlastSpellId[rank]},
		SpellCode:   SpellCode_MageArcaneBlast,
		SpellSchool: core.SpellSchoolArcane,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,
		Flags:       SpellFlagMage | core.SpellFlagAPL,

		RequiredLevel: ArcaneBlastLevel[rank],
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			BaseCost: 0.15,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD:      core.GCDDefault,
				CastTime: time.Millisecond * 1500,
			},
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: 0.429,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// The stack comes before the damage, so the hit counts its own stack's spell damage
			// (wowsims/forever EV-0190: 203 of 212 hits of one Arcane mage count it, and the log
			// puts the charge's apply ahead of the cast and the damage, misses included). The cost
			// reads the stacks held before the cast. More stacks don't move the 18 sec on from the
			// first one.
			if !mage.ArcaneBlastAura.IsActive() {
				mage.ArcaneBlastAura.Activate(sim)
			}
			mage.ArcaneBlastAura.AddStack(sim)
			baseDamage := sim.Roll(baseDamageLow, baseDamageHigh)
			spell.DealDamage(sim, spell.CalcDamage(sim, target, baseDamage, spell.OutcomeMagicHitAndCrit))
		},
	}
}
