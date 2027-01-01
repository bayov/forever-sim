package common

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// The uses and procs of the trinkets a tank could pick in Phase 1 that the sim had no effect for
// (2027-01-01). Values are from client 1.60.1.71619 with its hotfixes (wago ItemXItemEffect,
// ItemEffect, SpellEffect, SpellAuraOptions, SpellMisc, SpellDuration). A spell's Variance v rolls its
// base * (1 +- v/2). None of these spells has a spell power or attack power coefficient. They agree
// with what wowsims/forever makes of the same rows. Vigilance Charm, Force of Will and The Lion Horn of
// Stormwind are in forever_item_procs.go.
//
// "Doubled in Strongholds and Cities" (Defender's Grip Stabilizer, Toy Soldier, Mark of Tyranny)
// never applies, since our raid and dungeon fights are in neither.
//
// A defensive use is a CooldownTypeSurvival, so a tank's rotation needs a line for it
// (tools/rotopt/tank_defensive_uses.go).
//
// Not modelled, since the client doesn't say enough:
//   - Ragged John's Neverending Cup (15873): 20 less Physical damage and 40 Stamina for 10 Strength and
//     Agility, and "up to" 80 more magic damage taken. How much of the 80 a boss's spell takes is unknown.
//   - Six Demon Bag (7734): its spell (14537) is a dummy the server scripts.
//   - Arcanite Dragonling (16022), Defender of the Timbermaw (21326) and of the Barkskin (268873),
//     Zarla's Snack Pouch (276744), Parachute-Priest Pager (274761): each summons a creature, and a
//     creature's damage and heals aren't in the client.
//   - Highborne Research Tablet (260205): 69 to 81 Arcane on hit, whose row states no rate.
//   - Failsafe Phylactery (191312): it saves us from one death, then it's gone.
const (
	BootFlask                 = 744
	Lifestone                 = 833
	AnkhOfLife                = 1713
	GlimmeringMithrilInsignia = 10418
	UthersStrength            = 11302
	SmokingHeart              = 11811
	HeartOfTheScale           = 13164
	MarkOfTyranny             = 13966
	Prismcharm                = 15867
	MarkOfResolution          = 17759
	MajorRecombobulator       = 18637
	ArenaGrandMaster          = 19024
	TalismanOfArathor         = 20071
	DefilersTalisman          = 20072
	EarthenSigil              = 20525
	DefilersTalisman48        = 21115
	TalismanOfArathor48       = 21117
	DefendersGripStabilizer   = 272440
	ToySoldier                = 274386
	SeedOfEternity            = 278208
	LuckyShovelnoseTuft       = 280060
	BehemothBones             = 280065
)

// trinketCategory is the spell category a use shares a cooldown in, as the timer the sim has for it.
type trinketCategory func(*core.Character) *core.Timer

var (
	defensiveTrinkets = trinketCategory((*core.Character).GetDefensiveTrinketCD) // 2554, "Item - Defensive Trinket"
	burstTrinkets     = trinketCategory((*core.Character).GetOffensiveTrinketCD) // 1141, "Item - Burst Trinket"
	conjuredItems     = trinketCategory((*core.Character).GetConjuredCD)         // 1153, "Item - Combat Consumable (Non-Aggressive)"
	arathiTrinkets    = trinketCategory((*core.Character).GetArathiTrinketCD)    // 1155, "Arathi Basin Trinket"
)

// trinketUse is a trinket's use: its cooldown, and the category it puts on a shared one (nil: none).
type trinketUse struct {
	id       int32
	cooldown time.Duration
	category trinketCategory
	shared   time.Duration
}

func (use trinketUse) cast(character *core.Character) core.CastConfig {
	cast := core.CastConfig{CD: core.Cooldown{Timer: character.NewTimer(), Duration: use.cooldown}}
	if use.category != nil {
		cast.SharedCD = core.Cooldown{Timer: use.category(character), Duration: use.shared}
	}
	return cast
}

