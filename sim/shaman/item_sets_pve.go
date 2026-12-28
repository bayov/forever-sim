package shaman

import (
	"slices"
	"time"

	"github.com/wowsims/classic/sim/common/item_sets"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Forever keeps the layout (client ItemSetSpell for set 519), but its The Furious Storm (27775)
// gives 65 spell damage and healing, not 95. Its 6-piece row (14047) is the 23 spell damage and
// healing; the Classic map gives resistances there, a slip left as it was for the Classic rulesets.
var ItemSetTheFiveThunders = core.NewItemSet(core.ItemSet{
	ID:   519,
	Name: "The Five Thunders",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// +8 All Resistances.
		2: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddResistances(8)
		},
		// Chance on spell cast to increase your damage and healing by up to 95 for 10 sec.
		// (Proc chance: 4%)
		4: func(agent core.Agent) {
			c := agent.GetCharacter()

			procAura := c.NewTemporaryStatsAura("The Furious Storm", core.ActionID{SpellID: 27775}, stats.Stats{stats.SpellPower: 95}, time.Second*10)
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				Name:       "Item - The Furious Storm Proc (Spell Cast)",
				Callback:   core.CallbackOnCastComplete,
				ProcMask:   core.ProcMaskSpellDamage | core.ProcMaskSpellHealing,
				ProcChance: 0.04,
				Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
					procAura.Activate(sim)
				},
			})
		},
		// Increases damage and healing done by magical spells and effects by up to 23.
		6: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddResistances(8)
		},
		// +200 Armor.
		8: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.Armor, 200)
		},
	}, map[int32]core.ApplyEffect{
		// 18679: +8 All Resistances.
		2: func(agent core.Agent) {
			agent.GetCharacter().AddResistances(8)
		},
		// 27774: a 4% chance on a spell cast to increase your damage and healing by up to 65 for 10 sec.
		4: func(agent core.Agent) {
			c := agent.GetCharacter()

			procAura := c.NewTemporaryStatsAura("The Furious Storm", core.ActionID{SpellID: 27775}, stats.Stats{stats.SpellPower: 65}, time.Second*10)
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				Name:       "Item - The Furious Storm Proc (Spell Cast)",
				Callback:   core.CallbackOnCastComplete,
				ProcMask:   core.ProcMaskSpellDamage | core.ProcMaskSpellHealing,
				ProcChance: 0.04,
				Handler: func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
					procAura.Activate(sim)
				},
			})
		},
		// 14047: Increases damage and healing done by magical spells and effects by up to 23.
		6: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.SpellPower, 23)
		},
		// 14803: +200 Armor.
		8: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.Armor, 200)
		},
	}),
})

// https://www.wowhead.com/forever/item-set=1679/the-five-thunders
//
// Forever's reworked Five Thunders, sold by Mokvar in Orgrimmar. It has 24 pieces in three
// variants (caster 227001-227008, healer 227009-227016, Strength 227017-227024) that all carry set
// ID 1679, so pieces of different variants count together. The bonuses are the client's
// ItemSetSpell rows for set 1679 (1.60.1.70938). Forever's Dungeon Set 1 pieces (227033-227040,
// revealed 2026-11-17) are in set 1679 too, and their tooltips list the same bonuses.
//
// The 5-piece row (1302718, Electrocute) disarms a melee attacker when struck, which a boss fight
// does not test, so it is left out.
var ItemSetTheFiveThundersForever = core.NewItemSet(core.ItemSet{
	ID:   1679,
	Name: "The Five Thunders",
	Bonuses: core.RulesetSetBonuses(nil, map[int32]core.ApplyEffect{
		// 18679: +8 all resistances.
		2: func(agent core.Agent) {
			agent.GetCharacter().AddResistances(8)
		},
		// 18378: restores 8 mana per 5 sec.
		3: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.MP5, 8)
		},
		// 450626: a chance on a melee auto attack or a magic spell cast (proc flags 0x14004) to
		// gain 65 spell damage and healing for 10 sec (The Furious Storm, 27775), the row The
		// Elements' 5-piece uses too. The row says 100% with no rate, so the server sets the real
		// one: EV-0144 measured about 1 a minute on landed white swings (Windfury Totem swings
		// included) priced on the weapon's speed and on casts priced on their cast time, with no
		// Stormstrike or other melee special rolling (sim/common/item_sets/forever_dungeon_sets.go).
		4: item_sets.ForeverSpellPowerProc(450626, 27775, "The Furious Storm", item_sets.FuriousStormPPM),
		// 14047: increases damage and healing done by magical spells and effects by up to 23.
		6: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.SpellPower, 23)
		},
	}),
})

