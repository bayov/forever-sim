package hunter

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

// Forever's Serpent Sting (beta client, build 1.60.1.70338) kept rank 9's 555 over 15 sec and
// lowered the ranks below it (rank 8: 415, Classic 490). The launch realms' server hotfix of
// 2026-11-03 (foreverchanges.pro, read from the realms' hotfix cache) raises every rank, to
// 15 / 35 / 70 / 130 / 200 / 290 / 375 / 500 / 675 over 15 sec (Blizzard's 11-02 notes: "~20%");
// client 1.60.1.70753 still has the old ones. It has no spell power coefficient (Classic 100% over
// the duration). The client gives it no attack power share either, but the beta's combat logs put
// each tick at the base plus a share of ranged attack power, read live on every tick (about 0.035
// in ElliotWood/Forever's fit, the forever-hunter wiki's 3% by report assumption
// hunter_shot_ap_shares, user ruling 2026-10-15). Blizzard's 11-02 notes raise it to 5% a tick
// "from 3%". The level 60 logs agree: 0.050 to 0.052 of the logged attack power less 14 x the
// main-hand's dps (Warcraft Logs, 2026-12-21, 33 hunters; arcane_shot.go). The ticks crit with the hunter's ranged crit under Forever, and Mortal Shots is in its
// class mask.
const serpentStingRAPPerTick = 0.05

// SerpentStingDamage is each rank's damage over the 15 sec, before attack power.
var SerpentStingDamage = [10]float64{0, 15, 35, 70, 130, 200, 290, 375, 500, 675}

// Outside Forever the Classic values below apply (standards 37: notes-only and hotfix-only values are
// gated under Forever).
// Classic's Serpent Sting has no attack power share.
var classicSerpentStingDamage = [10]float64{0, 20, 40, 80, 140, 210, 290, 385, 490, 555}

func (hunter *Hunter) getSerpentStingConfig(rank int) core.SpellConfig {
	spellId := [10]int32{0, 1978, 13549, 13550, 13551, 13552, 13553, 13554, 13555, 25295}[rank]
	baseDamage := SerpentStingDamage[rank] / 5
	rapPerTick := serpentStingRAPPerTick
	if !hunter.Env.IsForever() {
		baseDamage = classicSerpentStingDamage[rank] / 5
		rapPerTick = 0
	}
	manaCost := [10]float64{0, 15, 30, 50, 80, 115, 150, 190, 230, 250}[rank]
	level := [10]int{0, 4, 10, 18, 26, 34, 42, 50, 58, 60}[rank]

	// Improved Stings: 6/13/20% (client curve) on the periodic damage.
	impStings := []float64{1, 1.06, 1.13, 1.20}[hunter.Talents.ImprovedStings]

	return core.SpellConfig{
		SpellCode:     SpellCode_HunterSerpentSting,
		ActionID:      core.ActionID{SpellID: spellId},
		SpellSchool:   core.SpellSchoolNature,
		DefenseType:   core.DefenseTypeRanged,
		ProcMask:      core.ProcMaskRangedSpecial,
		Flags:         core.SpellFlagAPL | core.SpellFlagPureDot | core.SpellFlagPoison | SpellFlagSting,
		CastType:      proto.CastType_CastTypeRanged,
		Rank:          rank,
		RequiredLevel: level,
		MissileSpeed:  40,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true, // Hunter GCD is locked at 1.5s
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return hunter.inRangedRange()
		},

		CritDamageBonus:  hunter.mortalShots(),
		DamageMultiplier: impStings,
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				// Tagged a poison (core.PoisonDebuffTag) as a SpellFlagPoison dot.
				Label: "SerpentSting" + hunter.Label + strconv.Itoa(rank),
			},
			NumberOfTicks: 5,
			TickLength:    time.Second * 3,

			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, baseDamage, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.SnapshotBaseDamage = (baseDamage + rapPerTick*dot.Spell.RangedAttackPower(target, false)) * dot.Spell.BaseDamageMultiplierAdditive
				if sim.IsForever() {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTickPhysicalCrit)
				} else {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				}
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcOutcome(sim, target, spell.OutcomeRangedHitNoHitCounter)

			spell.WaitTravelTime(sim, func(s *core.Simulation) {
				spell.DealOutcome(sim, result)

				if result.Landed() {
					// One sting a hunter on a target: it replaces the hunter's Scorpid Sting.
					if hunter.scorpidStingAuras != nil {
						hunter.scorpidStingAuras.Get(target).Deactivate(sim)
					}
					spell.Dot(target).Apply(sim)
				}
			})
		},
	}
}

// Rank 9 comes from an Ahn'Qiraj book, out under Forever (rank 8's 500 instead of 675).
func (hunter *Hunter) registerSerpentStingSpell() {
	maxRank := 9
	if !hunter.Env.IncludeAQRanks() {
		maxRank = 8
	}
	for rank := maxRank; rank >= 1; rank-- {
		config := hunter.getSerpentStingConfig(rank)

		if config.RequiredLevel <= int(hunter.Level) {
			hunter.SerpentSting = hunter.GetOrRegisterSpell(config)
			return
		}
	}
}