// register gives the trinket its use under Forever: setup adds what it does to the spell.
func (use trinketUse) register(cdType core.CooldownType, setup func(character *core.Character, config *core.SpellConfig)) {
	core.NewItemEffect(use.id, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		config := core.SpellConfig{
			ActionID: core.ActionID{ItemID: use.id},
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete,
			Cast:     use.cast(character),
		}
		if cdType.Matches(core.CooldownTypeSurvival) {
			config.Flags |= core.SpellFlagDefensiveEquipment
		}
		setup(character, &config)
		character.AddMajorCooldown(core.MajorCooldown{Type: cdType, Spell: character.RegisterSpell(config)})
	})
}

// buff is a use that puts an aura on us for duration, which change turns on (1) and off (-1).
func (use trinketUse) buff(label string, duration time.Duration, change func(sim *core.Simulation, character *core.Character, by float64)) {
	use.register(core.CooldownTypeSurvival, func(character *core.Character, config *core.SpellConfig) {
		aura := character.RegisterAura(core.Aura{
			Label:    label,
			ActionID: config.ActionID,
			Duration: duration,
			OnGain:   func(_ *core.Aura, sim *core.Simulation) { change(sim, character, 1) },
			OnExpire: func(_ *core.Aura, sim *core.Simulation) { change(sim, character, -1) },
		})
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
	})
}

func (use trinketUse) statBuff(label string, duration time.Duration, bonus stats.Stats) {
	use.buff(label, duration, func(sim *core.Simulation, character *core.Character, by float64) {
		character.AddStatsDynamic(sim, bonus.Multiply(by))
	})
}

// absorb is a use that shields us from schools (0: all) for lo to hi damage.
func (use trinketUse) absorb(label string, duration time.Duration, schools core.SpellSchool, lo, hi float64) {
	use.register(core.CooldownTypeSurvival, func(character *core.Character, config *core.SpellConfig) {
		shield := newTrinketShield(character, fmt.Sprintf("%s (%d)", label, use.id), config.ActionID, duration, schools)
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			shield.Apply(sim, spell, sim.Roll(lo, hi))
		}
	})
}

func newTrinketShield(character *core.Character, label string, actionID core.ActionID, duration time.Duration, schools core.SpellSchool) *core.Absorb {
	shield := character.NewAbsorbArray(core.Aura{Label: label, ActionID: actionID, Duration: duration}).Get(&character.Unit)
	shield.Schools = schools
	return shield
}

// heal is a use that heals us for lo to hi, which can crit like any heal (wowsims/forever has every
// item's heal so), and then does more (nil: nothing).
func (use trinketUse) heal(school core.SpellSchool, lo, hi float64, more func(character *core.Character) func(sim *core.Simulation)) {
	use.register(core.CooldownTypeSurvival, func(character *core.Character, config *core.SpellConfig) {
		config.SpellSchool = school
		config.DefenseType = core.DefenseTypeMagic
		config.Flags |= core.SpellFlagHelpful
		config.DamageMultiplier, config.ThreatMultiplier = 1, 1
		then := func(*core.Simulation) {}
		if more != nil {
			then = more(character)
		}
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			spell.CalcAndDealHealing(sim, &character.Unit, sim.Roll(lo, hi), spell.OutcomeHealingCrit)
			then(sim)
		}
	})
}

func allResistances(amount float64) stats.Stats {
	return stats.Stats{
		stats.ArcaneResistance: amount, stats.FireResistance: amount, stats.FrostResistance: amount,
		stats.NatureResistance: amount, stats.ShadowResistance: amount,
	}
}

