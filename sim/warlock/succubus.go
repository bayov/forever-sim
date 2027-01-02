package warlock

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

func (warlock *Warlock) makeSuccubus() *WarlockPet {
	cfg := PetConfig{
		Name:                 "Succubus",
		ManaPerIntellect:     11.5,
		MP5PerOwnerIntellect: 0.10,
	}

	switch warlock.Level {
	case 25:
		cfg.Stats = stats.Stats{
			stats.Strength:  50,
			stats.Agility:   40,
			stats.Stamina:   87,
			stats.Intellect: 35,
			stats.Spirit:    61,
			stats.Mana:      119,
			stats.MP5:       0,
			stats.MeleeCrit: 3.2685 * core.CritRatingPerCritChance,
			stats.SpellCrit: 3.3355 * core.CritRatingPerCritChance,
		}
		cfg.AutoAttacks = core.AutoAttackOptions{
			MainHand: core.Weapon{
				BaseDamageMin: 23,
				BaseDamageMax: 38,
				SwingSpeed:    2,
			},
			AutoSwingMelee: true,
		}
	case 40:
		cfg.Stats = stats.Stats{
			stats.Strength:  74,
			stats.Agility:   58,
			stats.Stamina:   148,
			stats.Intellect: 49,
			stats.Spirit:    97,
			stats.Mana:      521,
			stats.MP5:       0,
			stats.MeleeCrit: 3.2685 * core.CritRatingPerCritChance,
			stats.SpellCrit: 3.3355 * core.CritRatingPerCritChance,
		}
		cfg.AutoAttacks = core.AutoAttackOptions{
			MainHand: core.Weapon{
				BaseDamageMin: 41,
				BaseDamageMax: 61,
				SwingSpeed:    2,
			},
			AutoSwingMelee: true,
		}
	case 50:
		cfg.Stats = stats.Stats{
			stats.Strength:  107,
			stats.Agility:   71,
			stats.Stamina:   190,
			stats.Intellect: 59,
			stats.Spirit:    123,
			stats.Mana:      912,
			stats.MP5:       0,
			stats.MeleeCrit: 3.2685 * core.CritRatingPerCritChance,
			stats.SpellCrit: 3.3355 * core.CritRatingPerCritChance,
		}
		cfg.AutoAttacks = core.AutoAttackOptions{
			MainHand: core.Weapon{
				// Not updated
				BaseDamageMin: 41,
				BaseDamageMax: 61,
				SwingSpeed:    2,
			},
			AutoSwingMelee: true,
		}
	case 60:
		cfg.Stats = stats.Stats{
			stats.Strength:  129,
			stats.Agility:   85,
			stats.Stamina:   234,
			stats.Intellect: 70,
			stats.Spirit:    150,
			stats.Mana:      1066,
			stats.MP5:       0,
			stats.MeleeCrit: 3.2685 * core.CritRatingPerCritChance,
			stats.SpellCrit: 3.3355 * core.CritRatingPerCritChance,
		}
		cfg.AutoAttacks = core.AutoAttackOptions{
			MainHand: core.Weapon{
				BaseDamageMin: sayaadSwingAverage * (1 - 0.215),
				BaseDamageMax: sayaadSwingAverage * (1 + 0.215),
				SwingSpeed:    2,
			},
			AutoSwingMelee: true,
		}
	}

	cfg.Stats[stats.AttackPower] = demonAttackPower(warlock.Level)
	return warlock.makePet(cfg, warlock.Options.Summon == proto.WarlockOptions_Succubus)
}

func (wp *WarlockPet) registerSuccubusLashOfPainSpell() {
	warlockLevel := wp.owner.Level
	// assuming max rank available
	rank := map[int32]int{25: 1, 40: 3, 50: 4, 60: 6}[warlockLevel]

	if rank == 0 {
		rank = 1
	}

	// Forever halved Lash of Pain (50 at rank 6, 1.12 99, client 11780).
	data := lashOfPainRanks[rank]
	spellCoeff := data.Coef
	baseDamage := data.damageAt(warlockLevel)
	spellId := data.SpellID
	manaCost := data.Cost
	level := data.Level

	wp.primaryAbility = wp.RegisterSpell(core.SpellConfig{
		ActionID:      core.ActionID{SpellID: spellId},
		SpellSchool:   core.SpellSchoolShadow,
		DefenseType:   core.DefenseTypeMagic,
		ProcMask:      core.ProcMaskSpellDamage,
		RequiredLevel: level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    wp.NewTimer(),
				Duration: time.Second * 12,
			},
		},

		// Improved Sayaad: 10% a point of Lash of Pain's base damage only, not of what spell power
		// adds (user ruling 2027-01-01, Forever's Warcraft Logs, 21 warlocks in two checks: at rank 3
		// the rule on the whole hit reads 8.8% too high for 12 of 12, the one on the base 0.1% too
		// low; the client's modifier is a base points one, where Improved Imp's is on the damage).
		// Before, it multiplied the whole hit, as wowsims/forever's does. Malevolence's crit covers
		// Lash of Pain too.
		DamageMultiplier:             1,
		BaseDamageMultiplierAdditive: 1 + 0.1*float64(wp.owner.Talents.ImprovedSayaad),
		BonusCritRating:              float64(wp.owner.Talents.Malevolence) * core.SpellCritRatingPerCritChance,
		ThreatMultiplier:             1,
		BonusCoefficient:             spellCoeff,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMagicHitAndCrit)
		},
	})
}
