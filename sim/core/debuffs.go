package core

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type DebuffName int32

const (
	// General Buffs
	DemoralizingShout DebuffName = iota
)

func applyDebuffEffects(target *Unit, targetIdx int, debuffs *proto.Debuffs, raid *proto.Raid) {
	forever := target.Env.IsForever()
	level := raidLevel(target)

	if debuffs.JudgementOfWisdom && targetIdx == 0 {
		mana := 59.0
		if forever {
			mana = foreverJudgementOfWisdomMana[HighestRankAt(level, foreverJudgementOfWisdomLevel[:])]
		}
		if mana > 0 {
			MakePermanent(judgementOfWisdomAura(target, mana))
		}
	}

	if targetIdx == 0 {
		// Forever's judgement carries the old Improved Seal of the Crusader value (161 at
		// rank 6) whether or not the tristate says improved.
		if debuffs.JudgementOfTheCrusader == proto.TristateEffect_TristateEffectRegular && !forever {
			MakePermanent(JudgementOfTheCrusaderAura(nil, target, 140, 10*time.Second))
		} else if debuffs.JudgementOfTheCrusader != proto.TristateEffect_TristateEffectMissing {
			bonus := 161.0
			if forever {
				bonus = foreverJudgementOfTheCrusaderBonus[HighestRankAt(level, foreverJudgementOfTheCrusaderLevel[:])]
			}
			if bonus > 0 {
				MakePermanent(JudgementOfTheCrusaderAura(nil, target, bonus, 10*time.Second))
			}
		}
	}

	// Under Forever Improved Shadow Bolt, Improved Scorch and Winter's Chill only help the
	// warlock or mage who applies them, so another player's is worth nothing to us.
	if debuffs.ImprovedShadowBolt && targetIdx == 0 && !forever {
		ExternalIsbCaster(debuffs, target)
	}

	// Forever's Shadow Weaving only helps the priest who applies it.
	if debuffs.ShadowWeaving && !forever {
		aura := ShadowWeavingAura(target, 5)
		SchedulePeriodicDebuffApplication(aura, PeriodicActionOptions{
			Period:          time.Millisecond * 1500,
			NumTicks:        5,
			TickImmediately: true,
			Priority:        ActionPriorityDOT, // High prio
			OnAction: func(sim *Simulation) {
				aura.Activate(sim)
				if aura.IsActive() {
					aura.AddStack(sim)
				}
			},
		}, raid)
	}

	if debuffs.CurseOfElements {
		if !forever {
			MakePermanent(CurseOfElementsAura(target))
		} else if rank := HighestRankAt(level, foreverCurseOfElementsLevel[:]); rank > 0 {
			MakePermanent(foreverCurseOfElementsAura(target, rank))
		}
	}

	// Forever has no Curse of Shadow. Its Curse of the Elements covers Shadow and Arcane.
	if debuffs.CurseOfShadow && !forever {
		MakePermanent(CurseOfShadowAura(target))
	}

	if debuffs.ImprovedScorch && targetIdx == 0 && !forever {
		aura := ImprovedScorchAura(target)
		SchedulePeriodicDebuffApplication(aura, PeriodicActionOptions{
			Period:          time.Millisecond * 1500,
			NumTicks:        5,
			TickImmediately: true,
			Priority:        ActionPriorityDOT, // High prio
			OnAction: func(sim *Simulation) {
				aura.Activate(sim)
				if aura.IsActive() {
					aura.AddStack(sim)
				}
			},
		}, raid)
	}

	if debuffs.WintersChill && targetIdx == 0 && !forever {
		aura := WintersChillAura(target)
		SchedulePeriodicDebuffApplication(aura, PeriodicActionOptions{
			Period:          time.Millisecond * 1500,
			NumTicks:        5,
			TickImmediately: true,
			Priority:        ActionPriorityDOT, // High prio
			OnAction: func(sim *Simulation) {
				aura.Activate(sim)
				if aura.IsActive() {
					aura.AddStack(sim)
				}
			},
		}, raid)
	}

	// Under Forever Stormstrike only marks the target for the casting shaman's own spells,
	// so another shaman's is worth nothing.
	if debuffs.Stormstrike && targetIdx == 0 && !forever {
		ExternalStormstrikeCaster(debuffs, target)
	}

	// Gift of Arthas needs level 45 to drink.
	if debuffs.GiftOfArthas && (!forever || level >= 45) {
		MakePermanent(GiftOfArthasAura(target))
	}

	/* if debuffs.Mangle {
		MakePermanent(MangleAura(target, level))
	} */

	if debuffs.CrystalYield {
		MakePermanent(CrystalYieldAura(target))
	}

	// Major Armor Debuffs
	if targetIdx == 0 {
		exposeArmor := 2250.0
		if forever {
			exposeArmor = 5 * foreverExposeArmorPerPoint[HighestRankAt(level, foreverExposeArmorLevel[:])]
		}
		if debuffs.ExposeArmor != proto.TristateEffect_TristateEffectMissing && exposeArmor > 0 {
			aura := exposeArmorAura(target, exposeArmor)
			SchedulePeriodicDebuffApplication(aura, PeriodicActionOptions{
				Period:   time.Second * 3,
				NumTicks: 1,
				OnAction: func(sim *Simulation) {
					aura.Activate(sim)
				},
			}, raid)
		}

		sunderArmor := 450.0
		if forever {
			sunderArmor = foreverSunderArmor[HighestRankAt(level, foreverSunderArmorLevel[:])]
		}
		if debuffs.SunderArmor && sunderArmor > 0 {
			aura := sunderArmorAura(target, sunderArmor)
			SchedulePeriodicDebuffApplication(aura, PeriodicActionOptions{
				Period:          time.Millisecond * 200,
				NumTicks:        5,
				TickImmediately: true,
				Priority:        ActionPriorityDOT, // High prio so it comes before actual warrior sunders.
				OnAction: func(sim *Simulation) {
					aura.Activate(sim)
					if aura.IsActive() {
						aura.AddStack(sim)
					}
				},
			}, raid)
		} else if ramp := debuffs.SunderRamp; ramp != nil && sunderArmor > 0 && (ramp.PullSunders > 0 || ramp.Tank) {
			scheduleSunderRamp(sunderArmorAura(target, sunderArmor), ramp)
		}
	}

	if debuffs.CurseOfRecklessness {
		if !forever {
			MakePermanent(CurseOfRecklessnessAura(target))
		} else if armor := foreverMinorArmor[HighestRankAt(level, foreverCurseOfRecklessnessLevel[:])]; armor > 0 {
			MakePermanent(foreverCurseOfRecklessnessAura(target, armor))
		}
	}

	if debuffs.FaerieFire {
		if !forever {
			MakePermanent(FaerieFireAura(target))
		} else if armor := foreverMinorArmor[HighestRankAt(level, foreverFaerieFireLevel[:])]; armor > 0 {
			MakePermanent(ForeverFaerieFireAura(target, level))
		}
	}

	// A Tallstrider's Dust Cloud, at the rank of the raid's level. Forever only: Classic's
	// Tallstriders have no Dust Cloud.
	if debuffs.DustCloud && forever {
		if rank := HighestRankAt(level, foreverDustCloudLevel[:]); rank > 0 {
			MakePermanent(ForeverDustCloudAura(target, foreverDustCloudSpellID[rank], foreverDustCloudArmor[rank]))
		}
	}

	// A hunter's Serpent Sting, given: it only makes the target poisoned (PoisonDebuffTag), for a
	// rogue's Mutilate. Forever only, like the rule that reads it.
	if debuffs.SerpentSting && targetIdx == 0 && forever {
		MakePermanent(GivenSerpentStingAura(target))
	}

	// Forever took out the talents that raised these three, so we give the rank for the raid's
	// level and ignore "improved".
	if debuffs.CurseOfWeakness != proto.TristateEffect_TristateEffectMissing {
		if !forever {
			MakePermanent(CurseOfWeaknessAura(target, GetTristateValueInt32(debuffs.CurseOfWeakness, 0, 3)))
		} else if rank := HighestRankAt(level, foreverCurseOfWeaknessLevel[:]); rank > 0 {
			MakePermanent(curseOfWeaknessAuraInternal(target, "Curse of Weakness", foreverCurseOfWeaknessSpellID[rank], -foreverCurseOfWeakness[rank]))
		}
	}

	if debuffs.DemoralizingRoar != proto.TristateEffect_TristateEffectMissing {
		if !forever {
			MakePermanent(DemoralizingRoarAura(target, GetTristateValueInt32(debuffs.DemoralizingRoar, 0, 5)))
		} else if rank, reduction := foreverDemoralizingRoar.at(level); rank > 0 {
			MakePermanent(foreverDemoralizingAura(target, "Demoralizing Roar", foreverDemoralizingRoar.spellID[rank], time.Second*30, reduction))
		}
	}
	if debuffs.DemoralizingShout != proto.TristateEffect_TristateEffectMissing {
		if !forever {
			MakePermanent(DemoralizingShoutAura(target, 0, GetTristateValueInt32(debuffs.DemoralizingShout, 0, 5)))
		} else if rank, reduction := foreverDemoralizingShout.at(level); rank > 0 {
			MakePermanent(foreverDemoralizingAura(target, "Demoralizing Shout", foreverDemoralizingShout.spellID[rank], foreverDemoralizingShoutDuration, reduction))
		}
	}
	if debuffs.HuntersMark != proto.TristateEffect_TristateEffectMissing {
		if !forever {
			MakePermanent(HuntersMarkAura(target, GetTristateValueInt32(debuffs.HuntersMark, 0, 5)))
		} else if bonus := bestLearnedRank(level, foreverHuntersMarkLevel[:], foreverHuntersMark[:]); bonus > 0 {
			if level >= 60 {
				bonus = Assume("hunter_hm60", bonus)
			}
			MakePermanent(huntersMarkAura(target, bonus))
		}
	}

	// Atk spd reduction
	if debuffs.ThunderClap != proto.TristateEffect_TristateEffectMissing {
		if !forever {
			// +5% from Warrior's Conqueror's Battlegear 5pc
			MakePermanent(ThunderClapAura(target, 8205, GetTristateValueInt32(debuffs.ThunderClap, 10, 15)))
		} else if rank := HighestRankAt(level, foreverThunderClapLevel[:]); rank > 0 {
			// Every Forever rank slows attacks by 20%, and Improved Thunder Clap only cuts the Rage cost.
			MakePermanent(ThunderClapAura(target, foreverThunderClapSpellID[rank], 20))
		}
	}
	if debuffs.Thunderfury {
		MakePermanent(ThunderfuryASAura(target))
	}

	// Miss
	if debuffs.InsectSwarm && targetIdx == 0 {
		MakePermanent(InsectSwarmAura(target))
	}
	if debuffs.ScorpidSting && targetIdx == 0 {
		aura := MakePermanent(ScorpidStingAura(target))
		if forever && level >= 22 {
			// Forever's Scorpid Sting (3043, learned at 22) takes 2% off the target's chance to
			// hit. It shares Insect Swarm's slot, so the two give 2% together.
			increasedMissEffect(aura, 0.02)
		}
	}
}

