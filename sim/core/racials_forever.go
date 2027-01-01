package core

import (
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Forever racials, as read from the beta client tooltips (build 1.60.1.69876, see
// forever-wiki/racials.md) and checked against client 1.60.1.70425. Every race has two actives
// and two passives, and the resistance racials are gone. The weapon skill racials paid crit with
// their weapon type until 70425, which dropped every weapon requirement: Human Ruthless gives
// crit with any weapon.
//
// The racial pass of the development notes of 2026-10-26 (post 7) and 2026-10-27 (post 8),
// repeated in post 9 (2026-11-02), was server side until client 1.60.1.70753, which carries it:
// Ruthless 1% (20597 aura 290), The Human Spirit 10% (20598 aura 137), Artisan's Precision in
// Earth Fury's place (1259719, auras 54 and 55 at 1%), Endurance health only (20550), Wind Blessed
// 2% (1259710), Energized 50% for 15 sec (1270842), Command for hunters (20576) and warlocks
// (20575) and no Savage in the Orc's skill line, Blood Fury 2 min (SpellCooldowns 120000),
// Berserking 15 sec (DurationIndex 8) and Touch of the Grave's 15 sec lockout
// (ProcCategoryRecovery 15000). Every value below matches 70753.
//
// Cooldowns per the client: Eureka!, Blood Fury and the Undead and Gnome utilities 2 min,
// Berserking, Elune's Light and the Human, Dwarf and Orc utilities 3 min.

func applyForeverRaceEffects(agent Agent) {
	character := agent.GetCharacter()
	// on reports whether a racial part applies. Only the DPS Report leaves parts out (DASH_RACIALS_OFF).
	on := func(name string) bool { return !DashRacialOffFor(character.Class, name) }

	switch character.Race {
	case proto.Race_RaceHuman:
		// The Human Spirit, and Ruthless (20597): crit with all spells and attacks. Client 70338
		// called it Sword Specialization and gave 2% only with a sword or two-handed sword
		// (SpellEquippedItems subclass mask 384); 70425 renamed it and dropped the weapon rule.
		// Development notes 2026-10-26: "Ruthless now increases critical chance by 1% (was 2%)",
		// "Human Spirit now increases Spirit by 10% (was 5%)"; client 70753 has both.
		if on("spirit") {
			character.MultiplyStat(stats.Spirit, 1.10)
		}
		if on("ruthless") {
			character.AddStat(stats.MeleeCrit, 1*CritRatingPerCritChance)
			character.AddStat(stats.SpellCrit, 1*SpellCritRatingPerCritChance)
		}

	case proto.Race_RaceDwarf:
		// Artisan's Precision: "Increases hit chance with spells and attacks by 1%" (development
		// notes 2026-10-26, which remove Earth Fury, 70425's 2% critical strike bonus to damage
		// and healing; 70338 had Mace Specialization, 1% crit with a mace). And Big Game
		// Hunter, and Stoneform.
		if on("precision") {
			character.AddStat(stats.MeleeHit, 1*MeleeHitRatingPerHitChance)
			character.AddStat(stats.SpellHit, 1*SpellHitRatingPerHitChance)
		}
		if on("beast") {
			character.mobTypeDamageAura(proto.MobType_MobTypeBeast, 1.05)
		}
		if on("stoneform") {
			character.registerForeverStoneform()
		}

	case proto.Race_RaceNightElf:
		// Quickness keeps its dodge. Elune's Light is the new offensive cooldown.
		if on("dodge") {
			character.AddStat(stats.Dodge, 1)
		}
		if on("elune") {
			character.registerElunesLight()
		}
		if on("shadowmeld") {
			character.registerShadowmeld()
		}

	case proto.Race_RaceGnome:
		// Expansive Mind raises the resource pool itself now rather than Intellect.
		if on("mind") {
			if character.HasManaBar() {
				character.MultiplyStat(stats.Mana, 1.05)
			}
			if character.HasRageBar() {
				character.MultiplyMaxRage(1.05)
			}
			if character.HasEnergyBar() {
				character.MultiplyMaxEnergy(1.05)
			}
		}
		if on("eureka") {
			character.registerEureka()
		}

	case proto.Race_RaceOrc:
		// Development notes 2026-10-26: "Savage removed (1% increased critical strike chance)",
		// "Command re-added, increasing Warlock and Hunter pet damage by 5%". Savage was 70425's
		// weaponless Axe Specialization. Command is Classic's: every pet but the guardians
		// (a hunter's hawks, a warlock's Infernal), as racials.go has it.
		if on("command") && (character.Class == proto.Class_ClassHunter || character.Class == proto.Class_ClassWarlock) {
			for _, pet := range character.Pets {
				if !pet.IsGuardian() {
					pet.PseudoStats.DamageDealtMultiplier *= 1.05
				}
			}
		}
		if on("bloodfury") {
			character.registerForeverBloodFury()
		}

	case proto.Race_RaceUndead:
		if on("touch") {
			character.registerTouchOfTheGrave()
		}
		character.registerCannibalize()

	case proto.Race_RaceTauren:
		// Endurance (20550): 5% health. Development notes 2026-10-26: "Endurance no longer
		// provides any modifiers beyond 5% increased Health" (70425 added 2% critical strike
		// bonus to damage and healing, 70338 had 1% hit). Plainsrunning is movement.
		if on("endurance") {
			character.MultiplyStat(stats.Health, 1.05)
		}

	case proto.Race_RaceTroll:
		// Beast Slaying stays. Bow and Throwing Specialization are gone, and Berserking
		// is a flat 10% instead of scaling with missing health.
		if on("beast") {
			character.mobTypeDamageAura(proto.MobType_MobTypeBeast, 1.05)
		}
		if on("berserking") {
			makeBerserkingCooldown(character, .1, character.NewTimer())
		}
		if on("regen") {
			character.registerTrollRegeneration()
		}

	case proto.Race_RaceSkyborneHighOrder, proto.Race_RaceSkyborneWindshaper:
		// Wind Blessed (1259710): 2% spellcasting, melee and ranged haste ("Wind-Blessed Haste
		// bonus reduced to 2% (was 3%)", development notes 2026-10-26; 3% in client 70425 to
		// 70630, 1% in 70338) and Elemental Insight. Walk on Air and Skysight are movement; the
		// High Order's Read Leyline is regeneration, the one active the sim models.
		if on("windblessed") {
			character.PseudoStats.MeleeSpeedMultiplier *= 1.02
			character.PseudoStats.RangedSpeedMultiplier *= 1.02
			character.PseudoStats.CastSpeedMultiplier *= 1.02 // aura 65, multiplies with the rest (Unit.MultiplyCastSpeed)
		}
		if on("insight") {
			character.mobTypeDamageAura(proto.MobType_MobTypeElemental, 1.05)
		}
		if character.Race == proto.Race_RaceSkyborneHighOrder && on("leyline") {
			character.registerReadLeyline()
		}
	}
}

// Read Leyline (1259705): a 0.5 sec cast on a 2 min cooldown that triggers Energized (1270842),
// more mana regeneration (aura 110, MOD_POWER_REGEN_PERCENT) and health regeneration (aura 88).
// Client 1.60.1.70753 cut the cast from 2 sec to 0.5 (SpellMisc CastingTimeIndex 5 to 3) and
// has the development notes' 50% for 15 sec ("Read Leyline now increases Mana and Health
// regeneration by 50% (was 100%), with a 15-second duration", 2026-10-26; 70630 to 70707 read
// 100% for 30 sec). Used at a Ley Line it also grants Attuned (1259691) for an hour, which
// raises it to 100%; the sim fights away from Ley Lines, so it never gets that. Aura 110 is the
// one Innervate and Evocation use. Under Forever, Innervate's aura 110 multiplies the MP5 as well
// as the Spirit regen and leaves periodic energize ticks (Blessing of Wisdom, Mana Spring) alone
// (wowsims/forever EV-0114, a 1.60.1.70938 ledger), so Energized raises the Spirit regen and that
// MP5 by half. Inside the five second rule it adds half the MP5 and half of whatever Spirit regen
// goes on while casting. No log has measured Energized itself. The sim leaves it to the APL.
//
// "This ability cannot be used while Innervate is active, and will be replaced by Innervate as a
// more powerful effect" (development notes 2026-11-02): it can't be cast under an Innervate, and
// an Innervate landing ends Energized. The client has no aura restriction row for it, so this is
// the notes' rule.
func (character *Character) registerReadLeyline() {
	energized := character.RegisterAura(Aura{
		Label:    "Energized",
		ActionID: ActionID{SpellID: 1270842},
		Duration: time.Second * 15,
		OnGain: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.SpiritRegenMultiplier += 0.5
			character.PseudoStats.MP5RegenMultiplier += 0.5
			character.UpdateManaRegenRates()
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			character.PseudoStats.SpiritRegenMultiplier -= 0.5
			character.PseudoStats.MP5RegenMultiplier -= 0.5
			character.UpdateManaRegenRates()
		},
	})

	character.RegisterSpell(SpellConfig{
		ActionID: ActionID{SpellID: 1259705},
		Flags:    SpellFlagAPL | SpellFlagNoOnCastComplete,
		Cast: CastConfig{
			DefaultCast: Cast{
				GCD:      GCDDefault,
				CastTime: time.Millisecond * 500,
			},
			CD: Cooldown{
				Timer:    character.NewTimer(),
				Duration: time.Minute * 2,
			},
		},
		ExtraCastCondition: func(sim *Simulation, _ *Unit) bool {
			return !character.HasActiveAuraWithTag(InnervateAuraTag)
		},
		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			energized.Activate(sim)
		},
	})

	character.Env.RegisterPostFinalizeEffect(func() {
		for _, innervate := range character.GetAurasWithTag(InnervateAuraTag) {
			innervate.ApplyOnGain(func(_ *Aura, sim *Simulation) {
				energized.Deactivate(sim)
			})
		}
	})
}

