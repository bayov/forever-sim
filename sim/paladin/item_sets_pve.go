package paladin

import (
	"slices"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

///////////////////////////////////////////////////////////////////////////
//                            Classic Phase 1 Item Sets - Molten Core
///////////////////////////////////////////////////////////////////////////

var ItemSetLawbringerArmor = core.NewItemSet(core.ItemSet{
	Name: "Lawbringer Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases the chance of triggering a Judgement of Light heal by 10%.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// Improves your chance to get a critical strike with spells by 1%.
		// Improves your chance to get a critical strike by 1%.
		5: func(agent core.Agent) {
			paladin := agent.(PaladinAgent).GetPaladin()
			paladin.AddStat(stats.MeleeCrit, 1)
			paladin.AddStat(stats.SpellCrit, 1)
		},
		// Gives the Paladin a chance on every melee hit to heal your party for 189 to 211.
		8: func(agent core.Agent) {
			// Nothing to do
		},
	},
})

///////////////////////////////////////////////////////////////////////////
//                            Classic Phase 3 Item Sets - BWL
///////////////////////////////////////////////////////////////////////////

var ItemSetJudgementArmor = core.NewItemSet(core.ItemSet{
	Name: "Judgement Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases the radius of a Paladin's auras by 10.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// Increases damage and healing done by magical spells and effects by up to 47.
		5: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.SpellPower, 47)
		},
		// Inflicts 60 to 66 additional Holy damage on the target of a Paladin's Judgement.
		8: func(agent core.Agent) {
			paladin := agent.(PaladinAgent).GetPaladin()

			spellCodes := []int32{SpellCode_PaladinJudgementOfCommand, SpellCode_PaladinJudgementOfRighteousness}
			paladin.RegisterAura(core.Aura{
				Label: "Judgement - T2 - Paladin - 8P Bonus",
				OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if slices.Contains(spellCodes, spell.SpellCode) && result.Landed() {
						spell.CalcAndDealDamage(sim, result.Target, sim.Roll(60, 66), spell.OutcomeMagicCrit)
					}
				},
			})
		},
	},
})

///////////////////////////////////////////////////////////////////////////
//                            Classic Phase 4 Item Sets - ZG and AB
///////////////////////////////////////////////////////////////////////////

var ItemSetFreethinkersArmor = core.NewItemSet(core.ItemSet{
	Name: "Freethinker's Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// Restores 4 mana per 5 sec.
		2: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.MP5, 4)
		},
		// Reduces the casting time of your Holy Light spell by 0.1 sec.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// Increases the duration of all Blessings by 10%.
		5: func(agent core.Agent) {
			// Nothing to do
		},
	},
})

///////////////////////////////////////////////////////////////////////////
//                            Classic Phase 5 Item Sets - AQ
///////////////////////////////////////////////////////////////////////////

var ItemSetAvengersBattlegear = core.NewItemSet(core.ItemSet{
	Name: "Avenger's Battlegear",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases the duration of your Judgements by 20%.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// Increases damage and healing done by magical spells and effects by up to 71.
		5: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.SpellPower, 71)
		},
	},
})

var ItemSetBattlegearOfEternalJustice = core.NewItemSet(core.ItemSet{
	Name: "Battlegear of Eternal Justice",
	Bonuses: map[int32]core.ApplyEffect{
		// 20% chance to regain 100 mana when you cast a Judgement.
		3: func(agent core.Agent) {
			paladin := agent.(PaladinAgent).GetPaladin()

			manaMetrics := paladin.NewManaMetrics(core.ActionID{SpellID: 0})

			core.MakeProcTriggerAura(&paladin.Unit, core.ProcTrigger{
				Name:       "Battlegear of Eternal Justice 3 pc",
				Callback:   core.CallbackOnCastComplete,
				ProcChance: 0.20,
				Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
					if spell.SpellCode == SpellCode_PaladinJudgementOfCommand || spell.SpellCode == SpellCode_PaladinJudgementOfRighteousness {
						paladin.AddMana(sim, 100, manaMetrics)
					}
				},
			})
		},
	},
})

///////////////////////////////////////////////////////////////////////////
//                            Classic Phase 6 Item Sets - Naxx
///////////////////////////////////////////////////////////////////////////

