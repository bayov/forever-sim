package shaman

import (
	"slices"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

const (
	// Keep these ordered by ID
	NaturalAlignmentCrystal  = 19344
	WushoolaysCharmOfSpirits = 19956
	TotemOfTides             = 22345
	TotemOfRage              = 22395
	TotemOfTheStorm          = 23199
	TotemOfSustaining        = 23200
	TotemOfThunder           = 228176
	PolishedDriftwoodIcon    = 249398
	TotemOfChargedFlames     = 263412
	FirestormTotem           = 263436
	TidalTotem               = 272431
	TotemOfTheMaelstrom      = 272432
	BurningTotem             = 272433
	TotemOfTheUndergrove     = 278440
	TotemOfElders            = 278963
	TotemOfUrgency           = 279249
	RageOfTheStorm           = 280604
	LightningsGrasp          = 280607
)

func init() {
	core.AddEffectsToTest = false

	// Keep these ordered by name

	// https://www.wowhead.com/classic/item=19344/natural-alignment-crystal
	// Use: Aligns the Shaman with nature, increasing the damage done by spells by 20%, improving heal effects by 20%, and increasing mana cost of spells by 20% for 20 sec.
	// (5 Min Cooldown)
	core.NewItemEffect(NaturalAlignmentCrystal, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()

		duration := time.Second * 20

		aura := shaman.RegisterAura(core.Aura{
			ActionID: core.ActionID{ItemID: NaturalAlignmentCrystal},
			Label:    "Nature Aligned",
			Duration: duration,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				shaman.PseudoStats.SchoolDamageDealtMultiplier.MultiplyMagicSchools(1.20)
				shaman.PseudoStats.HealingDealtMultiplier *= 1.20
				shaman.PseudoStats.SchoolCostMultiplier.AddToAllSchools(20)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				shaman.PseudoStats.SchoolDamageDealtMultiplier.MultiplyMagicSchools(1 / 1.20)
				shaman.PseudoStats.HealingDealtMultiplier /= 1.20
				shaman.PseudoStats.SchoolCostMultiplier.AddToAllSchools(-20)
			},
		})

		spell := shaman.RegisterSpell(core.SpellConfig{
			ActionID: core.ActionID{ItemID: NaturalAlignmentCrystal},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    shaman.NewTimer(),
					Duration: time.Minute * 5,
				},
				SharedCD: core.Cooldown{
					Timer:    shaman.GetOffensiveTrinketCD(),
					Duration: duration,
				},
			},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				aura.Activate(sim)
			},
		})

		shaman.AddMajorCooldown(core.MajorCooldown{
			Spell:    spell,
			Priority: core.CooldownPriorityBloodlust,
			Type:     core.CooldownTypeDPS,
		})
	})

	// https://www.wowhead.com/forever/item=272433/burning-totem
	// Equip: Increases the duration of your Flame Shock ability by 3 sec.
	//
	// Flame Shock ticks every 3 sec, so this is one more tick.
	core.NewItemEffect(BurningTotem, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		core.MakePermanent(shaman.RegisterAura(core.Aura{
			Label: "Burning Totem",
			OnInit: func(aura *core.Aura, sim *core.Simulation) {
				for _, spell := range shaman.FlameShock {
					if spell == nil {
						continue
					}
					for _, dot := range spell.Dots() {
						if dot != nil {
							dot.NumberOfTicks += 1
							dot.RecomputeAuraDuration()
						}
					}
				}
			},
		}))
	})

	// https://www.wowhead.com/forever/item=278963/totem-of-elders
	// Equip: Fire Nova damage extends the duration of your Flame Shock on the target by 1 sec.
	// Against Beasts, this duration is extended by an additional 2 sec.
	//
	// The client (1308939) has the two as dummy auras of 1000 and 2000 ms. Each Fire Nova hit that
	// deals damage on a target with our Flame Shock moves the shock's end by the extension, to at
	// most 12 sec left after the hit (Flame Shock's own duration, without Call of Flame's ticks), so
	// an early hit on a 21 sec shock shortens it. The ticks keep their 3 sec rhythm, and a shock
	// that then ends between two ticks deals one whole tick at its end. User ruling 2026-12-28, from
	// Forever's Warcraft Logs (4 wearers, 84 applications): 25 with an early first hit ended exactly
	// at the last hit + 12, 81 of 84 at or below min(21 + hits, last hit + 12), and 63 of 64 ends
	// between ticks dealt a whole tick there; without the totem, 54 stay at 21 sec. Before, every
	// landed hit pushed the end back with no cap and no tick at a short end.
	core.RegisterItemConditions(TotemOfElders, core.MobTypeCondition(proto.MobType_MobTypeBeast))
	core.NewItemEffect(TotemOfElders, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		const longest = 12 * time.Second
		extender := core.NewDotExtender()
		core.MakePermanent(shaman.RegisterAura(core.Aura{
			Label: "Totem of Elders",
			OnInit: func(aura *core.Aura, sim *core.Simulation) {
				for _, flameShock := range shaman.FlameShock {
					if flameShock == nil {
						continue
					}
					for _, target := range shaman.Env.Encounter.TargetUnits {
						extender.Watch(flameShock.Dot(target))
					}
				}
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if !result.Landed() || result.Damage <= 0 || !slices.Contains(shaman.FireNovaHits, spell) {
					return
				}
				extension := time.Second
				if result.Target.MobType == proto.MobType_MobTypeBeast {
					extension += 2 * time.Second
				}
				for _, flameShock := range shaman.FlameShock {
					if flameShock == nil {
						continue
					}
					extender.Extend(sim, flameShock.Dot(result.Target), extension, longest)
				}
			},
		}))
	})

	// https://www.wowhead.com/forever/item=278440/totem-of-the-undergrove
	// Equip: Shock casts against Undead reduce the remaining cooldown on Stormstrike by 0.5 sec.
	//
	// The client (1307208) has it as a dummy aura of -500 ms on spell casts.
	core.RegisterItemConditions(TotemOfTheUndergrove, core.MobTypeCondition(proto.MobType_MobTypeUndead))
	core.NewItemEffect(TotemOfTheUndergrove, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shocks := []int32{SpellCode_ShamanEarthShock, SpellCode_ShamanFlameShock, SpellCode_ShamanFrostShock}
		core.MakePermanent(shaman.RegisterAura(core.Aura{
			Label: "Totem of The Undergrove",
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				if !slices.Contains(shocks, spell.SpellCode) || shaman.Stormstrike == nil ||
					shaman.CurrentTarget == nil || shaman.CurrentTarget.MobType != proto.MobType_MobTypeUndead {
					return
				}
				cd := &shaman.Stormstrike.CD
				if !cd.IsReady(sim) {
					cd.Set(max(sim.CurrentTime, cd.ReadyAt()-time.Millisecond*500))
				}
			},
		}))
	})

	// https://www.wowhead.com/forever/item=263436/firestorm-totem
	// Equip: Reduces the mana cost of your totems by 5%.
	//
	// The client's mask (1.60.1.70338, spell 1270492) holds every totem and not the Fire Nova
	// spell. We multiply it with Totemic Focus, the way The Earthshatterer's 2 piece does.
	core.NewItemEffect(FirestormTotem, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.Flags.Matches(SpellFlagTotem) && spell.Cost != nil {
				spell.Cost.Factor *= .95
			}
		})
	})

	// https://www.wowhead.com/forever/item=263412/totem-of-charged-flames
	// Equip: Reduces the mana cost of Flame Shock and Lightning Bolt by 5 Mana.
	//
	// The client (spell 1270478) takes 5 off before the percent cost cuts.
	core.NewItemEffect(TotemOfChargedFlames, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if (spell.SpellCode == SpellCode_ShamanFlameShock || spell.SpellCode == SpellCode_ShamanLightningBolt) && spell.Cost != nil {
				spell.Cost.FlatModifier -= 5
			}
		})
	})

	// https://www.wowhead.com/forever/item=228176/totem-of-thunder
	// Equip: Increases the critical strike chance of Lightning Bolt by 1%.
	//
	// Lightning Overload's copies share the bolt's spell code, so they get it too.
	core.NewItemEffect(TotemOfThunder, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanLightningBolt {
				spell.BonusCritRating += 1 * core.SpellCritRatingPerCritChance
			}
		})
	})

	// https://www.wowhead.com/forever/item=280607/lightnings-grasp
	// Equip: Increases the critical strike chance of your Lightning Bolt spell by 1%.
	//
	// It's the caster choice from the level 30 shaman quest that gives Rage of the Storm. Like
	// Totem of Thunder, it reaches Lightning Overload's copies too.
	core.NewItemEffect(LightningsGrasp, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanLightningBolt {
				spell.BonusCritRating += 1 * core.SpellCritRatingPerCritChance
			}
		})
	})

	// https://www.wowhead.com/forever/item=272432/totem-of-the-maelstrom
	// Equip: Your Lightning Bolt ability can now also trigger the Maelstrom Weapon talent, but with a 50% reduced chance.
	//
	// Forever first named it Totem of the Storm, like the Classic relic (23199), and renamed it
	// in client build 1.60.1.71139.
	core.NewItemEffect(TotemOfTheMaelstrom, func(agent core.Agent) {
		agent.(ShamanAgent).GetShaman().lightningBoltTriggersMaelstrom = true
	})

	// https://www.wowhead.com/forever/item=249398/polished-driftwood-icon
	// Equip: Allows 8% of your Mana regeneration to continue while casting.
	//
	// Enchanters make it (Enchanting, Forever).
	core.NewItemEffect(PolishedDriftwoodIcon, func(agent core.Agent) {
		agent.(ShamanAgent).GetShaman().PseudoStats.SpiritRegenRateCasting += .08
	})

	// Tidal Totem (272431, a level 60 drop): "Reduces the Mana cost of your Healing Wave ability by
	// 5%." Client 1.60.1.70753, spell 1291076: a 5% cost modifier (aura 108) on Healing Wave's mask
	// (0x40), a factor like Tidal Focus's.
	core.NewItemEffect(TidalTotem, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanHealingWave && spell.Cost != nil {
				spell.Cost.Factor *= 0.95
			}
		})
	})

	// Totem of Tides (22345, Classic's Totem of Rebirth, a Scholomance drop): Forever's is
	// "Reduces the Mana cost of Riptide by 5%." (client 1.60.1.70938 tooltip on foreverchanges.pro,
	// revealed 2026-11-16; https://foreverchanges.pro/item/22345). A 5% cost factor like Tidal
	// Totem's on every Riptide rank.
	core.NewItemEffect(TotemOfTides, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanRiptide && spell.Cost != nil {
				spell.Cost.Factor *= 0.95
			}
		})
	})

	// Totem of Urgency (279249, crafted): "Increases the critical strike chance of your Lesser
	// Healing Wave spell by 4%." Client 1.60.1.70753, spell 1306448: +4% crit (aura 107) on Lesser
	// Healing Wave's mask (0x80).
	core.NewItemEffect(TotemOfUrgency, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanLesserHealingWave {
				spell.BonusCritRating += 4 * core.SpellCritRatingPerCritChance
			}
		})
	})

	// https://www.wowhead.com/forever/item=280604/rage-of-the-storm
	// Equip: Increases the damage dealt by your Stormstrike ability by 10%.
	core.NewItemEffect(RageOfTheStorm, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanStormstrike {
				spell.DamageMultiplierAdditive += 0.10
			}
		})
	})

	// https://www.wowhead.com/classic/item=23199/totem-of-the-storm
	// Equip: Increases damage done by Chain Lightning and Lightning Bolt by up to 33.
	core.NewItemEffect(TotemOfTheStorm, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spell.SpellCode == SpellCode_ShamanLightningBolt || spell.SpellCode == SpellCode_ShamanChainLightning {
				spell.BonusDamage += 33
			}
		})
	})

	// Totem of Rage
	// Equip: Increases damage done by Earth Shock, Flame Shock, and Frost Shock by up to 30.
	// Acts as extra 30 spellpower for shocks.
	//
	// Forever: "Increases the damage of your Shock spells by 2%" (27859, client 1.60.1.70959).
	// Its first effect is aura 108 (a percent modifier) on the damage of Earth, Flame and Frost
	// Shock (class mask 0x90100000). Its second adds 2% to Flame Shock's damage over time (misc
	// 22, mask 0x10000000). So every hit and tick of our shocks does 2% more. It adds to the other
	// percent modifiers like Concussion, so it goes into DamageMultiplierAdditive as Concussion
	// does. The flat 30 is gone.
	core.NewItemEffect(TotemOfRage, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		forever := shaman.Env.IsForever()
		affectedSpellCodes := []int32{SpellCode_ShamanEarthShock, SpellCode_ShamanFlameShock, SpellCode_ShamanFrostShock}
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if !slices.Contains(affectedSpellCodes, spell.SpellCode) {
				return
			}
			if forever {
				spell.DamageMultiplierAdditive += 0.02
			} else {
				spell.BonusDamage += 30
			}
		})
	})

	// https://www.wowhead.com/classic/item=19956/wushoolays-charm-of-spirits
	// Use: Increases the damage dealt by your Lightning Shield spell by 100% for 20 sec. (3 Min Cooldown)
	core.NewItemEffect(WushoolaysCharmOfSpirits, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()

		duration := time.Second * 20
		actionID := core.ActionID{ItemID: WushoolaysCharmOfSpirits}

		var affectedSpells []*core.Spell

		aura := shaman.RegisterAura(core.Aura{
			ActionID: actionID,
			Label:    "Wushoolay's Charm of Spirits",
			Duration: time.Second * 20,
			OnInit: func(aura *core.Aura, sim *core.Simulation) {
				affectedSpells = core.FilterSlice(
					shaman.LightningShieldProcs,
					func(spell *core.Spell) bool { return spell != nil },
				)
			},
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, spell := range affectedSpells {
					spell.DamageMultiplier *= 2
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				for _, spell := range affectedSpells {
					spell.DamageMultiplier /= 2
				}
			},
		})

		spell := shaman.RegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolNature,
			ProcMask:    core.ProcMaskEmpty,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagOffensiveEquipment,
			Cast: core.CastConfig{
				CD: core.Cooldown{
					Timer:    shaman.NewTimer(),
					Duration: time.Minute * 3,
				},
				SharedCD: core.Cooldown{
					Timer:    shaman.GetOffensiveTrinketCD(),
					Duration: duration,
				},
			},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				aura.Activate(sim)
			},
		})

		shaman.AddMajorCooldown(core.MajorCooldown{
			Spell:    spell,
			Priority: core.CooldownPriorityDefault,
			Type:     core.CooldownTypeDPS,
		})
	})

	core.AddEffectsToTest = true
}