// Damage against one creature type, like Troll Beast Slaying. Applied to the attack
// tables after finalize because the targets are not known before then. The client gives Beast
// Slaying, Big Game Hunter and Elemental Insight aura 168 at 5% (damage done against the creature
// type), a plain damage aura: a crit doubles the bigger hit and gets no 5% of its own.
func (character *Character) mobTypeDamageAura(mobType proto.MobType, multiplier float64) {
	character.Env.RegisterPostFinalizeEffect(func() {
		for _, t := range character.Env.Encounter.Targets {
			if t.MobType == mobType {
				for _, at := range character.AttackTables[t.UnitIndex] {
					at.DamageDealtMultiplier *= multiplier
				}
			}
		}
	})
}

// Blood Fury: Attack Power and Spell Power increased by 10% for 15 sec. The Classic
// healing penalty is gone. The client gives it percent auras for attack power, ranged attack
// power and spell power, so the 10% follows the total while it's up. On the beta (2026-10-12)
// a Scroll of Strength used during Blood Fury added 20 attack power, where it adds 18 on its
// own.
//
// On the beta (2026-10-11, beta_results.txt) bonus healing also goes up 10% of its total,
// from 59 to 65 with 49 spell power and the +10 healing gloves. So the healing-only stat
// gets its 10% too. Blood Fury is also off the GCD: Lightning Shield went out 0.245 sec after
// it, and the client gives it no GCD category.
//
// Each weapon hit also gets 10% of the weapon's average damage, so the average hit is 1.1
// times bigger. The character sheet showed it first: the main hand range went up by 12.35 on
// Rage of the Storm (100 to 147) and 3.5 on Bloody Brass Knuckles (24 to 46), with the same
// spread, and the off-hand and ranged lines went up 10% too. The log agreed: 187 fist hits
// came out 1.105 times bigger and 34 Windfury attacks fit the weapon part too, where +10%
// attack power alone gives 1.056. Stormstrike rolls the same weapon, so it gets it too, and
// Stormstrikes with Blood Fury up fit that on a dagger and on a fist (2026-10-12). We add it
// to each weapon's damage range, after the weapon enchants and stones.
//
// Client 70425 lengthens its cooldown from 2 min to 3 min (SpellCooldowns 120000 to 180000);
// the effects are unchanged. The development notes of 2026-10-27 (post 8) take it back to 2 min
// ("Blood Fury's cooldown reduced to 2 minutes (was 3 minutes)"); client 70634 still reads
// 180000, so it's server side.
func (character *Character) registerForeverBloodFury() {
	actionID := ActionID{SpellID: 20572}

	statDeps := []*stats.StatDependency{
		character.NewDynamicMultiplyStat(stats.AttackPower, 1.1),
		character.NewDynamicMultiplyStat(stats.RangedAttackPower, 1.1),
		character.NewDynamicMultiplyStat(stats.SpellPower, 1.1),
		character.NewDynamicMultiplyStat(stats.HealingPower, 1.1),
		character.NewDynamicMultiplyStat(stats.SpellDamage, 1.1),
		// One school's spell damage too, like +Shadow on gear (wowsims/forever EV-0238: two Orc
		// warlocks' and an Orc mage's fixed-damage hits and ticks with 30 to 43 school spell damage).
		character.NewDynamicMultiplyStat(stats.ArcanePower, 1.1),
		character.NewDynamicMultiplyStat(stats.FirePower, 1.1),
		character.NewDynamicMultiplyStat(stats.FrostPower, 1.1),
		character.NewDynamicMultiplyStat(stats.HolyPower, 1.1),
		character.NewDynamicMultiplyStat(stats.NaturePower, 1.1),
		character.NewDynamicMultiplyStat(stats.ShadowPower, 1.1),
	}
	var bonusWeaponDamage [3]float64
	weapons := func() [3]*Weapon {
		return [3]*Weapon{character.AutoAttacks.MH(), character.AutoAttacks.OH(), character.AutoAttacks.Ranged()}
	}
	weaponPart := AssumeBloodFuryWeapon() // switch orc_bf_weapon = 0: no weapon damage (settled on, 2026-12-09)
	aura := character.RegisterAura(Aura{
		Label:    "Blood Fury",
		ActionID: actionID,
		Duration: time.Second * 15,
		OnGain: func(aura *Aura, sim *Simulation) {
			for _, dep := range statDeps {
				character.EnableDynamicStatDep(sim, dep)
			}
			for i, weapon := range weapons() {
				if !weaponPart {
					break
				}
				bonusWeaponDamage[i] = weapon.AverageDamage() * 0.1
				weapon.BaseDamageMin += bonusWeaponDamage[i]
				weapon.BaseDamageMax += bonusWeaponDamage[i]
			}
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			for _, dep := range statDeps {
				character.DisableDynamicStatDep(sim, dep)
			}
			for i, weapon := range weapons() {
				weapon.BaseDamageMin -= bonusWeaponDamage[i]
				weapon.BaseDamageMax -= bonusWeaponDamage[i]
			}
		},
	})

	spell := character.RegisterSpell(SpellConfig{
		ActionID: actionID,
		Flags:    SpellFlagNoOnCastComplete,
		Cast: CastConfig{
			CD: Cooldown{
				Timer:    character.NewTimer(),
				Duration: time.Minute * 2,
			},
		},
		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			aura.Activate(sim)
		},
	})

	character.AddMajorCooldown(MajorCooldown{
		Spell: spell,
		Type:  CooldownTypeDPS,
	})
}

