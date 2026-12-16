package shaman

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
)

const HealingStreamTotemRanks = 5

var HealingStreamTotemSpellId = [HealingStreamTotemRanks + 1]int32{0, 5394, 6375, 6377, 10462, 10463}
var HealingStreamTotemHealId = [HealingStreamTotemRanks + 1]int32{0, 5672, 6371, 6372, 10460, 10461}

// Forever's ranks heal less than Classic's 6, 8, 10, 12 and 14.
var HealingStreamTotemBaseHealing = [HealingStreamTotemRanks + 1]float64{0, 5, 6, 7, 9, 11}
var HealingStreamTotemSpellCoeff = [HealingStreamTotemRanks + 1]float64{0, .022, .022, .022, .022, .022}
var HealingStreamTotemManaCost = [HealingStreamTotemRanks + 1]float64{0, 40, 50, 60, 70, 80}
var HealingStreamTotemLevel = [HealingStreamTotemRanks + 1]int{0, 20, 30, 40, 50, 60}

// The chance a Healing Stream heal crits under Forever, whatever our spell crit.
const HealingStreamTotemCritChance = 0.05

func outcomeHealingStreamCrit(spell *core.Spell) core.OutcomeApplier {
	return func(sim *core.Simulation, result *core.SpellResult, attackTable *core.AttackTable) {
		metrics := &spell.SpellMetrics()[result.Target.UnitIndex]
		if sim.RandomFloat("Healing Stream Crit Roll") < HealingStreamTotemCritChance {
			result.Outcome = core.OutcomeCrit
			result.Damage *= spell.CritMultiplier(attackTable)
			metrics.Crits++
		} else {
			result.Outcome = core.OutcomeHit
			metrics.Hits++
		}
	}
}

func (shaman *Shaman) registerHealingStreamTotemSpell() {
	shaman.HealingStreamTotem = make([]*core.Spell, HealingStreamTotemRanks+1)

	for rank := 1; rank <= HealingStreamTotemRanks; rank++ {
		// Only the ranks the level has learned, so nothing below (a totem buff aura) is
		// built for a rank the shaman cannot cast.
		if shaman.KnowsRank(HealingStreamTotemSpellId[rank], int32(HealingStreamTotemLevel[rank])) {
			config := shaman.newHealingStreamTotemSpellConfig(rank)
			shaman.HealingStreamTotem[rank] = shaman.RegisterSpell(config)
		}
	}

	shaman.WaterTotems = append(
		shaman.WaterTotems,
		core.FilterSlice(shaman.HealingStreamTotem, func(spell *core.Spell) bool { return spell != nil })...,
	)
}

func (shaman *Shaman) newHealingStreamTotemSpellConfig(rank int) core.SpellConfig {
	spellId := HealingStreamTotemSpellId[rank]
	healId := HealingStreamTotemHealId[rank]
	// Restorative Totems adds 10% a point, but Purification adds nothing.
	//
	// Purification's tooltip says "your healing spells", but in the Forever client (70291) and
	// the Classic Era client (1.15.9) it only lists Healing Wave, Lesser Healing Wave and Chain
	// Heal, and we have none of those. Healing Stream's heal isn't on the list in either client.
	//
	// In Classic Restorative Totems raises only the base heal. Since the October 15 development
	// notes (client 1.60.1.70425) it raises all of the heal under Forever, the part from healing
	// power too (forever-bugs #291).
	restorativeTotems := 1 + shaman.restorativeTotemsModifier()
	baseHealing := HealingStreamTotemBaseHealing[rank]
	healingMultiplier := 1.0
	if shaman.Env.IsForever() {
		healingMultiplier = restorativeTotems
	} else {
		baseHealing *= restorativeTotems
	}
	spellCoeff := HealingStreamTotemSpellCoeff[rank]
	manaCost := HealingStreamTotemManaCost[rank]
	level := HealingStreamTotemLevel[rank]

	duration := time.Minute * 5 // Forever totems last 5 min, Classic 1
	healInterval := time.Second * 2

	config := shaman.newTotemSpellConfig(manaCost, spellId)
	config.RequiredLevel = level
	config.Rank = rank

	healSpell := shaman.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: healId},
		SpellSchool: core.SpellSchoolNature,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellHealing,
		Flags:       core.SpellFlagHelpful | core.SpellFlagNoOnCastComplete | core.SpellFlagNoLogs,

		DamageMultiplier: healingMultiplier,
		ThreatMultiplier: 1,
		BonusCoefficient: spellCoeff,
		DownrankLevel:    level,

		// Under Forever each heal can crit for 1.5 times, 5% of the time whatever our spell crit.
		//
		// The Forever client (70338) gives the heal the flag that lets periodic effects crit,
		// like Flame Shock's ticks (shaman_audit.md 5.7). Classic Era's client doesn't. But on
		// the beta our totems' heals crit on 27 of 549 (4.9%) with 12.3% spell crit on the
		// sheet, where Searing Totem and Flametongue Weapon crit at the full 12.3%. So we give
		// the heal a flat 5% until we know Forever's rule. Tidal Mastery and Elemental Fury
		// don't list Healing Stream in the client either. The heal is a periodic aura in the
		// client, and Water Shield's proc flags leave periodic heals out, so a crit here never
		// spends a Water Shield globe.
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			outcome := spell.OutcomeHealing
			if sim.IsForever() {
				outcome = outcomeHealingStreamCrit(spell)
			}
			spell.DealPeriodicHealing(sim, spell.CalcHealing(sim, target, baseHealing, outcome))
		},
	})

	config.Hot = core.DotConfig{
		Aura: core.Aura{
			Label: fmt.Sprintf("Healing Stream HoT (Rank %d)", rank),
		},
		NumberOfTicks: int32(duration / healInterval),
		TickLength:    healInterval,
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			if shaman.inTotemReach(sim, WaterTotem) {
				healSpell.Cast(sim, target)
			}
		},
	}

	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		shaman.placeTotem(sim, WaterTotem, spell, duration, func(sim *core.Simulation) {
			for _, agent := range shaman.Party.Players {
				spell.Hot(&agent.GetCharacter().Unit).Deactivate(sim)
			}
		})
		for _, agent := range shaman.Party.Players {
			spell.Hot(&agent.GetCharacter().Unit).Activate(sim)
		}
	}

	return config
}

