package druid

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Forever keeps the Classic layout (client ItemSetSpell for set 513).
var ItemSetFeralheartRaiment = core.NewItemSet(core.ItemSet{
	ID:   513,
	Name: "Feralheart Raiment",
	Bonuses: map[int32]core.ApplyEffect{
		// (2) Set : +8 All Resistances.
		2: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddResistances(8)
		},
		// (4) Set : When struck in combat has a chance of returning 300 mana, 10 rage, or 40 energy to the wearer. (Proc chance: 2%)
		4: func(agent core.Agent) {
			c := agent.GetCharacter()
			actionID := core.ActionID{SpellID: 27781}
			manaMetrics := c.NewManaMetrics(actionID)
			energyMetrics := c.NewEnergyMetrics(actionID)
			rageMetrics := c.NewRageMetrics(actionID)

			// Under Forever the proc only comes from being struck: 27781's ProcFlags are 0x28, a
			// melee swing or a melee ability taken, at 2%. Its spell (27798) is a dummy, so the
			// server picks the resource; the sim gives the one of the power bar in use.
			if c.Env.IsForever() {
				core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
					Name:       "Nature's Bounty",
					Callback:   core.CallbackOnSpellHitTaken,
					Outcome:    core.OutcomeLanded,
					ProcMask:   core.ProcMaskMelee,
					ProcChance: 0.02,
					Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
						switch {
						case c.GetCurrentPowerBar() == core.EnergyBar && c.HasEnergyBar():
							c.AddEnergy(sim, 40, energyMetrics)
						case c.GetCurrentPowerBar() == core.RageBar && c.HasRageBar():
							c.AddRage(sim, 10, rageMetrics)
						case c.HasManaBar():
							c.AddMana(sim, 300, manaMetrics)
						}
					},
				})
				return
			}

			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				Name:       "Nature's Bounty (Mana)",
				Callback:   core.CallbackOnCastComplete,
				ProcMask:   core.ProcMaskSpellDamage | core.ProcMaskSpellHealing,
				ProcChance: 0.02,
				Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
					c.AddMana(sim, 300, manaMetrics)
				},
			})
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				Name:       "Nature's Bounty (Energy)",
				Callback:   core.CallbackOnSpellHitDealt,
				Outcome:    core.OutcomeLanded,
				ProcMask:   core.ProcMaskMeleeWhiteHit,
				ProcChance: 0.02,
				Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
					if c.HasEnergyBar() {
						c.AddEnergy(sim, 40, energyMetrics)
					}
				},
			})
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				Name:       "Nature's Bounty (Rage)",
				Callback:   core.CallbackOnSpellHitTaken,
				ProcMask:   core.ProcMaskMelee,
				ProcChance: 0.02,
				Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
					if c.HasRageBar() {
						c.AddRage(sim, 10, rageMetrics)
					}
				},
			})
		},
		// (6) Set : Increases damage and healing done by magical spells and effects by up to 15.
		// (6) Set : +26 Attack Power (9334: melee and ranged).
		6: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.SpellPower, 15)
			c.AddStat(stats.AttackPower, 26)
			c.AddStat(stats.RangedAttackPower, 26)
		},
		// (8) Set : +200 Armor.
		8: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.Armor, 200)
		},
	},
})

var ItemSetCenarionRaiment = core.NewItemSet(core.ItemSet{
	Name: "Cenarion Raiment",
	Bonuses: map[int32]core.ApplyEffect{
		// (3) Set : Damage dealt by Thorns increased by 4 and duration increased by 50%.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// (5) Set : Improves your chance to get a critical strike with spells by 2%.
		5: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.SpellCrit, 2*core.SpellCritRatingPerCritChance)
		},
		// (8) Set : Reduces the cooldown of your Tranquility and Hurricane spells by 50%.
		8: func(agent core.Agent) {
			// Nothing to do
		},
	},
})

// Haruspex's Garb, the Zul'Gurub druid set (client ItemSet 479: 21618, 24479 and 24480).
var ItemSetHaruspexsGarb = core.NewItemSet(core.ItemSet{
	ID:   479,
	Name: "Haruspex's Garb",
	Bonuses: map[int32]core.ApplyEffect{
		// (2) Set : Restores 4 mana per 5 sec.
		2: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.MP5, 4)
		},
		// (3) Set : Increases the duration of Faerie Fire by 5 sec.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// (5) Set : Increases the critical strike chance of Starfire by 3%.
		5: func(agent core.Agent) {
			druid := agent.(DruidAgent).GetDruid()
			druid.OnSpellRegistered(func(spell *core.Spell) {
				if spell.SpellCode == SpellCode_DruidStarfire {
					spell.BonusCritRating += 3 * core.SpellCritRatingPerCritChance
				}
			})
		},
	},
})

// Wildheart Raiment, the druid Dungeon Set 1, lives with the other Dungeon Set 1 sets in
// sim/common/item_sets.