// Elune's Light: critical strike chance increased by 10% for 15 sec, 3 min cooldown.
func (character *Character) registerElunesLight() {
	actionID := ActionID{SpellID: 1259799}

	aura := character.NewTemporaryStatsAura("Elune's Light", actionID, stats.Stats{
		stats.MeleeCrit: 10 * CritRatingPerCritChance,
		stats.SpellCrit: 10 * SpellCritRatingPerCritChance,
	}, time.Second*15)

	spell := character.RegisterSpell(SpellConfig{
		ActionID: actionID,
		Flags:    SpellFlagNoOnCastComplete,
		Cast: CastConfig{
			CD: Cooldown{
				Timer:    character.NewTimer(),
				Duration: time.Minute * 3,
			},
		},
		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			aura.Activate(sim)
		},
	})

	character.AddMajorCooldown(MajorCooldown{
		Spell: spell,
		Type:  CooldownTypeDPS,
	})
}

// Shadowmeld (20580, client 1.60.1.70532): no global cooldown (no StartRecoveryCategory), a 10
// sec category cooldown that the tooltip raises to 2 min in combat, A_MOD_STEALTH, a threat drop
// (A_MOD_TOTAL_THREAT -999999) and the cancel auto attack bit (Attributes[0] 0x100000). Unlike
// Prowl and Stealth it has no not-in-combat bit, so it goes in combat. It does NOT count as
// stealth for the abilities that need it (Ambush, Garrote, Cheap Shot: the Stealth form of client
// 71309, which Shadowmeld doesn't apply; Ravage and Pounce: Blizzard's 2026-11-10 hotfix). While it
// is up melee is paused, and the next cast breaks it (AuraInterruptFlags 0x3C0F). As in
// wowsims/forever's shadowmeld.go the threat drop is left out: it does not change damage.
//
// The fight is in combat from the pull, so it always takes the 2 min cooldown. It cannot go
// before the pull: no class starts the fight in Stealth (orchestration/standards.md item 13).
// It is not a major cooldown, so only an APL line that follows it with a stealth ability casts it.
func (character *Character) registerShadowmeld() {
	actionID := ActionID{SpellID: 20580}

	var meleePaused bool
	character.ShadowmeldAura = character.RegisterAura(Aura{
		Label:    "Shadowmeld",
		ActionID: actionID,
		Duration: NeverExpires,
		OnGain: func(aura *Aura, sim *Simulation) {
			meleePaused = character.AutoAttacks.enabled
			character.AutoAttacks.CancelAutoSwing(sim)
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			if meleePaused {
				character.AutoAttacks.EnableAutoSwing(sim)
			}
		},
		OnCastComplete: func(aura *Aura, sim *Simulation, spell *Spell) {
			if spell.ActionID != actionID && spell.Flags.Matches(SpellFlagAPL|SpellFlagMCD) {
				aura.Deactivate(sim)
			}
		},
	})

	character.Shadowmeld = character.RegisterSpell(SpellConfig{
		ActionID: actionID,
		Flags:    SpellFlagAPL | SpellFlagNoOnCastComplete,
		Cast: CastConfig{
			CD: Cooldown{
				Timer:    character.NewTimer(),
				Duration: time.Minute * 2,
			},
		},
		ExtraCastCondition: func(sim *Simulation, _ *Unit) bool {
			return sim.CurrentTime >= 0 && !character.ShadowmeldAura.IsActive()
		},
		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			character.ShadowmeldAura.Activate(sim)
		},
	})
}