// raidLevel is the level of the highest player in the raid.
//
// Under Forever we take each raid debuff at the rank a player of that level has, because the
// players who put the debuffs up are about our level. A level 30 raid's Sunder Armor takes 180
// armor per stack, not the 450 of level 60.
func raidLevel(target *Unit) int32 {
	level := int32(0)
	for _, unit := range target.Env.Raid.AllUnits {
		if unit.Type == PlayerUnit && unit.Level > level {
			level = unit.Level
		}
	}
	if level == 0 {
		return CharacterMaxLevel
	}
	return level
}

// Forever's raid debuffs by rank, from the ForeverChanges spellbook (build 70245), with the
// level each rank is learned at. Index 0 is a level too low for the first rank.
var (
	foreverSunderArmorLevel = [...]int{0, 10, 22, 34, 46, 58}
	foreverSunderArmor      = [...]float64{0, 90, 180, 270, 360, 450} // per stack

	foreverExposeArmorLevel    = [...]int{0, 14, 26, 36, 46, 56}
	foreverExposeArmorPerPoint = [...]float64{0, 90, 180, 270, 360, 450}

	// Faerie Fire and Curse of Recklessness take the same armor at each rank, but learn
	// their ranks at different levels.
	foreverMinorArmor               = [...]float64{0, 175, 285, 395, 505}
	foreverFaerieFireLevel          = [...]int{0, 18, 30, 42, 54}
	foreverCurseOfRecklessnessLevel = [...]int{0, 14, 28, 42, 56}

	// The pet's Dust Cloud ranks (client 70532, sim/hunter/pet_forever.go): 65 / 175 / 285 / 395 /
	// 505 armor, learned at 12 / 24 / 36 / 48 / 60.
	foreverDustCloudLevel   = [...]int{0, 12, 24, 36, 48, 60}
	foreverDustCloudSpellID = [...]int32{0, 1265899, 1265901, 1265902, 1265903, 1265904}
	foreverDustCloudArmor   = [...]float64{0, 65, 175, 285, 395, 505}

	foreverCurseOfElementsLevel      = [...]int{0, 20, 30, 40, 50}
	foreverCurseOfElementsSpellID    = [...]int32{0, 440892, 1311676, 1311677, 1311680}
	foreverCurseOfElementsResistance = [...]float64{0, 30, 45, 60, 75}
	foreverCurseOfElementsDamage     = [...]float64{0, 0.04, 0.06, 0.08, 0.10}

	foreverJudgementOfTheCrusaderLevel = [...]int{0, 6, 12, 22, 32, 42, 52}
	foreverJudgementOfTheCrusaderBonus = [...]float64{0, 23, 35, 58, 92, 127, 161}

	foreverJudgementOfWisdomLevel = [...]int{0, 38, 48, 58}
	foreverJudgementOfWisdomMana  = [...]float64{0, 33, 46, 59}

	// Client 70338, wowhead and ForeverChanges all had rank 4 (14325, 71; Classic 110) below
	// rank 3 (14324, 98). The 2026-10-21 server hotfix gave rank 4 143, over 26 / 59 / 98 below it.
	// Blizzard 2026-12-04 class tuning (t/2438971), live Dec 4 (hotfix post t/2403040/19): 90 at max
	// rank (was 143), lower ranks reduced proportionately: hotfix push 114597 gives 15 / 35 / 60 / 90
	// (1130, 14323, 14324, 14325; ForeverHuntersMarkRank4). The ranks keep their order, so the top learned rank is cast.
	foreverHuntersMarkLevel = [...]int{0, 6, 22, 40, 58}
	foreverHuntersMark      = [...]float64{0, 15, 35, 60, ForeverHuntersMarkRank4}
)

type StormstrikeConfig struct {
	stormstrikeFrequency     float64
	natureAttackersFrequency float64
}

func (character *Character) createStormstrikeConfig(player *proto.Player) {
	character.StormstrikeConfig = StormstrikeConfig{
		stormstrikeFrequency:     player.StormstrikeFrequency,
		natureAttackersFrequency: player.StormstrikeNatureAttackerFrequency,
	}
	// Defaults if not configured
	if character.StormstrikeConfig.stormstrikeFrequency == 0.0 {
		character.StormstrikeConfig.stormstrikeFrequency = 20.0
	}
}

const (
	StormstrikeCooldown = time.Second * 20
)

func ExternalStormstrikeCaster(_ *proto.Debuffs, target *Unit) {
	stormstrikeConfig := target.Env.Raid.Parties[0].Players[0].GetCharacter().StormstrikeConfig
	stormstrikeAura := StormstrikeAura(target)
	var pa *PendingAction
	MakePermanent(target.GetOrRegisterAura(Aura{
		Label: "Stormstrike External Proc Aura",
		OnGain: func(aura *Aura, sim *Simulation) {
			pa = NewPeriodicAction(sim, PeriodicActionOptions{
				Period:          DurationFromSeconds(stormstrikeConfig.stormstrikeFrequency),
				TickImmediately: true,
				OnAction: func(s *Simulation) {
					stormstrikeAura.Activate(sim)
					stormstrikeAura.SetStacks(sim, stormstrikeAura.MaxStacks)
				},
			})
			sim.AddPendingAction(pa)
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			pa.Cancel(sim)
		},
	}))
}

func StormstrikeAura(unit *Unit) *Aura {
	stormstrikeConfig := unit.Env.Raid.Parties[0].Players[0].GetCharacter().StormstrikeConfig

	aura := unit.GetOrRegisterAura(Aura{
		Label:     "Stormstrike",
		ActionID:  ActionID{SpellID: 17364},
		Duration:  time.Second * 12,
		MaxStacks: 2,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexNature] *= 1.20
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexNature] /= 1.20
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			// In Forever the debuff lasts its full duration instead of being consumed by Nature damage
			if sim.IsForever() {
				return
			}

			if aura.GetStacks() > 0 && spell.SpellSchool.Matches(SpellSchoolNature) && result.Landed() && result.Damage > 0 {
				aura.RemoveStack(sim)
			}
		},
	})

	// External attacks using nature strike
	if stormstrikeConfig.natureAttackersFrequency > 0 {
		aura.OnReset = func(aura *Aura, sim *Simulation) {
			sim.AddPendingAction(
				NewPeriodicAction(sim, PeriodicActionOptions{
					Period: DurationFromSeconds(stormstrikeConfig.natureAttackersFrequency),
					OnAction: func(s *Simulation) {
						if aura.GetStacks() > 0 {
							aura.RemoveStack(sim)
						}
					},
				}),
			)
		}
	}

	return aura
}

