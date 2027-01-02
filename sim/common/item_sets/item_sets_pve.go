package item_sets

import (
	"slices"
	"time"

	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

///////////////////////////////////////////////////////////////////////////
//                                 Cloth
///////////////////////////////////////////////////////////////////////////

// Necropile Raiment's pieces carry client set 122. Forever's rows for it (client 1.60.1.71619,
// ItemSetSpell): 0.5% hit (1299734, 5 melee, ranged and spell hit rating) at 2 pieces, Necropile
// Drain (1299737) at 3, +5 all resistances (18676) at 4 and +23 spell damage and healing (14047) at
// 5, as wowsims/forever has them. Classic gave Stamina, Intellect and 15 resistances.
var ItemSetNecropileRaiment = core.NewItemSet(core.ItemSet{
	Name: "Necropile Raiment",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// +5 Stamina.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Stamina, 5)
		},
		// +5 Intellect.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Intellect, 5)
		},
		// +15 All Resistances.
		4: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddResistances(15)
		},
		// Increases damage and healing done by magical spells and effects by up to 23.
		5: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.SpellPower, 23)
		},
	}, map[int32]core.ApplyEffect{
		// 1299734: +0.5% hit with melee and ranged attacks and with spells.
		2: core.SetBonusStats(stats.Stats{stats.MeleeHit: 0.5, stats.SpellHit: 0.5}),
		// 1299737: Necropile Drain.
		3: func(agent core.Agent) {
			foreverNecropileDrain(agent.GetCharacter())
		},
		// 18676: +5 all resistances.
		4: func(agent core.Agent) {
			agent.GetCharacter().AddResistances(5)
		},
		// 14047: +23 spell damage and healing.
		5: core.SetBonusStats(stats.Stats{stats.SpellPower: 23}),
	}),
})

// Ironweave Battlesuit's pieces carry client set 520. Forever's rows for it (client 1.60.1.71619,
// ItemSetSpell): +200 armor (14803) at 2 pieces, 5 spell penetration (26283) at 3, a 10% chance to
// resist Silence and Interrupt effects (27733) at 4, +23 spell damage and healing (14047) at 5 and 15%
// less damage taken while stunned (1302374) at 6, as wowsims/forever has them. Classic gave the
// resistance at 4 and the armor at 8.
var ItemSetIronweaveBattlesuit = core.NewItemSet(core.ItemSet{
	Name: "Ironweave Battlesuit",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// Increases your chance to resist Silence and Interrupt effects by 10%.
		4: func(agent core.Agent) {
			// Nothing to do
		},
		// +200 Armor.
		8: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Armor, 200)
		},
	}, map[int32]core.ApplyEffect{
		// 14803: +200 armor.
		2: core.SetBonusStats(stats.Stats{stats.BonusArmor: 200}),
		// 26283: reduces the magical resistances of your spell targets by 5.
		3: core.SetBonusStats(stats.Stats{stats.SpellPenetration: 5}),
		// 27733: resists Silence and Interrupt effects: not simmed, a boss fight casts none.
		4: func(agent core.Agent) {},
		// 14047: +23 spell damage and healing.
		5: core.SetBonusStats(stats.Stats{stats.SpellPower: 23}),
		// 1302374: 15% less damage taken while stunned: not simmed, the sim stuns no player.
		6: func(agent core.Agent) {},
	}),
})

// The Postmaster's pieces carry client set 81. Forever's rows for it (client 1.60.1.71619,
// ItemSetSpell): 8% run speed (1302376) at 2 pieces, +23 spell damage and healing (14047) at 3, Return
// to Sender (1302380: below 25% health, reflects the next spell cast on you within 6 sec, once in 3
// min) at 4 and 1% hit (432639, melee and spell) at 5, as wowsims/forever has them. Classic gave
// armor, resistances, 12 spell power and Intellect.
var ItemSetThePostmaster = core.NewItemSet(core.ItemSet{
	Name: "The Postmaster",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// +50 Armor.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Armor, 50)
		},
		// +10 Fire Resistance.
		// +10 Arcane Resistance.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.ArcaneResistance, 10)
			character.AddStat(stats.FireResistance, 10)
		},
		// Increases damage and healing done by magical spells and effects by up to 12.
		4: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.SpellPower, 12)
		},
		// Increases run speed by 5%.
		// +10 Intellect.
		5: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Intellect, 10)
		},
	}, map[int32]core.ApplyEffect{
		// 1302376: 8% run speed: not simmed.
		2: func(agent core.Agent) {},
		// 14047: +23 spell damage and healing.
		3: core.SetBonusStats(stats.Stats{stats.SpellPower: 23}),
		// 1302380: Return to Sender: not simmed, no boss spell is reflected.
		4: func(agent core.Agent) {},
		// 432639: +1% hit with melee attacks and with spells.
		5: core.SetBonusStats(stats.Stats{stats.MeleeHit: 1, stats.SpellHit: 1}),
	}),
})

