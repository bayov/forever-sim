package priest

import (
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

const DarkSacrificeRanks = 5

// Dark Sacrifice is a new Undead priest spell in Forever (SkillLineAbility race mask 16):
// instant, 10 min cooldown, the priest gives up health over 15 sec for mana. The client
// (1.60.1.70338, wago.tools) has 5 ticks of 3 sec of a health drain (aura 226) and a mana
// gain (aura 24) of the same size, 320 a tick at 60 for rank 5. The tooltip adds the
// priest's Spirit to the mana ("${$o2+$SPI}"), which the server must do, so the sim gives
// 1600 plus Spirit, the Spirit part with the first tick.
//
// The health drain is the client's 320 a tick (1600 over the 15 sec, forever-wiki
// classes/priest.md: "gives up 1600 health over 15 sec"), paid as a health cost
// (PayHealthCost), unmitigated, and, as the Demonic Rune's life cost, only where the sim keeps
// our health: when we tank or every player's health is tracked (a healing fight). A DPS sim
// heals nobody, so there it would only run health down, and leaving it out keeps those results
// as they were.
var DarkSacrificeSpellId = [DarkSacrificeRanks + 1]int32{0, 1277324, 1277325, 1277326, 1277327, 1277328}
var DarkSacrificeTickMana = [DarkSacrificeRanks + 1]float64{0, 88, 144, 204, 266, 320}
var DarkSacrificeLevel = [DarkSacrificeRanks + 1]int{0, 20, 30, 40, 50, 60}

// The health drain a tick is the mana gain's base (aura 226 beside aura 24, the same base points).
var DarkSacrificeTickHealth = DarkSacrificeTickMana

func (priest *Priest) registerDarkSacrificeSpell() {
	if priest.Race != proto.Race_RaceUndead || core.DashRacialOffFor(priest.Class, "darksacrifice") {
		return
	}

	rank := core.HighestRankAt(priest.Level, DarkSacrificeLevel[:])
	if rank == 0 {
		return
	}

	actionID := core.ActionID{SpellID: DarkSacrificeSpellId[rank]}
	manaMetrics := priest.NewManaMetrics(actionID)
	tickMana := DarkSacrificeTickMana[rank]
	tickHealth := DarkSacrificeTickHealth[rank]
	paysHealth := func() bool {
		return priest.HasHealthBar() && (priest.Env.Encounter.TrackHealth || priest.IsTanking())
	}

	priest.DarkSacrifice = priest.RegisterSpell(core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolShadow,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagHelpful | core.SpellFlagAPL,

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: core.Cooldown{
				Timer:    priest.NewTimer(),
				Duration: time.Minute * 10,
			},
		},

		Hot: core.DotConfig{
			Aura: core.Aura{
				Label: "Dark Sacrifice",
			},
			SelfOnly:      true,
			NumberOfTicks: 5,
			TickLength:    time.Second * 3,
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				mana := tickMana
				if dot.TickCount == 1 {
					mana += priest.GetStat(stats.Spirit)
				}
				priest.AddMana(sim, mana, manaMetrics)
				if paysHealth() {
					priest.PayHealthCost(sim, tickHealth)
				}
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.SelfHot().Apply(sim)
		},
	})
}
