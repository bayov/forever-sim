package hunter

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

///////////////////////////////////////////////////////////////////////////
//                            Phase 1 Item Sets - Molten Core
///////////////////////////////////////////////////////////////////////////

var ItemSetGiantStalkers = core.NewItemSet(core.ItemSet{
	Name: "Giantstalker Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// (3) Set: Increases the range of your Mend Pet spell by 50% and the effect by 10%. Also reduces the cost by 30%.
		3: func(agent core.Agent) {
			// Not implemented in sim
		},
		// (5) Set: Increases your pet's stamina by 30 and all spell resistances by 40.
		5: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			if hunter.pet == nil {
				return
			}
			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Nature's Ally",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					hunter.pet.AddStatDynamic(sim, stats.Stamina, 30)
					hunter.pet.AddResistancesDynamic(sim, 40)
				},
			}))
		},
		// (8) Set: Increases the damage of Multi-shot and Volley by 15%.
		8: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			hunter.RegisterAura(core.Aura{
				Label: "Improved Volley and Multishot",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					hunter.Volley.BaseDamageMultiplierAdditive += 0.15
					hunter.MultiShot.BaseDamageMultiplierAdditive += 0.15
				},
			})
		},
	},
})

///////////////////////////////////////////////////////////////////////////
//                            Phase 2 Item Sets - Dire Maul
///////////////////////////////////////////////////////////////////////////

///////////////////////////////////////////////////////////////////////////
//                            Phase 3 Item Sets - BWL
///////////////////////////////////////////////////////////////////////////

var ItemSetDragonstalkersArmor = core.NewItemSet(core.ItemSet{
	Name: "Dragonstalker Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// (3) Set: Increases the Ranged Attack Power bonus of your Aspect of the Hawk by 20%.
		3: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Improved Aspect of the Hawk",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					hunter.AspectOfTheHawkAPMultiplier += 0.25
				},
			}))
		},
		// (5) Set: Increases your pet's stamina by 40 and all spell resistances by 60.
		5: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			if hunter.pet == nil {
				return
			}

			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Nature's Ally",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					hunter.pet.AddStatDynamic(sim, stats.Stamina, 40)
					hunter.pet.AddResistancesDynamic(sim, 60)
				},
			}))
		},
		// (8) Set: You have a chance whenever you deal ranged damage to apply an Expose Weakness effect to the target. Expose Weakness increases the Ranged Attack Power of all attackers against that target by 450 for 7 sec.
		8: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()

			debuffAuras := hunter.NewEnemyAuraArray(core.ExposeWeaknessAura)

			core.MakeProcTriggerAura(&hunter.Unit, core.ProcTrigger{
				Name:     "T2 - Hunter - Ranged 8P Bonus Trigger",
				Callback: core.CallbackOnSpellHitDealt,
				Outcome:  core.OutcomeLanded,
				ProcMask: core.ProcMaskRanged,
				PPM:      0.5,
				Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					debuffAuras.Get(result.Target).Activate(sim)
				},
			})
		},
	},
})

var ItemSetPredatorsArmor = core.NewItemSet(core.ItemSet{
	Name: "Predator's Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// (2) Set: +20 Attack Power.
		2: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			hunter.AddStats(stats.Stats{
				stats.AttackPower:       20,
				stats.RangedAttackPower: 20,
			})
		},
		// (3) Set: Decreases the cooldown of Concussive Shot by 1 sec.
		3: func(agent core.Agent) {
			// Concussive Shot not implemented in sim
		},
		// (5) Set: Increases the duration of Serpent Sting by 3 sec.
		5: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()

			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Improved Serpent Sting",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					for _, dot := range hunter.SerpentSting.Dots() {
						if dot != nil {
							dot.NumberOfTicks += 1
							dot.RecomputeAuraDuration()
						}
					}
				},
			}))
		},
	},
})

///////////////////////////////////////////////////////////////////////////
//                            Phase 4 Item Sets - AQ
///////////////////////////////////////////////////////////////////////////

