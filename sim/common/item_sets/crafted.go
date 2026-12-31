package item_sets

import (
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Keep these in alphabetical order.

// https://www.wowhead.com/classic/item-set=489/black-dragon-mail
//
// The set has three pieces, so Classic's 4-piece (+10 Fire Resistance) was never reached, and
// Forever's client has no row for it (ItemSetSpell, 1.60.1.71619). Under Forever the 2-piece's hit
// (15464) is melee and spell hit, as wowsims/forever has it.
var ItemSetBlackDragonMail = core.NewItemSet(core.ItemSet{
	Name: "Black Dragon Mail",
	ID:   489,
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// Improves your chance to hit by 1%.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.MeleeHit, 1)
		},
		// Improves your chance to get a critical strike by 2%.
		3: blackDragonMailCrit,
	}, map[int32]core.ApplyEffect{
		// 15464: +1% hit with melee attacks and with spells.
		2: core.SetBonusStats(stats.Stats{stats.MeleeHit: 1, stats.SpellHit: 1}),
		// 7598: +2% crit with melee and ranged attacks.
		3: blackDragonMailCrit,
	}),
})

func blackDragonMailCrit(agent core.Agent) {
	agent.GetCharacter().AddStat(stats.MeleeCrit, 2*core.CritRatingPerCritChance)
}

// https://www.wowhead.com/classic/item-set=491/blue-dragon-mail
var ItemSetBlueDragonMail = core.NewItemSet(core.ItemSet{
	Name: "Blue Dragon Mail",
	ID:   491,
	Bonuses: map[int32]core.ApplyEffect{
		// +4 All Resistances.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddResistances(4)
		},
		// Increases damage and healing done by magical spells and effects by up to 28.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.SpellPower, 28)
		},
	},
})

// https://www.wowhead.com/classic/item-set=443/bloodsoul-embrace
var ItemSetBloodsoulEmbrace = core.NewItemSet(core.ItemSet{
	Name: "Bloodsoul Embrace",
	Bonuses: map[int32]core.ApplyEffect{
		// Restores 12 mana per 5 sec (21636, at 3 pieces: client 1.60.1.71619 and Classic).
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.MP5, 12)
		},
	},
})

// https://www.wowhead.com/classic/item-set=421/bloodvine-garb
var ItemSetBloodvineGarb = core.NewItemSet(core.ItemSet{
	Name: "Bloodvine Garb",
	Bonuses: map[int32]core.ApplyEffect{
		// Improves your chance to get a critical strike with spells by 2%.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			if character.HasProfession(proto.Profession_Tailoring) {
				character.AddStat(stats.SpellCrit, 2*core.SpellCritRatingPerCritChance)
			}
		},
	},
})

// https://www.wowhead.com/classic/item-set=442/blood-tiger-harness
//
// The client's set requires Leatherworking 300 (ItemSet RequiredSkill 165, 1.60.1.71619), as
// wowsims/forever has it.
var ItemSetBloodTigerHarness = core.NewItemSet(core.ItemSet{
	Name: "Blood Tiger Harness",
	Bonuses: map[int32]core.ApplyEffect{
		// Improves your chance to get a critical strike by 1%.
		// Improves your chance to get a critical strike with spells by 1%.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			if !character.HasProfession(proto.Profession_Leatherworking) {
				return
			}
			character.AddStat(stats.MeleeCrit, 1*core.CritRatingPerCritChance)
			character.AddStat(stats.SpellCrit, 1*core.SpellCritRatingPerCritChance)
		},
	},
})

// https://www.wowhead.com/classic/item-set=143/devilsaur-armor
var ItemSetDevilsaurArmor = core.NewItemSet(core.ItemSet{
	Name: "Devilsaur Armor",
	ID:   143,
	Bonuses: map[int32]core.ApplyEffect{
		// Improves your chance to hit by 2%. Under Forever the 2-piece casts 460230, "Improves your
		// chance to hit with all spells and attacks by 2%" (client 1.60.1.71091: ItemSetSpell 7872,
		// set 143 at 2 pieces; SpellEffect auras 54 and 55, melee and spell hit, 2 each).
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.MeleeHit, 2*core.MeleeHitRatingPerHitChance)
			if character.Env.IsForever() {
				character.AddStat(stats.SpellHit, 2*core.SpellHitRatingPerHitChance)
			}
		},
	},
})