// IsShadowmelded is whether Shadowmeld is up. It counts as stealth for no ability (see
// registerShadowmeld).
func (character *Character) IsShadowmelded() bool {
	return character.ShadowmeldAura != nil && character.ShadowmeldAura.IsActive()
}

// BreakShadowmeld ends Shadowmeld, as any cast does.
func (character *Character) BreakShadowmeld(sim *Simulation) {
	if character.IsShadowmelded() {
		character.ShadowmeldAura.Deactivate(sim)
	}
}

// Eureka!: damaging abilities cost 10% less and deal 10% more damage for 8 sec, for every
// class since the 2026-09-24 beta build (before it the discount was Energy 20%, Rage 40%,
// Mana 50% and Priests 15%). A Priest's healing counts too. 2 min cooldown.
//
// Client 70425 shortened it from 15 sec to 8 sec (duration index 8 to 31) and dropped its
// SpellAuraOptions row, so the 3-charge limit is gone: every ability in the 8 sec gets it.
// Under 70338 it was the next 3 damaging abilities within 15 sec.
//
// Which spells it covers comes from the client: each class's Eureka! names its spells with a
// class mask, one for the cost, one for direct damage and one for periodic damage
// (racials_forever_eureka.go). Only Drain Life, Drain Soul and Wrack (Warlock) and Mind
// Flay, Penance and Starshards (Priest) get it on their ticks, as the 2026-10-01 development
// notes say ("no longer benefits periodic effects at all. Channeled spells do not count as
// periodics"). So a Corruption, a curse, Siphon Life, Incinerate, Shadow Word: Pain,
// Rupture, Garrote or Rend gets nothing, and Immolate and Holy Fire get it on the hit only.
//
// A class without its own Eureka! keeps the general rule: a spell the rotation can cast,
// that has a cost and that is set up to deal damage (or heal, for a Priest).
func (character *Character) registerEureka() {
	actionID := ActionID{SpellID: 1259812}
	healingCounts := character.Class == proto.Class_ClassPriest
	scopes := eurekaScopes[character.Class]
	pct, ok := eurekaPercents[character.Class]
	if !ok {
		pct = eurekaDefaultPercent
	}

	scopeOf := func(spell *Spell) uint8 {
		if scopes != nil {
			return scopes[spell.SpellID]
		}
		if !spell.Flags.Matches(SpellFlagAPL) || spell.Cost == nil {
			return 0
		}
		if spell.Flags.Matches(SpellFlagHelpful) {
			if healingCounts {
				return eurekaCost | eurekaDirect | eurekaPeriodic
			}
			return 0
		}
		if spell.DamageMultiplier == 0 {
			return 0
		}
		return eurekaCost | eurekaDirect | eurekaPeriodic
	}

	type affectedSpell struct {
		spell *Spell
		scope uint8
	}
	var affected []affectedSpell
	aura := character.RegisterAura(Aura{
		Label:    "Eureka!",
		ActionID: actionID,
		Duration: time.Second * 8, // duration index 31 in client 70425 (15 sec in 70338)
		OnInit: func(aura *Aura, sim *Simulation) {
			for _, spell := range character.Spellbook {
				if scope := scopeOf(spell); scope != 0 {
					affected = append(affected, affectedSpell{spell, scope})
				}
			}
		},
		OnGain: func(aura *Aura, sim *Simulation) {
			for _, a := range affected {
				applyEureka(a.spell, a.scope, pct, 1)
			}
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			for _, a := range affected {
				applyEureka(a.spell, a.scope, pct, -1)
			}
		},
	})

	spell := character.RegisterSpell(SpellConfig{
		ActionID: actionID,
		Flags:    SpellFlagNoOnCastComplete,
		Cast: CastConfig{
			CD: Cooldown{
				Timer:    character.NewTimer(),
				Duration: time.Minute * 2,
			},
		},
		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			aura.Activate(sim)
		},
	})

	character.AddMajorCooldown(MajorCooldown{
		Spell: spell,
		Type:  CooldownTypeDPS,
		ShouldActivate: func(sim *Simulation, character *Character) bool {
			if character.NextAbilityBuffCondition == nil {
				return true
			}
			return character.NextAbilityBuffCondition(sim, character)
		},
	})
}