///////////////////////////////////////////////////////////////////////////
//                                 Leather
///////////////////////////////////////////////////////////////////////////

// Embrace of the Viper uses the Forever set bonuses (Wailing Caverns leather set).
//
// Classic gave it Defense, resistances and a small Intellect bonus. The Forever
// beta reworked it into a leveling DPS set. The 4 piece heal when below 25%
// health and the 5 piece Dream Venom stun (1 sec, bosses are immune) do not
// change damage, so we only model the stat bonuses.
var ItemSetEmbraceOfTheViper = core.NewItemSet(core.ItemSet{
	Name: "Embrace of the Viper",
	Bonuses: map[int32]core.ApplyEffect{
		// +10 Intellect.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Intellect, 10)
		},
		// +10 Attack Power (9140: melee and ranged).
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.AttackPower, 10)
			character.AddStat(stats.RangedAttackPower, 10)
		},
	},
})

// Defias Leather uses the Forever set bonuses (the Deadmines leather set).
//
// Classic gave it Stamina, Defense and a dodge bonus. Forever made it a rogue set, with
// Attack Power against Humanoids, a bleed when striking from behind and a point of
// Dagger skill.
var ItemSetDefiasLeather = core.NewItemSet(core.ItemSet{
	Name: "Defias Leather",
	Bonuses: map[int32]core.ApplyEffect{
		// +5 Arcane Resistance.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.ArcaneResistance, 5)
		},
		// +15 Attack Power against Humanoids.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			humanoids := core.FilterSlice(character.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
				return unit.MobType == proto.MobType_MobTypeHumanoid
			})
			core.MakePermanent(character.RegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 1292025},
				Label:    "Humanoid Slaying 15",
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					for _, target := range humanoids {
						for _, at := range character.AttackTables[target.UnitIndex] {
							at.BonusAttackPowerTaken += 15
						}
					}
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					for _, target := range humanoids {
						for _, at := range character.AttackTables[target.UnitIndex] {
							at.BonusAttackPowerTaken -= 15
						}
					}
				},
			}))
		},
		// Grants your melee attacks a 5% chance when striking from behind to hit a vital
		// point, causing the target to Bleed for 68 to 83 Physical damage over 5 sec.
		//
		// The tooltip does not say how the bleed ticks, we assume once a second. A new
		// proc starts the bleed over with a fresh roll.
		4: func(agent core.Agent) {
			character := agent.GetCharacter()
			bleed := character.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: 1292028},
				SpellSchool:      core.SpellSchoolPhysical,
				DefenseType:      core.DefenseTypeMelee,
				ProcMask:         core.ProcMaskEmpty,
				Flags:            core.SpellFlagPureDot | core.SpellFlagNoOnCastComplete,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				Dot: core.DotConfig{
					Aura: core.Aura{
						Label: "Devious Strike",
					},
					NumberOfTicks: 5,
					TickLength:    time.Second,
					OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
						dot.Snapshot(target, sim.Roll(67.5, 82.5)/5, false)
					},
					OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
						dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
					},
				},
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.Dot(target).Apply(sim)
				},
			})
			core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
				ActionID:   core.ActionID{SpellID: 1292028},
				Name:       "Devious Strike Trigger",
				Callback:   core.CallbackOnSpellHitDealt,
				Outcome:    core.OutcomeLanded,
				ProcMask:   core.ProcMaskMelee,
				ProcChance: 0.05,
				Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
					if !character.PseudoStats.InFrontOfTarget {
						bleed.Cast(sim, result.Target)
					}
				},
			})
		},
		// Increased Daggers +1.
		5: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.PseudoStats.DaggersSkill += 1
		},
	},
})