var ItemSetStormrageRaiment = core.NewItemSet(core.ItemSet{
	Name: "Stormrage Raiment",
	Bonuses: map[int32]core.ApplyEffect{
		// (3) Set : Allows 15% of your Mana regeneration to continue while casting.
		3: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.PseudoStats.SpiritRegenRateCasting += .15
		},
		// (5) Set : Reduces the casting time of your Regrowth spell by 0.2 sec.
		5: func(agent core.Agent) {
			// Nothing to do.
		},
		// (8) Set : Increases the duration of your Rejuvenation spell by 3 sec.
		8: func(agent core.Agent) {
			// Nothing to do.
		},
	},
})

var ItemSetSymbolsOfUnendingLife = core.NewItemSet(core.ItemSet{
	Name: "Symbols of Unending Life",
	Bonuses: map[int32]core.ApplyEffect{
		// (3) Set : Your finishing moves now refund 30 energy on a Miss, Dodge, Block, or Parry.
		3: func(agent core.Agent) {
			c := agent.GetCharacter()
			actionID := core.ActionID{SpellID: 26107}
			energyMetrics := c.NewEnergyMetrics(actionID)
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				Name:     "Symbols of Unending Life Finisher Bonus",
				Callback: core.CallbackOnSpellHitDealt,
				Outcome:  core.OutcomeMiss | core.OutcomeDodge | core.OutcomeBlock | core.OutcomeParry,
				Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
					if spell.SpellCode == SpellCode_DruidFerociousBite || spell.SpellCode == SpellCode_DruidRip {
						c.AddEnergy(sim, 30, energyMetrics)
					}
				},
			})
		},
	},
})

// mobTypeBonus adds attack power or spell damage against every target of one creature type,
// for the Grovekeeper 4 piece bonuses.
func mobTypeBonus(c *core.Character, label string, mobType proto.MobType, attackPower, spellDamage float64) {
	targets := core.FilterSlice(c.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
		return unit.MobType == mobType
	})
	core.MakePermanent(c.RegisterAura(core.Aura{
		Label: label,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range c.AttackTables[target.UnitIndex] {
					at.BonusAttackPowerTaken += attackPower
					at.BonusSpellDamageTaken += spellDamage
				}
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, target := range targets {
				for _, at := range c.AttackTables[target.UnitIndex] {
					at.BonusAttackPowerTaken -= attackPower
					at.BonusSpellDamageTaken -= spellDamage
				}
			}
		},
	}))
}

// grovekeeperEclipseBonuses are the set bonuses of Grovekeeper Eclipse, Forever's crafted level 60
// Balance set (item set 2114, leather head, shoulders, chest, hands, legs and feet 280998 to 281003,
// in the 1.60.1.70338 client; spells 1300940, 1300975, 1301073 and 1335846, 1301242).
//
// The client pieces got stats in push 114864 and the reveals. ItemSetGrovekeeperEclipse below
// registers the set by its ID. We give the same bonuses to
// the synthetic Phase 1 Balance set below, the way the enhancement shaman's carries The Spiritcaller's Rage.
var grovekeeperEclipseBonuses = map[int32]core.ApplyEffect{
	// Improves your chance to hit by 1%.
	2: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.AddStats(stats.Stats{
			stats.MeleeHit: core.MeleeHitRatingPerHitChance,
			stats.SpellHit: core.SpellHitRatingPerHitChance,
		})
	},
	// Reduces the cooldown of your Nature's Grasp spell by 15 sec.
	3: func(agent core.Agent) {
		// Nothing to do
	},
	// Increases damage done by your spells and effects by up to 21 when fighting Demons, and damage
	// and healing by up to 14 since push 114864 (core.ForeverTier1SpellPower).
	4: func(agent core.Agent) {
		agent.GetCharacter().AddStats(core.ForeverTier1SpellPower)
		mobTypeBonus(agent.GetCharacter(), "Spell Damage against Demons", proto.MobType_MobTypeDemon, 0, 21)
	},
	// Increases the duration of your Insect Swarm spell by 4 sec. 3 sec until server hotfix push 114860
	// (build 71346, wago.tools: spell 1301242, SpellEffect 1326279 base 3000 to 4000 ms).
	5: func(agent core.Agent) {
		druid := agent.(DruidAgent).GetDruid()
		druid.InsectSwarmBonusDuration += time.Second * 4
	},
}