// applyEureka adds (sign 1) or takes back (sign -1) Eureka!'s percents on one spell (10% less
// cost, 10% more damage in client 1.60.1.71619, eurekaPercents). A spell whose damage all counts
// (direct damage with no ticks, a channel, a spell covered both ways) gets the damage percent as
// a multiplier; Immolate or Holy Fire, covered on the hit only, get it on the hit only.
// The cost cut is its own factor too: in game each percent cost row multiplies the others
// (wowsims/forever fef2bcaebd: Improved Wrath with Moonglow leaves a 120-mana Wrath at 45, not 30).
func applyEureka(spell *Spell, scope uint8, pct eurekaPercent, sign float64) {
	if scope&eurekaCost != 0 && spell.Cost != nil {
		if sign > 0 {
			spell.Cost.Factor *= 1 + pct.Cost/100
		} else {
			spell.Cost.Factor /= 1 + pct.Cost/100
		}
	}
	direct, periodic := scope&eurekaDirect != 0, scope&eurekaPeriodic != 0
	if !direct && !periodic {
		return
	}
	hasTicks := len(spell.Dots()) > 0 || spell.AOEDot() != nil
	if direct && hasTicks && !periodic {
		// A factor of its own on the hit too, beside the class's percent rows (Aftermath and
		// Agonizing Flames on Immolate multiply the impact multiplier).
		if sign > 0 {
			spell.ImpactDamageMultiplierAdditive *= 1 + pct.Direct/100
		} else {
			spell.ImpactDamageMultiplierAdditive /= 1 + pct.Direct/100
		}
		return
	}
	// Covered both ways, the two percents are the same (tools/sources/eureka.py checks it).
	damage := 1 + pct.Direct/100
	if !direct {
		damage = 1 + pct.Periodic/100
	}
	if sign > 0 {
		spell.DamageMultiplier *= damage
	} else {
		spell.DamageMultiplier /= damage
	}
}