func ExternalIsbCaster(_ *proto.Debuffs, target *Unit) {
	isbConfig := target.Env.Raid.Parties[0].Players[0].GetCharacter().IsbConfig
	isbAura := ImprovedShadowBoltAura(target, 5)
	isbCrit := isbConfig.casterCrit / 100.0
	var pa *PendingAction
	MakePermanent(target.GetOrRegisterAura(Aura{
		Label: "Isb External Proc Aura",
		OnGain: func(aura *Aura, sim *Simulation) {
			pa = NewPeriodicAction(sim, PeriodicActionOptions{
				Period: DurationFromSeconds(isbConfig.shadowBoltFrequency),
				OnAction: func(s *Simulation) {
					for i := 0; i < int(isbConfig.isbWarlocks); i++ {
						if sim.Proc(isbCrit, "External Isb Crit") {
							isbAura.Activate(sim)
							isbAura.SetStacks(sim, isbAura.MaxStacks)
						} else if isbAura.IsActive() {
							isbAura.RemoveStack(sim)
						}
					}
				},
			})
			sim.AddPendingAction(pa)
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			pa.Cancel(sim)
		},
	}))
}

type IsbConfig struct {
	shadowBoltFrequency float64
	casterCrit          float64
	isbWarlocks         int32
	isbShadowPriests    int32
}

func (character *Character) createIsbConfig(player *proto.Player) {
	character.IsbConfig = IsbConfig{
		shadowBoltFrequency: player.IsbSbFrequency,
		casterCrit:          player.IsbCrit,
		isbWarlocks:         player.IsbWarlocks,
		isbShadowPriests:    player.IsbSpriests,
	}
	//Defaults if not configured
	if character.IsbConfig.shadowBoltFrequency == 0.0 {
		character.IsbConfig.shadowBoltFrequency = 3.0
	}
	if character.IsbConfig.casterCrit == 0.0 {
		character.IsbConfig.casterCrit = 25.0
	}
	if character.IsbConfig.isbWarlocks == 0 {
		character.IsbConfig.isbWarlocks = 1
	}
}

const (
	ISBNumStacksBase = 4
)

func ImprovedShadowBoltAura(unit *Unit, rank int32) *Aura {
	isbLabel := "Improved Shadow Bolt"
	if unit.GetAura(isbLabel) != nil {
		return unit.GetAura(isbLabel)
	}

	isbConfig := unit.Env.Raid.Parties[0].Players[0].GetCharacter().IsbConfig

	priestGcds := []bool{false, true, true, true, true, true}
	priestCurGcd := 0
	externalShadowPriests := isbConfig.isbShadowPriests
	var priestPa *PendingAction

	damageMulti := 1. + 0.04*float64(rank)
	aura := unit.GetOrRegisterAura(Aura{
		Label:     isbLabel,
		ActionID:  ActionID{SpellID: 17800},
		Duration:  12 * time.Second,
		MaxStacks: ISBNumStacksBase,
		OnReset: func(aura *Aura, sim *Simulation) {
			// External shadow priests simulation
			if externalShadowPriests > 0 {
				priestCurGcd = 0
				priestPa = NewPeriodicAction(sim, PeriodicActionOptions{
					Period: GCDDefault,
					OnAction: func(s *Simulation) {
						if priestGcds[priestCurGcd] {
							for i := 0; i < int(externalShadowPriests); i++ {
								if aura.IsActive() {
									aura.RemoveStack(sim)
								}
							}
						}
						priestCurGcd++
						if priestCurGcd >= len(priestGcds) {
							priestCurGcd = 0
						}
					},
				})
				sim.AddPendingAction(priestPa)
			}
		},
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexShadow] *= damageMulti
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexShadow] /= damageMulti
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if spell.SpellSchool.Matches(SpellSchoolShadow) && result.Landed() && result.Damage > 0 {
				aura.RemoveStack(sim)
			}
		},
	})

	return aura
}

var ShadowWeavingSpellIDs = [6]int32{0, 15257, 15331, 15332, 15333, 15334}

func ShadowWeavingAura(unit *Unit, rank int) *Aura {
	spellId := ShadowWeavingSpellIDs[rank]
	return unit.GetOrRegisterAura(Aura{
		Label:     "Shadow Weaving",
		ActionID:  ActionID{SpellID: spellId},
		Duration:  time.Second * 15,
		MaxStacks: 5,
		OnStacksChange: func(aura *Aura, sim *Simulation, oldStacks int32, newStacks int32) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexShadow] /= 1.0 + 0.03*float64(oldStacks)
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexShadow] *= 1.0 + 0.03*float64(newStacks)
		},
	})
}

func SchedulePeriodicDebuffApplication(aura *Aura, options PeriodicActionOptions, _ *proto.Raid) {
	aura.OnReset = func(aura *Aura, sim *Simulation) {
		aura.Duration = NeverExpires
		StartPeriodicAction(sim, options)
	}
}

const JudgementAuraTag = "Judgement"

// TODO: Classic verify logic
// AreaChannelCastHits lands the cast of Blizzard or Rain of Fire, under Forever, on every enemy as
// a hit that deals no damage, which pays Judgement of Wisdom once for each enemy that has it; the
// waves pay none, as periodic ticks don't (EV-0116: Rain of Fire paid 67 times in 139 casts on one
// debuffed enemy, 31 in 29 on two and 16 in 8 on three, and none of 1,406 channel waves paid).
// Hellfire's cast lands on the warlock and pays none. The caster's OnAreaChannelCastHit handlers
// hear each landing too (Soulrip Staff's proc).
func AreaChannelCastHits(sim *Simulation, spell *Spell) {
	if !sim.IsForever() {
		return
	}
	for _, target := range sim.Encounter.ActiveTargetUnits {
		for _, handler := range spell.Unit.areaCastHit {
			handler(sim, spell, target)
		}
		aura := target.GetAura("Judgement of Wisdom")
		if aura == nil || !aura.IsActive() || aura.OnSpellHitTaken == nil {
			continue
		}
		aura.OnSpellHitTaken(aura, sim, spell, &SpellResult{Target: target, Outcome: OutcomeHit, areaCastHit: true})
	}
}

// OnAreaChannelCastHit calls handler for each enemy the cast of the unit's Blizzard or Rain of Fire
// lands on, under Forever (AreaChannelCastHits). The landing deals no damage and reaches no
// OnSpellHitDealt.
func (unit *Unit) OnAreaChannelCastHit(handler func(sim *Simulation, spell *Spell, target *Unit)) {
	unit.areaCastHit = append(unit.areaCastHit, handler)
}

// IsAreaChannel is whether the spell is an area channel like Blizzard or Rain of Fire, whose waves
// strike each enemy in the area.
func (spell *Spell) IsAreaChannel() bool {
	return spell.Flags.Matches(SpellFlagChanneled) && spell.AOEDot() != nil
}

func JudgementOfWisdomAura(target *Unit) *Aura {
	return judgementOfWisdomAura(target, 59)
}

// jowMana is the mana each proc gives back.
func judgementOfWisdomAura(target *Unit, jowMana float64) *Aura {
	return newJudgementOfWisdomAura(target, &jowMana)
}