// Cadaverous Garb's pieces carry client set 121. Forever's rows for it (client 1.60.1.71619,
// ItemSetSpell): +10 attack power (9140) and 10% shorter snares and roots (1292546, not simmed) at 3
// pieces, +5 all resistances (18676) at 4 and 2% hit (460230, melee and spell) at 5, as
// wowsims/forever has them. Classic gave Defense at 2 and 15 resistances.
var ItemSetCadaverousGarb = core.NewItemSet(core.ItemSet{
	Name: "Cadaverous Garb",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// Increased Defense +3.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Defense, 3)
		},
		// +10 Attack Power.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.AttackPower, 10)
			character.AddStat(stats.RangedAttackPower, 10)
		},
		// +15 All Resistances.
		4: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddResistances(15)
		},
		// Improves your chance to hit by 2%.
		5: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.MeleeHit, 2)
		},
	}, map[int32]core.ApplyEffect{
		// 9140: +10 attack power.
		3: core.SetBonusStats(stats.Stats{stats.AttackPower: 10, stats.RangedAttackPower: 10}),
		// 18676: +5 all resistances.
		4: func(agent core.Agent) {
			agent.GetCharacter().AddResistances(5)
		},
		// 460230: +2% hit with melee attacks and with spells.
		5: core.SetBonusStats(stats.Stats{stats.MeleeHit: 2, stats.SpellHit: 2}),
	}),
})

///////////////////////////////////////////////////////////////////////////
//                                 Mail
///////////////////////////////////////////////////////////////////////////

// Bloodmail Regalia's pieces carry client set 123. Forever's rows for it differ from Classic's
// (client 1.60.1.71309, ItemSetSpell): +10 attack power (9140) at 2 pieces, the bleed (1299740) at 3,
// +5 all resistances (18676) at 4 and "Increased Critical 1.5 - All" (1299738, 21 melee, ranged and
// spell crit rating, 1.5%) at 5. Classic's rows (Defense at 2, attack power at 3, 15 resistances
// at 4, parry at 5) are what the client's set 1788 still has, and that set's pieces aren't in the game.
var ItemSetBloodmailRegalia = core.NewItemSet(core.ItemSet{
	Name: "Bloodmail Regalia",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// Increased Defense +3.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Defense, 3)
		},
		// +10 Attack Power.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.AttackPower, 10)
			character.AddStat(stats.RangedAttackPower, 10)
		},
		// +15 All Resistances.
		4: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddResistances(15)
		},
		// Increases your chance to parry an attack by 1%.
		5: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Parry, 1)
		},
	}, map[int32]core.ApplyEffect{
		// 9140: +10 attack power.
		2: core.SetBonusStats(stats.Stats{stats.AttackPower: 10, stats.RangedAttackPower: 10}),
		// 1299740: the Bloodmail bleed.
		3: func(agent core.Agent) {
			foreverBloodmailBleed(agent.GetCharacter())
		},
		// 18676: +5 all resistances.
		4: func(agent core.Agent) {
			agent.GetCharacter().AddResistances(5)
		},
		// 1299738: +1.5% crit with melee and ranged attacks and with spells.
		5: core.SetBonusStats(stats.Stats{
			stats.MeleeCrit: 1.5 * core.CritRatingPerCritChance,
			stats.SpellCrit: 1.5 * core.SpellCritRatingPerCritChance,
		}),
	}),
})

///////////////////////////////////////////////////////////////////////////
//                                 Plate
///////////////////////////////////////////////////////////////////////////

