package rogue

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

// Death Mark, the 31-point Subtlety talent of Blizzard's November 2 development notes: "Finishing move
// that marks the target, storing a portion of the damage dealt by your attacks per Combo Point.
// Garrote and Rupture damage is stored at twice the rate. After 6 sec, the stored damage is dealt
// up to a maximum increased by Attack Power and Critical Strike chance." 25 Energy, 10 sec cooldown.
//
// The spell is in the client since 70425 (1316709 at 40, 1325756 at 48, 1325757 at 56, 1325758 at
// 60; client 1.60.1.70753): 25 Energy and the combo points, a 10 sec cooldown, a 1 sec GCD, a melee
// defense, physical. Its aura is a 6 sec periodic damage effect (aura 3, period 6000) plus a dummy
// that procs on any damage the target takes (ProcTypeMask 0x800AAAA8). SpellDescriptionVariables
// 1021: $ratio 12 (12% stored a combo point) and $maxAP 0.04. Every rank is Always Hit (Attributes[3]
// 0x40000, as Shank), so the mark never misses, is dodged or parried. Rank 4's tooltip (Wowhead's
// Forever tooltip, tools/dps_report/forever_tt_cache/forever/spell/1325758.json) gives the cap as
// (156 + 245 a combo point + 4% of attack power a combo point) x (1 + $mcrit / 100), $mcrit the
// melee crit the character sheet shows; rank 1's base is 63 + 102 a point.
//
// Modelled: the rogue's physical damage to the marked target (direct, periodic and auto attacks,
// Rupture and Garrote twice; no poison or other magic, EV-0192, and no Windfury Totem strike) is
// stored at 12% a combo point; after 6 sec the store is dealt as one physical hit that cannot crit
// (the crit is in the cap; wowsims/forever's death_mark.go) and that no armor or modifier touches
// again, since the stored damage already went through them. Each store is clamped to the cap as it
// stands at that moment, attack power and crit read live (wowsims/forever's death_mark.go). Coup de
// Grace raises the storage rate and the cap by 7/13/20%, once. Assumed (notes.md, Rogue): ranks 2
// and 3 use rank 1's cap (their tooltips give none), and the mark's own hit isn't stored.
//
// Forever's Warcraft Logs (user ruling 2026-12-25; 845 paid marks in our logs, 663 in cached
// Warcraft Logs): the store carries Coup de Grace's 1.2 once (205 of 249 marks exactly 1.200, none
// 1.44), where the sim multiplied it at the store and again at the payout; Windfury Totem's strikes
// are not stored (of 467 marks with totem hits in the window, 334 match exactly without them and 0
// with them); and the cap follows attack power and Leader of the Pack as they change inside the
// mark, rather than as they stood at the cast.
func (rogue *Rogue) registerDeathMark() {
	if !rogue.Talents.DeathMark || rogue.Level < 40 {
		return
	}

	spellID := rankSpellID(rogue.Level, map[int32]int32{40: 1316709, 48: 1325756, 56: 1325757, 60: 1325758})
	capBase, capPerPoint := 63.0, 102.0
	if rogue.Level >= 60 {
		capBase, capPerPoint = 156, 245
	}
	const storedPerPoint = 0.12
	const capAPPerPoint = 0.04
	coupDeGrace := rogue.coupDeGraceMultiplier()

	var storeRate, capPoints, stored float64

	// The cap as it stands now: (base + a point + 4% of attack power a point) x (1 + sheet crit),
	// x 1.5 from the Dec 7 class tuning (t/2438971, the tooltip's $coup of server hotfix push 114623,
	// class_tuning_1207.go), x Coup de Grace.
	currentCap := func(target *core.Unit) float64 {
		sheetCrit := rogue.GetStat(stats.MeleeCrit) / core.CritRatingPerCritChance
		return (capBase + capPerPoint*capPoints + capAPPerPoint*capPoints*rogue.DeathMark.MeleeAttackPower(target)) *
			(1 + sheetCrit/100) * rogue.hotfix1207(hotfix1207DeathMarkCap) * coupDeGrace
	}

	detonate := rogue.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: spellID, Tag: 1},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreResists | core.SpellFlagIgnoreModifiers | core.SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, stored, spell.OutcomeAlwaysHit)
		},
	})

	rogue.DeathMarkAuras = rogue.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Death Mark-" + strconv.Itoa(int(rogue.Index)),
			ActionID: core.ActionID{SpellID: spellID},
			Duration: time.Second * 6,
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				// Only when the 6 sec run out, not when the fight ends first.
				if aura.ExpiresAt() <= sim.CurrentTime {
					detonate.Cast(sim, aura.Unit)
				}
				stored = 0
			},
		})
	})

	store := func(spell *core.Spell, result *core.SpellResult) {
		// Physical damage only: poisons, Fiery Weapon and Touch of the Grave store nothing
		// (wowsims/forever's EV-0192, a level 60 rogue's log, build 71091: the 43 payouts under the
		// cap fit physical 1, magic 0, bleeds 2 at a median of 1.000).
		if result.Damage <= 0 || spell == detonate || spell == rogue.DeathMark || !spell.SpellSchool.Matches(core.SpellSchoolPhysical) {
			return
		}
		// Windfury Totem's strike (10610) isn't stored (Forever's Warcraft Logs, above).
		if spell.ProcMask == core.ProcMaskMeleeMHAuto && rogue.AutoAttacks.IsWindfuryTotemAttack() {
			return
		}
		aura := rogue.DeathMarkAuras.Get(result.Target)
		if !aura.IsActive() {
			return
		}
		rate := storeRate
		if spell.SpellCode == SpellCode_RogueRupture || spell.SpellCode == SpellCode_RogueGarrote {
			rate *= 2
		}
		// Clamped to the live cap at each store; a store already at or above it takes nothing more.
		if limit := currentCap(result.Target); stored < limit {
			stored = min(stored+result.Damage*rate, limit)
		}
	}

	core.MakePermanent(rogue.RegisterAura(core.Aura{
		Label: "Death Mark Storage",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			store(spell, result)
		},
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			store(spell, result)
		},
	}))

	rogue.DeathMark = rogue.RegisterSpell(core.SpellConfig{
		SpellCode:   SpellCode_RogueDeathMark,
		ActionID:    core.ActionID{SpellID: spellID},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		// The mark rolls no weapon proc, combat enchant or poison: all four ranks have Suppress
		// Weapon Procs (Attributes[4] 0x800000 in wowsims/forever's client data, their
		// SpellFlagSuppressWeaponProcs). User ruling 2026-12-27, Forever's Warcraft Logs over 14
		// rogues: Instant Poison 0 of 508 marks against 75.6 due, Deadly Poison 0 of 507 against
		// 41.8, Crusader 0 of 183 against 8.0, where Rupture rolls Instant Poison on 16%. It deals
		// no damage, so Hand of Justice and Heart of Wyrmthalak don't roll on it either
		// (item_effects.go).
		Flags:        rogue.finisherFlags() | core.SpellFlagSuppressWeaponProcs,
		MetricSplits: 6,

		EnergyCost: core.EnergyCostOptions{
			Cost:   25,
			Refund: rogue.finisherMissRefund(),
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second,
			},
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    rogue.NewTimer(),
				Duration: time.Second * 10,
			},
			ModifyCast: func(sim *core.Simulation, spell *core.Spell, cast *core.Cast) {
				spell.SetMetricsSplit(spell.Unit.ComboPoints())
			},
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return rogue.ComboPoints() > 0
		},

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			rogue.BreakStealth(sim)
			result := spell.CalcOutcome(sim, target, spell.OutcomeAlwaysHitNoHitCounter)
			points := float64(rogue.ComboPoints())
			aura := rogue.DeathMarkAuras.Get(target) // the 10 sec cooldown outlasts the 6 sec mark
			storeRate = storedPerPoint * points * coupDeGrace
			capPoints = points
			stored = 0
			aura.Activate(sim)
			rogue.SpendComboPoints(sim, spell)
			spell.DealOutcome(sim, result)
		},
	})
	rogue.Finishers = append(rogue.Finishers, rogue.DeathMark)
}