// newJudgementOfWisdomAura reads the mana a proc gives back from jowMana, so a paladin's own
// judgement can set it (JudgeWisdom).
func newJudgementOfWisdomAura(target *Unit, jowMana *float64) *Aura {
	actionID := ActionID{SpellID: 20355}

	return target.GetOrRegisterAura(Aura{
		Label:    "Judgement of Wisdom",
		ActionID: actionID,
		Tag:      JudgementAuraTag,
		Duration: time.Second * 10,
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			unit := spell.Unit
			if !unit.HasManaBar() {
				return
			}

			if spell.ProcMask.Matches(ProcMaskEmpty|ProcMaskProc|ProcMaskSpellDamageProc) && !spell.Flags.Matches(SpellFlagNotAProc) {
				return // Phantom spells (Romulo's, Lightning Capacitor, etc.) don't proc JoW.
			}

			if !spell.ProcMask.Matches(ProcMaskDirect) {
				return
			}

			// Under Forever an item's chance on hit strike pays nothing: with Judgement of Wisdom
			// on the target, 185 Brain Hacker hits added about 0.07 mana returns each where a 50%
			// roll adds 0.5 (the user's logs, Nov 26 to 30, settled 2026-12-07). wowsims/forever's
			// proc hits reach no listener without Can Proc From Procs.
			if target.Env.IsForever() && spell.Flags.Matches(SpellFlagItemProcHit) {
				return
			}

			// EV-0116: an area channel's waves (Rain of Fire's) pay nothing under Forever; its
			// cast pays (AreaChannelCastHits).
			if target.Env.IsForever() && spell.IsAreaChannel() && spell.ProcMask.Matches(ProcMaskSpellDamage) && !result.areaCastHit {
				return
			}

			// In Classic a melee auto attack doesn't even need to land. Under Forever it does: a
			// missed, dodged or parried swing paid 1 time in 52 against 164 of 336 landed ones
			// (wowsims/forever 9f254e8d87, EV-0018: a level 41 paladin's log, 2026-11-09).
			if !result.Landed() && (target.Env.IsForever() || !spell.ProcMask.Matches(ProcMaskMeleeWhiteHit)) {
				return
			}

			if sim.RandomFloat("jow") < 0.5 {
				if unit.JowManaMetrics == nil {
					unit.JowManaMetrics = unit.NewManaMetrics(actionID)
				}
				// JoW returns flat mana
				unit.AddMana(sim, *jowMana, unit.JowManaMetrics)
			}
		},
	})
}

// judgementOfWisdom is one target's Judgement of Wisdom once a paladin can judge it. It is one
// debuff per target, as Judgement of the Crusader is: the last paladin to judge sets its mana, and
// that paladin's melee hits refresh it.
type judgementOfWisdom struct {
	caster *Unit   // who judged last; nil while the settings' permanent one is up
	mana   float64 // the mana a proc gives back
}

// JudgementOfWisdomCastAura is the Judgement of Wisdom a paladin's Seal of Wisdom judges on target:
// mana is the rank's (33 / 46 / 59 under Forever, client 20268, 20352, 20353) and it lasts duration
// (40 sec under Forever, client 20186, 20354, 20355: "Your melee strikes will refresh the spell's
// duration"). It is the settings' aura when they give it (judgement_of_wisdom), which stays up and
// gives its own mana; a paladin's judgement then only refreshes it.
func JudgementOfWisdomCastAura(caster *Unit, target *Unit, mana float64, duration time.Duration) *Aura {
	env := target.Env
	if env.judgementsOfWisdom == nil {
		env.judgementsOfWisdom = make(map[*Unit]*judgementOfWisdom)
	}
	if env.judgementsOfWisdom[target] != nil {
		return target.GetAura("Judgement of Wisdom")
	}
	jow := &judgementOfWisdom{mana: mana}
	env.judgementsOfWisdom[target] = jow

	aura := target.GetAura("Judgement of Wisdom")
	if aura == nil {
		aura = newJudgementOfWisdomAura(target, &jow.mana)
		aura.Duration = duration
	}
	procs := aura.OnSpellHitTaken
	aura.OnSpellHitTaken = func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
		procs(aura, sim, spell, result)
		if jow.caster != nil && spell.Unit == jow.caster && refreshesJudgement(spell, result) {
			aura.Refresh(sim)
		}
	}
	return aura
}

// JudgeWisdom puts caster's Judgement of Wisdom on aura's target (an aura from
// JudgementOfWisdomCastAura). Another paladin's is replaced. The settings' permanent one stays.
func JudgeWisdom(sim *Simulation, aura *Aura, caster *Unit, mana float64) {
	jow := aura.Unit.Env.judgementsOfWisdom[aura.Unit]
	if aura.Duration != NeverExpires {
		jow.caster, jow.mana = caster, mana
	}
	aura.Activate(sim)
}

// DropJudgementOfWisdom takes caster's Judgement of Wisdom off target, as a paladin's other
// judgement does ("Only one Judgement per Paladin can be active at any one time"). Another
// paladin's, or the settings' one, stays.
func DropJudgementOfWisdom(sim *Simulation, target *Unit, caster *Unit) {
	jow := target.Env.judgementsOfWisdom[target]
	if jow == nil || jow.caster != caster {
		return
	}
	if aura := target.GetAura("Judgement of Wisdom"); aura != nil && aura.Duration != NeverExpires {
		aura.Deactivate(sim)
	}
}

// DropJudgementOfTheCrusader is the same for caster's Judgement of the Crusader.
func DropJudgementOfTheCrusader(sim *Simulation, target *Unit, caster *Unit) {
	jotc := target.Env.judgementsOfTheCrusader[target]
	if jotc != nil && jotc.caster == nil {
		jotc = jotc.stronger
	}
	if jotc != nil && jotc.caster == caster {
		jotc.aura.Deactivate(sim)
	}
}

func JudgementOfLightAura(target *Unit) *Aura {
	actionID := ActionID{SpellID: 20271}

	return target.GetOrRegisterAura(Aura{
		Label:    "Judgement of Light",
		ActionID: actionID,
		Tag:      JudgementAuraTag,
		Duration: time.Second * 10,
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if !spell.ProcMask.Matches(ProcMaskMelee) || !result.Landed() {
				return
			}
		},
	})
}

// judgementOfTheCrusader is one target's Judgement of the Crusader. It is one debuff per
// target, the strongest paladin's (JudgeTheCrusader), and that paladin's melee hits refresh it.
type judgementOfTheCrusader struct {
	aura    *Aura
	caster  *Unit   // whose judgement it is; nil for the settings' permanent one
	bonus   float64 // the bonus the next activation adds
	applied float64 // the bonus it added when it went up
	judges  []*Unit // every paladin that can judge it

	// On the settings' permanent one: a stronger paladin's, up over it while that paladin keeps it
	// up. It adds only what it has over the settings' bonus, its under. nil when none is stronger.
	stronger *judgementOfTheCrusader
	under    float64
}

// bonus is the Holy damage taken the judgement adds, duration how long it lasts before
// a melee strike of the caster has to refresh it (10 sec in Classic, 40 under Forever).
// caster is nil for the settings' permanent one. A paladin activates it with
// JudgeTheCrusader, so the bonus and the refreshes are that paladin's.
func JudgementOfTheCrusaderAura(caster *Unit, target *Unit, bonus float64, duration time.Duration) *Aura {
	env := target.Env
	if jotc := env.judgementsOfTheCrusader[target]; jotc != nil {
		if caster != nil {
			jotc.judges = append(jotc.judges, caster)
			if jotc.caster == nil && jotc.stronger == nil && weakerJudgement(jotc.bonus, bonus) {
				jotc.stronger = &judgementOfTheCrusader{caster: caster, bonus: bonus, under: jotc.bonus}
				jotc.stronger.register(target, "Judgement of the Crusader (stronger)", ActionID{SpellID: 20303, Tag: 1}, duration)
			}
		}
		return jotc.aura
	}

	jotc := &judgementOfTheCrusader{caster: caster, bonus: bonus}
	if caster != nil {
		jotc.judges = []*Unit{caster}
	}
	if env.judgementsOfTheCrusader == nil {
		env.judgementsOfTheCrusader = make(map[*Unit]*judgementOfTheCrusader)
	}
	env.judgementsOfTheCrusader[target] = jotc
	return jotc.register(target, "Judgement of the Crusader", ActionID{SpellID: 20303}, duration)
}

func (jotc *judgementOfTheCrusader) register(target *Unit, label string, actionID ActionID, duration time.Duration) *Aura {
	jotc.aura = target.RegisterAura(Aura{
		Label:    label,
		ActionID: actionID,
		Tag:      JudgementAuraTag,
		Duration: duration,

		OnGain: func(aura *Aura, sim *Simulation) {
			jotc.applied = jotc.bonus - jotc.under
			aura.Unit.PseudoStats.SchoolBonusDamageTaken[stats.SchoolIndexHoly] += jotc.applied
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.SchoolBonusDamageTaken[stats.SchoolIndexHoly] -= jotc.applied
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if jotc.caster != nil {
				if spell.Unit != jotc.caster {
					return
				}
			} else if !slices.Contains(jotc.judges, spell.Unit) {
				// The settings' permanent one, which a paladin's hits refresh for the log only.
				return
			}
			if refreshesJudgement(spell, result) {
				aura.Refresh(sim)
			}
		},
	})
	return jotc.aura
}