// Deathbone Guardian's pieces carry client set 124. Forever's rows for it (client 1.60.1.71619,
// ItemSetSpell): Defense +3 (7516) at 2 pieces, Deathbone Surge (1299743) at 3, +5 all resistances
// (18676) at 4 and 2% expertise (1213289) at 5, as wowsims/forever has them. Classic gave 50 armor
// at 3, 15 resistances and parry at 5.
var ItemSetDeathboneGuardian = core.NewItemSet(core.ItemSet{
	Name: "Deathbone Guardian",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// Increased Defense +3.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Defense, 3)
		},
		// +50 Armor.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Armor, 50)
		},
		// +15 All Resistances.
		4: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddResistances(15)
		},
		// Increases your chance to parry an attack by 1%
		5: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Parry, 1)
		},
	}, map[int32]core.ApplyEffect{
		// 7516: Increased Defense +3.
		2: core.SetBonusStats(stats.Stats{stats.Defense: 3}),
		// 1299743: Deathbone Surge.
		3: func(agent core.Agent) {
			foreverDeathboneSurge(agent.GetCharacter())
		},
		// 18676: +5 all resistances.
		4: func(agent core.Agent) {
			agent.GetCharacter().AddResistances(5)
		},
		// 1213289: reduces the chance for your attacks to be dodged or parried by 2%.
		5: core.SetBonusStats(stats.Stats{stats.Expertise: 2 * core.ExpertiseRatingPerExpertiseChance}),
	}),
})

///////////////////////////////////////////////////////////////////////////
//                                 Other
///////////////////////////////////////////////////////////////////////////

var ItemSetSpidersKiss = core.NewItemSet(core.ItemSet{
	Name: "Spider's Kiss",
	Bonuses: map[int32]core.ApplyEffect{
		// Chance on Hit: Immobilizes the target and lowers their armor by 100 for 10 sec.
		// Unsure about exlusive effects with this aura also looks like it might be lowering the characters armor instead of the enemy?
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			procAura := character.NewTemporaryStatsAura("Spider's Kiss", core.ActionID{SpellID: 17333}, stats.Stats{stats.Armor: -100}, time.Second*10)
			core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
				ActionID:   core.ActionID{SpellID: 17333},
				Name:       "Spider's Kiss",
				Callback:   core.CallbackOnSpellHitDealt,
				Outcome:    core.OutcomeLanded,
				ProcMask:   core.ProcMaskMelee,
				ProcChance: 0.05,
				Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
					procAura.Activate(sim)
				},
			})
		},
	},
})

var ItemSetDalRendsArms = core.NewItemSet(core.ItemSet{
	Name: "Dal'Rend's Arms",
	Bonuses: map[int32]core.ApplyEffect{
		// +50 Attack Power.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.AttackPower, 50)
			character.AddStat(stats.RangedAttackPower, 50)
		},
	},
})

// Shard of the Gods is Classic's set 241 (Shard of the Scale and Shard of the Flame). Forever's client
// names set 241 Scale of the Gods, with Shard of the Scale (17064) and the new trinket Bark of the Scale
// (278476), so under Forever ItemSetScaleOfTheGods below carries it by ID.
var ItemSetShardOfTheGods = core.NewItemSet(core.ItemSet{
	Name: "Shard of the Gods",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// +10 All Resistances.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddResistances(15)
		},
	}, nil),
})

// ItemSetScaleOfTheGods is Forever's set 241 (client 1.60.1.71346 ItemSet and ItemSetSpell): two
// 2-piece bonuses, Increased All Resist 10 (18681) and Increase Spell Dam Dragonkin 53 (1308237, aura
// 180 at 53 on creature type mask 2: Dragonkin). Bark of the Scale's own equip only heals on a Dragonkin
// kill. The item database still puts Classic's Shard of the Flame (17082) in set 241, which Forever's
// ItemSet table doesn't list.
var ItemSetScaleOfTheGods = core.NewItemSet(core.ItemSet{
	ID:   241,
	Name: "Scale of the Gods",
	Bonuses: core.RulesetSetBonuses(nil, map[int32]core.ApplyEffect{
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddResistances(10)
			mobTypeSpellDamage(character, "Scale of the Gods", proto.MobType_MobTypeDragonkin, 53)
		},
	}),
})

// callOfEskhandar calls forth Eskhandar for 2 min on a proc of the 4-piece bonus.
func callOfEskhandar(character *core.Character, trigger core.ProcTrigger) {
	trigger.Name = "Call of Eskhandar Trigger"
	trigger.Callback = core.CallbackOnSpellHitDealt
	trigger.Outcome = core.OutcomeLanded
	trigger.Handler = func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		for _, petAgent := range character.PetAgents {
			if eskhandar, ok := petAgent.(*guardians.Eskhandar); ok {
				eskhandar.EnableWithTimeout(sim, eskhandar, time.Minute*2)
				break
			}
		}
	}
	core.MakeProcTriggerAura(&character.Unit, trigger)
}

