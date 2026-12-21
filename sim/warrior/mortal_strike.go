package warrior

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

func (warrior *Warrior) registerMortalStrikeSpell(cdTimer *core.Timer) {
	if !warrior.Talents.MortalStrike {
		return
	}

	// Ranks at 40, 48, 54 and 60 (client 70338, the same as Classic).
	spellIDs := []int32{0, 12294, 21551, 21552, 21553}
	rank := max(1, warrior.knownRank([]int32{0, 40, 48, 54, 60}, spellIDs))
	bonusDamage := []float64{0, 85, 110, 135, 160}[rank]
	spellID := spellIDs[rank]

	// The 2026-12-15 tuning (core.ForeverDec15Tuning; Kaivax, us.forums.blizzard.com t/2447984,
	// second post of 2026-12-12): "Mortal Strike now deals 150% Weapon damage (Was 100%)". Hotfix
	// push 114967 of 2026-12-15 adds effect 3 to every rank, a weapon percent damage of 150
	// (SpellEffect 1378984-1378986 and 1378988), keeps effect 2's normalized weapon damage and its
	// flat bonus (689350: 85 at rank 1), and makes the tooltip "deals $s3% weapon damage plus $s2".
	// The server adds the bonus to the weapon damage before it takes the 150%, as it does for
	// Backstab: 1.5 x (normalized weapon damage + bonus), 240 at rank 4, not the tooltip's 150% of the
	// weapon plus 160. Warcraft Logs, 2026-12-21: 283 normal hits from 10 Arms warriors with two-handers
	// give an added bonus of 249 +- 9 over 1.5 x the normalized weapon damage at speed 3.3 (see notes.md,
	// normalized speeds).
	weaponPercent := 1.0
	if core.ForeverChangeLive(core.ForeverDec15Tuning) && warrior.Env.IsForever() {
		weaponPercent = 1.5
	}

	warrior.MortalStrike = warrior.RegisterSpell(AnyStance, core.SpellConfig{
		SpellCode:   SpellCode_WarriorMortalStrike,
		ActionID:    core.ActionID{SpellID: spellID},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagAPL | SpellFlagOffensive,

		RageCost: core.RageCostOptions{
			Cost:   30,
			Refund: 0.8,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    cdTimer,
				Duration: time.Second * 6,
			},
		},

		CritDamageBonus: warrior.impale(),

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := weaponPercent * (bonusDamage + spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target)))

			result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)

			if !result.Landed() {
				spell.IssueRefund(sim)
			}
		},
	})
}