const ManaSpringTotemRanks = 4

var ManaSpringTotemSpellId = [ManaSpringTotemRanks + 1]int32{0, 5675, 10495, 10496, 10497}
var ManaSpringTotemManaRestore = [ManaSpringTotemRanks + 1]int32{0, 4, 6, 8, 10}
var ManaSpringTotemManaCost = [ManaSpringTotemRanks + 1]float64{0, 40, 60, 80, 100}
var ManaSpringTotemLevel = [ManaSpringTotemRanks + 1]int{0, 26, 36, 46, 56}

func (shaman *Shaman) registerManaSpringTotemSpell() {
	shaman.ManaSpringTotem = make([]*core.Spell, ManaSpringTotemRanks+1)

	for rank := 1; rank <= ManaSpringTotemRanks; rank++ {
		// Only the ranks the level has learned, so nothing below (a totem buff aura) is
		// built for a rank the shaman cannot cast.
		if shaman.KnowsRank(ManaSpringTotemSpellId[rank], int32(ManaSpringTotemLevel[rank])) {
			config := shaman.newManaSpringTotemSpellConfig(rank)
			shaman.ManaSpringTotem[rank] = shaman.RegisterSpell(config)
		}
	}

	shaman.WaterTotems = append(
		shaman.WaterTotems,
		core.FilterSlice(shaman.ManaSpringTotem, func(spell *core.Spell) bool { return spell != nil })...,
	)
}

func (shaman *Shaman) newManaSpringTotemSpellConfig(rank int) core.SpellConfig {
	spellId := ManaSpringTotemSpellId[rank]
	manaCost := ManaSpringTotemManaCost[rank]
	level := ManaSpringTotemLevel[rank]

	// The totem gives its mana to the shaman and the party every 2 sec. Restorative Totems adds
	// 5% per point under Forever. The raid buff in buffs.go is the given form, a plain MP5.
	manaRestore := float64(ManaSpringTotemManaRestore[rank]) * (1 + 0.05*float64(shaman.Talents.RestorativeTotems))

	// The ticks get their own tag, because the totem's cast cost is already reported under
	// the plain spell ID. With both under one ID the results of a multi threaded sim and a
	// single threaded one did not match.
	manaMetrics := shaman.NewManaMetrics(core.ActionID{SpellID: spellId, Tag: 1})

	aura := manaSpringTotemAura(&shaman.Character, rank, manaRestore, manaMetrics)
	// It reaches our party's players with mana. Every shaman's Mana Spring of this rank shares
	// one aura on a receiver, so two don't stack, and the first one's ticks count: a shaman
	// receiver's own, or else the first shaman's to build it.
	receivers := shaman.newTotemBuffReceivers(true, func(char *core.Character) *core.Aura {
		if !char.HasManaBar() {
			return nil
		}
		if shared := char.GetAura(fmt.Sprintf("Mana Spring Totem (Rank %d)", rank)); shared != nil {
			return shared
		}
		return manaSpringTotemAura(char, rank, manaRestore, char.NewManaMetrics(core.ActionID{SpellID: spellId, Tag: 1}))
	})

	spell := shaman.newTotemSpellConfig(manaCost, spellId)
	spell.RequiredLevel = level
	spell.Rank = rank
	spell.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		// The ticks start over from the drop.
		shaman.placeTotem(sim, WaterTotem, spell, aura.Duration, shaman.endHeldTotemBuff(aura, receivers))
		shaman.holdTotemBuff(sim, WaterTotem, aura, receivers)
		shaman.setTotemAuraReach(WaterTotem, aura)
	}
	return spell
}

