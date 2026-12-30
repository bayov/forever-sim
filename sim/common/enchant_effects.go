package common

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// RevelationEffectID is Forever's Enchant Weapon - Revelation, by its spell ID like the other
// new Forever enchants (tools/database/forever_enchants.go).
const RevelationEffectID = 1248805

// InsightEffectID is Forever's Enchant Weapon - Insight (client enchant 8216), by its spell ID like
// the other new Forever enchants.
const InsightEffectID = 1248757

// Insight's proc (client 1.60.1.71346: enchant 8216 casts 1248758, aura 42 that triggers 1299796).
const (
	InsightICD      = 45 * time.Second // ProcCategoryRecovery 45000
	InsightDuration = 10 * time.Second // 1299796's DurationIndex 1
	InsightBuffID   = 1299796
)

// InsightProcChance is Insight's chance a roll (SpellAuraOptions ProcChance 35). Tests set it to 1.
var InsightProcChance = 0.35

// RevelationProcChance, when 0 or more, replaces Revelation's chance for every class (rotopt's
// -revelation-chance). Below 0 the sim uses RevelationClassChance.
var RevelationProcChance = -1.0

// RevelationClassChance is the chance of a landed direct spell hit that does not crit to give
// Revelation, by class, for a level 60 wearer on spells at most 12 levels under them: the enchant's
// 8% for every class that gains it (user ruling 2026-12-30, Forever's Warcraft Logs after the Dec 22
// reset: mage 7.49% [6.66, 8.39] of 10,888 rolls, warlock 8.49%, priest 8.99%, all classes 7.63%
// [6.97, 8.31]; crits don't roll, and each Arcane Missiles missile and Hellfire tick does). It is
// wowsims/forever's 0.08 from the enchant's effect (sim/common/forever/enchants.go:428). Before, the
// sim took the class rates of their EV-0149 counts on 1,356 reports (mage 8.94% of 312,128 rolls,
// warlock 8.84%, priest 8.65%, druid 7.90%, shaman 7.30%, paladin 7.02%), which the new count
// doesn't bear out for the mage; until 2026-11-25 it gave every class 7.2%, a guess. No warrior or
// rogue gains Revelation in the logs, so they have none. The tooltip's fall with the wearer's crit
// (about 0.27 points a crit percent in EV-0149's logs) has no formula yet and is left out.
var RevelationClassChance = map[proto.Class]float64{
	proto.Class_ClassMage:    0.08,
	proto.Class_ClassWarlock: 0.08,
	proto.Class_ClassPriest:  0.08,
	proto.Class_ClassDruid:   0.08,
	proto.Class_ClassShaman:  0.08,
	proto.Class_ClassPaladin: 0.08,
	proto.Class_ClassHunter:  0.08,
}

// revelationLevelShare is the share of Revelation's chance a spell of learnLevel keeps for a
// wearer of level: all of it down to 12 levels under the wearer, none from 32 under, and a straight
// line between (EV-0149, clamp((SpellLevel + 32 - level) / 20, 0, 1)). A spell with no level of its
// own keeps all of it.
func revelationLevelShare(level int32, learnLevel int) float64 {
	if learnLevel <= 0 {
		return 1
	}
	return max(0, min(1, float64(learnLevel+32-int(level))/20))
}

// revelationNoShare are the spells that keep none of Revelation's chance: Touch of the Grave's procs
// (1260189, 1260201) and its drain (1260198). Under Forever's Warcraft Logs (user ruling 2026-12-27)
// 2 of 552 landed non-crit drains gave it (0.36%), where the full chance would give about 50. Before,
// the drain had no rank, so it kept the full chance. Other spells with no rank keep it, so a high
// level class spell without one still rolls. The item procs lean the same way (Soul Link 0 of 142,
// Reeking Miasma 0 of 123, Flametongue 0 of 53, Windfury 0 of 25), which is left open.
var revelationNoShare = map[int32]bool{1260189: true, 1260198: true, 1260201: true}

// revelationDotOnly are casts that only put up a dot but lack SpellFlagPureDot: Insect Swarm's ranks
// and Siphon Life's. Like Corruption, Shadow Word: Pain and Bane of Agony (PureDot), they don't spend
// Revelation (user ruling 2026-12-27, Forever's Warcraft Logs: Siphon Life 0 of 10 casts with it
// up, Insect Swarm 2 of 16, against Corruption 0 of 51, Shadow Word: Pain 0 of 20, Bane of Agony 1
// of 25). Before, these two spent it.
var revelationDotOnly = map[int32]bool{
	5570: true, 24974: true, 24975: true, 24976: true, 24977: true, // Insect Swarm
	18265: true, 18879: true, 18880: true, 18881: true, // Siphon Life
}