// refreshesJudgement says whether the judging paladin's hit refreshes its Judgement of the
// Crusader or Wisdom. Under Forever only a landed white swing or Windfury Totem hit does (an extra
// attack is a white swing); Holy Strike, Seal of Command's hit, the judgements and Hammer of Wrath
// don't (EV-0117: 408 of 416 lone white swings and 13 of 13 Windfury Totem hits refreshed, none
// of 186 Holy Strikes, 72 Judgements of Command, 82 of Righteousness or 8 Hammers of Wrath, at
// levels 43 to 46). In Classic any landed melee hit does.
func refreshesJudgement(spell *Spell, result *SpellResult) bool {
	if !result.Landed() {
		return false
	}
	if spell.Unit.Env.IsForever() {
		return spell.ProcMask.Matches(ProcMaskMeleeWhiteHit)
	}
	return spell.ProcMask.Matches(ProcMaskMelee)
}

// JudgeTheCrusader puts caster's Judgement of the Crusader on aura's target. The strongest
// counts (user ruling 2027-01-01, Forever's Warcraft Logs): a weaker judgement does nothing while
// another paladin's stronger one is up (0 of 8 went on in one fight, 161 over 194, and all 11
// takeovers between unequal ones went up), and an equal or stronger one replaces it (equal pairs
// swapped 626 times). wowsims/forever lets the strongest win too. Before, the last one won.
//
// The settings' permanent one always stays. A stronger paladin's (Libram of Fervor, the PvP gloves)
// goes up over it, and it counts again when that one runs out.
func JudgeTheCrusader(sim *Simulation, aura *Aura, caster *Unit, bonus float64) {
	jotc := aura.Unit.Env.judgementsOfTheCrusader[aura.Unit]
	if jotc.caster == nil && aura.IsActive() {
		aura.Activate(sim)
		if jotc.stronger == nil || !weakerJudgement(jotc.bonus, bonus) {
			return
		}
		jotc = jotc.stronger
	}
	if jotc.aura.IsActive() {
		if jotc.caster != caster && weakerJudgement(bonus, jotc.bonus) {
			return
		}
		if jotc.caster != caster || jotc.bonus != bonus {
			jotc.aura.Deactivate(sim)
		}
	}
	jotc.caster, jotc.bonus = caster, bonus
	jotc.aura.Activate(sim)
}

// weakerJudgement says whether a judgement with bonus a is weaker than one with bonus b, by more
// than rounding (a paladin's 161 is 140 x 1.15).
func weakerJudgement(a, b float64) bool {
	return a < b-0.01
}

func CurseOfElementsAura(target *Unit) *Aura {
	if target.Env.IsForever() {
		return foreverCurseOfElementsAura(target, len(foreverCurseOfElementsLevel)-1)
	}

	resistance := 75.0
	dmgMod := 1.1

	aura := target.GetOrRegisterAura(Aura{
		Label:    "Curse of Elements",
		ActionID: ActionID{SpellID: 11722},
		Duration: time.Minute * 5,
	})
	spellSchoolDamageEffect(aura, stats.SchoolIndexFire, dmgMod, 0.0, false)
	spellSchoolDamageEffect(aura, stats.SchoolIndexFrost, dmgMod, 0.0, false)

	spellSchoolResistanceEffect(aura, stats.SchoolIndexFire, resistance, 0.0, false)
	spellSchoolResistanceEffect(aura, stats.SchoolIndexFrost, resistance, 0.0, false)

	return aura
}

// ForeverCurseOfElementsRankAt is the highest rank of Forever's Curse of the Elements a
// warlock of this level knows, zero below 20.
func ForeverCurseOfElementsRankAt(level int32) int {
	return HighestRankAt(level, foreverCurseOfElementsLevel[:])
}

// ForeverCurseOfElementsAura is the given rank of Forever's curse, for the warlock's own cast.
func ForeverCurseOfElementsAura(target *Unit, rank int) *Aura {
	return foreverCurseOfElementsAura(target, rank)
}

// foreverCurseOfElementsAura is Forever's curse. It takes resistance and adds damage taken
// for every Magic school, Nature and Holy too, because Forever folded Curse of Shadow into it.
// wowhead lists its effects as "Mod Resistance (All)" and "Mod % Damage Taken (All)".
func foreverCurseOfElementsAura(target *Unit, rank int) *Aura {
	resistance := foreverCurseOfElementsResistance[rank]
	dmgMod := 1 + foreverCurseOfElementsDamage[rank]

	aura := target.GetOrRegisterAura(Aura{
		Label:    "Curse of Elements",
		ActionID: ActionID{SpellID: foreverCurseOfElementsSpellID[rank]},
		Duration: time.Minute * 5,
	})
	for _, school := range []stats.SchoolIndex{stats.SchoolIndexArcane, stats.SchoolIndexFire, stats.SchoolIndexFrost, stats.SchoolIndexHoly, stats.SchoolIndexNature, stats.SchoolIndexShadow} {
		spellSchoolDamageEffect(aura, school, dmgMod, 0.0, false)
	}
	// One effect takes the resistance off every school.
	spellSchoolResistanceEffect(aura, stats.SchoolIndexArcane, resistance, 0.0, false)

	return aura
}

func CurseOfShadowAura(target *Unit) *Aura {
	resistance := 75.0
	dmgMod := 1.1

	aura := target.GetOrRegisterAura(Aura{
		Label:    "Curse of Shadow",
		ActionID: ActionID{SpellID: 17937},
		Duration: time.Minute * 5,
	})
	spellSchoolDamageEffect(aura, stats.SchoolIndexArcane, dmgMod, 0.0, false)
	spellSchoolDamageEffect(aura, stats.SchoolIndexShadow, dmgMod, 0.0, false)

	spellSchoolResistanceEffect(aura, stats.SchoolIndexArcane, resistance, 0.0, false)
	spellSchoolResistanceEffect(aura, stats.SchoolIndexShadow, resistance, 0.0, false)

	return aura
}

func spellSchoolDamageEffect(aura *Aura, school stats.SchoolIndex, multiplier float64, extraPriority float64, exclusive bool) *ExclusiveEffect {
	return aura.NewExclusiveEffect("spellDamage"+strconv.Itoa(int(school)), exclusive, ExclusiveEffect{
		Priority: multiplier + extraPriority,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[school] *= multiplier
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[school] /= multiplier
		},
	})
}

func spellSchoolResistanceEffect(aura *Aura, school stats.SchoolIndex, amount float64, extraPriority float64, exclusive bool) *ExclusiveEffect {
	return aura.NewExclusiveEffect("resistance"+strconv.Itoa(int(school)), exclusive, ExclusiveEffect{
		Priority: amount + extraPriority,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			aura.Unit.AddResistancesDynamic(sim, -amount)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			aura.Unit.AddResistancesDynamic(sim, amount)
		},
	})
}

// GiftOfArthasAura: 8 more Physical damage taken. EV-0154: under Forever it lands before the
// target's armor, 8 times the share that gets through (a crit leaves 10.71 over twice the swing at a
// mean share of 0.655, against 10.48 for 8 doubled before armor).
func GiftOfArthasAura(target *Unit) *Aura {
	forever := target.Env != nil && target.Env.IsForever()
	return target.GetOrRegisterAura(Aura{
		Label:    "Gift of Arthas",
		ActionID: ActionID{SpellID: 11374},
		Duration: time.Minute * 3,
		OnGain: func(aura *Aura, sim *Simulation) {
			if forever {
				aura.Unit.PseudoStats.BonusPhysicalDamageTakenBeforeArmor += 8
				return
			}
			aura.Unit.PseudoStats.SchoolBonusDamageTaken[stats.SchoolIndexPhysical] += 8
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			if forever {
				aura.Unit.PseudoStats.BonusPhysicalDamageTakenBeforeArmor -= 8
				return
			}
			aura.Unit.PseudoStats.SchoolBonusDamageTaken[stats.SchoolIndexPhysical] -= 8
		},
	})
}

func MangleAura(target *Unit) *Aura {
	return bleedDamageAura(target, Aura{
		Label:    "Mangle",
		ActionID: ActionID{SpellID: 409828},
		Duration: time.Minute,
	}, 1.3)
}

// Bleed Damage Multiplier category
const BleedEffectCategory = "BleedDamage"

func bleedDamageAura(target *Unit, config Aura, multiplier float64) *Aura {
	aura := target.GetOrRegisterAura(config)
	aura.NewExclusiveEffect(BleedEffectCategory, true, ExclusiveEffect{
		Priority: multiplier,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.PseudoStats.BleedDamageTakenMultiplier *= multiplier
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.PseudoStats.BleedDamageTakenMultiplier /= multiplier
		},
	})
	return aura
}