var ItemSetRedemptionArmor = core.NewItemSet(core.ItemSet{
	Name: "Redemption Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases the amount healed by your Judgement of Light by 20.
		2: func(agent core.Agent) {
			// Nothing to do
		},
		// Reduces cooldown on your Lay on Hands by 12 min.
		4: func(agent core.Agent) {
			// Nothing to do
		},
		// Your Flash of Light and Holy Light spells have a chance to imbue your target with Holy Power.
		6: func(agent core.Agent) {
			// Nothing to do
		},
		// Your Cleanse spell also heals the target for 200.
		8: func(agent core.Agent) {
			// Nothing to do
		},
	},
})

///////////////////////////////////////////////////////////////////////////
//                            Forever Item Sets
///////////////////////////////////////////////////////////////////////////

// justiceBattlegearBonuses are the set bonuses of Justice Battlegear, Forever's Tier 1 retribution set
// (item set 2106: head 280930, shoulders 280929, chest 280928, legs 280927, hands 280925, feet 280926,
// from the 1.60.1.70338 client, spells 1300951, 1301036, 1301084 and 1301702).
//
// The client pieces carry no stats yet. The set is registered by its client ID below, and the synthetic
// Phase 1 retribution set carries the same bonuses.
var justiceBattlegearBonuses = map[int32]core.ApplyEffect{
	// Increases your attack speed and casting speed by 1%.
	2: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.PseudoStats.MeleeSpeedMultiplier *= 1.01
		c.PseudoStats.RangedSpeedMultiplier *= 1.01
		c.PseudoStats.CastSpeedMultiplier *= 1.01 // aura 65, multiplies with the rest (Unit.MultiplyCastSpeed)
	},
	// Reduces the cooldown of your Hammer of Justice spell by 5 sec.
	3: func(agent core.Agent) {
		// Nothing to do
	},
	// +36 Attack Power against Undead, and +24 Attack Power since push 114864
	// (core.ForeverTier1AttackPower).
	// Melee and ranged: client 1.60.1.71619 added aura 131 (ranged) beside aura 102, the December
	// 18 hotfix "creature-specific Attack Power set bonuses". The loop covers every attack table.
	4: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.AddStats(core.ForeverTier1AttackPower)
		undead := core.FilterSlice(c.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
			return unit.MobType == proto.MobType_MobTypeUndead
		})
		core.MakePermanent(c.RegisterAura(core.Aura{
			Label: "Attack Power against Undead",
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, target := range undead {
					for _, at := range c.AttackTables[target.UnitIndex] {
						at.BonusAttackPowerTaken += 36
					}
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				for _, target := range undead {
					for _, at := range c.AttackTables[target.UnitIndex] {
						at.BonusAttackPowerTaken -= 36
					}
				}
			},
		}))
	},
	// Reduces the cooldown of your Judgement spell by 0.5 sec.
	5: func(agent core.Agent) {
		paladin := agent.(PaladinAgent).GetPaladin()
		paladin.OnSpellRegistered(func(spell *core.Spell) {
			if spell.ActionID.SpellID == JudgementSpellId {
				spell.CD.Duration -= time.Millisecond * 500
			}
		})
	},
}

// ItemSetRetributionSyntheticPhase1 is the set of the synthetic Phase 1 retribution items
// (tools/database/forever_synthetic_items_paladin.go), with the Justice Battlegear bonuses.
var ItemSetRetributionSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Retribution Synthetic (Phase 1)",
	Bonuses: justiceBattlegearBonuses,
})

// ItemSetProtectionSyntheticPhase1 is the set of the synthetic Phase 1 Protection paladin items
// (tools/database/forever_synthetic_items_paladin_tank.go): its head and chest carry Justice
// Battleplate's 2-piece bonus, +7 Defense (1300949).
var ItemSetProtectionSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name: "Protection Paladin Synthetic (Phase 1)",
	Bonuses: map[int32]core.ApplyEffect{
		2: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.Defense, 7)
		},
	},
})

// Forever's Tier 1 paladin sets, by the client's set IDs (ItemSetSpell, as wowsims/forever registers
// them in item_sets.go). Their 18 pieces carry the set ID and armor only. Each set's 3-piece bonus is a
// utility cooldown the sim does not cast: Hammer of Justice (2106), Blessing of Protection (2107) and
// Turn Undead's cast time (2108).

// https://www.wowhead.com/forever/item-set=2106/justice-battlegear
var ItemSetJusticeBattlegear = core.NewItemSet(core.ItemSet{
	ID:      2106,
	Name:    "Justice Battlegear",
	Bonuses: core.RulesetSetBonuses(nil, justiceBattlegearBonuses),
})

