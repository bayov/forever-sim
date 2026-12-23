package shaman

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
)

const LightningShieldRanks = 7

var LightningShieldSpellId = [LightningShieldRanks + 1]int32{0, 324, 325, 905, 945, 8134, 10431, 10432}
var LightningShieldProcSpellId = [LightningShieldRanks + 1]int32{0, 26364, 26365, 26366, 26367, 26369, 26370, 26363}

// Forever damage, mana and coefficient (wowhead Forever spell pages). Rank 2 and up hit for
// 10 to 20% less than in 1.12. The coefficient is 26.7% on every rank, where Classic
// lowered it for the ranks learned before level 20.
var LightningShieldBaseDamage = [LightningShieldRanks + 1]float64{0, 13, 24, 40, 64, 96, 134, 178}
var LightningShieldSpellCoef = [LightningShieldRanks + 1]float64{0, .267, .267, .267, .267, .267, .267, .267}
var LightningShieldManaCost = [LightningShieldRanks + 1]float64{0, 45, 80, 125, 180, 240, 305, 370}
var LightningShieldLevel = [LightningShieldRanks + 1]int{0, 8, 16, 24, 32, 40, 48, 56}

func (shaman *Shaman) registerLightningShieldSpell() {
	shaman.LightningShield = make([]*core.Spell, LightningShieldRanks+1)
	shaman.LightningShieldProcs = make([]*core.Spell, LightningShieldRanks+1)
	shaman.LightningShieldAuras = make([]*core.Aura, LightningShieldRanks+1)

	for rank := 1; rank <= LightningShieldRanks; rank++ {
		if shaman.KnowsRank(LightningShieldSpellId[rank], int32(LightningShieldLevel[rank])) {
			shaman.registerNewLightningShieldSpell(rank)
		}
	}
}

func (shaman *Shaman) registerNewLightningShieldSpell(rank int) {
	impLightningShieldBonus := 1 + []float64{0, .05, .10, .15}[shaman.Talents.ImprovedLightningShield]

	spellId := LightningShieldSpellId[rank]
	procSpellId := LightningShieldProcSpellId[rank]
	baseDamage := LightningShieldBaseDamage[rank]
	spellCoeff := LightningShieldSpellCoef[rank]
	manaCost := LightningShieldManaCost[rank]
	level := LightningShieldLevel[rank]

	baseCharges := int32(3)
	maxCharges := int32(3)

	// Under Forever an orb rolls spell hit like our other spells, but it never crits.
	//
	// On the beta (2026-10-10) 14 of 71 orbs missed level 33 to 35 mobs, and none of the 57
	// that hit was a crit at 12.3% spell crit. A missed orb still uses up its charge, as here.
	// Under Classic it keeps the old always hit.
	forever := shaman.Env.IsForever()

	shaman.LightningShieldProcs[rank] = shaman.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: procSpellId},
		SpellSchool: core.SpellSchoolNature,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | SpellFlagShaman | SpellFlagLightning,

		// Improved Lightning Shield raises the whole orb hit, the spell power part too.
		DamageMultiplier: impLightningShieldBonus,
		ThreatMultiplier: 1,
		BonusCoefficient: spellCoeff,
		DownrankLevel:    level,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			outcome := spell.OutcomeAlwaysHit
			if forever {
				outcome = spell.OutcomeMagicHit
			}
			spell.CalcAndDealDamage(sim, target, baseDamage, outcome)
			shaman.ActiveShieldAura.RemoveStack(sim)
		},
	})

	// We fire an orb at any enemy that lands a direct hit on us, at most one orb every 3.5 sec.
	//
	// Melee, ranged attacks and harmful spells all count, AoE too, but damage over time ticks
	// don't. Every rank has those proc flags (0x222a8) and a 3500 ms proc cooldown in both the
	// Forever (70291) and Era (1.15.9) clients.
	icd := core.Cooldown{
		Timer:    shaman.NewTimer(),
		Duration: time.Millisecond * 3500,
	}
	hitTaken := func(sim *core.Simulation, attacker *core.Unit) {
		if icd.IsReady(sim) {
			icd.Use(sim)
			shaman.LightningShieldProcs[rank].Cast(sim, attacker)
		}
	}

	shaman.LightningShieldAuras[rank] = shaman.RegisterAura(core.Aura{
		Label:     fmt.Sprintf("Lightning Shield (Rank %d)", rank),
		ActionID:  core.ActionID{SpellID: spellId},
		Duration:  time.Minute * 10,
		MaxStacks: maxCharges,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.SetStacks(sim, baseCharges)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			if shaman.ActiveShieldAura.ActionID == aura.ActionID {
				shaman.ActiveShieldAura = nil
				shaman.ActiveShield = nil
			}
		},
		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Landed() && spell.Unit.IsOpponent(&shaman.Unit) {
				hitTaken(sim, spell.Unit)
			}
		},
	})

	shaman.LightningShield[rank] = shaman.RegisterSpell(core.SpellConfig{
		ActionID:  core.ActionID{SpellID: spellId},
		SpellCode: SpellCode_ShamanLightningShield,
		ProcMask:  core.ProcMaskEmpty,
		Flags:     core.SpellFlagAPL | SpellFlagShaman | SpellFlagLightning | core.SpellFlagMagicGCD, // Nature in the client: a spell's hasted GCD

		RequiredLevel: level,
		Rank:          rank,

		ManaCost: core.ManaCostOptions{
			FlatCost: manaCost,
			Factor:   shaman.shamanisticFocusFactor(),
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			if shaman.ActiveShieldAura != nil {
				shaman.ActiveShieldAura.Deactivate(sim)
			}
			shaman.ActiveShield = spell
			shaman.ActiveShieldAura = shaman.LightningShieldAuras[rank]
			shaman.ActiveShieldAura.Activate(sim)
		},
	})
}
