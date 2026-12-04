package shaman

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

const WindfuryWeaponRanks = 4

var WindfuryWeaponSpellId = [WindfuryWeaponRanks + 1]int32{0, 8232, 8235, 10486, 16362}
var WindfuryWeaponEnchantId = [WindfuryWeaponRanks + 1]int32{0, 283, 284, 525, 1669}
var WindfuryWeaponLevel = [WindfuryWeaponRanks + 1]int32{0, 30, 40, 50, 60}

// The extra attack power at each rank's cap and its growth per level, like Rockbiter.
// Forever keeps Classic's values: 333 for rank 4 at level 60.
//
// wowhead's Forever tooltip shows 433 for rank 4, but that is the value at level 68. The
// rank grows 12.5 a level from 60 to 68 (its <!--ppl60:68:333:1250--> marker), and
// wowhead's Forever pages evaluate it at the top of that range while the Classic pages use
// level 60. ForeverChanges' spellbook says 333.
var WindfuryWeaponBonusAP = [WindfuryWeaponRanks + 1]float64{0, 103.6, 221.4, 315.4, 333}
var WindfuryWeaponScaling = [WindfuryWeaponRanks + 1]core.RankScaling{{}, {38, 7.2}, {48, 12.8}, {58, 8.3}, {60, 12.5}}

func (shaman *Shaman) windfuryRank() int {
	return core.HighestKnownRank(&shaman.Character, WindfuryWeaponLevel[:], WindfuryWeaponSpellId[:])
}

func (shaman *Shaman) newWindfuryImbueSpell(isMH bool) *core.Spell {
	rank := shaman.windfuryRank()

	ewMultiplier := []float64{1, 1.13, 1.27, 1.4}[shaman.Talents.ElementalWeapons]
	bonusAP := WindfuryWeaponScaling[rank].At(WindfuryWeaponBonusAP[rank], shaman.Level)

	actionID := core.ActionID{SpellID: WindfuryWeaponSpellId[rank]}.WithTag(core.TernaryInt32(isMH, 1, 2))
	procMask := core.ProcMaskMeleeMHSpecial
	damageMultiplier := 1.0
	weaponDamageFunc := shaman.MHWeaponDamage
	if !isMH {
		procMask = core.ProcMaskMeleeOHSpecial
		damageMultiplier = shaman.AutoAttacks.OHConfig().DamageMultiplier
		weaponDamageFunc = shaman.OHWeaponDamage
	}

	spellConfig := core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    procMask,
		// Under Forever the attacks roll no Windfury Totem. In the user's logs (bayov/wow-combat-logs)
		// they rolled it at about a white swing's chance through Nov 16 (47 of 162 imbue procs on
		// Nov 13, c7a99fa49; last in 111626_123605) and never from Nov 17 (111726_171435 onward: 0 of
		// 1,174 imbue procs with the totem up, about 250 expected at the same logs' white swing rate),
		// as in wowsims/forever's EV-0008 (0 of 13,207, logs of 2026-11-25 to 11-27).
		Flags: core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell | core.SpellFlagNoWindfuryTotem,

		DamageMultiplier: damageMultiplier,
		ThreatMultiplier: 1,
		// Flat "+N damage" effects like Zandalarian Hero Medallion add to it, as to a white hit.
		BonusCoefficient: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// Elemental Weapons adds its 13 / 27 / 40% to the extra attack power once.
			//
			// The SoD sim applies it twice on purpose (its commit bc9aa4d3), and we did too. But
			// on the beta (2026-10-09) rank 1's tooltip says 64 with 3 points (46 * 1.4), and with
			// a 3.6 speed axe at 198 AP, 28 normal Windfury hits averaged 1.196 times 91 normal
			// white hits. Once gives 1.201 and twice 1.281.
			mAP := spell.MeleeAttackPower(target) + bonusAP*ewMultiplier
			baseDamage := weaponDamageFunc(sim, mAP)
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		},
	}

	return shaman.RegisterSpell(spellConfig)
}

func (shaman *Shaman) RegisterWindfuryImbue(procMask core.ProcMask) {
	// Windfury Weapon is learned at 30.
	rank := shaman.windfuryRank()
	if procMask == core.ProcMaskUnknown || rank == 0 {
		return
	}
	enchantId := WindfuryWeaponEnchantId[rank]

	icdDuration := time.Millisecond * 1500

	if procMask.Matches(core.ProcMaskMeleeMH) {
		shaman.MainHand().TempEnchant = enchantId
	}
	if procMask.Matches(core.ProcMaskMeleeOH) {
		shaman.OffHand().TempEnchant = enchantId
	}

	// 20% a landed main hand hit. The user's logs of Nov 17-30 (one shaman, imbue known up from
	// a proc in the last 60 s, cooldown ready, no totem strike): 2,057 of 10,696 (19.2%, 95% CI
	// 18.5-20.0), 19.8% in the 10 min after a cast. Dodged, parried and missed hits never roll it
	// (0 of 1,165). A Windfury Totem strike rolls it like any main hand hit: hits the totem struck
	// after were followed by the imbue 30.3% of the time, against 1-(1-p)^2 = 30.0% expected and
	// 16.3% for hits it didn't strike after, on the same denominator (2026-12-04).
	var proc = 0.2
	if procMask == core.ProcMaskMelee {
		proc = 0.36
	}

	icd := core.Cooldown{
		Timer:    shaman.NewTimer(),
		Duration: icdDuration,
	}

	shaman.WindfuryWeaponMH = shaman.newWindfuryImbueSpell(true)

	aura := shaman.RegisterAura(core.Aura{
		Label:    "Windfury Imbue",
		Duration: core.NeverExpires,
		// The rotation reads the 1.5 sec cooldown through the weapon's spell ID (Aura Remaining
		// ICD), to hold Stormstrike until a Windfury Weapon proc is possible again. Keyed for the
		// proc only, so the aura gets no metrics row.
		ActionIDForProc: core.ActionID{SpellID: WindfuryWeaponSpellId[rank]},
		Icd:             &icd,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !spell.ProcMask.Matches(procMask) || spell.Flags.Matches(core.SpellFlagSuppressEquipProcs) {
				return
			}

			if !icd.IsReady(sim) {
				return
			}

			if sim.RandomFloat("Windfury Imbue") < proc {
				icd.Use(sim)

				// We swing two yellow attacks.
				//
				// The client still gives Windfury Weapon 2 extra attacks, like Era, where extra
				// attacks are white swings that can glance. On Forever they show in the combat
				// log as "Windfury Weapon" hits, not "Melee", and they're yellow like in the SoD
				// sim (the user, 2026-10-09). TestOrcShamanAttackTable checks they never glance.
				shaman.WindfuryWeaponMH.Cast(sim, result.Target)
				shaman.WindfuryWeaponMH.Cast(sim, result.Target)
			}
		},
	})

	shaman.RegisterOnItemSwapWithImbue(enchantId, &procMask, aura)
}

func (shaman *Shaman) ApplyWindfuryImbue(procMask core.ProcMask) {
	for _, item := range shaman.imbueTargets(procMask) {
		shaman.ApplyWindfuryImbueToItem(item)
	}
}

func (shaman *Shaman) ApplyWindfuryImbueToItem(item *core.Item) {
	if item == nil {
		return
	}

	rank := shaman.windfuryRank()
	if rank == 0 {
		return
	}
	item.TempEnchant = WindfuryWeaponEnchantId[rank]
}
