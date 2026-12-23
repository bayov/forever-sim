package rogue

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

// Shank is a Forever ability from Blizzard's November 2 development notes, which server hotfix push
// 113483 (launch realms, build 70707, 2026-11-03; orchestration/round_70753/hotfix_113483.md) carries:
// 1329283 at level 24 and 1329549 at 44. 5 Energy, 10 sec cooldown, 1 sec GCD, an off-hand strike for
// 50% weapon damage (effect 0) that gives 15 Energy, 25 at rank 2 (effect 1), and no combo point.
// "Shank cannot Miss": its attributes are the client's Always Hit (Attributes[3] 0x40000, so no miss,
// dodge or parry; it can still crit) and Requires Off-Hand Weapon (0x1000000). Push 113483 also had it
// suppress the caster's procs (Attributes[3] 0x10000, Attributes[4] 0x800000 Suppress Weapon Procs).
// The November 19 server hotfix (push 114268, SpellMisc 874521 / 874773, build 70959; foreverchanges.pro
// "Found in the game": "Shank can now apply your Poisons and trigger weapon enchantments and other
// chance-on-hit effects") clears both bits (Attributes[3] 0x01070000 -> 0x01040000, Attributes[4]
// 0x800000 -> 0), so Shank now procs poisons, weapon enchants, chance-on-hit and equip effects, and
// Hack and Slash, which reads the same suppress flag. Venom and Boot Knife go off as before. The 50%
// is of the off hand's weapon damage at its own speed, not normalized, after the usual off-hand halving
// and Dual Wield Specialization (user ruling 2026-12-23, Forever's Warcraft Logs: 13 players' ~360
// non-crit Shanks read a median 0.96 of that, 0.87-1.02 a player, against 0.64-1.01 normalized; a
// 1.3 speed dagger reads an implied speed of 1.31, not 2.4, and a 1.8 sword 1.79). wowsims/forever
// uses the real speed too (OHWeaponDamage).
var ShankActionID = core.ActionID{SpellID: 1329549}

func (rogue *Rogue) registerShank() {
	// Forever only: Classic has no Shank (standards 37).
	if !rogue.Env.IsForever() || rogue.Level < 24 || !rogue.HasOHWeapon() {
		return
	}

	// Flash of Steel (1329284): 3 more Energy and 0.4 sec off the cooldown a rank. Boot Knife
	// (1329286): a 20% chance a rank to add 2 combo points (1329285). Both from hotfix push 113483.
	energyGain := rankAt(rogue.Level, map[int32]float64{24: 15, 44: 25}) + 3*float64(rogue.Talents.FlashOfSteel)
	cooldown := time.Second*10 - 400*time.Millisecond*time.Duration(rogue.Talents.FlashOfSteel)
	bootKnifeChance := 0.2 * float64(rogue.Talents.BootKnife)
	actionID := core.ActionID{SpellID: rankSpellID(rogue.Level, map[int32]int32{24: 1329283, 44: 1329549})}
	energyMetrics := rogue.NewEnergyMetrics(actionID)
	cpMetrics := rogue.NewComboPointMetrics(actionID.WithTag(1))
	if bootKnifeChance > 0 {
		rogue.registerBootKnifeAura()
	}

	rogue.Shank = rogue.RegisterSpell(core.SpellConfig{
		SpellCode:   SpellCode_RogueShank,
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeOHSpecial,
		// It rolls Windfury Totem once, at a Sinister Strike's rate, though it strikes with the off
		// hand: wowsims/forever's EV-0155, 5,486 totem hits after 53,871 lone Shanks (10.18%).
		Flags: core.SpellFlagMeleeMetrics | core.SpellFlagAPL | core.SpellFlagRollsWindfuryTotem,

		EnergyCost: core.EnergyCostOptions{
			Cost: 5,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    rogue.NewTimer(),
				Duration: cooldown,
			},
		},

		DamageMultiplier: 0.5 * rogue.AutoAttacks.OHConfig().DamageMultiplier,
		ThreatMultiplier: 1,
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			rogue.BreakStealth(sim)
			// Venom goes up before the Shank's damage, so the poison its hit procs already rolls at
			// Venom's chance and deals its damage (wowsims/forever's EV-0222, Warcraft Logs: of the
			// Venoms logged with their Shank, 33,743 before its damage, 36,359 in the same
			// millisecond, 1 after; a fresh Shank's Instant Poison reads 1.24 of a normal hit, as
			// under Venom). Shank always hits (Always Hit), so it lands.
			if rogue.VenomAura != nil {
				rogue.VenomAura.Activate(sim)
			}
			baseDamage := rogue.OHWeaponDamage(sim, spell.MeleeAttackPower(target))
			result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialCritOnly)

			if result.Landed() {
				rogue.AddEnergy(sim, energyGain, energyMetrics)
				if bootKnifeChance > 0 && sim.Proc(bootKnifeChance, "Boot Knife") {
					rogue.AddComboPoints(sim, 2, target, cpMetrics)
					rogue.BootKnifeAura.Activate(sim)
				}
			}
		},
	})
}

// Boot Knife, Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: "now also decreases the cost of
// your next Finishing Move by 10 Energy when it triggers". Server hotfix push 114623 gives 1329286 a
// third effect that casts 1329285: SPELLMOD_COST -10 on the finishers' class mask (Eviscerate, Rupture,
// Slice and Dice, Expose Armor, Kidney Shot, Death Mark; the sim has no Kidney Shot), one charge, 10 sec
// (DurationIndex 1), not cumulative, so a second trigger before a finisher only refreshes it (10, not
// 20). It is flat and adds to the other flat cuts (Poised, Flawless Execution, the Grimstitch
// bonuses); Poised spends on the same cast.
func (rogue *Rogue) registerBootKnifeAura() {
	var finishers []*core.Spell
	rogue.BootKnifeAura = rogue.RegisterAura(core.Aura{
		Label:    "Boot Knife",
		ActionID: core.ActionID{SpellID: 1329285},
		Duration: time.Second * 10,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range rogue.Finishers {
				if spell != nil && spell.Cost != nil {
					finishers = append(finishers, spell)
				}
			}
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range finishers {
				spell.Cost.FlatModifier -= hotfix1207BootKnifeFinisherDiscount
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			for _, spell := range finishers {
				spell.Cost.FlatModifier += hotfix1207BootKnifeFinisherDiscount
			}
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			for _, s := range finishers {
				if s == spell {
					aura.Deactivate(sim)
					return
				}
			}
		},
	})
}