// Touch of the Grave: spells and attacks have a 20% chance (30% for Mages, Priests and
// Warlocks) to drain health from the target, up to 4% of the caster's maximum health, at
// most once every 15 sec. Client 70425 raised the chances from 5% and 10% and the
// ProcCategoryRecovery from 1000 to 25000 ms on both procs (1260189 and 1260201); the
// drain itself (1260198) is unchanged. The development notes of 2026-10-27 (post 8) cut the
// internal cooldown to 15 sec ("reduced to 15 seconds (was 25 seconds)"), server side: client
// 70634 still reads 25000.
//
// The racial's description says "up to" 5%, but the drain's own tooltip says "Steals life from
// target enemy equal to $1260189s1% of your maximum Health" (client 70170), with 5 base points and
// no coefficient, so the drain was 5% of maximum health (docs/tank_warrior.md, Racials 2026-11-24).
// The server hotfixes of build 71346 (push 114672, wago.tools; Blizzard's hotfixes of 2026-12-08)
// take SpellEffect 1269533/1269548/1269551 of 1260189/1260198/1260201 from 5 to 4 base points:
// 4% of maximum health. The same post raised its healing by 25%.
// It is Shadow damage that cannot crit, cannot proc anything and heals the caster for 1.25 times
// what it deals, less the 1/36 a level a target above the caster's level takes off what is made of
// a hit (LevelPayoutShare; user ruling 2027-01-01, Forever's Warcraft Logs: the heal is 1.25 times
// the damage at level 60 and 1.143 times at 63, and wowsims/forever's EV-0355 reads 1.14 over 4,113
// drains of 105 players). Before, it healed what it dealt.
//
// The triggers below share the internal cooldown (15 sec, below).
//
// The roll comes when a hit lands, once a target it lands on (Forever Warcraft Logs,
// 2026-12-21, two passes over 25 reports and about 120 Undead players, notes.md):
//   - A miss, dodge or parry rolls nothing: 0 of 451 missed abilities and 0 of 655 missed white
//     swings with the cooldown ready drained, where landed hits drain at 15 to 30%.
//   - A spell with a cast time or a travel time rolls when it lands: 0 of 954 cast events of
//     Frostbolt, Fireball, Pyroblast, Shadow Bolt and the like drained, and 21% of their hits did.
//   - An area attack rolls on each target it lands on: Arcane Explosion, Thunder Clap, Flamestrike,
//     Cleave and Cone of Cold drain after 18.6% of casts that land on one target (95% 9 to 31%,
//     14 Mages), 40% of those on two and 70.6% of those on three or more (corrected 2026-12-25; the
//     first count merged mobs of the same kind).
//   - A damage over time spell rolls on its cast, when it lands (Corruption 23%, Wrack 21%, Bane of
//     Agony 21 to 23%), and its ticks roll nothing (0 of 4,772 ticks with the cooldown ready).
//   - A Judgement's damage rolls (19 to 23%), its cast doesn't, and buffs, heals and utility casts
//     (Power Word: Shield, Renew, seals, Sunder Armor, Slice and Dice) roll nothing.
//
// Before 2026-12-21 the sim rolled an ability once when it was pressed, hit or miss, at the cast.
//
// Since the 2026-09-24 beta build the ability needs a damage component: an Expose Armor or a
// Kidney Shot no longer rolls (development notes). We use the same test for a damage component
// as Eureka!: the spell has a damage multiplier.
//
// So the first trigger below rolls on every landed direct hit: white swings, abilities, a bolt's
// impact, each target of an area attack, a DoT spell's landed cast (Corruption, Shadow Word: Pain,
// Rupture deal their outcome on the cast). A few DoT spells apply their DoT without dealing an
// outcome (Siphon Life); the second trigger gives those one roll on the cast, as before, since
// the sim can't tell there whether they landed.
//
// A spell that lays down an area or self-centred effect (an AOE dot: Consecration, Blizzard,
// Rain of Fire, Hurricane, Hellfire-like auras, traps, totems) hits no enemy when it is cast, so its
// cast rolls nothing: Warcraft Logs show 0 drains after 49,856 lone Consecration casts against
// 74,887 after 952,079 landed white swings of the same Undead paladins (wowsims/forever EV-0115,
// 2026-11-11 to 11-27), 0 of 1,629 in our own pass, and 0 after 324 Blizzard, 171 Rain of Fire and
// 100 Hellfire casts (EV-0116). Their periodic ticks and waves roll nothing either. Where such a
// spell also hits on its cast (Flamestrike), the hits dealt at the moment of the cast roll.
//
// Holy Shield's block damage is direct spell damage in the sim but rolls nothing
// (SpellFlagNoTouchOfTheGrave; user ruling 2026-12-25, Forever's Warcraft Logs: 0 drains after
// 1,120 lone block hits of 25 Undead paladins with the cooldown ready, where their other hits drain
// about 20%). Ignite (0 of 401), Deep Wound (0 of 103), shield spikes (0 of 329) and Consecration's
// ticks (0 of 4,276) roll nothing as well, as the sim had them: Ignite, Deep Wound and the spikes
// carry no direct proc mask and deal no direct hit, and Consecration's ticks are an area dot's.
//
// Nor do Seal of Fury's and Seal of Righteousness's hits (the same flag; user ruling 2027-01-01,
// Forever's Warcraft Logs, white swings with the cooldown ready): with Seal of Fury's hit beside them
// they drain 18.3% of the time (2,945 swings), plain ones 17.6%, and with Seal of Righteousness's
// 19.6% (626), plain 17.5%. Seal of Command's hit does roll (31.8% beside a swing). Before, all
// three rolled.
//
// The Blizzard hotfix of 2026-12-01 ("can no longer activate on targets affected by breakable
// crowd control or roots, such as Frost Nova") has nothing to act on here: the sim never roots or
// crowd-controls a target (raid bosses are immune, and a leveling Charge's stun breaks on nothing).
func (character *Character) registerTouchOfTheGrave() {
	const healShare = 1.25
	actionID := ActionID{SpellID: 1260189}
	procChance := 0.20
	switch character.Class {
	case proto.Class_ClassMage, proto.Class_ClassPriest, proto.Class_ClassWarlock:
		actionID = ActionID{SpellID: 1260201}
		procChance = 0.30
	}
	healthMetrics := character.NewHealthMetrics(actionID)

	drain := character.RegisterSpell(SpellConfig{
		ActionID:    actionID,
		SpellSchool: SpellSchoolShadow,
		DefenseType: DefenseTypeMagic,
		ProcMask:    ProcMaskEmpty,
		// "Touch of the Dead no longer scales with Shadow increases on the target or the
		// caster" (development notes, 2026-10-15, build 1.60.1.70425): no Shadowform, Shadow
		// Weaving, Curse of Shadow or Shadow Mastery on the drain. Client 70630 takes Ignore
		// Caster Modifiers (Attributes_3 0x20000000) and three healing bits off 1260198 but
		// keeps Ignore Damage Taken Modifiers (Attributes_4 0x100) and Ignore Caster Damage
		// Modifiers (Attributes_6 0x20000000), so the damage still ignores both sides; the
		// drain has no spell power coefficient for the dropped bit to let in.
		Flags: SpellFlagPassiveSpell | SpellFlagNoOnCastComplete | SpellFlagBinary | SpellFlagIgnoreModifiers,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			amount := character.MaxHealth() * 0.04 // 5% before the 2026-12-08 hotfixes
			result := spell.CalcAndDealDamage(sim, target, amount, spell.OutcomeMagicHit)
			if result.Landed() {
				character.GainHealth(sim, result.Damage*healShare*LevelPayoutShare(character.Level, target.Level), healthMetrics)
			}
		},
	})

	icd := Cooldown{
		Timer:    character.NewTimer(),
		Duration: time.Second * 15, // development notes 2026-10-27; ProcCategoryRecovery 25000 in clients 70425-70634 (1000 in 70338)
	}

	proc := func(sim *Simulation, spell *Spell, result *SpellResult) {
		if !icd.IsReady(sim) {
			return
		}
		icd.Use(sim)
		// A cast gives the handler no result, so the drain follows the unit the player
		// is on rather than the one that was hit.
		target := character.CurrentTarget
		if result != nil {
			target = result.Target
		}
		if target != nil {
			drain.Cast(sim, target)
		}
	}

	// The spells that dealt an outcome, and when: a cast that dealt one rolled on its hits.
	dealtAt := map[*Spell]time.Duration{}
	hits := MakeProcTriggerAura(&character.Unit, ProcTrigger{
		Name:     "Touch of the Grave",
		Callback: CallbackOnSpellHitDealt,
		ProcMask: ProcMaskDirect,
		Handler: func(sim *Simulation, spell *Spell, result *SpellResult) {
			if spell.DamageMultiplier == 0 || spell.Flags.Matches(SpellFlagNoTouchOfTheGrave) {
				return
			}
			dealtAt[spell] = sim.CurrentTime
			if !result.Landed() || (spell.AOEDot() != nil && sim.CurrentTime != spell.LastCastAt) {
				return
			}
			if sim.Proc(procChance, "Touch of the Grave") {
				proc(sim, spell, result)
			}
		},
	})
	hits.OnReset = func(aura *Aura, sim *Simulation) {
		clear(dealtAt)
		aura.Activate(sim) // the permanent trigger's own reset, which this one replaces
	}
	// OnCastComplete comes after the cast's effects, so a cast that dealt an outcome is known by
	// now. A spell with a travel time deals its outcome later, when it lands.
	MakeProcTriggerAura(&character.Unit, ProcTrigger{
		Name:     "Touch of the Grave (Casts Without a Hit)",
		Callback: CallbackOnCastComplete,
		ProcMask: ProcMaskDirect,
		Handler: func(sim *Simulation, spell *Spell, result *SpellResult) {
			if spell.DamageMultiplier == 0 || spell.AOEDot() != nil || spell.MissileSpeed != 0 || spell.Flags.Matches(SpellFlagNoTouchOfTheGrave) {
				return
			}
			if at, ok := dealtAt[spell]; ok && at == sim.CurrentTime {
				return
			}
			if sim.Proc(procChance, "Touch of the Grave") {
				proc(sim, spell, result)
			}
		},
	})
}