const SpellFirePowerEffectCategory = "spellFirePowerdebuff"

func ImprovedScorchAura(target *Unit) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:     "Improved Scorch",
		ActionID:  ActionID{SpellID: 12873},
		Duration:  time.Second * 30,
		MaxStacks: 5,
		OnStacksChange: func(aura *Aura, sim *Simulation, oldStacks int32, newStacks int32) {
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexFire] /= 1 + .03*float64(oldStacks)
			aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexFire] *= 1 + .03*float64(newStacks)
		},
	})

	return aura
}

const SpellCritEffectCategory = "spellcritdebuff"

func WintersChillAura(target *Unit) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:     "Winter's Chill",
		ActionID:  ActionID{SpellID: 28593},
		Duration:  time.Second * 15,
		MaxStacks: 5,
		OnStacksChange: func(aura *Aura, sim *Simulation, oldStacks, newStacks int32) {
			aura.Unit.PseudoStats.SchoolCritTakenChance[stats.SchoolIndexFrost] -= 0.02 * float64(oldStacks)
			aura.Unit.PseudoStats.SchoolCritTakenChance[stats.SchoolIndexFrost] += 0.02 * float64(newStacks)
		},
	})

	// effect = aura.NewExclusiveEffect(SpellCritEffectCategory, true, ExclusiveEffect{
	// 	Priority: 0,
	// 	OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
	// 		ee.Aura.Unit.PseudoStats.BonusSpellCritRatingTaken += ee.Priority * CritRatingPerCritChance
	// 	},
	// 	OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
	// 		ee.Aura.Unit.PseudoStats.BonusSpellCritRatingTaken -= ee.Priority * CritRatingPerCritChance
	// 	},
	// })
	return aura
}

var majorArmorReductionEffectCategory = "MajorArmorReduction"
var minorArmorReductionEffectCategory = "MinorArmorReduction"

// scheduleSunderRamp gives a raid's Sunder Armor as it builds up (docs/raid_sim.md, Sunder Armor): every
// other warrior's pull Sunder lands one GCD in, and a warrior tank adds a stack each GCD from the pull
// until there are 5, then keeps it at 5. Without a tank the stacks fall off 30 s after the last one,
// unless the player's own Sunders refresh them.
func scheduleSunderRamp(aura *Aura, ramp *proto.SunderRamp) {
	const gcd = time.Millisecond * 1500
	addStack := func(sim *Simulation) {
		aura.Activate(sim)
		if aura.IsActive() {
			aura.AddStack(sim)
		}
	}
	aura.OnReset = func(aura *Aura, sim *Simulation) {
		aura.Duration = time.Second * 30
		if ramp.PullSunders > 0 {
			StartDelayedAction(sim, DelayedActionOptions{
				DoAt:     gcd,
				Priority: ActionPriorityDOT,
				OnAction: func(sim *Simulation) {
					for i := int32(0); i < ramp.PullSunders; i++ {
						addStack(sim)
					}
				},
			})
		}
		if ramp.Tank {
			StartPeriodicAction(sim, PeriodicActionOptions{
				Period:          gcd,
				NumTicks:        5,
				TickImmediately: true,
				Priority:        ActionPriorityDOT,
				OnAction: func(sim *Simulation) {
					if aura.IsActive() && aura.GetStacks() == aura.MaxStacks {
						aura.Duration = NeverExpires
						aura.Refresh(sim)
						return
					}
					addStack(sim)
					if aura.GetStacks() == aura.MaxStacks {
						aura.Duration = NeverExpires
						aura.Refresh(sim)
					}
				},
			})
		}
	}
}

func SunderArmorAura(target *Unit) *Aura {
	return sunderArmorAura(target, 450)
}

// SunderArmorAuraOfRank is a warrior's own Sunder Armor of a lower rank, which takes this much
// armor a stack.
func SunderArmorAuraOfRank(target *Unit, spellID int32, arpen float64) *Aura {
	aura := sunderArmorAura(target, arpen)
	aura.ActionID = ActionID{SpellID: spellID}
	return aura
}

// arpen is the armor each stack takes.
func sunderArmorAura(target *Unit, arpen float64) *Aura {
	var effect *ExclusiveEffect
	aura := target.GetOrRegisterAura(Aura{
		Label:     "Sunder Armor",
		ActionID:  ActionID{SpellID: 11597},
		Duration:  time.Second * 30,
		MaxStacks: 5,
		OnStacksChange: func(aura *Aura, sim *Simulation, oldStacks int32, newStacks int32) {
			effect.SetPriority(sim, arpen*float64(newStacks))
		},
	})

	effect = aura.NewExclusiveEffect(majorArmorReductionEffectCategory, true, ExclusiveEffect{
		Priority: 0,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			aura.Unit.AddStatDynamic(sim, stats.Armor, -ee.Priority)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			aura.Unit.AddStatDynamic(sim, stats.Armor, ee.Priority)
		},
	})

	return aura
}

func ExposeArmorAura(target *Unit, improvedEA int32) *Aura {
	// Forever's rank 5 gives 450 armor per point. Improved Expose Armor no longer
	// raises it, so the improved flavor is the same debuff.
	return exposeArmorAura(target, 2250)
}

func exposeArmorAura(target *Unit, arpen float64) *Aura {
	spellID := int32(11198)

	// The given debuff below the top rank has its own label: a rogue's own Expose Armor registers at
	// 2250 and sets its value per cast, so the two never meet under one label with two values.
	label := "ExposeArmor"
	if arpen != 2250 {
		label = fmt.Sprintf("ExposeArmor (%v)", arpen)
	}
	aura := target.GetOrRegisterAura(Aura{
		Label:    label,
		ActionID: ActionID{SpellID: spellID},
		Duration: time.Second * 30,
	})

	aura.NewExclusiveEffect(majorArmorReductionEffectCategory, true, ExclusiveEffect{
		Priority: arpen,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			aura.Unit.AddStatDynamic(sim, stats.Armor, -ee.Priority)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			aura.Unit.AddStatDynamic(sim, stats.Armor, ee.Priority)
		},
	})

	return aura
}

func CurseOfRecklessnessAura(target *Unit) *Aura {
	// Forever's curse takes 505 armor and no longer gives the target attack power. It also
	// doesn't stack with Faerie Fire any more, so the two share the minor armor effect and
	// only one of them counts.
	if target.Env.IsForever() {
		return foreverCurseOfRecklessnessAura(target, 505)
	}

	arpen := float64(640)
	ap := float64(90)

	aura := target.GetOrRegisterAura(Aura{
		Label:    "Curse of Recklessness",
		ActionID: ActionID{SpellID: 11717},
		Duration: time.Minute * 2,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.AddStatDynamic(sim, stats.Armor, -arpen)
			aura.Unit.AddStatDynamic(sim, stats.AttackPower, ap)
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.AddStatDynamic(sim, stats.Armor, arpen)
			aura.Unit.AddStatDynamic(sim, stats.AttackPower, -ap)
		},
	})
	return aura
}

// ForeverCurseOfRecklessnessAura is the curse at the rank a level has. A rank below the top has its own
// label, as Faerie Fire's does, so a low-level warlock's cast curse and the given one at the same level
// are one aura, and ranks never meet under one label.
func ForeverCurseOfRecklessnessAura(target *Unit, level int32) *Aura {
	return foreverCurseOfRecklessnessAura(target, foreverMinorArmor[HighestRankAt(level, foreverCurseOfRecklessnessLevel[:])])
}

func foreverCurseOfRecklessnessAura(target *Unit, arpen float64) *Aura {
	label := "Curse of Recklessness"
	if arpen != 505 {
		label = fmt.Sprintf("Curse of Recklessness (%v)", arpen)
	}
	aura := target.GetOrRegisterAura(Aura{
		Label:    label,
		ActionID: ActionID{SpellID: 11717},
		Duration: time.Minute * 2,
	})
	aura.NewExclusiveEffect(minorArmorReductionEffectCategory, true, ExclusiveEffect{
		Priority: arpen,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, -arpen)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, arpen)
		},
	})
	return aura
}

// Decreases the armor of the target by X for 40 sec.
// Improved: Your Faerie Fire and Faerie Fire (Feral) also increase the chance for all attacks to hit that target by 1% for 40 sec.
func FaerieFireAura(target *Unit) *Aura {
	return faerieFireAuraInternal(target, "Faerie Fire", 9907, 505)
}

func FaerieFireFeralAura(target *Unit) *Aura {
	return faerieFireAuraInternal(target, "Faerie Fire (Feral)", 17392, 505)
}

