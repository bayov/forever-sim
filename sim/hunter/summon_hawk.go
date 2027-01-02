package hunter

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Summon Hawk, the 16 point Beast Mastery talent (beta client 1293241 and 1293525 to 1293527, build
// 1.60.1.70338). The dive bomb deals 24/35/64/81 by rank plus 4% of ranged attack power (Blizzard
// 2026-12-04 class tuning, t/2438971, live Dec 4: "damage reduced by approximately 25%"; hotfix
// push 114597 cuts the base from 32/47/85/108 and the share, the spell's fourth effect $s4, from
// 5%; the rows of rank 4 and of the share are logged for build 71139 only, the same push), costs
// 11% of base mana at every rank (server hotfix 113892 of 2026-11-10, SpellPower rows such as 313567;
// the client had 80/105/135/190) and shares Arcane Shot's 6 sec cooldown. It leaves a hawk that attacks the
// target for 18 sec (1293248), at most 2 at once (the spell's third effect), so a third replaces the
// one with the least time left. The dive bomb carries the client's always-hit attribute. Unleashed
// Fury and Ferocity name Summon Hawk in their class masks, so the dive bomb deals 3% more a rank of
// the first and 2 more a rank of the second: Ferocity's dive effect (client 19598) is aura 107 op 3,
// a flat 2/4/6/8/10 on effect 1, the dive's damage (mask2 0x2000), not crit (user ruling 2026-12-30,
// Forever's Warcraft Logs: at Ferocity 5 the dive crits as often as the hunter's shots, +1.1 points
// [-1.8, +4.0] over 11 players and 1,357 dives, and the gap between the hawk's swing crit and the dive's
// grows 7 points from Ferocity 0 to 5, as the swing's own Ferocity crit makes it; wowsims/forever's
// SpellMod_BaseDamage_Flat). Before, the dive took 2% crit a rank.
var SummonHawkBaseDamage = [5]float64{0, 24, 35, 64, 81}

const summonHawkRAPCoefficient = 0.04

const hawkDuration = time.Second * 18

// The dive bomb lands, and the hawk appears, 1 sec after the cast (EV-0127).
const summonHawkDiveTime = time.Second

// The hawk is a guardian the client does not describe; the row that scales it, Hunter Guardian Hawk
// Pet Scaling 01 (1293586), is not in the client, so its swing is fitted to combat logs. Since
// Blizzard's 2026-12-04 class tuning ("damage reduced by approximately 25%"), a swing before armor at
// level 60 is 0.121 of the creature auto attack dps over its 2.5 sec swing, 20% either side, plus
// 2.5/98.4 of the hawk's attack power (98.4 attack power a point of dps), both as logged with
// Unleashed Fury 5/5 and Focused Fire 2/2, which reach the hawk, so they are stated here before
// them. Warcraft Logs, 2026-12-21: 1,715 non-crit swings (hits and glances, whose unmitigated amount
// is the same) of 7 hunters in 16 Hyjal Summit fights with both talents read 18.2 + 0.0254 x the
// hawk's own logged attack power (its cast events) at 1,494 to 2,308 of it (slope 95% 0.0248 to
// 0.0260 over fights, 0.0230 to 0.0258 within fights; 18.2 at 0, 17.3 to 19.2; two more fights read
// 12% above it all fight, a damage buff the hunter had, and are left out). The spread is the same
// ±3.55 at the lower and the higher half of the attack power (sd 2.08 and 2.06, uniform), so it is
// on the fixed part alone, ±19.5% of it. The hawk's logged attack power is 0.800 of its owner's
// (3,062 swings), and the owner's logged attack power is the ranged attack power plus 14 a point of
// the main hand's dps (34 hunters: 1.011 of the sheet's ranged attack power plus that, quartiles
// 0.988 to 1.054), so the attack power the sim gives the hawk below is the one the fit reads.
// The cut came on Dec 4: 2 hawks in dungeon logs of Nov 28 and Dec 1 still hit for 1.015 and 0.997
// of the rule before (426 swings), 2 on Dec 6 for 0.655 and 0.648 (964), as today's 0.653 (SE
// 0.001). So the pet auto attack cut of 2026-12-08 (pet.go) doesn't reach it. Before Dec 4 (from
// 2026-11-25; EV-0073, wowsims/forever: 7,352 swings of 24 level 60 hunters after the 2026-11-10
// hotfix, which raised it by about 80%) the swing was 0.153 of the creature dps, 22% either side,
// plus 2.5/60 of the attack power; the cut takes off about 35% at today's attack power (39% of the
// attack power's part, 21% of the fixed part). Below level 60 the fixed part scales with the
// creature auto attack dps of the hawk's level (hawkSwingAverageAt; user ruling 2026-12-23, our
// logs of Nov 6-9 at levels 19 to 35 read the fixed part at 0.15 to 0.24 of its level's creature
// dps with no trend in level, which rules out the level 60 value at every level the sim took
// before). Before 2026-11-25, the sim took the level 30 pre-hotfix fit (0.0815 of the creature
// dps, 112 attack power a point of dps, 80% of ranged attack power alone) times the announced 1.8.
const hawkLogDamageMultiplier = 1.15 * 1.02

// The fit above is stated against the client's level 60 creature auto attack dps, 60.4529, from before
// hotfix push 114504 raised ExpectedStat to 72.5435 (pet.go creatureAutoAttackDps60). Its logs are all
// from after that push, so the hawk keeps the share of the old value it was fitted on: the same swing.
const hawkFitCreatureAutoAttackDps60 = 60.4529

var hawkSwingAverage = 0.121 * hawkFitCreatureAutoAttackDps60 * 2.5 / hawkLogDamageMultiplier

// creatureAutoAttackDpsByLevel is ExpectedStat's creature auto attack dps (ExpansionID -2,
// ContentSetID 0) at levels 1 to 60, index 0 is level 1, after hotfix push 114504's x1.2 at every
// level (wowsims/forever's sim/core/base_stats_auto_gen.go, 7e370962df, generated from the game
// files); level 60's is pet.go's creatureAutoAttackDps60. Only its shape over the levels is used.
var creatureAutoAttackDpsByLevel = [60]float64{
	0.9244, 1.3890, 1.9549, 2.7009, 3.6076, 4.8048, 6.2203, 7.2289, 8.2868, 9.1435,
	10.3194, 11.8030, 12.8553, 14.1699, 15.4258, 16.3045, 17.4766, 18.3036, 19.4186, 20.5234,
	21.2945, 22.3184, 23.0720, 24.0629, 24.9942, 25.7822, 26.8176, 27.5954, 28.5862, 29.6325,
	30.3788, 31.3011, 32.0871, 33.0130, 33.9068, 34.7332, 35.8228, 36.7512, 37.9072, 39.1027,
	40.9711, 43.5431, 46.4490, 50.2965, 52.7910, 53.8745, 55.2256, 56.3150, 57.6356, 59.0420,
	60.1920, 61.6622, 62.8429, 64.2751, 65.6194, 66.9154, 68.3277, 69.6379, 71.0582, creatureAutoAttackDps60,
}

// hawkSwingAverageAt is the hawk's average swing before attack power at a level: the level 60 fit
// times the creature auto attack dps of that level over level 60's.
func hawkSwingAverageAt(level int32) float64 {
	level = min(max(level, 1), 60)
	return hawkSwingAverage * creatureAutoAttackDpsByLevel[level-1] / creatureAutoAttackDps60
}

const (
	hawkSwingSpread          = 0.2
	hawkLogAttackPowerPerDPS = 98.4
)

// The hawk takes 80% of its owner's attack power as the log shows it: the ranged attack power plus 14
// a point of the main hand's dps, or 7 with no main-hand weapon; the ranged weapon and the off hand
// add nothing (EV-0073: 17 main-hand swaps read 1.01 of 14 x the dps change, 12 ranged swaps 0.21
// and 9 off-hand swaps -0.02; a hawk's own attack power moved by 0.97 of 0.8 x 14 x it over 19 more).
// The tamed pet takes none of this weapon part (EV-0134).
const (
	hawkOwnerAPPerMainHandDPS = 14.0
	hawkOwnerUnarmedWeaponAP  = 7.0
)

func (hunter *Hunter) hawkWeaponAP() float64 {
	if hunter.GetMHWeapon() == nil {
		return hawkOwnerUnarmedWeaponAP
	}
	mainHand := hunter.WeaponFromMainHand()
	return hawkOwnerAPPerMainHandDPS * mainHand.DPS()
}

// A hawk swings on arrival and every 2.5 sec after at its owner's ranged speed, the quiver, Quick
// Shots and Rapid Fire included, following each change while it is up; attack speed (Berserking)
// does not reach it (0fc13fcb30, e759dc1802: 2.277 sec with a 10% quiver, 1.764 sec with Quick Shots
// too, 2.27 and 2.22 sec under Berserking alone). Its crit is the tamed pet's: all of the hunter's
// (pet.go), none from Agility, 5% of its own since about Dec 2 (Initialize), plus Ferocity whole (EV-0074: 407 Warcraft Logs reports of
// 2026-11-25 to 11-26, after the hotfix that raised it; at Ferocity 5 hawks crit 22.8% of 119,911
// and tamed pets 23.8% under 60, 27.7% and 28.9% at 60, 0.2 to 2.5 points under the tamed pet at
// every rank. It was half the hunter's before, b89878e6f9). Its melee hit and expertise are the
// hunter's, as the tamed pet's are (its ranged-only hit included since 2026-12-28, pet.go), on the usual table: since the 2026-12-08 hotfix hit takes off
// only misses and expertise only dodges (user ruling 2026-12-27; wowsims/forever's EV-0074
// recount, 1,430 reports of 2026-12-08 to 24; our Forever logs: hawks missed 0.22% and were
// dodged 4.80% of 13,104 swings, the dodges flat with hit). Before, the sim took the earlier
// EV-0074 reading: hit took misses, dodges and parries off alike, and no expertise. Hawks are
// parried in the logs (1.25% of swings) and the sim's aren't: left for a later check of pets'
// base miss. 30% of the hunter's armor, as the tamed pet; its health (5% of the creature's) is
// left out, as nothing hits it. The hunter's ranged attack power, crit and hit reach it live; Hunter's
// Mark, a bonus to ranged attackers of the target, does not, as the hawk attacks in melee.
func (hunter *Hunter) hawkStatInheritance(ownerStats stats.Stats) stats.Stats {
	return stats.Stats{
		stats.AttackPower: 0.8 * (ownerStats[stats.RangedAttackPower] + hunter.hawkWeaponAP()),
		stats.MeleeCrit:   ownerStats[stats.MeleeCrit],
		stats.MeleeHit:    ownerStats[stats.MeleeHit] + hunter.BonusRangedHitRating(),
		stats.Expertise:   ownerStats[stats.Expertise],
		stats.Armor:       0.3 * ownerStats[stats.Armor],
	}
}

type HawkPet struct {
	core.Pet
}

func (hawk *HawkPet) GetPet() *core.Pet { return &hawk.Pet }
func (hawk *HawkPet) Initialize() {
	// Its swing has the tamed pet's 5% crit of its own (34,774 swings at level 63).
	if hawk.Env.IsForever() {
		hawk.AutoAttacks.MHConfig().BonusCritRating += core.PetSwingBaseCritRating
	}
}
func (hawk *HawkPet) Reset(_ *core.Simulation)      {}
func (hawk *HawkPet) OnGCDReady(_ *core.Simulation) {}
func (hawk *HawkPet) ExecuteCustomRotation(sim *core.Simulation) {
	// A hawk only swings.
	hawk.WaitUntil(sim, sim.CurrentTime+hawkDuration)
}

func summonHawkRank(level int32) int {
	for i := 4; i >= 1; i-- {
		if []int32{0, 25, 36, 48, 60}[i] <= level {
			return i
		}
	}
	return 0
}

// The hawks, guardians with no player buffs. A hawk deals 3% more a rank of Unleashed Fury, and takes
// the damage the hunter deals as it is summoned (Focused Fire with the pet out, Lone Wolf without
// it, the world buffs) on top, as wowsims/forever's hawk does (81651da664). The hunter's damage done
// against a creature type (Improved Tracking) is not in that and doesn't reach it.
func (hunter *Hunter) newHawks() []*HawkPet {
	if !hunter.Talents.SummonHawk || summonHawkRank(hunter.Level) == 0 {
		return nil
	}

	hawks := make([]*HawkPet, 2)
	for i := range hawks {
		hawk := &HawkPet{
			Pet: core.NewPet("Hawk "+strconv.Itoa(i+1), &hunter.Character, stats.Stats{}, hunter.hawkStatInheritance, false, true),
		}
		hawk.FollowsOwnerRangedSpeed = true
		hawk.EnableAutoAttacks(hawk, core.AutoAttackOptions{
			MainHand: core.Weapon{
				BaseDamageMin:     hawkSwingAverageAt(hunter.Level) * (1 - hawkSwingSpread),
				BaseDamageMax:     hawkSwingAverageAt(hunter.Level) * (1 + hawkSwingSpread),
				SwingSpeed:        2.5,
				AttackPowerPerDPS: hawkLogAttackPowerPerDPS * hawkLogDamageMultiplier,
			},
			AutoSwingMelee: true,
		})

		hawk.PseudoStats.DamageDealtMultiplier *= 1 + 0.03*float64(hunter.Talents.UnleashedFury)
		hawk.AddStat(stats.MeleeCrit, 2*float64(hunter.Talents.Ferocity)*core.CritRatingPerCritChance)

		inherited := 1.0
		hawk.OnPetEnable = func(sim *core.Simulation) {
			inherited = hunter.PseudoStats.DamageDealtMultiplier
			hawk.PseudoStats.DamageDealtMultiplier *= inherited
			hawk.EnableDynamicStats(hunter.hawkStatInheritance)
			hawk.AutoAttacks.ResetMeleeSwingAt()
		}
		hawk.OnPetDisable = func(sim *core.Simulation) {
			hawk.PseudoStats.DamageDealtMultiplier /= inherited
		}

		hunter.AddPet(hawk)
		hawks[i] = hawk
	}
	return hawks
}

func (hunter *Hunter) registerSummonHawkSpell(timer *core.Timer) {
	if len(hunter.hawks) == 0 {
		return
	}

	rank := summonHawkRank(hunter.Level)
	spellID := [5]int32{0, 1293241, 1293525, 1293526, 1293527}[rank]
	baseDamage := SummonHawkBaseDamage[rank] + 2*float64(hunter.Talents.Ferocity) // Ferocity (above)
	unleashedFury := 1 + 0.03*float64(hunter.Talents.UnleashedFury)

	// Each hawk's time out is a dot on the hunter, which the rotations read (Summon Hawk while
	// fewer than 2 hawks are out).
	lifetimes := make([]*core.Spell, len(hunter.hawks))
	for i, hawk := range hunter.hawks {
		lifetimes[i] = hunter.RegisterSpell(core.SpellConfig{
			SpellCode:   SpellCode_HunterSummonHawk,
			ActionID:    core.ActionID{SpellID: spellID, Tag: int32(i + 1)},
			SpellSchool: core.SpellSchoolPhysical,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoMetrics | core.SpellFlagNoOnCastComplete,

			Dot: core.DotConfig{
				IsAOE: true,
				Aura: core.Aura{
					Label: "Summon Hawk " + strconv.Itoa(i+1),
					OnGain: func(aura *core.Aura, sim *core.Simulation) {
						hawk.Enable(sim, hawk)
					},
					OnExpire: func(aura *core.Aura, sim *core.Simulation) {
						hawk.Disable(sim)
					},
				},
				NumberOfTicks: 1,
				TickLength:    hawkDuration,
				OnTick:        func(_ *core.Simulation, _ *core.Unit, _ *core.Dot) {},
			},
		})
	}

	hunter.SummonHawk = hunter.RegisterSpell(core.SpellConfig{
		SpellCode:     SpellCode_HunterSummonHawk,
		ActionID:      core.ActionID{SpellID: spellID},
		SpellSchool:   core.SpellSchoolPhysical,
		DefenseType:   core.DefenseTypeRanged,
		ProcMask:      core.ProcMaskRangedSpecial,
		Flags:         core.SpellFlagMeleeMetrics | core.SpellFlagAPL,
		CastType:      proto.CastType_CastTypeRanged,
		Rank:          rank,
		RequiredLevel: 25,

		ManaCost: core.ManaCostOptions{
			BaseCost: 0.11,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    timer,
				Duration: time.Second * 6,
			},
		},

		DamageMultiplier: unleashedFury,
		ThreatMultiplier: 1,

		// EV-0127: the dive flies the row's minimum of 1 sec at any distance in range (160 summons in
		// five advanced logs: 0.912 to 1.129 sec, 0.999 sec plus nothing a yard). Its damage lands
		// then, and the hawk appears with it and swings at once, on a fresh swing timer also when it
		// replaces another.
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := baseDamage + summonHawkRAPCoefficient*spell.RangedAttackPower(target, false)
			result := spell.CalcDamage(sim, target, damage, spell.OutcomeRangedCritOnly)

			core.StartDelayedAction(sim, core.DelayedActionOptions{
				DoAt: sim.CurrentTime + summonHawkDiveTime,
				OnAction: func(sim *core.Simulation) {
					spell.DealDamage(sim, result)

					// A free slot, or else the hawk with the least time left.
					slot := 0
					for i, l := range lifetimes[1:] {
						cur, dot := lifetimes[slot].AOEDot(), l.AOEDot()
						if cur.IsActive() && (!dot.IsActive() || dot.RemainingDuration(sim) < cur.RemainingDuration(sim)) {
							slot = i + 1
						}
					}

					hunter.hawks[slot].CurrentTarget = target
					lifetimes[slot].AOEDot().Apply(sim)
				},
			})
		},
	})
}