// Forever Stoneform (20594, client 1.60.1.71037): Physical damage taken reduced by 10% for 8 sec
// (aura 87, misc 1; DurationIndex 31), 3 min cooldown, on the global cooldown. Its Bleed, Poison
// and Disease removal and immunity are left out: no scored boss applies one to the tank. The
// Classic Stoneform in racials.go (10% armor) never runs under Forever.
func (character *Character) registerForeverStoneform() {
	actionID := ActionID{SpellID: 20594}
	aura := character.RegisterAura(Aura{
		Label:    "Stoneform",
		ActionID: actionID,
		Duration: time.Second * 8,
		OnGain: func(_ *Aura, _ *Simulation) {
			character.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] *= 0.9
		},
		OnExpire: func(_ *Aura, _ *Simulation) {
			character.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] /= 0.9
		},
	})
	spell := character.RegisterSpell(SpellConfig{
		ActionID: actionID,
		Flags:    SpellFlagNoOnCastComplete,
		Cast: CastConfig{
			DefaultCast: Cast{GCD: GCDDefault},
			CD: Cooldown{
				Timer:    character.NewTimer(),
				Duration: time.Minute * 3,
			},
		},
		ApplyEffects: func(sim *Simulation, _ *Unit, _ *Spell) {
			aura.Activate(sim)
		},
	})
	character.AddMajorCooldown(MajorCooldown{
		Spell: spell,
		Type:  CooldownTypeSurvival,
	})
}