// Spirit of Eskhandar, set 261. Forever's client 1.60.1.71346 gives it a 2-piece (Humanoid Slaying 30,
// 1298478: aura 102 and 131 at 30 on creature mask 64, melee and ranged attack power against Humanoids)
// and a 3-piece (Spirit of Eskhandar, 1314828: aura 290 at 1, "Improves your chance to get a critical
// strike by 1%. This effect is doubled at Night."), and its 4-piece (Call of Eskhandar, 22648) reads
// "on a melee hit" with SpellAuraOptions 133395: 1% chance, 120 sec proc cooldown, proc type 4 (melee
// auto attacks).
var ItemSetSpiritOfEskhandar = core.NewItemSet(core.ItemSet{
	Name: "Spirit of Eskhandar",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// 1% chance on a melee hit to call forth the spirit of Eskhandar to protect you in battle for 2 min.
		4: func(agent core.Agent) {
			callOfEskhandar(agent.GetCharacter(), core.ProcTrigger{
				ProcMask:   core.ProcMaskMelee,
				ProcChance: 1,
				ICD:        time.Minute * 1,
			})
		},
	}, map[int32]core.ApplyEffect{
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			mobTypeAttackPower(character, "Spirit of Eskhandar", proto.MobType_MobTypeHumanoid, 30)
		},
		// The sim has no time of day, so it takes the day value (open question in the update ledger).
		3: func(agent core.Agent) {
			agent.GetCharacter().AddStats(stats.Stats{
				stats.MeleeCrit: 1 * core.CritRatingPerCritChance,
				stats.SpellCrit: 1 * core.CritRatingPerCritChance,
			})
		},
		4: func(agent core.Agent) {
			callOfEskhandar(agent.GetCharacter(), core.ProcTrigger{
				ProcMask:   core.ProcMaskMeleeWhiteHit,
				ProcChance: 0.01,
				ICD:        time.Minute * 2,
			})
		},
	}),
})

// mobTypeAttackPower gives melee and ranged attack power against one creature type, for the whole fight.
func mobTypeAttackPower(character *core.Character, label string, mobType proto.MobType, bonus float64) {
	targets := core.FilterSlice(character.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
		return unit.MobType == mobType
	})
	core.MakePermanent(character.RegisterAura(core.Aura{
		Label: label + " Attack Power",
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusAttackPowerTaken += bonus
				}
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusAttackPowerTaken -= bonus
				}
			}
		},
	}))
}

// mobTypeSpellDamage gives spell damage against one creature type, for the whole fight.
func mobTypeSpellDamage(character *core.Character, label string, mobType proto.MobType, bonus float64) {
	targets := core.FilterSlice(character.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
		return unit.MobType == mobType
	})
	core.MakePermanent(character.RegisterAura(core.Aura{
		Label: label + " Spell Damage",
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusSpellDamageTaken += bonus
				}
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range character.AttackTables[target.UnitIndex] {
					at.BonusSpellDamageTaken -= bonus
				}
			}
		},
	}))
}

var ItemSetMajorMojoInfusion = core.NewItemSet(core.ItemSet{
	Name: "Major Mojo Infusion",
	Bonuses: map[int32]core.ApplyEffect{
		// +30 Attack Power.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStats(stats.Stats{
				stats.AttackPower:       30,
				stats.RangedAttackPower: 30,
			})
		},
	},
})

var ItemSetOverlordsResolution = core.NewItemSet(core.ItemSet{
	Name: "Overlord's Resolution",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases our chance to dodge an attack by 1%
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Dodge, 1)
		},
	},
})

var ItemSetPrayerOfThePrimal = core.NewItemSet(core.ItemSet{
	Name: "Prayer of the Primal",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases healing done by up to 33
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.HealingPower, 33)
		},
	},
})