func faerieFireAuraInternal(target *Unit, label string, spellID int32, arPen float64) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    label,
		ActionID: ActionID{SpellID: spellID},
		Duration: time.Second * 40,
	})

	aura.NewExclusiveEffect(minorArmorReductionEffectCategory, true, ExclusiveEffect{
		Priority: arPen,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, -arPen)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, arPen)
		},
	})

	return aura
}

// ForeverFaerieFireAura is Faerie Fire at the rank a level knows. Below the top rank it's an aura of its
// own, so a druid's and a given one of other ranks don't share one.
func ForeverFaerieFireAura(target *Unit, level int32) *Aura {
	armor := foreverMinorArmor[HighestRankAt(level, foreverFaerieFireLevel[:])]
	label := "Faerie Fire"
	if armor != 505 {
		label = fmt.Sprintf("Faerie Fire (%v)", armor)
	}
	return faerieFireAuraInternal(target, label, 9907, armor)
}

// ForeverDustCloudAura is a Tallstrider's Dust Cloud on an enemy for 30 sec (client 70532, rank 5
// 1265904: 505 armor at 60), in the minor armor slot with Faerie Fire and Curse of Recklessness, so
// only the strongest of them counts.
func ForeverDustCloudAura(target *Unit, spellID int32, armor float64) *Aura {
	label := "Dust Cloud"
	if armor != 505 {
		label = fmt.Sprintf("Dust Cloud (%v)", armor)
	}
	aura := target.GetOrRegisterAura(Aura{
		Label:    label,
		ActionID: ActionID{SpellID: spellID},
		Duration: time.Second * 30,
	})
	aura.NewExclusiveEffect(minorArmorReductionEffectCategory, true, ExclusiveEffect{
		Priority: armor,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, -armor)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatDynamic(sim, stats.Armor, armor)
		},
	})
	return aura
}

func CurseOfWeaknessAura(target *Unit, points int32) *Aura {
	modDmgReduction := -31.0

	modDmgReduction *= []float64{1, 1.06, 1.13, 1.20}[points]
	modDmgReduction = math.Floor(modDmgReduction)

	return curseOfWeaknessAuraInternal(target, "Curse of Weakness"+strconv.Itoa(int(points)), 11708, modDmgReduction)
}

// Forever's Curse of Weakness ranks (client 70338). Improved Curse of Weakness is gone.
var foreverCurseOfWeaknessLevel = [...]int{0, 4, 12, 22, 32, 42, 52}
var foreverCurseOfWeaknessSpellID = [...]int32{0, 702, 1108, 6205, 7646, 11707, 11708}
var foreverCurseOfWeakness = [...]float64{0, 4, 7, 12, 18, 26, 37}

func curseOfWeaknessAuraInternal(target *Unit, label string, spellID int32, modDmgReduction float64) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    label,
		ActionID: ActionID{SpellID: spellID},
		Duration: time.Minute * 2,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.BonusPhysicalDamage += modDmgReduction
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.PseudoStats.BonusPhysicalDamage -= modDmgReduction
		},
	})
	return aura
}

const HuntersMarkAuraTag = "HuntersMark"

// ForeverHuntersMarkRank4 is Hunter's Mark rank 4's ranged attack power under Forever: 90 since
// Blizzard 2026-12-04 class tuning (t/2438971), live Dec 4 ("90 Ranged Attack Power at max rank (was
// 143)"; client 71309 doesn't bake it, hotfix push 114597 does). It retires the 2026-10-23 ruling that took the 2026-10-21
// server hotfix's 143 (before it the sim had 140 by report assumption hunter_tsa_hm_rank, and client
// 70532 still read 71).
const ForeverHuntersMarkRank4 = 90

func HuntersMarkAura(target *Unit, points int32) *Aura {
	return huntersMarkAura(target, 110.0*(1+0.03*float64(points)))
}

// ForeverHuntersMarkAura is the mark a level's hunter casts under Forever, the same one the raid
// debuff gives (standards 23: a hunter on Hunter's Mark duty casts it with the debuff off).
func ForeverHuntersMarkAura(target *Unit, level int32) *Aura {
	bonus := bestLearnedRank(level, foreverHuntersMarkLevel[:], foreverHuntersMark[:])
	if level >= 60 {
		bonus = Assume("hunter_hm60", bonus)
	}
	return huntersMarkAura(target, bonus)
}

// bonus is the ranged attack power every attacker gains against the target.
func huntersMarkAura(target *Unit, bonus float64) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    "HuntersMark-" + strconv.Itoa(int(bonus)),
		Tag:      HuntersMarkAuraTag,
		ActionID: ActionID{SpellID: 14325},
		Duration: time.Minute * 2,
	})

	aura.NewExclusiveEffect("HuntersMark", true, ExclusiveEffect{
		Priority: bonus,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			for _, unit := range sim.Environment.Raid.AllUnits {
				if rangedAttackTable := unit.AttackTables[target.UnitIndex][proto.CastType_CastTypeRanged]; rangedAttackTable != nil {
					rangedAttackTable.BonusAttackPowerTaken += bonus
				}
			}
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			for _, unit := range sim.Environment.Raid.AllUnits {
				if rangedAttackTable := unit.AttackTables[target.UnitIndex][proto.CastType_CastTypeRanged]; rangedAttackTable != nil {
					rangedAttackTable.BonusAttackPowerTaken -= bonus
				}
			}
		},
	})

	return aura
}

func ExposeWeaknessAura(target *Unit) *Aura {
	bonus := 450.0

	aura := target.GetOrRegisterAura(Aura{
		ActionID: ActionID{SpellID: 23577},
		Label:    "Expose Weakness",
		Duration: time.Second * 7,
		OnGain: func(aura *Aura, sim *Simulation) {
			for _, unit := range sim.Environment.Raid.AllUnits {
				if rangedAttackTable := unit.AttackTables[target.UnitIndex][proto.CastType_CastTypeRanged]; rangedAttackTable != nil {
					rangedAttackTable.BonusAttackPowerTaken += bonus
				}
			}
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			for _, unit := range sim.Environment.Raid.AllUnits {
				if rangedAttackTable := unit.AttackTables[target.UnitIndex][proto.CastType_CastTypeRanged]; rangedAttackTable != nil {
					rangedAttackTable.BonusAttackPowerTaken -= bonus
				}
			}
		},
	})

	return aura
}

func DemoralizingRoarAura(target *Unit, points int32) *Aura {
	baseAPReduction := 138.0

	aura := target.GetOrRegisterAura(Aura{
		Label:    "DemoralizingRoar-" + strconv.Itoa(int(points)),
		ActionID: ActionID{SpellID: 9898},
		Duration: time.Second * 30,
	})
	apReductionEffect(aura, math.Floor(baseAPReduction*(1+0.08*float64(points))))
	return aura
}

const DemoralizingShoutRanks = 5

var DemoralizingShoutSpellId = [DemoralizingShoutRanks + 1]int32{0, 1160, 6190, 11554, 11555, 11556}
var DemoralizingShoutBaseAP = [DemoralizingShoutRanks + 1]float64{0, 45, 56, 76, 111, 146}
var DemoralizingShoutLevel = [DemoralizingShoutRanks + 1]int{0, 14, 24, 34, 44, 54}

func DemoralizingShoutAura(target *Unit, boomingVoicePts int32, impDemoShoutPts int32) *Aura {
	rank := int32(5)
	spellId := DemoralizingShoutSpellId[rank]
	baseAPReduction := DemoralizingShoutBaseAP[rank]

	aura := target.GetOrRegisterAura(Aura{
		Label:    "DemoralizingShout-" + strconv.Itoa(int(impDemoShoutPts)),
		ActionID: ActionID{SpellID: spellId},
		Duration: time.Duration(float64(time.Second*30) * (1 + 0.1*float64(boomingVoicePts))),
	})
	apReductionEffect(aura, math.Floor(baseAPReduction*(1+0.08*float64(impDemoShoutPts))))
	return aura
}

// foreverDemoralizingRanks holds Forever's ranks of Demoralizing Shout or Roar (client 70338).
// Each rank grows a little a level from the level it's learned, for 10 levels, and the
// server drops the fraction.
type foreverDemoralizingRanks struct {
	level    [6]int
	spellID  [6]int32
	base     [6]float64
	perLevel [6]float64
}

func (r *foreverDemoralizingRanks) at(level int32) (int, float64) {
	rank := HighestRankAt(level, r.level[:])
	if rank == 0 {
		return 0, 0
	}
	learned := int32(r.level[rank])
	return rank, math.Floor(r.base[rank] + r.perLevel[rank]*float64(min(level, learned+10)-learned))
}