var ItemSetTheEarthfury = core.NewItemSet(core.ItemSet{
	Name: "The Earthfury",
	Bonuses: map[int32]core.ApplyEffect{
		// The radius of your totems that affect friendly targets is increased to 30 yd.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// After casting your Healing Wave or Lesser Healing Wave spell, gives you a 25% chance to gain Mana equal to 35% of the base cost of the spell.
		5: func(agent core.Agent) {
			// Nothing to do
		},
		// Your Healing Wave will now jump to additional nearby targets. Each jump reduces the effectiveness of the heal by 80%, and the spell will jump to up to two additional targets.
		8: func(agent core.Agent) {
			// Nothing to do
		},
	},
})

var ItemSetTheTenStorms = core.NewItemSet(core.ItemSet{
	Name: "The Ten Storms",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases the amount healed by Chain Heal to targets beyond the first by 30%.
		3: func(agent core.Agent) {
			// Nothing to do
		},
		// Improves your chance to get a critical strike with Nature spells by 3%.
		5: func(agent core.Agent) {
			shaman := agent.(ShamanAgent).GetShaman()
			shaman.PseudoStats.SchoolBonusCritChance[stats.SchoolIndexNature] += 3 * core.SpellCritRatingPerCritChance
		},
		// When you cast a Healing Wave or Lesser Healing Wave, there is a 25% chance the target also receives a free Lightning Shield that causes 50 Nature damage to attacker on hit.
		8: func(agent core.Agent) {
			// Nothing to do
		},
	},
})

var ItemSetStormcallersGarb = core.NewItemSet(core.ItemSet{
	Name: "Stormcaller's Garb",
	Bonuses: map[int32]core.ApplyEffect{
		// Your Lightning Bolt, Chain Lightning, and Shock spells have a 20% chance to grant up to 50 Nature damage to spells for 8 sec. (Proc chance: 20%)
		3: func(agent core.Agent) {
			shaman := agent.(ShamanAgent).GetShaman()

			buffAura := shaman.RegisterAura(core.Aura{
				ActionID: core.ActionID{SpellID: 26121},
				Label:    "Stormcaller's Wrath",
				Duration: time.Second * 8,
				OnGain: func(aura *core.Aura, sim *core.Simulation) {
					shaman.AddStatDynamic(sim, stats.NaturePower, 50)
				},
				OnExpire: func(aura *core.Aura, sim *core.Simulation) {
					shaman.AddStatDynamic(sim, stats.NaturePower, -50)
				},
			})

			affectedSpellCodes := []int32{SpellCode_ShamanLightningBolt, SpellCode_ShamanChainLightning, SpellCode_ShamanEarthShock, SpellCode_ShamanFlameShock, SpellCode_ShamanFrostShock}

			core.MakeProcTriggerAura(&shaman.Unit, core.ProcTrigger{
				Name:     "Stormcaller Spelldamage Bonus",
				Callback: core.CallbackOnSpellHitDealt,
				Outcome:  core.OutcomeLanded,
				Handler: func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if slices.Contains(affectedSpellCodes, spell.SpellCode) && sim.Proc(0.20, "Stormcaller's Wrath") {
						buffAura.Activate(sim)
					}
				},
			})
		},
		// -0.4 seconds on the casting time of your Chain Heal spell.
		5: func(agent core.Agent) {
		},
	},
})