var ItemSetPrimalBlessing = core.NewItemSet(core.ItemSet{
	Name: "Primal Blessing",
	Bonuses: map[int32]core.ApplyEffect{
		// Grants a small chance when ranged or melee damage is dealt to infuse the wielder with a blessing from the Primal Gods.
		// Ranged and melee attack power increased by 300 for 12 sec.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()

			aura := character.RegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 467742},
				Label:    "Primal Blessing",
				Duration: time.Second * 12,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					character.AddStatsDynamic(sim, stats.Stats{
						stats.AttackPower:       300,
						stats.RangedAttackPower: 300,
					})
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					character.AddStatsDynamic(sim, stats.Stats{
						stats.AttackPower:       -300,
						stats.RangedAttackPower: -300,
					})
				},
			})

			core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
				Name:       "Primal Blessing Trigger",
				Callback:   core.CallbackOnSpellHitDealt,
				ProcMask:   core.ProcMaskMeleeOrRanged,
				Outcome:    core.OutcomeLanded,
				ProcChance: 0.05,
				ICD:        time.Second * 72,
				Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					aura.Activate(sim)
				},
			})
		},
	},
})

var ItemSetTwinBladesofHakkari = core.NewItemSet(core.ItemSet{
	Name: "The Twin Blades of Hakkari",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases Swords +6
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.PseudoStats.SwordsSkill += 6
		},
	},
})

var ItemSetZanzilsConcentration = core.NewItemSet(core.ItemSet{
	Name: "Zanzil's Concentration",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases damage and healing done by magical spells and effects by up to 6 (9396).
		// Improves your chance to hit with spells by 1% (23727: spell hit only, client 1.60.1.71619).
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStats(stats.Stats{
				stats.SpellPower: 6,
				stats.SpellHit:   1 * core.SpellHitRatingPerHitChance,
			})
		},
	},
})

var ItemSetRegaliaOfUndeadCleansing = core.NewItemSet(core.ItemSet{
	Name: "Regalia of Undead Cleansing",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases your damage against undead by 2%.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			delta := 1.02

			character.Env.RegisterPostFinalizeEffect(func() {
				for _, target := range character.Env.Encounter.TargetUnits {
					if target.MobType != proto.MobType_MobTypeUndead {
						continue
					}

					for _, at := range character.AttackTables[target.UnitIndex] {
						at.DamageDealtMultiplier *= delta
						at.CritMultiplier *= delta
					}
				}
			})
		},
	},
})

var ItemSetUndeadSlayersArmor = core.NewItemSet(core.ItemSet{
	Name: "Undead Slayer's Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases your damage against undead by 2%.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			delta := 1.02

			character.Env.RegisterPostFinalizeEffect(func() {
				for _, target := range character.Env.Encounter.TargetUnits {
					if target.MobType != proto.MobType_MobTypeUndead {
						continue
					}

					for _, at := range character.AttackTables[target.UnitIndex] {
						at.DamageDealtMultiplier *= delta
						at.CritMultiplier *= delta
					}
				}
			})
		},
	},
})

var ItemSetGarbOfTheUndeadSlayer = core.NewItemSet(core.ItemSet{
	Name: "Garb of the Undead Slayer",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases your damage against undead by 2%.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			delta := 1.02

			character.Env.RegisterPostFinalizeEffect(func() {
				for _, target := range character.Env.Encounter.TargetUnits {
					if target.MobType != proto.MobType_MobTypeUndead {
						continue
					}

					for _, at := range character.AttackTables[target.UnitIndex] {
						at.DamageDealtMultiplier *= delta
						at.CritMultiplier *= delta
					}
				}
			})
		},
	},
})

var ItemSetBattlegearOfUndeadSlaying = core.NewItemSet(core.ItemSet{
	Name: "Battlegear of Undead Slaying",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases your damage against undead by 2%.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			delta := 1.02

			character.Env.RegisterPostFinalizeEffect(func() {
				for _, target := range character.Env.Encounter.TargetUnits {
					if target.MobType != proto.MobType_MobTypeUndead {
						continue
					}

					for _, at := range character.AttackTables[target.UnitIndex] {
						at.DamageDealtMultiplier *= delta
						at.CritMultiplier *= delta
					}
				}
			})
		},
	},
})

// The chance of a Forever Scholomance set's 3-piece proc, which its row does not state.
const (
	// EV-0167: Bloodmail Regalia's bleed follows 10.7% of landed white swings and Windfury hits.
	BloodmailBleedChance = 0.107
	// EV-0168: Necropile Raiment's drain follows 13.9% of landed harmful spells that are not ticks.
	NecropileDrainChance = 0.139
)