// Rank 5 of Demoralizing Shout takes 204 attack power at 60 and rank 2 85 at 30. Improved
// Demoralizing Shout is gone.
var foreverDemoralizingShout = foreverDemoralizingRanks{
	level:    [6]int{0, 14, 24, 34, 44, 54},
	spellID:  [6]int32{0, 1160, 6190, 11554, 11555, 11556},
	base:     [6]float64{0, 49, 77, 98, 147, 196},
	perLevel: [6]float64{0, 1.4, 1.4, 1.4, 1.4, 1.4},
}

// Every rank of Forever's Demoralizing Shout lasts 45 sec (client 70425, spell 11556).
const foreverDemoralizingShoutDuration = time.Second * 45

// ForeverDemoralizingShoutAura is a warrior's own Demoralizing Shout on the target under Forever,
// the highest rank at the warrior's level.
func ForeverDemoralizingShoutAura(target *Unit, level int32) *Aura {
	rank, reduction := foreverDemoralizingShout.at(level)
	return foreverDemoralizingAura(target, "DemoralizingShout-Forever", foreverDemoralizingShout.spellID[rank], foreverDemoralizingShoutDuration, reduction)
}

// ForeverDemoralizingRoarAura is a bear's own Demoralizing Roar on the target under Forever, the
// highest rank at the druid's level, for 30 sec.
func ForeverDemoralizingRoarAura(target *Unit, level int32) *Aura {
	rank, reduction := foreverDemoralizingRoar.at(level)
	return foreverDemoralizingAura(target, "DemoralizingRoar-Forever", foreverDemoralizingRoar.spellID[rank], time.Second*30, reduction)
}

// Rank 5 of Demoralizing Roar takes 204 attack power at 60 and rank 2 88 at 30. Feral
// Aggression is gone.
var foreverDemoralizingRoar = foreverDemoralizingRanks{
	level:    [6]int{0, 10, 20, 32, 42, 52},
	spellID:  [6]int32{0, 99, 1735, 9490, 9747, 9898},
	base:     [6]float64{0, 46, 74, 95, 144, 193},
	perLevel: [6]float64{0, 1, 1.4, 1, 1.4, 1.4},
}

// ForeverDemoralizingScreechAura is a Carrion Bird's Demoralizing Screech rank 4 (client 24579; skill
// line 213, the one family that learns it under Forever) on an enemy for 30 sec, in the same attack
// power reduction slot as Demoralizing Shout and Roar.
func ForeverDemoralizingScreechAura(target *Unit, apReduction float64) *Aura {
	return foreverDemoralizingAura(target, "Demoralizing Screech", 24579, time.Second*30, apReduction)
}

func foreverDemoralizingAura(target *Unit, label string, spellID int32, duration time.Duration, apReduction float64) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    label,
		ActionID: ActionID{SpellID: spellID},
		Duration: duration,
	})
	apReductionEffect(aura, apReduction)
	return aura
}

// Forever's Thunder Clap ranks (client 70338).
var foreverThunderClapLevel = [...]int{0, 6, 18, 28, 38, 48, 58}
var foreverThunderClapSpellID = [...]int32{0, 6343, 8198, 8204, 8205, 11580, 11581}

func VindicationAura(target *Unit, points int32, _ int32) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    "Vindication",
		ActionID: ActionID{SpellID: 26016},
		Duration: time.Second * 10,
	})
	return aura
}

func apReductionEffect(aura *Aura, apReduction float64) *ExclusiveEffect {
	statReduction := stats.Stats{stats.AttackPower: -apReduction}
	return aura.NewExclusiveEffect("APReduction", false, ExclusiveEffect{
		Priority: apReduction,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatsDynamic(sim, statReduction)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.AddStatsDynamic(sim, statReduction.Invert())
		},
	})
}

func ThunderClapAura(target *Unit, spellID int32, atkSpeedReductionPercent int32) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    "ThunderClap-" + strconv.Itoa(int(atkSpeedReductionPercent)),
		ActionID: ActionID{SpellID: spellID},
		Duration: time.Second * 30,
	})
	AtkSpeedReductionEffect(aura, 1+0.01*float64(atkSpeedReductionPercent))
	return aura
}

func ThunderfuryASAura(target *Unit) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    "Thunderfury",
		ActionID: ActionID{SpellID: 21992},
		Duration: time.Second * 12,
	})
	AtkSpeedReductionEffect(aura, 1.2)
	return aura
}

func AtkSpeedReductionEffect(aura *Aura, speedMultiplier float64) *ExclusiveEffect {
	return aura.NewExclusiveEffect("AtkSpdReduction", false, ExclusiveEffect{
		Priority: speedMultiplier,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.MultiplyAttackSpeed(sim, 1/speedMultiplier)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.MultiplyAttackSpeed(sim, speedMultiplier)
		},
	})
}

func InsectSwarmAura(target *Unit) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    "InsectSwarmMiss",
		ActionID: ActionID{SpellID: 24977},
		Duration: time.Second * 12,
	})
	increasedMissEffect(aura, 0.02)
	return aura
}

// PoisonDebuffTag marks a debuff of the Poison dispel type: the dots of SpellFlagPoison spells (dot.go)
// and the poisons that aren't dots (Wound Poison, Scorpid Sting, cast or given). Under Forever a rogue's
// Mutilate does 50% more to a target with any poison on it, from anyone: another rogue's poison or a
// hunter's Serpent Sting counts, not only the rogue's own (user ruling 2026-12-23, Forever's Warcraft
// Logs: of the Mutilates with the rogue's own Deadly Poison down, 123 hit poisoned and none clean under
// a hunter's Serpent Sting alone, 7 and none under another rogue's poison alone, 5 and 378 under
// neither).
const PoisonDebuffTag = "Poison"

// GivenSerpentStingAura is a hunter's Serpent Sting from the settings (Debuffs.serpent_sting). It
// deals no damage here: it is only there to make the target poisoned (PoisonDebuffTag).
func GivenSerpentStingAura(target *Unit) *Aura {
	return target.GetOrRegisterAura(Aura{
		Label:    "Serpent Sting (given)",
		Tag:      PoisonDebuffTag,
		ActionID: ActionID{SpellID: 25295},
		Duration: time.Second * 15,
	})
}

// ScorpidStingAura is the given Scorpid Sting (Debuffs.scorpid_sting). It is a poison (SpellCategories
// DispelType 4), so under Forever a rogue's Mutilate counts it, as it counts the one a hunter casts
// (user ruling 2026-12-23). The UI keeps this debuff off (normalizeDebuffs, a defensive debuff), so
// there it changes nothing; the report's presets carry it on.
func ScorpidStingAura(target *Unit) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    "Scorpid Sting",
		Tag:      PoisonDebuffTag,
		ActionID: ActionID{SpellID: 3043},
		Duration: time.Second * 20,
	})
	return aura
}

// ForeverScorpidStingAura is the Scorpid Sting a hunter casts under Forever (standards 23: a hunter
// on Scorpid Sting duty casts it with the raid's debuff off): 2% off the target's chance to hit, in
// the slot it shares with Insect Swarm. Its length is the hunter's (Improved Stings adds to it). It
// is a poison (SpellCategories DispelType 4), so a rogue's Mutilate counts it, as it counts the given
// Scorpid Sting (ScorpidStingAura).
func ForeverScorpidStingAura(target *Unit, duration time.Duration) *Aura {
	aura := target.GetOrRegisterAura(Aura{
		Label:    "Scorpid Sting (cast)",
		Tag:      PoisonDebuffTag,
		ActionID: ActionID{SpellID: 3043},
		Duration: duration,
	})
	increasedMissEffect(aura, 0.02)
	return aura
}

func increasedMissEffect(aura *Aura, increasedMissChance float64) *ExclusiveEffect {
	return aura.NewExclusiveEffect("IncreasedMiss", false, ExclusiveEffect{
		Priority: increasedMissChance,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.PseudoStats.IncreasedMissChance += increasedMissChance
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.PseudoStats.IncreasedMissChance -= increasedMissChance
		},
	})
}

func CrystalYieldAura(target *Unit) *Aura {
	return target.GetOrRegisterAura(Aura{
		Label:    "Crystal Yield",
		ActionID: ActionID{SpellID: 15235},
		Duration: 2 * time.Minute,
		OnGain: func(aura *Aura, sim *Simulation) {
			aura.Unit.stats[stats.Armor] -= 200
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			aura.Unit.stats[stats.Armor] += 200
		},
	})
}