var ItemSetGiftOfTheGatheringStorm = core.NewItemSet(core.ItemSet{
	Name: "Gift of the Gathering Storm",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases the chain target damage multiplier of your Chain Lightning spell by 5%.
		3: func(agent core.Agent) {
			shaman := agent.(ShamanAgent).GetShaman()
			shaman.RegisterAura(core.Aura{
				Label: "Gift of the Gathering Storm Chain Lightning Bonus",
				OnInit: func(aura *core.Aura, sim *core.Simulation) {
					shaman.ChainLightningBounceCoefficient += 0.05
				},
			})
		},
	},
})

var ItemSetTheEarthshatterer = core.NewItemSet(core.ItemSet{
	Name: "The Earthshatterer",
	Bonuses: map[int32]core.ApplyEffect{
		// Reduces the mana cost of your totem spells by 12%. It multiplies with Totemic Focus.
		2: func(agent core.Agent) {
			shaman := agent.(ShamanAgent).GetShaman()
			shaman.OnSpellRegistered(func(spell *core.Spell) {
				if spell.Flags.Matches(SpellFlagTotem) {
					spell.Cost.Factor *= .88
				}
			})
		},
		// Increases the mana gained from your Mana Spring totems by 25%.
		4: func(agent core.Agent) {
		},
		// Your Healing Wave and Lesser Healing Wave spells have a chance to imbue your target with Totemic Power.
		6: func(agent core.Agent) {
		},
		// Your Lightning Shield spell also grants you 15 mana per 5 sec. while active.
		8: func(agent core.Agent) {
			shaman := agent.(ShamanAgent).GetShaman()
			shaman.RegisterAura(core.Aura{
				Label: "Lightning Shield",
				OnInit: func(_ *core.Aura, _ *core.Simulation) {
					for _, lsAura := range shaman.LightningShieldAuras {
						if lsAura == nil {
							return
						}

						oldOnGain := lsAura.OnGain
						lsAura.OnGain = func(aura *core.Aura, sim *core.Simulation) {
							oldOnGain(aura, sim)
							shaman.AddStatDynamic(sim, stats.MP5, 15)
						}

						oldOnExpire := lsAura.OnExpire
						lsAura.OnExpire = func(aura *core.Aura, sim *core.Simulation) {
							oldOnExpire(aura, sim)
							shaman.AddStatDynamic(sim, stats.MP5, -15)
						}
					}
				},
			})
		},
	},
})

// spiritcallersRageBonuses are the set bonuses of The Spiritcaller's Rage, Forever's crafted level 60
// enhancement set (Spiritcaller Leggings 273932, Grips 273933, Spaulders 273934, Treads 273935, from the
// 1.60.1.70205 client). The 1.60.1.70338 client names its bonus spells "Tier 1" (item set 2110), with
// the same values.
//
// The client pieces got stats in push 114864 and the reveals.
// The set is registered by its ID at the end of the file. We give the same bonuses to
// the synthetic Phase 1 enhancement set below, because it is the only enhancement set Forever has at level 60.
var spiritcallersRageBonuses = map[int32]core.ApplyEffect{
	// Increases your attack speed and casting speed by 1%.
	2: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.PseudoStats.MeleeSpeedMultiplier *= 1.01
		c.PseudoStats.RangedSpeedMultiplier *= 1.01
		c.PseudoStats.CastSpeedMultiplier *= 1.01 // aura 65, multiplies with the rest (Unit.MultiplyCastSpeed)
	},
	// Increases the radius of effect of your beneficial Air and Earth totems by 10 yds.
	3: func(agent core.Agent) {
		// Nothing to do
	},
	// +36 Attack Power against Elementals, and +24 Attack Power since push 114864
	// (core.ForeverTier1AttackPower).
	// Melee and ranged: client 1.60.1.71619 added aura 131 (ranged) beside aura 102, the December
	// 18 hotfix "creature-specific Attack Power set bonuses". The loop covers every attack table.
	4: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.AddStats(core.ForeverTier1AttackPower)
		elementals := core.FilterSlice(c.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
			return unit.MobType == proto.MobType_MobTypeElemental
		})
		core.MakePermanent(c.RegisterAura(core.Aura{
			Label: "Attack Power against Elementals",
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, target := range elementals {
					for _, at := range c.AttackTables[target.UnitIndex] {
						at.BonusAttackPowerTaken += 36
					}
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				for _, target := range elementals {
					for _, at := range c.AttackTables[target.UnitIndex] {
						at.BonusAttackPowerTaken -= 36
					}
				}
			},
		}))
	},
	// Reduces the cooldown of your Stormstrike ability by 0.5 sec.
	5: func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanStormstrike {
				spell.CD.Duration -= time.Millisecond * 500
			}
		})
	},
}