// https://www.wowhead.com/forever/item-set=2107/justice-armor
var ItemSetJusticeArmor = core.NewItemSet(core.ItemSet{
	ID:      2107,
	Name:    "Justice Armor",
	Bonuses: core.RulesetSetBonuses(nil, justiceArmorBonuses),
})

// ItemSetHolySyntheticPhase1 is the set of the synthetic Phase 1 Holy paladin items
// (tools/database/forever_synthetic_items_paladin_holy.go), with the Justice Armor bonuses.
var ItemSetHolySyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Holy Synthetic (Phase 1)",
	Bonuses: justiceArmorBonuses,
})

var justiceArmorBonuses = map[int32]core.ApplyEffect{
	// 1300948: +10 Spirit.
	2: func(agent core.Agent) {
		agent.GetCharacter().AddStat(stats.Spirit, 10)
	},
	// Reduces the cooldown of your Blessing of Protection by 30 sec.
	3: func(agent core.Agent) {
		// Nothing to do
	},
	// 1301080: increases healing done by up to 26 and damage done by up to 9 for all magical
	// spells and effects.
	4: func(agent core.Agent) {
		agent.GetCharacter().AddStats(stats.Stats{stats.HealingPower: 26, stats.SpellDamage: 9})
	},
	// 1301694: reduces the cooldown of your Holy Shock by 1 sec.
	5: func(agent core.Agent) {
		paladin := agent.(PaladinAgent).GetPaladin()
		paladin.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_PaladinHolyShock {
				spell.CD.Duration -= time.Second
			}
		})
	},
}

// https://www.wowhead.com/forever/item-set=2108/justice-battleplate
var ItemSetJusticeBattleplate = core.NewItemSet(core.ItemSet{
	ID:   2108,
	Name: "Justice Battleplate",
	Bonuses: core.RulesetSetBonuses(nil, map[int32]core.ApplyEffect{
		// 1300949: +7 Defense.
		2: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.Defense, 7)
		},
		// Reduces the cast time of your Turn Undead by 1.5 sec.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// 1301083: 12 expertise rating, 1.2% off the chance to be dodged or parried at Forever's 10
		// rating a percent (wowsims/forever's ExpertiseRatingPerExpertisePercent).
		4: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.Expertise, 1.2*core.ExpertiseRatingPerExpertiseChance)
		},
		// 1301697: reduces the duration of Forbearance by 10 sec.
		5: func(agent core.Agent) {
			agent.(PaladinAgent).GetPaladin().forbearanceReduction += time.Second * 10
		},
	}),
})

// https://www.wowhead.com/forever/item-set=516/soulforge-armor
//
// Dungeon Set 2, with its Forever rows (client ItemSetSpell for set 516). The sim had no Classic
// version of the set, so it has bonuses under Forever only.
var ItemSetSoulforgeArmor = core.NewItemSet(core.ItemSet{
	ID:   516,
	Name: "Soulforge Armor",
	Bonuses: core.RulesetSetBonuses(nil, map[int32]core.ApplyEffect{
		// 18679: +8 All Resistances.
		2: func(agent core.Agent) {
			agent.GetCharacter().AddResistances(8)
		},
		// 27498: a melee swing can increase damage and healing done by magical spells and effects by
		// up to 65 for 10 sec (Crusader's Wrath, 27499). The row states 100% on every swing and no
		// rate, so we keep the 3 per minute our Classic Lightforge Armor gives the same buff.
		4: func(agent core.Agent) {
			c := agent.GetCharacter()
			// Forever's Soulforge (set 1673) procs the same buff, and 4 + 4 pieces fit.
			buff := c.GetAura("Crusader's Wrath")
			if buff == nil {
				buff = c.NewTemporaryStatsAura("Crusader's Wrath", core.ActionID{SpellID: 27499}, stats.Stats{stats.SpellPower: 65}, time.Second*10)
			}
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				ActionID: core.ActionID{SpellID: 27498},
				Name:     "Item - Crusader's Wrath Proc - Soulforge Armor",
				Callback: core.CallbackOnSpellHitDealt,
				Outcome:  core.OutcomeLanded,
				ProcMask: core.ProcMaskMeleeWhiteHit,
				PPM:      3,
				Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
					buff.Activate(sim)
				},
			})
		},
		// 14049: +40 Attack Power.
		6: func(agent core.Agent) {
			agent.GetCharacter().AddStats(stats.Stats{stats.AttackPower: 40, stats.RangedAttackPower: 40})
		},
		// 14803: +200 Armor.
		8: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.Armor, 200)
		},
	}),
})
