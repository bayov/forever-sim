package warrior

import (
	"time"

	"github.com/wowsims/classic/sim/core"
)

func (warrior *Warrior) registerSweepingStrikesCD() {
	if !warrior.Talents.SweepingStrikes {
		return
	}

	// Procs from auto attacks and most abilities https://www.wowhead.com/classic/spell=12723/sweeping-strikes
	//
	// Under Forever the copy is the first hit's damage, its crit included, with the first target's
	// armor taken out and the second target's put in, and the attacker's damage bonuses apply to it
	// a second time, except one that needs a weapon: Two-Handed Weapon Specialization counts once
	// (wowsims/forever EV-0182, 20,650 copies from 148 warriors: Enrage's +10% moves the copy's
	// ratio to its hit by +9.85%, and a two-hander's copy equals its hit on equal armor). The
	// target's damage taken modifiers went into the hit and are not taken again. From 2026-10-23 to
	// 2026-11-25 the copy skipped the attacker's bonuses too, on their earlier reading of the row
	// (replaced by the user's ruling of 2026-11-25). Classic runs the copy through every damage
	// multiplier a second time.
	var curDmg float64
	copyFlags := core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete
	if warrior.Env.IsForever() {
		copyFlags |= core.SpellFlagIgnoreTargetModifiers
	}
	// 12723 states no DefenseType, so no chance-on-hit weapon or combat enchant hears it
	// (EV-0007: 0 procs on 567 copies), and it keeps no proc mask.
	hitSchoolDamagWithValue := warrior.RegisterSpell(AnyStance, core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 12723},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskEmpty, // No proc mask, so it won't proc itself.
		Flags:       copyFlags,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := curDmg
			if sim.IsForever() && warrior.twoHandSpecPhysical > 0 {
				damage /= warrior.twoHandSpecPhysical
			}
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeAlwaysHit)
		},
	})

	// Whirlwind's copy, and under Forever an Execute's onto a target above execute range:
	// https://www.wowhead.com/classic/spell=26654/sweeping-strikes
	//
	// Under Forever the normalized hit has the melee DefenseType and is a main-hand special, so the
	// main hand's chance-on-hit weapons roll on it (R-0042, EV-0007: 0.83 of the white hit rate).
	// Classic gives it no proc mask.
	hitSpecialNormalized := warrior.RegisterSpell(AnyStance, core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 26654},
		SpellSchool: core.SpellSchoolPhysical,
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.Ternary(warrior.Env.IsForever(), core.ProcMaskMeleeMHSpecial, core.ProcMaskEmpty),
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			damage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeSpecialCritOnly)
		},
	})

	// A dual wielder's Whirlwind under Forever also brings 462890, the off-hand's normalized hit:
	// its client row is 26654's with the off-hand attribute (Attributes_3 0x1000000) added, so it
	// is the off-hand's normalized weapon damage at the off-hand's damage multiplier, a melee strike
	// that can crit and is never avoided (wowsims/forever EV-0216: 76 hits and 17 crits, no
	// avoidance; Warcraft Logs: its unmitigated damage over an off-hand Whirlwind hit has median
	// 0.99 over 53 casts), and as 26654 is a main-hand special, it is an off-hand one.
	var hitOffHandNormalized *core.Spell
	if warrior.Env.IsForever() && warrior.AutoAttacks.IsDualWielding {
		hitOffHandNormalized = warrior.RegisterSpell(AnyStance, core.SpellConfig{
			ActionID:    core.ActionID{SpellID: 462890},
			SpellSchool: core.SpellSchoolPhysical,
			DefenseType: core.DefenseTypeMelee,
			ProcMask:    core.ProcMaskMeleeOHSpecial,
			Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete,

			DamageMultiplier: warrior.AutoAttacks.OHConfig().DamageMultiplier,
			ThreatMultiplier: 1,

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				damage := spell.Unit.OHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))
				spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeSpecialCritOnly)
			},
		}).Spell
	}

	actionID := core.ActionID{SpellID: 12292}

	// Forever's Sweeping Strikes lasts 20 sec (client row 12292, DurationMs 20000; Wowhead's Forever
	// buff tooltip reads "20 seconds remaining").
	// The last Whirlwind cast that used a charge, by its time.
	whirlwindSpentAt := core.NeverExpires

	ssAura := warrior.RegisterAura(core.Aura{
		Label:     "Sweeping Strikes",
		ActionID:  actionID,
		Duration:  core.TernaryDuration(warrior.Env.IsForever(), time.Second*20, time.Second*10),
		MaxStacks: 5,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			whirlwindSpentAt = core.NeverExpires
		},
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.SetStacks(sim, 5)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if aura.GetStacks() == 0 || !spell.ProcMask.Matches(core.ProcMaskMelee) || spell == hitSpecialNormalized.Spell || spell == hitOffHandNormalized {
				return
			}

			// Under Forever a dual wielder's Whirlwind brings its one 26654 and then a 462890 for each
			// off-hand strike, landed or not, each using a charge while any are left (user ruling
			// 2026-12-22; Warcraft Logs, 303 Sweeping Strikes from 8 dual-wield warriors: one 26654 on
			// 60 of 61 casts with charges up, and this count fits 54 of 61, though 6 of the 11 casts
			// that ended with charges left brought fewer). A two-hander's Whirlwind brings the 26654 alone.
			if spell == warrior.whirlwindOH {
				target := warrior.sweepingStrikesTarget(sim, result.Target)
				if target == nil {
					return
				}
				if whirlwindSpentAt != sim.CurrentTime {
					// No main-hand strike landed to bring the 26654.
					whirlwindSpentAt = sim.CurrentTime
					warrior.castSweepingStrike(sim, aura, hitSpecialNormalized.Spell, target)
					if aura.GetStacks() == 0 {
						return
					}
				}
				warrior.castSweepingStrike(sim, aura, hitOffHandNormalized, target)
				return
			}

			if result.Damage <= 0 {
				return
			}

			// Whirlwind's main-hand hits; a dual wielder's off-hand strikes, also 1680, are taken above.
			whirlwind := spell.SpellID == 1680
			// Under Forever a Whirlwind uses one charge however many targets it hits (Warcraft Logs,
			// 2026-12-21: 31 casts landing on two or more targets used one, none more, where Cleave's
			// two hits used one each on 17 of 29). Classic's uses one a target.
			if whirlwind && warrior.Env.IsForever() && whirlwindSpentAt == sim.CurrentTime {
				return
			}

			target := warrior.sweepingStrikesTarget(sim, result.Target)
			if target == nil {
				// "Sweeping Strikes no longer loses charges if no second target is hit"
				// (Blizzard hotfixes of 2026-11-10).
				if !warrior.Env.IsForever() {
					aura.RemoveStack(sim)
				}
				return
			}

			// Under Forever an Execute's copy onto a target above execute range is the normalized
			// hit, as Whirlwind's (Warcraft Logs, 2026-12-21: 9 of 9 Executes with the second
			// target above 20% health; 5 of 5 below it copied the Execute).
			executeOnHealthy := warrior.Env.IsForever() && spell.SpellCode == SpellCode_WarriorExecute && !sim.InExecuteRange(target, 20)

			spellToUse := hitSpecialNormalized
			if !whirlwind && !executeOnHealthy {
				curDmg = result.Damage
				curDmg /= result.ResistanceMultiplier // Undo armor reduction to get the raw damage value.
				// The copy loses by the level of the target its hit landed on (core.LevelPayoutShare; user
				// ruling 2027-01-02). The normalized strikes are hits of their own and lose nothing.
				curDmg *= warrior.RaidLevelPayoutShare(result.Target)
				spellToUse = hitSchoolDamagWithValue
			}
			if whirlwind {
				whirlwindSpentAt = sim.CurrentTime
			}

			warrior.castSweepingStrike(sim, aura, spellToUse.Spell, target)
		},
	})

	SweepingStrikes := warrior.RegisterSpell(BattleStance, core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolPhysical,
		Flags:       core.SpellFlagHelpful,

		RageCost: core.RageCostOptions{
			Cost: 30,
		},
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    warrior.NewTimer(),
				Duration: time.Second * 30,
			},
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			ssAura.Activate(sim)
		},
	})

	warrior.AddMajorCooldown(core.MajorCooldown{
		Spell: SweepingStrikes.Spell,
		Type:  core.CooldownTypeDPS,
		ShouldActivate: func(sim *core.Simulation, character *core.Character) bool {
			if _, onUs := sim.Encounter.LevelingMobCounts(); sim.Encounter.IsLeveling() && onUs < 2 {
				return false
			}
			return sim.Encounter.AoETargetCount(0) >= 2
		},
	})
}

// castSweepingStrike strikes target with one of Sweeping Strikes' hits, uncounted as a cast, and
// uses a charge.
func (warrior *Warrior) castSweepingStrike(sim *core.Simulation, aura *core.Aura, spell *core.Spell, target *core.Unit) {
	spell.Cast(sim, target)
	spell.SpellMetrics()[target.UnitIndex].Casts--
	aura.RemoveStack(sim)
}

// sweepingStrikesTarget is the second target a hit on first strikes too, nil when there's none. In
// a leveling session it's another mob that has reached us.
func (warrior *Warrior) sweepingStrikesTarget(sim *core.Simulation, first *core.Unit) *core.Unit {
	if !sim.Encounter.IsLeveling() {
		if sim.Encounter.AoETargetCount(0) > 1 {
			return warrior.Env.NextTargetUnit(first)
		}
		return nil
	}
	for _, mob := range sim.Encounter.ActiveTargetUnits {
		if mob != first && sim.Encounter.LevelingDistance(sim, mob) <= meleeReach {
			return mob
		}
	}
	return nil
}