// https://www.wowhead.com/classic/item-set=490/green-dragon-mail
var ItemSetGreenDragonMail = core.NewItemSet(core.ItemSet{
	Name: "Green Dragon Mail",
	ID:   490,
	Bonuses: map[int32]core.ApplyEffect{
		// Restores 3 mana per 5 sec.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.MP5, 3)
		},
		// Allows 15% of your Mana regeneration to continue while casting.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.PseudoStats.SpiritRegenRateCasting += .15
		},
	},
})

// https://www.wowhead.com/classic/item-set=321/imperial-plate
//
// Forever reworked the set (client ItemSetSpell, as wowsims/forever's items_sets.go has it): the
// Imperial Plate Gauntlets (250589) join the seven Classic pieces, and every bonus is new. The
// 4-piece bonus (1302372) keeps movement speed from dropping below 80% and has no place in the sim.
var ItemSetImperialPlate = core.NewItemSet(core.ItemSet{
	ID:   321,
	Name: "Imperial Plate",
	Bonuses: core.RulesetSetBonuses(map[int32]core.ApplyEffect{
		// +100 Armor.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Armor, 100)
		},
		// +28 Attack Power.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.AttackPower, 28)
			character.AddStat(stats.RangedAttackPower, 28)
		},
		// +18 Stamina.
		4: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.Stamina, 18)
		},
	}, map[int32]core.ApplyEffect{
		// 13385: Increased Defense +7.
		2: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.Defense, 7)
		},
		// 1251990: Improves your chance to hit by 1%, with melee and ranged attacks and with spells.
		3: func(agent core.Agent) {
			agent.GetCharacter().AddStats(stats.Stats{
				stats.MeleeHit: 1 * core.MeleeHitRatingPerHitChance,
				stats.SpellHit: 1 * core.SpellHitRatingPerHitChance,
			})
		},
		// 1251984: +20 Strength.
		5: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.Strength, 20)
		},
		// 1251991: Improves your chance to get a critical strike by 1%, with every school.
		6: func(agent core.Agent) {
			agent.GetCharacter().AddStats(stats.Stats{
				stats.MeleeCrit: 1 * core.CritRatingPerCritChance,
				stats.SpellCrit: 1 * core.SpellCritRatingPerCritChance,
			})
		},
	}),
})

// https://www.wowhead.com/forever/item-set=1968/blessed-plate
//
// New in Forever (Blacksmithing, items 250586 to 250594), so it has bonuses under Forever only. The
// 4-piece bonus (1302375) restores 20 health every 5 sec to party members within 10 yards, which
// the sim does not track.
var ItemSetBlessedPlate = core.NewItemSet(core.ItemSet{
	ID:   1968,
	Name: "Blessed Plate",
	Bonuses: core.RulesetSetBonuses(nil, map[int32]core.ApplyEffect{
		// 14673: Increased Shadow Resistance +10.
		2: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.ShadowResistance, 10)
		},
		// 1252009: +20 Strength.
		3: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.Strength, 20)
		},
		// 1252013: Improves your chance to hit by 2%.
		5: func(agent core.Agent) {
			agent.GetCharacter().AddStats(stats.Stats{
				stats.MeleeHit: 2 * core.MeleeHitRatingPerHitChance,
				stats.SpellHit: 2 * core.SpellHitRatingPerHitChance,
			})
		},
		// 21518: Increases damage done by Holy spells and effects by up to 29.
		6: func(agent core.Agent) {
			agent.GetCharacter().AddStat(stats.HolyPower, 29)
		},
	}),
})

// https://www.wowhead.com/classic/item-set=144/ironfeather-armor
var ItemSetIronfeatherArmor = core.NewItemSet(core.ItemSet{
	Name: "Ironfeather Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// Increases damage and healing done by magical spells and effects by up to 20.
		2: func(agent core.Agent) {
			character := agent.GetCharacter()
			character.AddStat(stats.SpellPower, 20)
		},
	},
})