// Troll Regeneration (20555, client 1.60.1.71037): health regeneration increased by 20% (aura 88)
// and 20% of it continues in combat (aura 116); 70338 had 10% and 10%. A sim fight is all combat,
// so this is the whole racial: every 2 sec tick, 20% of 1.2 times the Spirit regeneration the
// leveling sim uses (outOfCombatHealthRegen, Wrath's tables; a beta measurement put real ticks at
// 0.65 to 1.35 times them). It reads Spirit, not health, so a tank score's replay can follow it.
func (character *Character) registerTrollRegeneration() {
	metrics := character.NewHealthMetrics(ActionID{SpellID: 20555})
	tick := func(sim *Simulation) {
		perSecond := outOfCombatHealthRegen(character.Class, character.Level, character.GetStat(stats.Spirit)) *
			trollHealthRegenMultiplier * trollCombatHealthRegen
		if perSecond > 0 {
			character.GainHealth(sim, perSecond*2, metrics)
		}
	}
	// The ticks start at the first damage taken: a pending action every 2 sec changes when the
	// rotation is looked at again, so a damage dealer that never takes damage keeps its numbers.
	started := false
	MakePermanent(character.RegisterAura(Aura{
		Label: "Regeneration (Troll)",
		OnReset: func(_ *Aura, _ *Simulation) {
			started = false
		},
		OnSpellHitTaken: func(_ *Aura, sim *Simulation, _ *Spell, result *SpellResult) {
			if started || result.Damage <= 0 || sim.Encounter.leveling != nil {
				return // the leveling session ticks the regen itself, in and out of combat (levelingSession.tick)
			}
			started = true
			StartPeriodicAction(sim, PeriodicActionOptions{Period: time.Second * 2, OnAction: tick})
		},
	}))
}