// grovekeeperFerocityBonuses are the set bonuses of Grovekeeper Ferocity, Forever's crafted level 60
// Feral set (item set 2115, leather head, shoulders, chest, hands, legs and feet 280992 to 280997, in the
// 1.60.1.70338 client; spells 1300934, 1300999, 1301075 and 1335843, 1301247). ItemSetGrovekeeperFerocity
// below registers the set by its ID, and the synthetic Phase 1 Feral sets carry its bonuses.
var grovekeeperFerocityBonuses = map[int32]core.ApplyEffect{
	// Increases your attack speed and casting speed by 1%.
	2: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.PseudoStats.MeleeSpeedMultiplier *= 1.01
		c.PseudoStats.RangedSpeedMultiplier *= 1.01
		c.PseudoStats.CastSpeedMultiplier *= 1.01 // aura 65, multiplies with the rest (Unit.MultiplyCastSpeed)
	},
	// Hibernate can be cast in Cat Form, faster, with a 15 sec cooldown.
	3: func(agent core.Agent) {
		// Nothing to do
	},
	// +36 Attack Power against Demons, and +24 Attack Power since push 114864
	// (core.ForeverTier1AttackPower).
	// Melee and ranged: client 1.60.1.71619 added aura 131 (ranged) beside aura 102, the December
	// 18 hotfix "creature-specific Attack Power set bonuses". The loop covers every attack table.
	4: func(agent core.Agent) {
		agent.GetCharacter().AddStats(core.ForeverTier1AttackPower)
		mobTypeBonus(agent.GetCharacter(), "Attack Power against Demons", proto.MobType_MobTypeDemon, 36, 0)
	},
	// Reduces the cooldown of your Shifting Power ability by 1 sec.
	5: func(agent core.Agent) {
		druid := agent.(DruidAgent).GetDruid()
		druid.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_DruidShiftingPower {
				spell.CD.Duration -= time.Second
			}
		})
	},
}

// The sets of the synthetic Phase 1 druid items (tools/database/forever_synthetic_items_druid.go).
var ItemSetBalanceSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Balance Synthetic (Phase 1)",
	Bonuses: grovekeeperEclipseBonuses,
})

var ItemSetFeralSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Feral Synthetic (Phase 1)",
	Bonuses: grovekeeperFerocityBonuses,
})

// The Feral tank's synthetic set (tools/database/forever_synthetic_items_druid_tank.go), the cat's
// bonuses.
var ItemSetFeralTankSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Feral Tank Synthetic (Phase 1)",
	Bonuses: grovekeeperFerocityBonuses,
})

// grovekeeperRageBonuses are the set bonuses of Grovekeeper Rage, Forever's Tier 1 Guardian set
// (item set 2113, 280986 to 280991, and the crafted legs, hands, shoulders and feet 273896 to 273899;
// ItemSetSpell in client 1.60.1.71427). Push 114864 gave it no second 4-piece bonus.
var grovekeeperRageBonuses = map[int32]core.ApplyEffect{
	// 1300942: +7 Defense.
	2: func(agent core.Agent) {
		agent.GetCharacter().AddStat(stats.Defense, 7)
	},
	// 1301005: reduces the cooldown of your Challenging Roar by 300 sec.
	3: func(agent core.Agent) {
		// Nothing to do
	},
	// 1301076: 12 expertise rating, 1.2% off the chance to be dodged or parried, as Justice
	// Battleplate's 4-piece bonus.
	4: func(agent core.Agent) {
		agent.GetCharacter().AddStat(stats.Expertise, 1.2*core.ExpertiseRatingPerExpertiseChance)
	},
	// 1301249: reduces the cooldown of your Barkskin by 20 sec (Berserk until client 70170).
	5: func(agent core.Agent) {
		druid := agent.(DruidAgent).GetDruid()
		druid.OnSpellRegistered(func(spell *core.Spell) {
			if spell.ActionID.SpellID == 22812 && spell.CD.Timer != nil {
				spell.CD.Duration -= time.Second * 20
			}
		})
	},
}

// Forever's Tier 1 druid sets, by the client's set IDs (ItemSet and ItemSetSpell in client
// 1.60.1.71427, wago.tools). Each set has six raid pieces and four crafted ones (legs, hands,
// shoulders and feet, 273884 to 273899) that carry the same set ID. Forever only, like the other
// classes' Tier 1 sets.

// https://www.wowhead.com/forever/item-set=2112/grovekeeper-raiment
var ItemSetGrovekeeperRaiment = core.NewItemSet(core.ItemSet{
	ID:      2112,
	Name:    "Grovekeeper Raiment",
	Bonuses: core.RulesetSetBonuses(nil, grovekeeperRaimentBonuses),
})

// https://www.wowhead.com/forever/item-set=2113/grovekeeper-rage
var ItemSetGrovekeeperRage = core.NewItemSet(core.ItemSet{
	ID:      2113,
	Name:    "Grovekeeper Rage",
	Bonuses: core.RulesetSetBonuses(nil, grovekeeperRageBonuses),
})

// https://www.wowhead.com/forever/item-set=2114/grovekeeper-eclipse
var ItemSetGrovekeeperEclipse = core.NewItemSet(core.ItemSet{
	ID:      2114,
	Name:    "Grovekeeper Eclipse",
	Bonuses: core.RulesetSetBonuses(nil, grovekeeperEclipseBonuses),
})

// https://www.wowhead.com/forever/item-set=2115/grovekeeper-ferocity
var ItemSetGrovekeeperFerocity = core.NewItemSet(core.ItemSet{
	ID:      2115,
	Name:    "Grovekeeper Ferocity",
	Bonuses: core.RulesetSetBonuses(nil, grovekeeperFerocityBonuses),
})