// ItemSetEnhancementSyntheticPhase1 is the set of the synthetic Phase 1 enhancement items
// (tools/database/forever_synthetic_items.go), with The Spiritcaller's Rage bonuses.
var ItemSetEnhancementSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Enhancement Synthetic (Phase 1)",
	Bonuses: spiritcallersRageBonuses,
})

// ItemSetWardenSyntheticPhase1 is the set of the synthetic Phase 1 Warden (shaman tank) items
// (tools/database/forever_synthetic_items_shaman_tank.go), with The Spiritcaller's Rage bonuses like the
// Enhancement set: Forever's melee shaman set, and the only one it has at level 60.
var ItemSetWardenSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Warden Synthetic (Phase 1)",
	Bonuses: spiritcallersRageBonuses,
})

// spiritcallersStormBonuses are the set bonuses of The Spiritcaller's Storm, Forever's elemental Tier 1
// set (item set 2111 in the 1.60.1.70338 client, wago.tools ItemSetSpell and SpellEffect). The client
// links the crafted Spiritcaller Kilt, Gloves, Mantle and Boots (276538 to 276541) to it as well.
//
// The client pieces got stats in push 114864 and the reveals.
// The set is registered by its ID at the end of the file. We give the same bonuses to
// the synthetic Phase 1 elemental set below, the way the enhancement set carries The Spiritcaller's Rage.
var spiritcallersStormBonuses = map[int32]core.ApplyEffect{
	// Improves your chance to hit by 1%. Spell 1300959 has a melee hit and a spell hit aura of 1 each.
	2: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.AddStat(stats.MeleeHit, 1*core.MeleeHitRatingPerHitChance)
		c.AddStat(stats.SpellHit, 1*core.SpellHitRatingPerHitChance)
	},
	// Reduces the cooldown of your Earthbind Totem spell by 2 sec.
	3: func(agent core.Agent) {
		// Nothing to do
	},
	// Increases damage done by your spells and effects by up to 21 when fighting Elementals, and
	// damage and healing by up to 14 since push 114864 (core.ForeverTier1SpellPower).
	4: func(agent core.Agent) {
		c := agent.GetCharacter()
		c.AddStats(core.ForeverTier1SpellPower)
		elementals := core.FilterSlice(c.Env.Encounter.TargetUnits, func(unit *core.Unit) bool {
			return unit.MobType == proto.MobType_MobTypeElemental
		})
		core.MakePermanent(c.RegisterAura(core.Aura{
			Label: "Spell Power against Elementals",
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, target := range elementals {
					for _, at := range c.AttackTables[target.UnitIndex] {
						at.BonusSpellDamageTaken += 21
					}
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				for _, target := range elementals {
					for _, at := range c.AttackTables[target.UnitIndex] {
						at.BonusSpellDamageTaken -= 21
					}
				}
			},
		}))
	},
	// Reduces the cooldown of Lightning Mastery by 30 sec. Client 1.60.1.71309 redesigned the 5 piece
	// (1301711: base points -1000 -> -30000, class mask word 1 16384, Lightning Mastery and its
	// Clearcasting; finding mechanics-20261205-3) in place of Lava Burst's 1 sec, which the November 2
	// notes removed. The sim's Lightning Mastery has no Clearcasting spell of its own with a cooldown,
	// so the cut goes on Lightning Mastery (16166) alone: 2 min - 30 sec = 90 sec under Forever.
	5: func(agent core.Agent) {
		agent.(ShamanAgent).GetShaman().OnSpellRegistered(func(spell *core.Spell) {
			if spell.ActionID.SpellID == 16166 && spell.CD.Timer != nil {
				spell.CD.Duration -= 30 * time.Second
			}
		})
	},
}

