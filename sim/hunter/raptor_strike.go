package hunter

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

const RaptorStrikeRanks = 8

var RaptorStrikeSpellId = [RaptorStrikeRanks + 1]int32{0, 2973, 14260, 14261, 14262, 14263, 14264, 14265, 14266}

// Forever's Raptor Strike adds less from rank 4 up (rank 8: 70, Classic 140) and rank 1 costs 10 mana
// (Classic 15), beta client build 1.60.1.70338. Still weapon damage, not normalized.
//
// The mana costs are the client's SpellPower rows (wago 1.60.1.71619; wowsims/forever reads the same).
//
// Rank 8 adds the client's 70 (user ruling 2026-12-23, Forever's Warcraft Logs: each hit less the
// same player's white swings at the same logged attack power gives 75 [72, 78] median, 78 [76, 81]
// hit-weighted, 88 player-reports, 2,906 hits; the same method reads Heroic Strike rank 8 at 138.8
// against the client's 138). It was 96 since 2026-10-15, halfway to 123 (report assumption
// hunter_raptor_31plus, now settled).
var RaptorStrikeBaseDamage = [RaptorStrikeRanks + 1]float64{0, 5, 11, 21, 30, 35, 40, 55, 70}
var RaptorStrikeManaCost = [RaptorStrikeRanks + 1]float64{0, 10, 25, 35, 45, 55, 70, 85, 100}
var RaptorStrikeLevel = [RaptorStrikeRanks + 1]int{0, 1, 8, 16, 24, 32, 40, 48, 56}

// Returns true if the regular melee swing should be used, false otherwise.
func (hunter *Hunter) TryRaptorStrike(sim *core.Simulation, mhSwingSpell *core.Spell) *core.Spell {
	if hunter.curQueuedAutoSpell != nil && hunter.curQueuedAutoSpell.CanCast(sim, hunter.CurrentTarget) {
		return hunter.curQueuedAutoSpell
	}
	return mhSwingSpell
}

func (hunter *Hunter) getRaptorStrikeConfig(rank int) core.SpellConfig {
	spellID := RaptorStrikeSpellId[rank]
	manaCost := RaptorStrikeManaCost[rank]
	level := RaptorStrikeLevel[rank]

	hunter.RaptorStrikeHit = hunter.newRaptorStrikeHitSpell(rank)

	spellConfig := core.SpellConfig{
		SpellCode:     SpellCode_HunterRaptorStrike,
		ActionID:      core.ActionID{SpellID: spellID},
		SpellSchool:   core.SpellSchoolPhysical,
		DefenseType:   core.DefenseTypeMelee,
		ProcMask:      core.ProcMaskMeleeMHSpecial | core.ProcMaskMeleeMHAuto,
		Flags:         core.SpellFlagMeleeMetrics | SpellFlagStrike,
		Rank:          rank,
		RequiredLevel: level,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},

		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    hunter.NewTimer(),
				Duration: time.Second * 6,
			},
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return hunter.inMeleeRange()
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			hunter.RaptorStrikeHit.Cast(sim, target)

			if hunter.curQueueAura != nil {
				hunter.curQueueAura.Deactivate(sim)
			}
		},
	}

	return spellConfig
}

func (hunter *Hunter) newRaptorStrikeHitSpell(rank int) *core.Spell {
	spellID := RaptorStrikeSpellId[rank]
	baseDamage := RaptorStrikeBaseDamage[rank]

	return hunter.RegisterSpell(core.SpellConfig{
		SpellCode:   SpellCode_HunterRaptorStrikeHit,
		ActionID:    core.ActionID{SpellID: spellID}.WithTag(1),
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := baseDamage + hunter.MHWeaponDamage(sim, spell.MeleeAttackPower(target))
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		},
	})
}

func (hunter *Hunter) makeQueueSpellsAndAura() *core.Spell {
	queueAura := hunter.RegisterAura(core.Aura{
		Label:    "Raptor Strike Queued",
		ActionID: hunter.RaptorStrike.ActionID,
		Duration: core.NeverExpires,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			if hunter.curQueueAura != nil {
				hunter.curQueueAura.Deactivate(sim)
			}
			// Under Forever a queued Raptor Strike leaves the off hand's dual-wield miss penalty on,
			// as Heroic Strike does ("Queueing Heroic Strike will no longer increase off-hand hit
			// chance", warrior/heroic_strike_cleave.go).
			hunter.PseudoStats.DisableDWMissPenalty = !hunter.Env.IsForever()
			hunter.curQueueAura = aura
			hunter.curQueuedAutoSpell = hunter.RaptorStrike
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			hunter.PseudoStats.DisableDWMissPenalty = false
			hunter.curQueueAura = nil
			hunter.curQueuedAutoSpell = nil
		},
	})

	queueSpell := hunter.RegisterSpell(core.SpellConfig{
		SpellCode: SpellCode_HunterRaptorStrike,
		ActionID:  hunter.RaptorStrike.WithTag(3),
		Flags:     core.SpellFlagMeleeMetrics | core.SpellFlagAPL,

		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return hunter.curQueueAura != queueAura &&
				hunter.CurrentMana() >= hunter.RaptorStrike.Cost.GetCurrentCost() &&
				!hunter.IsCasting(sim) &&
				hunter.inMeleeRange() &&
				hunter.RaptorStrike.IsReady(sim)
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			queueAura.Activate(sim)
		},
	})
	queueSpell.CdSpell = hunter.RaptorStrike

	return queueSpell
}

func (hunter *Hunter) registerRaptorStrikeSpell() {
	rank := 1
	for i := RaptorStrikeRanks; i >= 1; i-- {
		if RaptorStrikeLevel[i] <= int(hunter.Level) {
			rank = i
			break
		}
	}

	config := hunter.getRaptorStrikeConfig(rank)
	hunter.RaptorStrike = hunter.GetOrRegisterSpell(config)
	hunter.makeQueueSpellsAndAura()
}
