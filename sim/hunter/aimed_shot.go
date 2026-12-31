package hunter

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Forever trains Aimed Shot at level 20 instead of making it a talent. The beta client (build
// 1.60.1.70338) gives every rank a 2 sec cast (Classic 3) and a much smaller bonus (rank 6: 166,
// Classic 600). The launch realms' server hotfix of 2026-11-03 (foreverchanges.pro, read from the
// realms' hotfix cache; Blizzard's 11-02 notes: "increased by ~110%") raises the bonus to
// 40 / 70 / 115 / 185 / 260 / 350; client 1.60.1.70753 still has 20 to 166. The mana costs and the
// 6 sec cooldown are Classic's, and the cooldown is shared with Multi-Shot (client category 2 on
// both).
var AimedShotBonus = [7]float64{0, 40, 70, 115, 185, 260, 350}

// Outside Forever the Classic values below apply (standards 37: notes-only and hotfix-only values are
// gated under Forever).
var classicAimedShotBonus = [7]float64{0, 70, 125, 200, 330, 460, 600}

// Under Forever, Aimed Shot and Multi-Shot add 9 to their base damage, inside every multiplier
// (user ruling 2026-12-30, Forever's Warcraft Logs; wowsims/forever's normalizedShotBonus, their
// EV-0068): against the same player's Auto Shots, Multi-Shot reads +8.0 [3.2, 12.8] (32 players,
// 366 hits) and a paired fit of Aimed Shot and Multi-Shot +8.8 [4.7, 13.3]. Rechecked 2026-12-31 with
// every multiplier, Improved Tracking (+1% a rank) and Focused Fire included: Aimed Shot +5.3 [1.6,
// 8.9] (92 players, 1,069 hits), Multi-Shot +10.9 [6.1, 15.6] (33 players), pooled +6.7 [3.4, 10.0]
// (101 players), Aimed less Multi within a player -3.1 [-7.6, 1.8] (30 players), flat with attack
// power; the earlier Aimed-alone +18 left those two out. The client states no such term.
const foreverShotBonus = 9.0

func (hunter *Hunter) shotBonus() float64 {
	if hunter.Env.IsForever() {
		return foreverShotBonus
	}
	return 0
}

func (hunter *Hunter) getAimedShotConfig(rank int, timer *core.Timer) core.SpellConfig {
	spellId := [7]int32{0, 19434, 20900, 20901, 20902, 20903, 20904}[rank]
	baseDamage := AimedShotBonus[rank] + hunter.shotBonus()
	if !hunter.Env.IsForever() {
		baseDamage = classicAimedShotBonus[rank]
	}
	manaCost := [7]float64{0, 75, 115, 160, 210, 260, 310}[rank]
	level := [7]int{0, 20, 28, 36, 44, 52, 60}[rank]

	return core.SpellConfig{
		SpellCode:     SpellCode_HunterAimedShot,
		ActionID:      core.ActionID{SpellID: spellId},
		SpellSchool:   core.SpellSchoolPhysical,
		DefenseType:   core.DefenseTypeRanged,
		ProcMask:      core.ProcMaskRangedSpecial,
		Flags:         core.SpellFlagMeleeMetrics | core.SpellFlagAPL | SpellFlagShot | core.SpellFlagKeepsSwingTimer, // Do Not Reset Combat Timers in the client (Attributes[2] 0x20000 on every rank)
		CastType:      proto.CastType_CastTypeRanged,
		Rank:          rank,
		RequiredLevel: level,
		MissileSpeed:  40,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD:      core.GCDDefault,
				CastTime: time.Second * 2,
			},
			CD: core.Cooldown{
				Timer:    timer,
				Duration: time.Second * 6,
			},
			ModifyCast: func(sim *core.Simulation, spell *core.Spell, cast *core.Cast) {
				cast.CastTime = spell.CastTime()
			},
			IgnoreHaste: true, // Hunter GCD is locked at 1.5s
			CastTime: func(spell *core.Spell) time.Duration {
				return time.Duration(float64(spell.DefaultCast.CastTime) / hunter.RangedSwingSpeed())
			},
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return hunter.inRangedRange()
		},
		// We only get in or out of range with an event, like the PvP downtime.
		ExtraCastConditionNeedsEvent: true,

		CritDamageBonus: hunter.mortalShots(),

		DamageMultiplier: hunter.barrageMultiplier(),
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := hunter.AutoAttacks.Ranged().CalculateNormalizedWeaponDamage(sim, spell.RangedAttackPower(target, false)) +
				hunter.NormalizedAmmoDamageBonus +
				baseDamage

			result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeRangedHitAndCrit)
			spell.WaitTravelTime(sim, func(s *core.Simulation) {
				spell.DealDamage(sim, result)
			})
		},
	}
}

func (hunter *Hunter) registerAimedShotSpell(timer *core.Timer) {
	for i := 6; i >= 1; i-- {
		config := hunter.getAimedShotConfig(i, timer)

		if config.RequiredLevel <= int(hunter.Level) {
			hunter.AimedShot = hunter.GetOrRegisterSpell(config)
			return
		}
	}
}
