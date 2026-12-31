package druid

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

type FerociousBiteRankInfo struct {
	id           int32
	level        int32
	dmgBase      float64
	dmgRange     float64
	dmgPerCombo  float64
	dmgPerEnergy float64
	// foreverDmgPerEnergy is Forever's damage a point of extra Energy since the launch realms'
	// server hotfix push 113403 (wago.tools hotfixes, region 91, build 70755, first seen
	// 2026-11-04): SpellEffect effect 1 of every rank, about 20 to 24% over the client's.
	foreverDmgPerEnergy float64
	// foreverOnly is a rank only Forever has.
	foreverOnly bool
}

var ferociousBiteRanks = []FerociousBiteRankInfo{
	// Forever's new rank 1 at 24 (1328618), from the launch realms' 2026-10-30 hotfix (wago.tools
	// hotfixes, region 91, build 70707): 14 base points and 24 a combo point (33 to 43 damage with 1
	// combo point, up to 129 to 139 with 5, its tooltip), and 0.6 damage a point of extra Energy
	// (effect 1, 60 / 100). The old ranks became ranks 2 to 6, their rows unchanged.
	{
		id:                  1328618,
		level:               24,
		dmgBase:             9.0,
		dmgRange:            10.0,
		dmgPerCombo:         24.0,
		dmgPerEnergy:        0.6,
		foreverDmgPerEnergy: 0.7,
		foreverOnly:         true,
	},
	{
		id:                  22568,
		level:               32,
		dmgBase:             14.0,
		dmgRange:            16.0,
		dmgPerCombo:         36.0,
		dmgPerEnergy:        1.0,
		foreverDmgPerEnergy: 1.2,
	},
	{
		id:                  22827,
		level:               40,
		dmgBase:             20.0,
		dmgRange:            24.0,
		dmgPerCombo:         59.0,
		dmgPerEnergy:        1.5,
		foreverDmgPerEnergy: 1.8,
	},
	{
		id:                  22828,
		level:               48,
		dmgBase:             30.0,
		dmgRange:            40.0,
		dmgPerCombo:         92.0,
		dmgPerEnergy:        2.0,
		foreverDmgPerEnergy: 2.5,
	},
	{
		id:                  22829,
		level:               56,
		dmgBase:             45.0,
		dmgRange:            50.0,
		dmgPerCombo:         128.0,
		dmgPerEnergy:        2.5,
		foreverDmgPerEnergy: 3.1,
	},
	{
		id:                  31018,
		level:               60,
		dmgBase:             52.0,
		dmgRange:            60.0,
		dmgPerCombo:         147.0,
		dmgPerEnergy:        2.7,
		foreverDmgPerEnergy: 3.3,
	},
}

func (druid *Druid) registerFerociousBiteSpell() {
	// Forever's ranks from level 32 match 1.12's (1.60.1.70338, wago.tools). The last comes from an
	// Ahn'Qiraj book, which Forever leaves out (Environment.IncludeAQRanks).
	maxRank := len(ferociousBiteRanks) - core.TernaryInt(druid.Env.IncludeAQRanks(), 1, 2)
	rank := -1
	for i := 0; i <= maxRank; i++ {
		if ferociousBiteRanks[i].foreverOnly && !druid.Env.IsForever() {
			continue
		}
		if druid.Level >= ferociousBiteRanks[i].level {
			rank = i
		}
	}
	if rank < 0 {
		return
	}
	config := druid.newFerociousBiteSpellConfig(ferociousBiteRanks[rank])
	druid.FerociousBite = druid.RegisterSpell(Cat, config)
}

func (druid *Druid) newFerociousBiteSpellConfig(rank FerociousBiteRankInfo) core.SpellConfig {
	// A Bite that misses, is dodged or parried gives back 80% of its 35 Energy and keeps the extra
	// Energy and the combo points under Forever. The rows carry ATTR_EX_1_DISCOUNT_POWER_ON_MISS
	// (0x8000000, 22568 to 31018), as the rogue finishers' do, and wowsims/forever's 0384d8f98c
	// measured it on a 1.60.1.70862 log: five avoided Bites cost 6.1 to 6.7 Energy. That replaces
	// their c91498c01, which spent the 35 and kept the rest.
	//
	// Predatory Discipline (1328613, a Feral row 4 talent since the launch realms' 2026-10-30
	// hotfix): "Your Ferocious Bite ability no longer converts extra Energy into damage, but still
	// deals extra damage based on your excess Energy." Its one effect is a dummy aura with base
	// points 20 that the server reads, and the tooltip names no number. The sim takes the most
	// literal reading, as wowsims/forever does: the Bite still deals its rank's damage a point of
	// extra Energy, and spends only its 35. The dummy's 20 is not used (the report's
	// druid_predatory_discipline assumption). Forever's Warcraft Logs bear it out (2026-12-31, two
	// checks): with the talent all 343 landed level 60 Bites of 27 cats cost 34 to 35 Energy, and
	// the damage still rises with the excess Energy by about the rank's 3.1 a point (0.97 [0.93,
	// 1.02] of it on the raw rank 5 numbers, 1.11 [1.01, 1.19] at level 60, which leans on the
	// damage multipliers; 1.2 is ruled out).
	keepsExtraEnergy := druid.Talents.PredatoryDiscipline

	// The November 2 development notes raise the base points and the attack power part by about
	// 25% (tuning_70753.go). The damage a point of extra Energy comes from hotfix push 113403.
	scale := core.TernaryFloat64(druid.Env.IsForever(), nov2BleedScale, 1)
	dmgPerEnergy := core.TernaryFloat64(druid.Env.IsForever(), rank.foreverDmgPerEnergy, rank.dmgPerEnergy)

	return core.SpellConfig{
		SpellCode:   SpellCode_DruidFerociousBite,
		ActionID:    core.ActionID{SpellID: rank.id},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       SpellFlagOmen | core.SpellFlagMeleeMetrics | core.SpellFlagAPL,

		EnergyCost: core.EnergyCostOptions{
			Cost:   35,
			Refund: core.TernaryFloat64(druid.Env.IsForever(), 0.8, 0),
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second,
			},
			IgnoreHaste: true,
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return druid.ComboPoints() > 0
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			comboPoints := float64(druid.ComboPoints())
			attackPower := spell.MeleeAttackPower(target)
			excessEnergy := druid.CurrentEnergy()

			baseDamage := scale*(rank.dmgBase+rank.dmgRange*sim.RandomFloat("Ferocious Bite")+
				rank.dmgPerCombo*comboPoints+
				attackPower*0.03*comboPoints) +
				dmgPerEnergy*excessEnergy

			rendAndTear := druid.RendAndTearMultiplier(target)
			spell.DamageMultiplier *= rendAndTear
			result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)
			spell.DamageMultiplier /= rendAndTear

			if result.Landed() && !keepsExtraEnergy {
				druid.SpendEnergy(sim, excessEnergy, spell.EnergyMetrics())
			}
			if result.Landed() {
				druid.SpendComboPoints(sim, spell)
			} else {
				spell.IssueRefund(sim)
			}
		},
	}
}

func (druid *Druid) CurrentFerociousBiteCost() float64 {
	return druid.FerociousBite.Cost.GetCurrentCost()
}