func init() {
	core.AddEffectsToTest = false
	defer func() { core.AddEffectsToTest = true }()

	// Avoidance, armor and resistances.

	// Defender's Grip Stabilizer: Stabilized (1291105), 8% Block for 15 sec. 6 min cooldown, 15 sec on
	// the burst trinkets' category. It does nothing without a shield.
	trinketUse{DefendersGripStabilizer, time.Minute * 6, burstTrinkets, time.Second * 15}.
		statBuff("Stabilized", time.Second*15, stats.Stats{stats.Block: 8 * core.BlockRatingPerBlockChance})
	// Lucky Shovelnose Tuft: Lucky Shovelnose Snout (1315844), 5% Dodge for 15 sec. 5 min, 15 sec shared.
	trinketUse{LuckyShovelnoseTuft, time.Minute * 5, defensiveTrinkets, time.Second * 15}.
		statBuff("Lucky Shovelnose Snout", time.Second*15, stats.Stats{stats.Dodge: 5 * core.DodgeRatingPerDodgeChance})
	// Toy Soldier (1293820): 3% Dodge for 20 sec. 5 min, 20 sec shared.
	trinketUse{ToySoldier, time.Minute * 5, defensiveTrinkets, time.Second * 20}.
		statBuff("Toy Soldier", time.Second*20, stats.Stats{stats.Dodge: 3 * core.DodgeRatingPerDodgeChance})
	// Smoking Heart of the Mountain: Heart of the Mountain (1300752), 520 armor (aura 674, bonus armor)
	// for 20 sec. 6 min, nothing shared.
	trinketUse{id: SmokingHeart, cooldown: time.Minute * 6}.
		statBuff("Heart of the Mountain", time.Second*20, stats.Stats{stats.BonusArmor: 520})
	// Prismcharm: Prismstone (19638), 27 to all resistances for 30 sec. 5 min, 30 sec shared.
	trinketUse{Prismcharm, time.Minute * 5, defensiveTrinkets, time.Second * 30}.
		statBuff("Prismstone", time.Second*30, allResistances(27))
	// Glimmering Mithril Insignia: Fearless (12733), 10 to all resistances for 30 sec. 10 min, nothing
	// shared. Its immunity to Fear isn't modelled.
	trinketUse{id: GlimmeringMithrilInsignia, cooldown: time.Minute * 10}.
		statBuff("Fearless", time.Second*30, allResistances(10))

	// Seed of Eternity (1308118): "Increases healing received by up to 252 for 20 sec", on each heal by
	// its coefficient (aura 115). 6 min, nothing shared. A tank score's stand-in healer heals in a
	// stream of no particular spells, so there it adds nothing; the healing sim's healers do get it.
	trinketUse{id: SeedOfEternity, cooldown: time.Minute * 6}.
		buff("Seed of Eternity", time.Second*20, func(_ *core.Simulation, character *core.Character, by float64) {
			character.PseudoStats.BonusHealingTaken += 252 * by
		})

	// Mark of Tyranny: Bastion of Tyranny (1287842), 620 max health for 15 sec, and as much health,
	// which goes again when it fades. 5 min, 15 sec shared.
	trinketUse{MarkOfTyranny, time.Minute * 5, defensiveTrinkets, time.Second * 15}.
		register(core.CooldownTypeSurvival, func(character *core.Character, config *core.SpellConfig) {
			healthMetrics := character.NewHealthMetrics(config.ActionID)
			aura := character.RegisterAura(core.Aura{
				Label:    "Bastion of Tyranny",
				ActionID: config.ActionID,
				Duration: time.Second * 15,
				OnGain:   func(_ *core.Aura, sim *core.Simulation) { character.GainMaxHealth(sim, 620, healthMetrics) },
				OnExpire: func(_ *core.Aura, sim *core.Simulation) { character.LoseMaxHealth(sim, 620) },
			})
			config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
		})

	// Absorbs.

	// Arena Grand Master: Aura of Protection (23506), 1350 damage of any school, variance 0.5, for 20
	// sec. 9 min, 20 sec shared.
	trinketUse{ArenaGrandMaster, time.Minute * 9, defensiveTrinkets, time.Second * 20}.
		absorb("Aura of Protection", time.Second*20, 0, 1012.5, 1687.5)
	// Mark of Resolution: Physical Protection (21956), 780 Physical, variance 0.6, for 10 sec. 5 min, 10
	// sec shared. Its lower chance to be stunned or feared isn't modelled.
	trinketUse{MarkOfResolution, time.Minute * 5, defensiveTrinkets, time.Second * 10}.
		absorb("Physical Protection", time.Second*10, core.SpellSchoolPhysical, 546, 1014)
	// The Talismans: Damage Absorb for 15 sec on a 3 min cooldown they share, 770 Physical, variance 0.2
	// (23991), or the level 48 ones' 630, variance 0.1977 (25746).
	for _, id := range []int32{TalismanOfArathor, DefilersTalisman} {
		trinketUse{id, time.Minute * 3, arathiTrinkets, time.Minute * 3}.
			absorb("Damage Absorb", time.Second*15, core.SpellSchoolPhysical, 693, 847)
	}
	for _, id := range []int32{TalismanOfArathor48, DefilersTalisman48} {
		trinketUse{id, time.Minute * 3, arathiTrinkets, time.Minute * 3}.
			absorb("Damage Absorb", time.Second*15, core.SpellSchoolPhysical, 567.724, 692.276)
	}
	// Uther's Strength: equip aura 8397 rolls on a melee swing or ability that hits us (ProcFlags 0x28),
	// and Uther's Light Effect (10368) absorbs 216 damage of any school for 15 sec. ProcChance is 4, the
	// chance "doubled in Wasteland and Haunted areas", and the tooltip's own number (effect 0) is 2%, as
	// The Lion Horn of Stormwind's halves (wowsims/forever's R-0057).
	core.NewItemEffect(UthersStrength, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() {
			return
		}
		actionID := core.ActionID{SpellID: 10368}
		shield := newTrinketShield(character, "Uther's Light", actionID, time.Second*15, 0)
		spell := character.RegisterSpell(core.SpellConfig{
			ActionID: actionID,
			ProcMask: core.ProcMaskEmpty,
			Flags:    core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				shield.Apply(sim, spell, 216)
			},
		})
		core.MakeProcTriggerAura(&character.Unit, core.ProcTrigger{
			Name:       "Uther's Strength Trigger",
			ActionID:   core.ActionID{SpellID: 8397},
			Callback:   core.CallbackOnSpellHitTaken,
			ProcMask:   core.ProcMaskMelee,
			Outcome:    core.OutcomeLanded,
			ProcChance: 0.02,
			Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				spell.Cast(sim, &character.Unit)
			},
		})
	})

	// Heals.

	// Lifestone: Lifestone Healing (17712), 800, variance 0.4. 8 min, 20 sec shared. "Increased by 1% for
	// each 1% of your Health missing" isn't modelled: a tank score can't read the tank's health, and
	// wowsims/forever leaves it out too. Nor are its 10 health per 5 sec, a stat the sim lacks.
	trinketUse{Lifestone, time.Minute * 8, defensiveTrinkets, time.Second * 20}.
		heal(core.SpellSchoolPhysical, 640, 960, nil)
	// Ankh of Life: Heal (1317424), 900, variance 0.2, on the target, here us. 5 min, 2 min shared with
	// the runes and Healthstones.
	trinketUse{AnkhOfLife, time.Minute * 5, conjuredItems, time.Minute * 2}.
		heal(core.SpellSchoolHoly, 810, 990, nil)
	// Behemoth Bones: Behemoth Bone (1315849), 505, variance 0.1. 5 min, 20 sec shared. The heal on our
	// nearest ally isn't modelled.
	trinketUse{BehemothBones, time.Minute * 5, defensiveTrinkets, time.Second * 20}.
		heal(core.SpellSchoolHoly, 479.75, 530.25, nil)
	// Major Recombobulator: Recombobulate (23064), 833 health and 304 mana, variance 0.5 each. 5 min, 2
	// min shared with the runes and Healthstones.
	trinketUse{MajorRecombobulator, time.Minute * 5, conjuredItems, time.Minute * 2}.
		heal(core.SpellSchoolArcane, 624.75, 1041.25, func(character *core.Character) func(sim *core.Simulation) {
			if !character.HasManaBar() {
				return func(*core.Simulation) {}
			}
			manaMetrics := character.NewManaMetrics(core.ActionID{ItemID: MajorRecombobulator})
			return func(sim *core.Simulation) { character.AddMana(sim, sim.Roll(228, 380), manaMetrics) }
		})

	// Mana.

	// Earthen Sigil (24884): 40 mana every sec for 10 sec. 3 min, nothing shared. We press it once we're
	// 400 mana short.
	core.NewItemEffect(EarthenSigil, func(agent core.Agent) {
		character := agent.GetCharacter()
		if !character.Env.IsForever() || !character.HasManaBar() {
			return
		}
		actionID := core.ActionID{ItemID: EarthenSigil}
		manaMetrics := character.NewManaMetrics(actionID)
		character.AddMajorCooldown(core.MajorCooldown{
			Type: core.CooldownTypeMana,
			Spell: character.RegisterSpell(core.SpellConfig{
				ActionID: actionID,
				ProcMask: core.ProcMaskEmpty,
				Flags:    core.SpellFlagNoOnCastComplete,
				Cast:     trinketUse{cooldown: time.Minute * 3}.cast(character),
				ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
					core.StartPeriodicAction(sim, core.PeriodicActionOptions{
						Period:   time.Second,
						NumTicks: 10,
						Priority: core.ActionPriorityAuto,
						OnAction: func(sim *core.Simulation) { character.AddMana(sim, 40, manaMetrics) },
					})
				},
			}),
			ShouldActivate: func(_ *core.Simulation, character *core.Character) bool {
				return character.MaxMana()-character.CurrentMana() >= 400
			},
			ShouldActivateNeedsEvent: true,
		})
	})

	// Damage. These go off with the autocast.

	// Heart of the Scale (17275): for 5 min, 20 Fire resistance, and 20 Fire damage to whoever hits us in
	// melee (aura 15). 30 min, nothing shared, so it's pressed at the pull.
	trinketUse{id: HeartOfTheScale, cooldown: time.Minute * 30}.
		register(core.CooldownTypeDPS, func(character *core.Character, config *core.SpellConfig) {
			shield := character.RegisterSpell(core.SpellConfig{
				ActionID:    core.ActionID{SpellID: 17275},
				SpellSchool: core.SpellSchoolFire,
				ProcMask:    core.ProcMaskEmpty,
				// Forever's damage shields are never partially resisted (Thorns', core/buffs.go).
				Flags:            core.SpellFlagBinary | core.SpellFlagNoPartialResist | core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
					spell.CalcAndDealDamage(sim, target, 20, spell.OutcomeMagicHit)
				},
			})
			aura := character.RegisterAura(core.Aura{
				Label:    "Heart of the Scale",
				ActionID: config.ActionID,
				Duration: time.Minute * 5,
				OnGain: func(_ *core.Aura, sim *core.Simulation) {
					character.AddStatDynamic(sim, stats.FireResistance, 20)
				},
				OnExpire: func(_ *core.Aura, sim *core.Simulation) {
					character.AddStatDynamic(sim, stats.FireResistance, -20)
				},
				OnSpellHitTaken: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
					if result.Landed() && spell.ProcMask.Matches(core.ProcMaskMelee) {
						shield.Cast(sim, spell.Unit)
					}
				},
			})
			config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
		})

	// Thunderbrew's Boot Flask: Breath of Fire (12257) deals 75 Fire (12278) every sec for 5 sec to all
	// enemies in front of us, twice as much to Plants. 5 min, nothing shared. We take it that every
	// enemy is in front of us, as for the other cones.
	core.RegisterItemConditions(BootFlask, core.ConditionVsPlants)
	trinketUse{id: BootFlask, cooldown: time.Minute * 5}.
		register(core.CooldownTypeDPS, func(character *core.Character, config *core.SpellConfig) {
			breath := character.RegisterSpell(core.SpellConfig{
				ActionID:         core.ActionID{SpellID: 12278},
				SpellSchool:      core.SpellSchoolFire,
				DefenseType:      core.DefenseTypeMagic,
				ProcMask:         core.ProcMaskEmpty,
				Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagPassiveSpell,
				DamageMultiplier: 1,
				ThreatMultiplier: 1,
				ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
					for _, target := range sim.Encounter.ActiveTargetUnits {
						damage := 75.0
						if target.MobFamily == proto.MobFamily_MobFamilyPlant {
							damage *= 2
						}
						spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
					}
				},
			})
			config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				core.StartPeriodicAction(sim, core.PeriodicActionOptions{
					Period:   time.Second,
					NumTicks: 5,
					OnAction: func(sim *core.Simulation) { breath.Cast(sim, character.CurrentTarget) },
				})
			}
		})
}