// manaSpringTotemAura gives the character the totem's mana every 2 sec while it's up.
func manaSpringTotemAura(char *core.Character, rank int, manaRestore float64, manaMetrics *core.ResourceMetrics) *core.Aura {
	var tick *core.PendingAction
	return char.RegisterAura(core.Aura{
		Label:    fmt.Sprintf("Mana Spring Totem (Rank %d)", rank),
		ActionID: core.ActionID{SpellID: ManaSpringTotemSpellId[rank]},
		Duration: time.Minute * 5, // Forever totems last 5 min, Classic 1
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			tick = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period: time.Second * 2,
				OnAction: func(sim *core.Simulation) {
					char.AddMana(sim, manaRestore, manaMetrics)
				},
			})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			tick.Cancel(sim)
		},
	})
}

const ManaTideTotemRanks = 4

// Forever's ranks (client 1.60.1.70425, wago.tools). The talent teaches rank 1 (88 mana a tick,
// Classic's gives 170) and the trainer the rest at 38, 48 and 58. 70425 added rank 4 (1325256)
// with what was rank 3's 290 mana and 60 cost, and moved ranks 2 and 3 ten levels down with
// lower values (they were 197 and 290 at 48 and 58).
var ManaTideTotemSpellId = [ManaTideTotemRanks + 1]int32{0, 16190, 17354, 17359, 1325256}
var ManaTideTotemManaRestore = [ManaTideTotemRanks + 1]float64{0, 88, 133, 197, 290}

// ManaTideTotemDec15ManaRestore is each rank's mana a tick from the class tuning of 2026-12-15,
// 25% more (Blizzard's post t/2447984 and hotfix post t/2403040/26, "all ranks"; hotfix push
// 115007's SpellEffect rows 693253 / 694604 / 694758 / 1362475). Behind core.ForeverDec15Tuning.
var ManaTideTotemDec15ManaRestore = [ManaTideTotemRanks + 1]float64{0, 110, 166, 246, 363}
var ManaTideTotemManaCost = [ManaTideTotemRanks + 1]float64{0, 10, 20, 30, 60}
var ManaTideTotemLevel = [ManaTideTotemRanks + 1]int{0, 1, 38, 48, 58}

// Mana Tide Totem is a water totem that stands for 13 sec and gives the group its mana every
// 3 sec, 4 times. It takes the water slot, so Mana Spring Totem goes away and has to be put
// down again once the tide is over. All ranks share the 5 min cooldown.
//
// The Forever client (70338) gives every rank 13 sec, where Classic's last 12. The ticks
// still come at 3, 6, 9 and 12 sec, so the extra second only keeps the water slot taken
// (shaman_audit.md 7.1).
func (shaman *Shaman) registerManaTideTotemSpell() {
	shaman.ManaTideTotem = make([]*core.Spell, ManaTideTotemRanks+1)
	if !shaman.Talents.ManaTideTotem {
		return
	}

	cooldown := shaman.NewTimer()
	for rank := 1; rank <= ManaTideTotemRanks; rank++ {
		if shaman.KnowsRank(ManaTideTotemSpellId[rank], int32(ManaTideTotemLevel[rank])) {
			shaman.ManaTideTotem[rank] = shaman.RegisterSpell(shaman.newManaTideTotemSpellConfig(rank, cooldown))
		}
	}

	shaman.WaterTotems = append(
		shaman.WaterTotems,
		core.FilterSlice(shaman.ManaTideTotem, func(spell *core.Spell) bool { return spell != nil })...,
	)
}

func (shaman *Shaman) newManaTideTotemSpellConfig(rank int, cooldown *core.Timer) core.SpellConfig {
	spellId := ManaTideTotemSpellId[rank]
	manaRestore := ManaTideTotemManaRestore[rank]
	if shaman.dec15Tuning() {
		manaRestore = ManaTideTotemDec15ManaRestore[rank]
	}
	duration := core.ManaTideTotemDuration

	var players []*core.Character
	var metrics []*core.ResourceMetrics
	for _, agent := range shaman.Party.Players {
		char := agent.GetCharacter()
		if char.HasManaBar() {
			players = append(players, char)
			metrics = append(metrics, char.NewManaMetrics(core.ActionID{SpellID: spellId, Tag: 1}))
		}
	}

	var tick *core.PendingAction
	aura := shaman.RegisterAura(core.Aura{
		Label:    fmt.Sprintf("Mana Tide Totem (Rank %d)", rank),
		ActionID: core.ActionID{SpellID: spellId},
		Duration: duration,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			tick = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   core.ManaTideTotemTickPeriod,
				NumTicks: 4,
				OnAction: func(sim *core.Simulation) {
					if !shaman.inTotemReach(sim, WaterTotem) {
						return
					}
					for i, char := range players {
						char.AddMana(sim, manaRestore, metrics[i])
					}
				},
			})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			tick.Cancel(sim)
		},
	})

	config := shaman.newTotemSpellConfig(ManaTideTotemManaCost[rank], spellId)
	config.RequiredLevel = ManaTideTotemLevel[rank]
	config.Rank = rank
	config.Cast.CD = core.Cooldown{
		Timer:    cooldown,
		Duration: time.Minute * 5,
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		shaman.placeTotem(sim, WaterTotem, spell, duration, endTotemBuff(aura))
		aura.Activate(sim)
	}
	return config
}