// hhttps://www.wowhead.com/classic/item-set=515/beastmaster-armor
// Forever keeps the layout (client ItemSetSpell for set 515).
var ItemSetBeastmasterArmor = core.NewItemSet(core.ItemSet{
	ID:   515,
	Name: "Beastmaster Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// +8 All Resistances.
		2: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddResistances(8)
		},
		// Your normal ranged attacks have a 4% chance of restoring 200 mana.
		4: func(agent core.Agent) {
			c := agent.GetCharacter()
			actionID := core.ActionID{SpellID: 27785}
			manaMetrics := c.NewManaMetrics(actionID)

			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				ActionID:   actionID,
				Name:       "Hunter Armor Energize",
				Callback:   core.CallbackOnSpellHitDealt,
				Outcome:    core.OutcomeLanded,
				ProcMask:   core.ProcMaskWhiteHit,
				ProcChance: 0.04,
				Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
					if c.HasManaBar() {
						c.AddMana(sim, 200, manaMetrics)
					}
				},
			})
		},
		// +40 Attack Power.
		6: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStats(stats.Stats{
				stats.AttackPower:       40,
				stats.RangedAttackPower: 40,
			})
		},
		// +200 Armor.
		8: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.Armor, 200)
		},
	},
})

// https://www.wowhead.com/classic/item-set=509/strikers-garb
var ItemSetStrikersGarb = core.NewItemSet(core.ItemSet{
	Name: "Striker's Garb",
	Bonuses: map[int32]core.ApplyEffect{
		// (3) Set : Reduces the cost of your Arcane Shots by 10%.
		3: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Striker's Arcane Shot Bonus",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					if hunter.ArcaneShot != nil {
						hunter.ArcaneShot.Cost.Multiplier -= 10.0
					}
				},
			}))
		},
		// (5) Set : Reduces the cooldown of your Rapid Fire ability by 2 minutes.
		5: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Striker's Rapid Bonus",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					hunter.RapidFire.CD.Duration -= time.Minute * 2
				},
			}))
		},
	},
})

///////////////////////////////////////////////////////////////////////////
//                            Phase 5 Item Sets - Naxx
///////////////////////////////////////////////////////////////////////////

// https://www.wowhead.com/classic/item-set=530/cryptstalker-armor
var ItemSetCryptstalkerArmor = core.NewItemSet(core.ItemSet{
	Name: "Cryptstalker Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// (2) Set : Increases the duration of your Rapid Fire by 4 secs.
		2: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Rapid Fire Duration",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					hunter.RapidFireAura.Duration += time.Second * 4
				},
			}))
		},
		// (4) Set : Increases Attack Power by 50 for both you and your pet.
		4: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			hunter.AddStats(stats.Stats{
				stats.AttackPower:       50,
				stats.RangedAttackPower: 50,
			})
			if hunter.pet == nil {
				return
			}

			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Stalker's Ally",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					hunter.pet.AddStatsDynamic(sim, stats.Stats{
						stats.AttackPower:       50,
						stats.RangedAttackPower: 50,
					})
				},
			}))
		},
		// (6) Set : Your ranged critical hits cause an Adrenaline Rush, granting you 50 mana.
		6: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			actionID := core.ActionID{SpellID: 28753}
			manaMetrics := hunter.NewManaMetrics(actionID)

			hunter.RegisterAura(core.Aura{
				Label:    "Adrenaline Rush",
				Duration: core.NeverExpires,
				OnReset: func(aura *core.Aura, sim *core.Simulation) {
					aura.Activate(sim)
				},
				OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if spell.ProcMask.Matches(core.ProcMaskRanged) && result.DidCrit() {
						hunter.AddMana(sim, 50, manaMetrics)
					}
				},
			})

		},
		// (8) Set : Reduces the mana cost of your Multi-Shot and Aimed Shot by 20.
		8: func(agent core.Agent) {
			hunter := agent.(HunterAgent).GetHunter()
			core.MakePermanent(hunter.RegisterAura(core.Aura{
				Label: "Cryptstalker Aimed and Multishot Bonus",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					if hunter.AimedShot != nil {
						hunter.AimedShot.Cost.FlatModifier -= 20.0
					}
					hunter.MultiShot.Cost.FlatModifier -= 20.0
				},
			}))
		},
	},
})