// revelationLingers are Fireball's and Pyroblast's ranks: a cast of one spends Revelation at the end
// of its moment, not at once, so an instant cast in the same ms crits by it too. Under Forever's
// Warcraft Logs (user ruling 2026-12-27) an instant in the same ms as the hard cast that spent it
// crit 8 of 8 times after Fireball and 13 of 15 after Pyroblast, but at its normal rate after
// Scorch (13 of 42), Arcane Blast (5 of 31), Arcane Wrath (3 of 13) and Frostbolt (10 of 18). A game
// quirk with no rule behind it that we know of.
var revelationLingers = map[int32]bool{
	133: true, 143: true, 145: true, 3140: true, 8400: true, 8401: true, 8402: true, // Fireball
	10148: true, 10149: true, 10150: true, 10151: true, 25306: true,
	11366: true, 12505: true, 12522: true, 12523: true, 12524: true, 12525: true, 12526: true, 18809: true, // Pyroblast
}

func init() {
	core.AddEffectsToTest = false

	///////////////////////////////////////////////////////////////////////////
	//                        All effects ordered by ID
	///////////////////////////////////////////////////////////////////////////

	// Ranged Scopes
	core.AddWeaponEffect(32, func(agent core.Agent, _ proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.Ranged()
		w.BaseDamageMin += 2
		w.BaseDamageMax += 2
	})

	// Accurate Scope
	core.AddWeaponEffect(33, func(agent core.Agent, _ proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.Ranged()
		w.BaseDamageMin += 3
		w.BaseDamageMax += 3
	})

	// Weapon - Fiery Blaze
	core.NewEnchantEffect(36, func(agent core.Agent) {
		character := agent.GetCharacter()

		procMask := character.GetProcMaskForEnchant(36)
		procChance := 0.15

		procSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 6296},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskSpellDamage,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				for _, aoeTarget := range sim.Encounter.ActiveTargetUnits {
					damage := sim.Roll(9, 13)
					spell.CalcAndDealDamage(sim, aoeTarget, damage, spell.OutcomeMagicHitAndCrit)
				}

			},
		})

		aura := character.GetOrRegisterAura(core.Aura{
			Label:    "Fiery Blaze",
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if !result.Landed() || !spell.ProcMask.Matches(procMask) || spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
					return
				}

				if sim.RandomFloat("Fiery Blaze") < procChance {
					procSpell.Cast(sim, result.Target)
				}
			},
		})

		character.ItemSwap.RegisterOnSwapItemForEffect(36, aura)
	})

	// Weapon - Lesser Striking
	core.AddWeaponEffect(241, func(agent core.Agent, slot proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.MH()
		if slot == proto.ItemSlot_ItemSlotOffHand {
			w = agent.GetCharacter().AutoAttacks.OH()
		}
		w.BaseDamageMin += 2
		w.BaseDamageMax += 2
	})

	// Weapon - Beast Slaying
	core.AddWeaponEffect(249, func(agent core.Agent, slot proto.ItemSlot) {
		character := agent.GetCharacter()

		if character.CurrentTarget.MobType == proto.MobType_MobTypeBeast {
			w := character.AutoAttacks.MH()
			if slot == proto.ItemSlot_ItemSlotOffHand {
				w = character.AutoAttacks.OH()
			}

			w.BaseDamageMin += 2
			w.BaseDamageMax += 2

			w = character.AutoAttacks.Ranged()
			w.BaseDamageMin += 2
			w.BaseDamageMax += 2
		}
	})

	// Weapon - Minor Striking
	core.AddWeaponEffect(250, func(agent core.Agent, slot proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.MH()
		if slot == proto.ItemSlot_ItemSlotOffHand {
			w = agent.GetCharacter().AutoAttacks.OH()
		}
		w.BaseDamageMin += 1
		w.BaseDamageMax += 1
	})

	// Deadly Scope
	core.AddWeaponEffect(663, func(agent core.Agent, _ proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.Ranged()
		w.BaseDamageMin += 5
		w.BaseDamageMax += 5
	})

	// Sniper Scope
	core.AddWeaponEffect(664, func(agent core.Agent, _ proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.Ranged()
		w.BaseDamageMin += 7
		w.BaseDamageMax += 7
	})

	// Weapon - Fiery Weapon
	core.AddWeaponEffect(803, func(agent core.Agent, _ proto.ItemSlot) {
		character := agent.GetCharacter()

		procMask := character.GetProcMaskForEnchant(803)
		ppmm := character.AutoAttacks.NewPPMManager(6.0, procMask)

		procMaskOnAuto := core.ProcMaskDamageProc     // Both spell and melee proc combo
		procMaskOnSpecial := core.ProcMaskSpellDamage // TODO: check if core.ProcMaskSpellDamage remains on special
		// Under Forever the hit is a proc when a special sets it off too, as it is on a white swing.
		//
		// 13897 is a spell that enchant 803 triggers, so only auras with Can Proc From Procs
		// (Attributes[3] 0x04000000) hear it. Elemental Devastation (30160) lacks it, and on Warcraft
		// Logs 0 of 36 lone Fiery Weapon crits from 4 Enhancement shamans with it at 3/3 gave the buff,
		// while 81 of 81 of their shock and Lightning Bolt crits did (2026-12-20). On the beta
		// Flametongue Weapon, Flametongue Totem and Fire Nova crits never gave it either. Until then
		// a Fiery Weapon crit off Stormstrike or a Windfury attack gave Elemental Devastation, and
		// Prism of Duality, Judgement of Wisdom and Water Shield heard it too.
		if character.Env.IsForever() {
			procMaskOnSpecial = procMaskOnAuto
		}

		procSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 13897},
			SpellSchool: core.SpellSchoolFire,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    procMaskOnAuto,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 40, spell.OutcomeMagicHitAndCrit)
			},
		})

		aura := core.MakePermanent(character.GetOrRegisterAura(core.Aura{
			Label: "Fiery Weapon",
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if !result.Landed() || spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
					return
				}
				for i := core.WeaponProcRolls(spell); i > 0; i-- {
					if ppmm.Proc(sim, spell.ProcMask, "Fiery Weapon") {
						if spell.ProcMask.Matches(core.ProcMaskMeleeSpecial) {
							procSpell.ProcMask = procMaskOnSpecial
						} else {
							procSpell.ProcMask = procMaskOnAuto
						}
						procSpell.Cast(sim, result.Target)
					}
				}
			},
		}))

		character.ItemSwap.RegisterOnSwapItemForEffectWithPPMManager(803, 6.0, &ppmm, aura)
	})

	// Weapon - Greater Striking
	core.AddWeaponEffect(805, func(agent core.Agent, slot proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.MH()
		if slot == proto.ItemSlot_ItemSlotOffHand {
			w = agent.GetCharacter().AutoAttacks.OH()
		}
		w.BaseDamageMin += 4
		w.BaseDamageMax += 4
	})

	// Weapon - Lesser Beastslayer
	core.AddWeaponEffect(853, func(agent core.Agent, slot proto.ItemSlot) {
		character := agent.GetCharacter()

		if character.CurrentTarget.MobType == proto.MobType_MobTypeBeast {
			w := character.AutoAttacks.MH()
			if slot == proto.ItemSlot_ItemSlotOffHand {
				w = character.AutoAttacks.OH()
			}

			w.BaseDamageMin += 6
			w.BaseDamageMax += 6

			w = character.AutoAttacks.Ranged()
			w.BaseDamageMin += 6
			w.BaseDamageMax += 6
		}
	})

	// Weapon - Lesser Elemental Slayer
	core.AddWeaponEffect(854, func(agent core.Agent, slot proto.ItemSlot) {
		character := agent.GetCharacter()

		if character.CurrentTarget.MobType == proto.MobType_MobTypeElemental {
			w := character.AutoAttacks.MH()
			if slot == proto.ItemSlot_ItemSlotOffHand {
				w = character.AutoAttacks.OH()
			}

			w.BaseDamageMin += 6
			w.BaseDamageMax += 6

			w = character.AutoAttacks.Ranged()
			w.BaseDamageMin += 6
			w.BaseDamageMax += 6
		}
	})

	// Boots - Minor Speed
	core.NewEnchantEffect(911, func(agent core.Agent) {
		character := agent.GetCharacter()

		character.RegisterAura(core.Aura{
			Label: "Minor Speed",
			OnInit: func(aura *core.Aura, sim *core.Simulation) {
				character.AddMoveSpeedModifier(&core.ActionID{SpellID: 13889}, 1.08)
			},
		})
	})

	// Weapon - Striking
	core.AddWeaponEffect(943, func(agent core.Agent, slot proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.MH()
		if slot == proto.ItemSlot_ItemSlotOffHand {
			w = agent.GetCharacter().AutoAttacks.OH()
		}
		w.BaseDamageMin += 3
		w.BaseDamageMax += 3
	})

	// Forever's 2H Minor Impact, Lesser Impact and Impact: +4, +5 and +6 damage, up from 1.12's
	// +2, +3 and +5. They have effect IDs of their own, see tools/database/forever_enchants.go.
	//
	// Greater Impact and Superior Impact keep 1.12's +7 and +9 (hyjal.cc recipe pages) and its
	// effect IDs, 963 and 1896.
	for effectID, damage := range map[int32]float64{7745: 4, 13529: 5, 13695: 6, 963: 7, 1896: 9} {
		core.AddWeaponEffect(effectID, func(agent core.Agent, slot proto.ItemSlot) {
			w := agent.GetCharacter().AutoAttacks.MH()
			w.BaseDamageMin += damage
			w.BaseDamageMax += damage
		})
	}

	// Forever's Weapon - Insight (Enchanting 140): a spell of ours that lands may double our Spirit
	// for 10 sec (1299796: aura 137, MOD_TOTAL_STAT_PERCENTAGE, +100%, misc B 16 = Spirit), 35% a
	// time, at most once in 45 sec (client 1.60.1.71346, 1248758's SpellAuraOptions).
	//
	// What rolls it: 1248758's ProcTypeMask 0x14000 is a helpful (0x4000) or harmful (0x10000) magic
	// spell we deal, with no hit mask, so one that lands, and not a periodic tick (0x40000, not in the
	// mask). The game rolls once a target the spell lands on, so a Chain Heal or Prayer of Healing
	// rolls for each player it heals. In the sim that is:
	//   - each direct heal of a heal spell (OnHealDealt), one roll a target;
	//   - each landed direct hit of a damage spell, a debuff's application too (OnSpellHitDealt),
	//     not melee or ranged attacks;
	//   - a helpful heal spell that lands with no direct heal (a HoT's application, Power Word: Shield,
	//     Prayer of Mending on its first target), one roll as its cast completes.
	// Spells cast by a proc (SpellFlagPassiveSpell: Prayer of Mending's jumps, item procs) roll
	// nothing: an aura's proc does not trigger another without the client's "can proc from procs"
	// attribute. Warcraft Logs: 64 of 99 Forever raid healers wear it, with 14-19% uptime
	// (orchestration/tankheal_logs_plan/heal_rules.md, G9).
	core.AddWeaponEffect(InsightEffectID, func(agent core.Agent, _ proto.ItemSlot) {
		character := agent.GetCharacter()
		if character.HasAura("Insight Weapon") {
			return // On the other weapon too. They share the buff.
		}
		spirit := character.NewDynamicMultiplyStat(stats.Spirit, 2)
		buff := character.RegisterAura(core.Aura{
			Label:    "Insight",
			ActionID: core.ActionID{SpellID: InsightBuffID},
			Duration: InsightDuration,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.EnableDynamicStatDep(sim, spirit)
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				aura.Unit.DisableDynamicStatDep(sim, spirit)
			},
		})
		icd := core.Cooldown{Timer: character.NewTimer(), Duration: InsightICD}
		roll := func(sim *core.Simulation) {
			if icd.IsReady(sim) && sim.Proc(InsightProcChance, "Insight") {
				icd.Use(sim)
				buff.Activate(sim)
			}
		}
		ours := func(spell *core.Spell) bool {
			return !spell.Flags.Matches(core.SpellFlagPassiveSpell|core.SpellFlagNoProcs) &&
				!spell.ProcMask.Matches(core.ProcMaskMeleeOrRanged)
		}
		// The last moment each spell rolled by its hits, so its cast doesn't roll again.
		rolledAt := map[*core.Spell]time.Duration{}
		hit := func(sim *core.Simulation, spell *core.Spell) {
			rolledAt[spell] = sim.CurrentTime
			roll(sim)
		}
		core.MakePermanent(character.RegisterAura(core.Aura{
			Label: "Insight Weapon",
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				clear(rolledAt)
			},
			OnHealDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if ours(spell) && spell.ProcMask.Matches(core.ProcMaskSpellHealing) && result.Landed() {
					hit(sim, spell)
				}
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if ours(spell) && result.Landed() && !spell.Flags.Matches(core.SpellFlagHelpful) &&
					(spell.ProcMask.Matches(core.ProcMaskSpellDamage) || spell.DefenseType == core.DefenseTypeMagic) {
					hit(sim, spell)
				}
			},
			// A spell's effects come before its cast completes, so a heal that healed has rolled.
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				if ours(spell) && spell.Flags.Matches(core.SpellFlagHelpful) && spell.ProcMask.Matches(core.ProcMaskSpellHealing) {
					if at, ok := rolledAt[spell]; !ok || at != sim.CurrentTime {
						roll(sim)
					}
				}
			},
		}))
	})

	// Forever's Weapon - Revelation (Enchanting 140): a direct spell hit that lands but does not
	// crit has a chance to give Revelation, whose one charge gives the next spell the wearer casts
	// +100% crit chance for 15 sec.
	//
	// Which hits roll it (wowsims/forever EV-0149, R-0051, on 1,356 Warcraft Logs reports): every
	// landed direct hit of a magic spell that deals damage, the wearer's own or an item's, and each
	// hit of a channel that casts a spell a tick (Arcane Missiles' missiles, Blizzard, Rain of
	// Fire, Hellfire, Hurricane: their area ticks are hits in game). Since Blizzard's hotfix of
	// 2026-11-25 an area spell rolls once per wave, not once for each target. Lightning
	// Overload's copies roll apart from their bolt. Periodic ticks, damage shields and melee or
	// ranged attacks (the paladin's judgements) roll nothing. The user saw an enhancement shaman's
	// Windfury and Flametongue Weapon procs, its totems and Fire Nova neither roll nor spend it
	// (2026-10-05), so the sim keeps the shaman's imbue procs and the Searing and Magma Totem
	// attacks out.
	//
	// Fire Nova rolls it and spends it under Forever (user ruling 2026-12-23, Forever's Warcraft
	// Logs, over the user's sighting, which came before the hotfix of 2026-11-25): a wave rolls once
	// with its first hit deciding, as Chain Lightning does. 13 of 157 waves whose first hit didn't
	// crit gave it within 32 ms (7.6%), and all 8 waves cast with it up spent it, 7 of them critting
	// on every target. EV-0149 has 7.63% over 32,900 hits.
	//
	// What spends the charge (EV-0028, EV-0149): the cast of a spell it reaches, as the cast
	// completes, so every target an area spell hits crits and a spell in flight keeps its crit.
	// Under Forever it goes at once (user ruling 2026-12-27, Forever's Warcraft Logs: 3,428 of
	// 3,553 buffs drop in the ms of the cast that spent them), so an instant in the same ms gets
	// none of it, except after Fireball or Pyroblast (revelationLingers). Before, every cast spent
	// it at the end of its moment, so any instant in the same ms crit by it too. A cast that only
	// puts up a dot doesn't spend it (Corruption 0 of 51, Shadow Word: Pain 0 of 20, Bane of Agony 1
	// of 25), where one with a direct hit does (Immolate 37 of 37, Moonfire 12 of 12, Flame Shock 6
	// of 6). Since the hotfix of 2026-11-25 a channel's first tick spends it and only that tick
	// crits. Before it, the logs (R-0048) showed every tick of the channel crit.
	//
	// The crit reaches a cast's direct hits, not the ticks of its dot or of any other dot (user
	// ruling 2026-12-27, Forever's Warcraft Logs: dot ticks crit 14.73% with it up, 296 of 2,009,
	// against 14.96% with it down, Fireball's, Pyroblast's, Immolate's, Moonfire's, Insect Swarm's,
	// Flame Shock's, Shadow Word: Pain's and the warlock dots' alike, and the dot of the cast that
	// spent it ticks as usual). Before, the +100% sat on the whole spell, so its ticks read it as
	// well. A channel's ticks are its hits and keep it.
	core.AddWeaponEffect(RevelationEffectID, func(agent core.Agent, _ proto.ItemSlot) {
		character := agent.GetCharacter()
		if character.HasAura("Revelation Weapon") {
			return
		}
		chance, ok := RevelationClassChance[character.Class]
		if RevelationProcChance >= 0 {
			chance, ok = RevelationProcChance, true
		}
		if !ok || chance == 0 {
			return
		}

		// Fire Nova's cast and its hits. The cast goes off from the fire totem as one of the
		// wearer's own casts (SpellFlagCastFromTotem with SpellFlagAPL, where the totems' attacks
		// have no APL flag), and its hits are a proc that reports under the cast's spell id,
		// tagged 1.
		fireNovas := map[*core.Spell]bool{}
		fireNova := func(spell *core.Spell) bool {
			if spell.Flags.Matches(core.SpellFlagCastFromTotem) {
				return spell.Flags.Matches(core.SpellFlagAPL)
			}
			if spell.ActionID.Tag != 1 || spell.ActionID.SpellID == 0 {
				return false
			}
			is, ok := fireNovas[spell]
			if !ok {
				cast := character.GetSpell(core.ActionID{SpellID: spell.ActionID.SpellID})
				is = cast != nil && cast.Flags.Matches(core.SpellFlagCastFromTotem) && cast.Flags.Matches(core.SpellFlagAPL)
				fireNovas[spell] = is
			}
			return is
		}

		// The spells the buff reaches: the wearer's own damage spells, Fire Nova and a channel's
		// missiles, not item procs, imbue procs, totems or spells that only tick.
		buffed := func(spell *core.Spell) bool {
			if fireNova(spell) {
				return true
			}
			if revelationDotOnly[spell.ActionID.SpellID] {
				return false
			}
			if !spell.ProcMask.Matches(core.ProcMaskSpellDamage) || spell.ProcMask.Matches(core.ProcMaskMeleeOrRanged) {
				return false
			}
			if spell.Flags.Matches(core.SpellFlagPassiveSpell | core.SpellFlagCastFromTotem) {
				return false
			}
			return spell.Flags.Matches(core.SpellFlagChanneled) || !spell.Flags.Matches(core.SpellFlagPureDot)
		}
		// The hits that roll it.
		rolls := func(spell *core.Spell, result *core.SpellResult) bool {
			if !result.Landed() || result.DidCrit() || result.Damage <= 0 {
				return false
			}
			if spell.ProcMask.Matches(core.ProcMaskMeleeOrRanged | core.ProcMaskSpellHealing) {
				return false
			}
			if fireNova(spell) {
				return true
			}
			// Flametongue Weapon's and Flametongue Totem's procs (the imbues), not the item procs
			// that carry the damage proc mask beside the spell proc one (Thunderfury, Dragonbreath
			// Chili), Lightning Overload's copies (EV-0149) or Fire Nova's hits (above).
			if spell.ProcMask.Matches(core.ProcMaskDamageProc) && !spell.ProcMask.Matches(core.ProcMaskSpellProc) && !spell.Flags.Matches(core.SpellFlagOverload) {
				return false
			}
			if spell.Flags.Matches(core.SpellFlagCastFromTotem | core.SpellFlagNoPartialResist | core.SpellFlagHelpful) {
				return false
			}
			return spell.ProcMask.Matches(core.ProcMaskSpellDamage) || spell.DefenseType == core.DefenseTypeMagic
		}
		learnLevel := func(spell *core.Spell) int {
			return core.Ternary(spell.Rank > 0, spell.RequiredLevel, 0)
		}
		roll := func(sim *core.Simulation, spell *core.Spell) bool {
			if revelationNoShare[spell.ActionID.SpellID] {
				return false
			}
			return sim.Proc(chance*revelationLevelShare(character.Level, learnLevel(spell)), "Revelation")
		}

		var buff *core.Aura
		// The buff comes at the end of the moment that gave it, so no target of the wave that gave
		// it (the targets of one area cast, or of one tick of an area channel) crits by it. A
		// channel's tick or a missile spends it at the end of its moment too, so every target of
		// that wave crits. A cast spends it as it completes, after all its targets were hit.
		later := func(sim *core.Simulation, action func(*core.Simulation)) {
			core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime, OnAction: action})
		}
		spending := false
		spend := func(sim *core.Simulation, aura *core.Aura) {
			if spending || aura.StartedAt() == sim.CurrentTime {
				return
			}
			spending = true
			later(sim, func(sim *core.Simulation) {
				spending = false
				buff.Deactivate(sim)
			})
		}
		spendNow := func(sim *core.Simulation, aura *core.Aura) {
			if spending || aura.StartedAt() == sim.CurrentTime {
				return
			}
			aura.Deactivate(sim)
		}
		// The channel the buff reaches that we're in, or nil.
		channel := func() *core.Dot {
			if dot := character.ChanneledDot; dot != nil && dot.IsActive() && buffed(dot.Spell) {
				return dot
			}
			return nil
		}
		// The spells a channel casts a tick (Arcane Missiles' missiles). A missile can land after
		// its channel ends, so they're noted as they launch.
		missiles := map[*core.Spell]bool{}

		// The crit a spell gets from it. A channel has it on the whole spell while the buff is up,
		// so its ticks crit. Any other spell has it only while its effects run (its direct hits,
		// as Shatter does it in sim/mage/talents.go), so its dot's ticks, which come later, don't
		// read it. Under Forever a dot ticks live (Dot.liveTick), so one the cast puts up ticks
		// without it once the buff is gone. Effects are wrapped as the buff first comes, once every
		// spell is set up, and stay wrapped.
		bonus := float64(100 * core.SpellCritRatingPerCritChance)
		wrapped := map[*core.Spell]bool{}
		wrap := func(spell *core.Spell) {
			if wrapped[spell] {
				return
			}
			wrapped[spell] = true
			applyEffects := spell.ApplyEffects
			spell.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				if !buff.IsActive() {
					applyEffects(sim, target, spell)
					return
				}
				spell.BonusCritRating += bonus
				applyEffects(sim, target, spell)
				spell.BonusCritRating -= bonus
			}
		}

		buff = character.RegisterAura(core.Aura{
			Label:    "Revelation",
			ActionID: core.ActionID{SpellID: RevelationEffectID},
			Duration: time.Second * 15,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				for _, spell := range character.Spellbook {
					if !buffed(spell) {
						continue
					}
					if spell.Flags.Matches(core.SpellFlagChanneled) {
						spell.BonusCritRating += bonus
					} else {
						wrap(spell)
					}
				}
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				for _, spell := range character.Spellbook {
					if buffed(spell) && spell.Flags.Matches(core.SpellFlagChanneled) {
						spell.BonusCritRating -= bonus
					}
				}
			},
			// A cast spends it as it completes, after every target of an area spell was hit. Under
			// Forever it goes at once, but Fireball and Pyroblast leave it to the end of the moment
			// (revelationLingers). A channel spends it on its first tick instead (below).
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				if spell.Flags.Matches(core.SpellFlagAPL) && buffed(spell) && !spell.Flags.Matches(core.SpellFlagChanneled) {
					if character.Env.IsForever() && !revelationLingers[spell.ActionID.SpellID] {
						spendNow(sim, aura)
					} else {
						spend(sim, aura)
					}
				}
			},
			// Since the hotfix of 2026-11-25 a channel's first tick takes the charge, and only that
			// tick crits (Blizzard: "no longer affects the entire duration of channeled spells").
			// A charge gained during a channel goes on its next tick. A tick is a periodic hit
			// (Blizzard, Mind Flay) or a missile (Arcane Missiles).
			OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if dot := channel(); dot != nil && dot.Spell == spell {
					spend(sim, aura)
				}
			},
			// A missile rolls its crit as it launches and spends the charge as it lands, so the first
			// missile launched after the gain spends it, crit by it. One already in flight at the gain
			// keeps its own roll and spends it only when it crits (EV-0149: 305 of 306 missiles
			// launched after the gain spend it, 70 of 543 launched before it, 66 of those crit).
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if missiles[spell] && result.DidCrit() {
					spend(sim, aura)
				}
			},
		})

		// Since the hotfix of 2026-11-25 an area spell rolls once per wave, not once per target
		// (Blizzard: "It now rolls once per wave"). Like wowsims/forever, the first hit of a spell
		// that lands at a moment decides for the wave: when it crits, the wave rolls nothing.
		var waveSpell *core.Spell
		var waveAt time.Duration
		hit := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || result.Damage <= 0 {
				return
			}
			if spell == waveSpell && sim.CurrentTime == waveAt {
				return
			}
			waveSpell, waveAt = spell, sim.CurrentTime
			if rolls(spell, result) && roll(sim, spell) {
				later(sim, func(sim *core.Simulation) { buff.Activate(sim) })
			}
		}
		core.MakePermanent(character.RegisterAura(core.Aura{
			Label: "Revelation Weapon",
			OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
				if dot := channel(); dot != nil && dot.Spell != spell && buffed(spell) && !spell.Flags.Matches(core.SpellFlagAPL) {
					missiles[spell] = true
				}
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				hit(sim, spell, result)
			},
			// An area channel's ticks are hits of the spell it casts each tick.
			OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.Flags.Matches(core.SpellFlagChanneled) && spell.AOEDot() != nil {
					hit(sim, spell, result)
				}
			},
		}))
	})

	// Weapon - Superior Striking
	core.AddWeaponEffect(1897, func(agent core.Agent, slot proto.ItemSlot) {
		w := agent.GetCharacter().AutoAttacks.MH()
		if slot == proto.ItemSlot_ItemSlotOffHand {
			w = agent.GetCharacter().AutoAttacks.OH()
		}
		w.BaseDamageMin += 5
		w.BaseDamageMax += 5
	})

	// Weapon - Lifestealing
	core.AddWeaponEffect(1898, func(agent core.Agent, slot proto.ItemSlot) {
		character := agent.GetCharacter()

		procMask := character.GetProcMaskForEnchant(1898)
		ppmm := character.AutoAttacks.NewPPMManager(6.66, procMask)

		procMaskOnAuto := core.ProcMaskDamageProc     // Both spell and melee proc combo
		procMaskOnSpecial := core.ProcMaskSpellDamage // TODO: check if core.ProcMaskSpellDamage remains on special
		// Under Forever the hit is a proc off a special too, by the same client rule as Fiery Weapon's.
		if character.Env.IsForever() {
			procMaskOnSpecial = procMaskOnAuto
		}

		procSpell := character.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 20004},
			SpellSchool: core.SpellSchoolShadow,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    procMaskOnAuto,
			Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

			DamageMultiplier: 1,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 30, spell.OutcomeMagicHitAndCrit)
			},
		})

		aura := core.MakePermanent(character.GetOrRegisterAura(core.Aura{
			Label: "Lifestealing Weapon",
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.Landed() && !spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) && ppmm.Proc(sim, spell.ProcMask, "Lifestealing Weapon") {
					if spell.ProcMask.Matches(core.ProcMaskMeleeSpecial) {
						procSpell.ProcMask = procMaskOnSpecial
					} else {
						procSpell.ProcMask = procMaskOnAuto
					}
					procSpell.Cast(sim, result.Target)
				}
			},
		}))

		character.ItemSwap.RegisterOnSwapItemForEffectWithPPMManager(1898, 6.66, &ppmm, aura)
	})

	// TODO: Crusader, Mongoose, and Executioner could also be modelled as AddWeaponEffect instead
	// ApplyCrusaderEffect will be applied twice if there is two weapons with this enchant.
	//   However, it will automatically overwrite one of them, so it should be ok.
	//   A single application of the aura will handle both mh and oh procs.
	core.NewEnchantEffect(1900, func(agent core.Agent) {
		character := agent.GetCharacter()

		procMask := character.GetProcMaskForEnchant(1900)
		ppmm := character.AutoAttacks.NewPPMManager(1.0, procMask)

		// We give 100 Strength at level 60 and below, and 4 less a level over 60.
		//
		// Below 60 the old formula grew instead, so a level 30 proc gave 220 Strength. The
		// Forever client's Holy Strength (20007, build 70291) is 100 with nothing per level, and
		// level 19 twinks got the full 100 in 2019 Classic.
		strBonus := 100.0 - 4.0*float64(max(character.Level-60, 0))
		mhAura := character.NewTemporaryStatsAura("Crusader Enchant MH", core.ActionID{SpellID: 20007, Tag: 1}, stats.Stats{stats.Strength: strBonus}, time.Second*15)
		ohAura := character.NewTemporaryStatsAura("Crusader Enchant OH", core.ActionID{SpellID: 20007, Tag: 2}, stats.Stats{stats.Strength: strBonus}, time.Second*15)

		aura := character.GetOrRegisterAura(core.Aura{
			Label:    "Crusader Enchant",
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if !result.Landed() || spell.Flags.Matches(core.SpellFlagSuppressWeaponProcs) {
					return
				}
				for i := core.WeaponProcRolls(spell); i > 0; i-- {
					if ppmm.Proc(sim, spell.ProcMask, "Crusader") {
						procAura := core.Ternary(spell.IsMH(), mhAura, ohAura)
						// Under Forever Holy Strength lands one batch window (10 ms) after the hit, so
						// the two Windfury Weapon strikes that hit set off miss it, as wowsims/forever
						// has it. The user's logs (Nov 26 to 30, settled 2026-12-07, the user's go):
						// with the aura logged about 21 ms after the swing, as in about two thirds of
						// cases, the strikes showed 0.38 of its bonus; at the swing's own ms, all of it.
						if sim.IsForever() {
							core.StartDelayedAction(sim, core.DelayedActionOptions{
								DoAt:     sim.CurrentTime + core.SpellBatchWindow,
								OnAction: procAura.Activate,
							})
						} else {
							procAura.Activate(sim)
						}
					}
				}
			},
		})

		character.ItemSwap.RegisterOnSwapItemForEffectWithPPMManager(1900, 1.0, &ppmm, aura)
	})

	// Biznicks 247x128 Accurascope
	core.AddWeaponEffect(2523, func(agent core.Agent, _ proto.ItemSlot) {
		character := agent.GetCharacter()
		character.AddBonusRangedHitRating(3)
	})

	// SAF-T Ultra Precision Scope: +2% crit with ranged attacks only, not melee or spells
	// (client 1.60.1.71619, enchant 8720, spell 1310308 aura 290).
	core.AddWeaponEffect(8720, func(agent core.Agent, _ proto.ItemSlot) {
		agent.GetCharacter().AddBonusRangedCritRating(2 * core.CritRatingPerCritChance)
	})

	// Gloves - Threat
	core.NewEnchantEffect(2613, func(agent core.Agent) {
		character := agent.GetCharacter()

		character.RegisterAura(core.Aura{
			Label: "Threat +2%",
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				character.PseudoStats.ThreatMultiplier *= 1.02
			},
		})
	})

	// Cloak - Subtlety
	core.NewEnchantEffect(2621, func(agent core.Agent) {
		character := agent.GetCharacter()

		character.RegisterAura(core.Aura{
			Label: "Subtlety",
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				character.PseudoStats.ThreatMultiplier /= 1.02
			},
		})
	})

	core.AddEffectsToTest = true
}