// https://www.wowhead.com/classic/item-set=142/stormshroud-armor
var ItemSetStormshroudArmor = core.NewItemSet(core.ItemSet{
	Name: "Stormshroud Armor",
	Bonuses: map[int32]core.ApplyEffect{
		// 5% chance of dealing 15 to 25 Nature damage on a successful melee attack.
		2: func(a core.Agent) {
			char := a.GetCharacter()
			proc := char.RegisterSpell(core.SpellConfig{
				ActionID:    core.ActionID{SpellID: 18980},
				SpellSchool: core.SpellSchoolNature,
				DefenseType: core.DefenseTypeMagic,
				ProcMask:    core.ProcMaskEmpty,

				DamageMultiplier: 1,
				ThreatMultiplier: 1,

				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealDamage(sim, target, sim.Roll(15, 25), spell.OutcomeMagicHitAndCrit)
				},
			})
			char.RegisterAura(core.Aura{
				Label:    "Lightning",
				ActionID: core.ActionID{SpellID: 18979},
				Duration: core.NeverExpires,
				OnReset: func(aura *core.Aura, sim *core.Simulation) {
					aura.Activate(sim)
				},
				OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskMelee) {
						return
					}
					if sim.RandomFloat("Lightning") < 0.05 {
						proc.Cast(sim, result.Target)
					}
				},
			})
		},
		// 2% chance on melee attack of restoring 30 energy (Classic). Forever: 3% chance of restoring
		// 18 energy (Blizzard hotfixes, November 20, 2026: "changed to a 3% chance (was 4%) on melee
		// attack of restoring 18 energy (was 30)"), confirmed by server hotfix push 114204 (wago.tools:
		// SpellAuraOptions 134496 ProcChance 4 -> 3, SpellEffect 700855 30 -> 18).
		3: func(a core.Agent) {
			char := a.GetCharacter()
			if !char.HasEnergyBar() {
				return
			}
			chance, energy := 0.02, 30.0
			if char.Env.IsForever() {
				chance, energy = 0.03, 18.0
			}
			metrics := char.NewEnergyMetrics(core.ActionID{SpellID: 23863})
			proc := char.RegisterSpell(core.SpellConfig{
				ActionID:    core.ActionID{SpellID: 23864},
				SpellSchool: core.SpellSchoolNature,
				ApplyEffects: func(sim *core.Simulation, u *core.Unit, spell *core.Spell) {
					char.AddEnergy(sim, energy, metrics)
				},
			})
			char.RegisterAura(core.Aura{
				Label:    "Revitalize",
				ActionID: core.ActionID{SpellID: 18979},
				Duration: core.NeverExpires,
				OnReset: func(aura *core.Aura, sim *core.Simulation) {
					aura.Activate(sim)
				},
				OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskMelee) {
						return
					}
					if sim.RandomFloat("Revitalize") < chance {
						proc.Cast(sim, result.Target)
					}
				},
			})

		},
		// +14 Attack Power.
		4: func(a core.Agent) {
			a.GetCharacter().AddStat(stats.AttackPower, 14)
			a.GetCharacter().AddStat(stats.RangedAttackPower, 14)
		},
	},
})

// https://www.wowhead.com/classic/item-set=444/the-darksoul
//
// The client's set requires Blacksmithing 300 (ItemSet RequiredSkill 164, 1.60.1.71619).
var ItemSetTheDarksoul = core.NewItemSet(core.ItemSet{
	Name: "The Darksoul",
	Bonuses: map[int32]core.ApplyEffect{
		// Increased Defense +20 (21416, at 3 pieces: client 1.60.1.71619 and Classic).
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			if character.HasProfession(proto.Profession_Blacksmithing) {
				character.AddStat(stats.Defense, 20)
			}
		},
	},
})

// https://www.wowhead.com/classic/item-set=141/volcanic-armor
var ItemSetVolcanicArmor = core.NewItemSet(core.ItemSet{
	Name: "Volcanic Armor",
	ID:   141,
	Bonuses: map[int32]core.ApplyEffect{
		// 5% chance of dealing 15 to 25 Fire damage on a successful melee attack.
		3: func(agent core.Agent) {
			character := agent.GetCharacter()
			procSpell := character.RegisterSpell(core.SpellConfig{
				ActionID:    core.ActionID{SpellID: 9057},
				SpellSchool: core.SpellSchoolFire,
				DefenseType: core.DefenseTypeMagic,
				ProcMask:    core.ProcMaskEmpty,

				DamageMultiplier: 1,
				ThreatMultiplier: 1,

				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealDamage(sim, target, sim.Roll(15, 25), spell.OutcomeMagicHitAndCrit)
				},
			})

			core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
				Name:       "Firebolt Trigger (Volcanic Armor)",
				Callback:   core.CallbackOnSpellHitDealt,
				Outcome:    core.OutcomeLanded,
				ProcMask:   core.ProcMaskMelee,
				ProcChance: .05,
				Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
					procSpell.Cast(sim, result.Target)
				},
			})
		},
	},
})