// Windfury Weapon's hits (shaman.WindfuryWeaponSpellId), which roll Bloodmail Regalia's bleed.
var windfuryWeaponHits = []int32{8232, 8235, 10486, 16362}

// EV-0167: under Forever Bloodmail Regalia's 3-piece (1299740) puts Bloodmail (1299739), 7 Physical a
// second for 10 sec, on the target of 10.7% of landed white swings and Windfury hits, with no hit roll
// of its own; melee abilities never roll it (wowsims/forever, Warcraft Logs).
func foreverBloodmailBleed(character *core.Character) {
	bleed := character.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 1299739},
		SpellSchool:      core.SpellSchoolPhysical,
		DefenseType:      core.DefenseTypeMelee,
		ProcMask:         core.ProcMaskEmpty,
		Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagPureDot,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		Dot: core.DotConfig{
			Aura:          core.Aura{Label: "Bloodmail"},
			NumberOfTicks: 10,
			TickLength:    time.Second,
			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.Snapshot(target, 7, isRollover)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.Dot(target).Apply(sim)
		},
	})
	core.MakePermanent(character.RegisterAura(core.Aura{
		Label: "Bloodmail Regalia - 3pc",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !(spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) || slices.Contains(windfuryWeaponHits, spell.ActionID.SpellID)) {
				return
			}
			if sim.Proc(BloodmailBleedChance, "Bloodmail") {
				bleed.Cast(sim, result.Target)
			}
		},
	}))
}

// Deathbone Guardian's 3-piece under Forever (1299743, client 1.60.1.71619): a melee hit taken
// (proc flags 0x28) has a 15% chance, once a minute, to give Deathbone Surge (1299746), +70 spell
// damage and healing for 10 sec.
func foreverDeathboneSurge(character *core.Character) {
	buff := character.NewTemporaryStatsAura("Deathbone Surge", core.ActionID{SpellID: 1299746}, stats.Stats{stats.SpellPower: 70}, time.Second*10)
	core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
		ActionID:   core.ActionID{SpellID: 1299743},
		Name:       "Deathbone Guardian - 3pc",
		Callback:   core.CallbackOnSpellHitTaken,
		Outcome:    core.OutcomeLanded,
		ProcMask:   core.ProcMaskMelee,
		ProcChance: 0.15,
		ICD:        time.Minute,
		Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			buff.Activate(sim)
		},
	})
}

// EV-0168: under Forever Necropile Raiment's 3-piece (1299737) casts Necropile Drain (1299735), 28
// Shadow taken from the target and given to the wearer, on 13.9% of landed harmful spells that are
// not ticks (wowsims/forever, Warcraft Logs). The drain rolls the wearer's general spell hit and crit,
// 1.5 times on a crit, and heals for what it deals, less the level share (user ruling 2027-01-02, two
// checks of Forever's Warcraft Logs: 11 of 90 missed at level 63, and 89 of 1,301 crit where the
// wearers' crit gives 85.6; Shadow Focus doesn't count). Before, and in wowsims/forever, it always
// hit and never crit.
func foreverNecropileDrain(character *core.Character) {
	healthMetrics := character.NewHealthMetrics(core.ActionID{SpellID: 1299735})
	var drain *core.Spell
	drain = character.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 1299735},
		SpellSchool:      core.SpellSchoolShadow,
		DefenseType:      core.DefenseTypeMagic,
		ProcMask:         core.ProcMaskSpellDamageProc,
		Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcAndDealDamage(sim, target, 28, spell.OutcomeMagicHitAndCrit)
			if result.Landed() {
				character.GainHealth(sim, result.Damage*character.RaidLevelPayoutShare(target), healthMetrics)
			}
		},
	})
	core.MakePermanent(character.RegisterAura(core.Aura{
		Label: "Necropile Raiment - 3pc",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskSpellDamage) || spell == drain ||
				spell.Flags.Matches(core.SpellFlagPassiveSpell) {
				return
			}
			if sim.Proc(NecropileDrainChance, "Necropile Drain") {
				drain.Cast(sim, result.Target)
			}
		},
	}))
}
