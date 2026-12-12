package item_sets

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// Sets on the Phase 1 lists that the sim had no bonuses for. The values are from Wowhead's Forever
// tooltips (dataEnv 16, 2026-12-12) and the client's ItemSetSpell, SpellEffect and
// SpellAuraOptions rows (1.60.1.71346).

// The rates of the set procs whose rows state 100% and no rate, so the server sets them.
const (
	partnersInCrimeAngryPPM = 1.0
	gladiatorHastePPM       = 1.0
)

// https://www.wowhead.com/forever/item-set=2131/partners-in-crime
//
// Band of the Better Half (284716) and First Mate Band (284715). 2 pieces: +22 Strength (1317038),
// and "Chance on melee swing to become Angry, increasing Strength by 50 for 10 sec" (1317039 ->
// 1317040, proc flags 0x14 for melee swings and abilities, 100 ms cooldown).
var ItemSetPartnersInCrime = core.NewItemSet(core.ItemSet{
	ID:   2131,
	Name: "Partners in Crime",
	Bonuses: core.RulesetSetBonuses(nil, map[int32]core.ApplyEffect{
		2: func(agent core.Agent) {
			c := agent.GetCharacter()
			c.AddStat(stats.Strength, 22)
			angry := c.NewTemporaryStatsAura("Angry", core.ActionID{SpellID: 1317040}, stats.Stats{stats.Strength: 50}, time.Second*10)
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				ActionID: core.ActionID{SpellID: 1317039},
				Name:     "Now you're making me angry",
				Callback: core.CallbackOnSpellHitDealt,
				Outcome:  core.OutcomeLanded,
				ProcMask: core.ProcMaskMelee,
				PPM:      partnersInCrimeAngryPPM,
				ICD:      time.Millisecond * 100,
				Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
					angry.Activate(sim)
				},
			})
		},
	}),
})

// https://www.wowhead.com/forever/item-set=2130/rider-of-the-plaguelands
//
// Horseman's Unyielding Shroud, Blade of Senseless Slaughter and Signet of the Soulless Rider. 2
// pieces: mounted speed in the Plaguelands. 3 pieces: "Chance on melee attack to lash the target,
// inflicting 140 Shadow damage" (1330858 -> 1315077). Its row states a 15% chance on a melee auto
// attack (proc flags 0x4) with a 45 sec cooldown.
var ItemSetRiderOfThePlaguelands = core.NewItemSet(core.ItemSet{
	ID:   2130,
	Name: "Rider of the Plaguelands",
	Bonuses: core.RulesetSetBonuses(nil, map[int32]core.ApplyEffect{
		3: func(agent core.Agent) {
			c := agent.GetCharacter()
			lash := c.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: 1315077},
				SpellSchool:      core.SpellSchoolShadow,
				DefenseType:      core.DefenseTypeMagic,
				ProcMask:         core.ProcMaskEmpty,
				Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealDamage(sim, target, 140, spell.OutcomeMagicHitAndCrit)
				},
			})
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				ActionID:   core.ActionID{SpellID: 1330858},
				Name:       "Rider of the Plaguelands - 3pc",
				Callback:   core.CallbackOnSpellHitDealt,
				Outcome:    core.OutcomeLanded,
				ProcMask:   core.ProcMaskMeleeWhiteHit,
				ProcChance: 0.15,
				ICD:        time.Second * 45,
				Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
					lash.Cast(sim, result.Target)
				},
			})
		},
	}),
})

// https://www.wowhead.com/forever/item-set=1/the-gladiator
//
// Forever's layout. 2 pieces: fear resistance. 3 pieces: +20 Attack Power (9331). 4 pieces: "Chance
// on hit to gain 5% attack speed for 10 sec. Attacks while no allies are within 20 yds are 2 times
// as likely to activate this effect" (1301123 -> 1301124, proc flags 0x14). A raid always has
// allies near, so we take the base rate. 5 pieces: +1% crit (1314795).
var ItemSetTheGladiator = core.NewItemSet(core.ItemSet{
	ID:   1,
	Name: "The Gladiator",
	Bonuses: core.RulesetSetBonuses(nil, map[int32]core.ApplyEffect{
		3: func(agent core.Agent) {
			agent.GetCharacter().AddStats(stats.Stats{stats.AttackPower: 20, stats.RangedAttackPower: 20})
		},
		4: func(agent core.Agent) {
			c := agent.GetCharacter()
			haste := c.GetOrRegisterAura(core.Aura{
				Label:    "The Gladiator - 4pc Haste",
				ActionID: core.ActionID{SpellID: 1301124},
				Duration: time.Second * 10,
			}).AttachMultiplyAttackSpeed(&c.Unit, 1.05)
			core.MakeProcTriggerAura(&c.Unit, core.ProcTrigger{
				ActionID: core.ActionID{SpellID: 1301123},
				Name:     "The Gladiator - 4pc",
				Callback: core.CallbackOnSpellHitDealt,
				Outcome:  core.OutcomeLanded,
				ProcMask: core.ProcMaskMelee,
				PPM:      gladiatorHastePPM,
				Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
					haste.Activate(sim)
				},
			})
		},
		5: func(agent core.Agent) {
			agent.GetCharacter().AddStats(stats.Stats{
				stats.MeleeCrit: 1 * core.CritRatingPerCritChance,
				stats.SpellCrit: 1 * core.SpellCritRatingPerCritChance,
			})
		},
	}),
})