// ItemSetElementalSyntheticPhase1 is the set of the synthetic Phase 1 elemental items
// (tools/database/forever_synthetic_items_shaman.go), with The Spiritcaller's Storm bonuses.
var ItemSetElementalSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Elemental Synthetic (Phase 1)",
	Bonuses: spiritcallersStormBonuses,
})

// ItemSetRestorationSyntheticPhase1 carries the bonuses of Forever's Tier 1 Restoration shaman set
// (Molten Core; bonus spells 1300960, 1301059, 1301093 and 1301713 in the client) on two pieces of the
// synthetic Phase 1 Restoration set (tools/database/forever_synthetic_items_shaman_restoration.go), so
// only the 2 piece is live (standards 6; healer_mechanics-20261104-6).
var spiritcallerRestorationBonuses = map[int32]core.ApplyEffect{
	// +10 Spirit (1300960).
	2: func(agent core.Agent) {
		agent.GetCharacter().AddStat(stats.Spirit, 10)
	},
	// The radius of your totems that affect friendly targets is larger (1301059).
	3: func(agent core.Agent) {
		// Nothing to do
	},
	// Increases healing done by up to 26 and damage done by up to 9 for all magical spells and
	// effects (1301093). Spell power heals too, so 9 spell power and 17 healing.
	4: func(agent core.Agent) {
		agent.GetCharacter().AddStats(stats.Stats{stats.HealingPower: 17, stats.SpellPower: 9})
	},
	// Riptide's cooldown 1 sec shorter (1301713, aura 107 on Riptide's cooldown, mask word 2 0x10).
	5: func(agent core.Agent) {
		agent.(ShamanAgent).GetShaman().riptideCooldownCut += time.Second
	},
}

var ItemSetRestorationSyntheticPhase1 = core.NewItemSet(core.ItemSet{
	Name:    "Restoration Synthetic (Phase 1)",
	Bonuses: spiritcallerRestorationBonuses,
})

// The Tier 1 pieces in the client so far carry the set ID and armor only. Push 114864 (2026-12-09,
// build 71346) and the reveals since carry their stats, so the sets are registered by the client's
// set ID, Forever only, and count the real pieces once the item database has them.

var ItemSetSpiritcallersRage = core.NewItemSet(core.ItemSet{
	ID:      2110,
	Name:    "The Spiritcaller's Rage",
	Bonuses: core.RulesetSetBonuses(nil, spiritcallersRageBonuses),
})

var ItemSetSpiritcallersStorm = core.NewItemSet(core.ItemSet{
	ID:      2111,
	Name:    "The Spiritcaller's Storm",
	Bonuses: core.RulesetSetBonuses(nil, spiritcallersStormBonuses),
})

// Item set 2109 is the Restoration Tier 1 set (Spiritcaller Helmet, Epaulets, Breastplate, Gauntlets,
// Pants and Greaves, 280944 to 280951, in the 1.60.1.71346 client). Its bonus spells are the ones above
// (1300960, 1301059, 1301093, 1301713). Push 114864 gave it no second 4 piece bonus (core.ForeverTier1SpellPower).
var ItemSetSpiritcallerRestoration = core.NewItemSet(core.ItemSet{
	ID:      2109,
	Name:    "Spiritcaller Restoration (Tier 1)",
	Bonuses: core.RulesetSetBonuses(nil, spiritcallerRestorationBonuses),
})