// wildstalkerArmorBonuses are the bonuses of Wildstalker Armor, Forever's Molten Core tier set for the
// hunter (set 2101, items 280893 to 280898, client 1.60.1.70338 ItemSetSpell, spells 1300945, 1301012,
// 1301078 and 1301252). Its client pieces got stats in push 114864 and the reveals.
// The set is registered by its ID at the end of the file.
// The synthetic Phase 1 hunter sets below get the same bonuses.
var wildstalkerArmorBonuses = map[int32]core.ApplyEffect{
	// 1% attack and casting speed (auras 342 and 65).
	2: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.PseudoStats.MeleeSpeedMultiplier *= 1.01
		c.PseudoStats.RangedSpeedMultiplier *= 1.01
		c.PseudoStats.CastSpeedMultiplier *= 1.01
	},
	// Trap cooldowns 3 sec shorter. Client 71309 (finding mechanics-20261205-3) widens spell 1301012's
	// class mask (mask_0 0 -> 128) from Frost and Freezing Trap to all four traps, so Immolation and
	// Explosive Trap take it too. The traps share one timer, each with its own 27 sec duration. Frost
	// Trap isn't modelled.
	3: func(agent core.Agent) {
		hunter := agent.(HunterAgent).GetHunter()
		hunter.OnSpellRegistered(func(spell *core.Spell) {
			switch spell.SpellCode {
			case SpellCode_HunterImmolationTrap, SpellCode_HunterExplosiveTrap, SpellCode_HunterFreezingTrap:
				spell.CD.Duration -= 3 * time.Second
			}
		})
	},
	// 36 attack power against Beasts, and +24 Attack Power since push 114864
	// (core.ForeverTier1AttackPower). The 36 was melee alone (aura 102); client 1.60.1.71542 adds the
	// same 36 as ranged attack power (spell 1380440, aura 131; wowsims/forever 0f81cfdca6), which the
	// sim takes since 2026-12-27 (user ruling 2026-12-27, from the 2026-12-26 comparison).
	4: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.AddStats(core.ForeverTier1AttackPower)
		beasts := core.FilterSlice(c.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
			return unit.MobType == proto.MobType_MobTypeBeast
		})
		core.MakePermanent(c.RegisterAura(core.Aura{
			Label: "Attack Power against Beasts",
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, target := range beasts {
					c.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand].BonusAttackPowerTaken += 36
					c.AttackTables[target.UnitIndex][proto.CastType_CastTypeOffHand].BonusAttackPowerTaken += 36
					c.AttackTables[target.UnitIndex][proto.CastType_CastTypeRanged].BonusAttackPowerTaken += 36
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				for _, target := range beasts {
					c.AttackTables[target.UnitIndex][proto.CastType_CastTypeMainHand].BonusAttackPowerTaken -= 36
					c.AttackTables[target.UnitIndex][proto.CastType_CastTypeOffHand].BonusAttackPowerTaken -= 36
					c.AttackTables[target.UnitIndex][proto.CastType_CastTypeRanged].BonusAttackPowerTaken -= 36
				}
			},
		}))
	},
	// Aimed Shot, Multi-Shot and Strider Kick cooldowns 1 sec shorter. The effect's class mask (spell 1301252
	// EffectSpellClassMask_0) was Aimed Shot's alone (131072) until server hotfix push 114065 (the
	// November 13 hotfixes) made it 135168, Aimed Shot's and Multi-Shot's (4096), as the tooltip
	// says. Server hotfix push 114860 (build 71346, wago.tools: SpellEffect 1326293 from [135168,0,0,0]
	// to [135168,0,2097152,0]) adds Strider Kick's bit, so its cooldown is 1 sec shorter too. The three
	// still share the cooldown timer, each with its own duration.
	5: func(agent core.Agent) {
		hunter := agent.(HunterAgent).GetHunter()
		hunter.OnSpellRegistered(func(spell *core.Spell) {
			switch spell.SpellCode {
			case SpellCode_HunterAimedShot, SpellCode_HunterMultiShot, SpellCode_HunterStriderKick:
				spell.CD.Duration -= time.Second
			}
		})
	},
}

// The synthetic Phase 1 hunter sets (tools/database/forever_synthetic_items_hunter.go), with the
// Wildstalker Armor bonuses.
var ItemSetHunterSyntheticRanged = core.NewItemSet(core.ItemSet{
	Name:    "Hunter Synthetic Ranged (Phase 1)",
	Bonuses: wildstalkerArmorBonuses,
})

var ItemSetHunterSyntheticSurvival = core.NewItemSet(core.ItemSet{
	Name:    "Hunter Synthetic Survival (Phase 1)",
	Bonuses: wildstalkerArmorBonuses,
})

// The Tier 1 pieces in the client so far carry the set ID and armor only. Push 114864 (2026-12-09,
// build 71346) and the reveals since carry their stats, so the sets are registered by the client's
// set ID, Forever only, and count the real pieces once the item database has them.

var ItemSetWildstalkerArmor = core.NewItemSet(core.ItemSet{
	ID:      2101,
	Name:    "Wildstalker Armor",
	Bonuses: core.RulesetSetBonuses(nil, wildstalkerArmorBonuses),
})
