package shaman

import (
	"github.com/wowsims/classic/sim/core"
)

const FlametongueWeaponRanks = 6

var FlametongueWeaponSpellId = [FlametongueWeaponRanks + 1]int32{0, 8024, 8027, 8030, 16339, 16341, 16342}
var FlametongueWeaponEnchantId = [FlametongueWeaponRanks + 1]int32{0, 5, 4, 3, 523, 1665, 1666}
var FlametongueWeaponLevel = [FlametongueWeaponRanks + 1]int32{0, 10, 18, 26, 36, 46, 56}

// Damage per 4 seconds of weapon speed at each rank's cap, and its growth per level. The
// Forever tooltip gives it as N / 25 (440, 653, 1052, 1728, 2372 and 3122), the same as
// 1.12.
//
// We keep the exact N / 25, so rank 2 is 26.12 and not 26.1. The Forever client (70338) has
// the same points (shaman_audit.md 7.1).
//
// Rank 6 keeps growing up to level 64 and wowhead shows it there (3122 / 25). At level 60
// it is 2810 / 25 = 112.4, the same as Classic and ForeverChanges' spellbook.
var FlametongueWeaponMaxDamage = [FlametongueWeaponRanks + 1]float64{0, 440.0 / 25, 653.0 / 25, 1052.0 / 25, 1728.0 / 25, 2372.0 / 25, 2810.0 / 25}
var FlametongueWeaponScaling = [FlametongueWeaponRanks + 1]core.RankScaling{{}, {16, .76}, {24, 1.16}, {34, 1.68}, {44, 2.92}, {54, 2.48}, {60, 3.12}}

// The flat damage each rank's hit loses under Forever.
//
// On the beta at level 30, rank 3 hits 5.0 below the client's points on every weapon we tried
// (Rage of the Storm at 3.3 speed hit 33.3 for our 38.3 in 230 hits), rank 2 about 2 below
// and rank 1 not at all. No database or server core has this, so it's likely a Forever server
// change, and Classic keeps the full points (shaman_audit.md 7.3).
//
// Rank 5 hits about 7 below at level 47, from our log of 2026-11-09 on Mograine's Might (3.4
// speed): 74 raw in about 140 hits, where the full points give 81. That's the only weapon speed
// we have for it, so we don't know yet whether its cut is flat like rank 3's.
//
// Rank 6 hits 6.8 below (user ruling 2026-12-22): Forever's Warcraft Logs of 2026-12-22, 11 level 60
// shamans reading in rank 6's range (7 of them with the rank 6 imbue, 16342, in their casts), 488
// non-crit hits at the spell power each hit's own cast event logs, read a cut of 6.8 (95% 6.45 to
// 7.5, over players), the same at 1.5 and 3.8 speed. The spell power share reads the 10%. It was
// 5.5 from our logs of Nov 12 and 13 at levels 55 to 60 (Alcaz Willcrusher at 3.2 speed and
// Frightskull Shaft at 3.4), with spell power summed from gear. We haven't seen rank 4, so it
// keeps the client's points.
var FlametongueWeaponCut = [FlametongueWeaponRanks + 1]float64{0, 0, 2, 5, 0, 7, 6.8}

func (shaman *Shaman) flametongueRank() int {
	return core.HighestKnownRank(&shaman.Character, FlametongueWeaponLevel[:], FlametongueWeaponSpellId[:])
}

func (shaman *Shaman) newFlametongueImbueSpell(weapon *core.Item) *core.Spell {
	rank := shaman.flametongueRank()
	spellID := FlametongueWeaponSpellId[rank]
	maxDamage := FlametongueWeaponScaling[rank].At(FlametongueWeaponMaxDamage[rank], shaman.Level)

	baseDamage := maxDamage / 4
	cut := 0.0
	if shaman.Env.IsForever() {
		cut = FlametongueWeaponCut[rank]
	}
	spellCoeff := .1

	return shaman.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: spellID},
		SpellSchool: core.SpellSchoolFire,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamageProc,
		// A shaman spell, so Elemental Fury raises its crits. Forever's Elemental Fury lists
		// the Flametongue Weapon procs among the spells it affects.
		Flags: SpellFlagShaman | core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,

		DamageMultiplier: []float64{1, 1.05, 1.1, 1.15}[shaman.Talents.ElementalWeapons],
		ThreatMultiplier: 1,
		BonusCoefficient: spellCoeff,
		DownrankLevel:    int(FlametongueWeaponLevel[rank]),

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if weapon.SwingSpeed != 0 {
				damage := baseDamage*weapon.SwingSpeed - cut
				spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
			}
		},
	})
}

func (shaman *Shaman) ApplyFlametongueImbueToItem(item *core.Item) {
	if item == nil {
		return
	}

	rank := shaman.flametongueRank()
	if rank == 0 {
		return
	}
	item.TempEnchant = FlametongueWeaponEnchantId[rank]
}

func (shaman *Shaman) ApplyFlametongueImbue(procMask core.ProcMask) {
	for _, item := range shaman.imbueTargets(procMask) {
		shaman.ApplyFlametongueImbueToItem(item)
	}
}

func (shaman *Shaman) RegisterFlametongueImbue(procMask core.ProcMask) {
	rank := shaman.flametongueRank()
	if procMask == core.ProcMaskUnknown && !shaman.ItemSwap.IsEnabled() || rank == 0 {
		return
	}
	enchantId := FlametongueWeaponEnchantId[rank]

	mhSpell := shaman.newFlametongueImbueSpell(shaman.MainHand())
	ohSpell := shaman.newFlametongueImbueSpell(shaman.OffHand())

	aura := shaman.RegisterAura(core.Aura{
		Label:    "Flametongue Imbue",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !spell.ProcMask.Matches(procMask) {
				return
			}

			if spell.IsMH() {
				mhSpell.Cast(sim, result.Target)
			} else {
				ohSpell.Cast(sim, result.Target)
			}
		},
	})

	shaman.RegisterOnItemSwapWithImbue(enchantId, &procMask, aura)
}
