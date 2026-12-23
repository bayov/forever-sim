package core

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type ApplySpellResults func(sim *Simulation, target *Unit, spell *Spell)
type ExpectedDamageCalculator func(sim *Simulation, target *Unit, spell *Spell, useSnapshot bool) *SpellResult
type CanCastCondition func(sim *Simulation, target *Unit) bool

type SpellConfig struct {
	// See definition of Spell (below) for comments on these.
	ActionID
	// Used to identify spells with multiple ranks that need to be referenced
	SpellCode     int32
	SpellSchool   SpellSchool
	DefenseType   DefenseType
	ProcMask      ProcMask
	Flags         SpellFlag
	CastType      proto.CastType
	MissileSpeed  float64
	MaxRange      float64
	BaseCost      float64
	MetricSplits  int
	Rank          int
	RequiredLevel int
	// Forever's downranking penalty (downrank.go): Downrank sets the spell's kind (read from the
	// ProcMask by default) or exempts it, and DownrankLevel gives a rank-less sub-spell (a tick,
	// a totem's attack, an imbue's proc) the learn level of the rank it belongs to.
	Downrank      DownrankKind
	DownrankLevel int

	ManaCost   ManaCostOptions
	EnergyCost EnergyCostOptions
	RageCost   RageCostOptions
	FocusCost  FocusCostOptions

	Cast               CastConfig
	ExtraCastCondition CanCastCondition

	// ExtraCastConditionNeedsEvent says that once ExtraCastCondition is false, it stays false
	// until something happens in the sim (a hit, an aura, the execute phase), not just as time
	// passes. A rotation waiting for something to do then knows it can't cast the spell yet,
	// see apl_idle.go.
	ExtraCastConditionNeedsEvent bool

	BonusHitRating  float64
	BonusCritRating float64

	CritDamageBonus float64

	BaseDamageMultiplierAdditive     float64 // Applies an additive multiplier to spell base damage
	DamageMultiplier                 float64 // Applies a multiplicative multiplier to full spell damage
	DamageMultiplierAdditive         float64 // Applies an additive multiplier to full spell damage
	ImpactDamageMultiplierAdditive   float64 // Applies an additive multiplier to full non-periodic spell damage
	PeriodicDamageMultiplierAdditive float64 // Applies an additive multiplier to full spell periodic damage

	BonusDamage      float64 // Bonus scaling power e.g. Idol of the Moon "Increases the damage of X spell by N" https://www.wowhead.com/classic/item=23197/idol-of-the-moon
	BonusCoefficient float64 // EffectBonusCoefficient in SpellEffect client DB table, "SP mod" on Wowhead (not necessarily shown there even if > 0)
	// TakenBonusCoefficient, when above 0, is the coefficient a direct hit takes the target's flat
	// school bonus damage taken at (Judgement of the Crusader), after the done multipliers, in place
	// of BonusCoefficient. Forever's Holy Strike takes the whole 42.9% though its own spell power goes
	// through the weapon percent (user ruling 2026-12-23, Forever's Warcraft Logs).
	TakenBonusCoefficient float64

	ThreatMultiplier float64

	FlatThreatBonus float64

	// Chance to avoid interruption caused by damage while casting spell
	// Apply Aura: Modifies Pushback Reduction (9)
	PushbackReduction float64

	// Performs the actions of this spell.
	ApplyEffects ApplySpellResults

	// Optional field. Calculates expected average damage.
	ExpectedInitialDamage ExpectedDamageCalculator
	ExpectedTickDamage    ExpectedDamageCalculator

	// Optional, for a heal with a cast time: its average healing on the target, before
	// overhealing. Other healers see it as a heal in flight (heal_comm.go).
	ExpectedHealing func(target *Unit) float64

	Dot    DotConfig
	Hot    DotConfig
	Shield ShieldConfig

	RelatedAuras []AuraArray
}

type Spell struct {
	// ID for this spell.
	ActionID

	// Used to identify spells with multiple ranks that need to be referenced
	SpellCode int32

	// The item whose use this spell is, or 0 (AddMajorCooldown).
	itemUse int32

	// The unit who will perform this spell.
	Unit *Unit

	SpellSchool       SpellSchool         // Schoolmask of all schools this spell uses. Do not change this! Whatever you try to do is a hack and probably wrong.
	SchoolIndex       stats.SchoolIndex   // Do not change this! Whatever you try to do is a hack and probably wrong.
	SchoolBaseIndices []stats.SchoolIndex // Base school indices for multi schools. Do not change this! Whatever you try to do is a hack and probably wrong.
	DefenseType       DefenseType

	// Controls which effects can proc from this spell.
	ProcMask ProcMask

	// Flags
	Flags SpellFlag

	// From which slot this spell cast. Usually from Mainhand
	CastType proto.CastType

	// Speed in yards/second. Spell missile speeds can be found in the game data.
	// Example: https://wow.tools/dbc/?dbc=spellmisc&build=3.4.0.44996
	MissileSpeed float64

	// Yards the spell reaches, from the client's SpellRange. Only a leveling session, where
	// mobs stand at a distance (leveling.go), holds a spell to it; 0 is no limit.
	MaxRange float64

	Rank          int
	RequiredLevel int

	ResourceMetrics *ResourceMetrics
	healthMetrics   []*ResourceMetrics

	Cost *SpellCost // Cost for the spell.

	DefaultCast        Cast // Default cast parameters with all static effects applied.
	CD                 Cooldown
	SharedCD           Cooldown
	ExtraCastCondition CanCastCondition

	extraCastConditionNeedsEvent bool

	castTimeFn func(spell *Spell) time.Duration // allows to override CastTime()

	castFn CastSuccessFunc // Performs a cast of this spell.

	// The metrics of the split we're in, by target (SpellMetrics).
	metrics []SpellMetrics
	// Whether anything took the metrics since the last reset. Until then they are all zero.
	metricsTaken bool

	splitSpellMetrics [][]SpellMetrics // Used to split metrics by some condition, via SetMetricsSplit
	splitTags         []int32          // Tags for each splitSpellMetrics used in doneIteration, defaults to the metrics splitIdx.

	casts int // Sum of casts on all targets, for efficient CPM calculation

	// Performs the actions of this spell.
	ApplyEffects ApplySpellResults

	// Optional field. Calculates expected average damage.
	expectedInitialDamageInternal ExpectedDamageCalculator
	expectedTickDamageInternal    ExpectedDamageCalculator
	expecting                     bool // Inside an expected damage call, which takes a Forever resist's average instead of rolling it.

	// The current or most recent cast data.
	CurCast    Cast
	LastCastAt time.Duration

	BonusHitRating     float64
	BonusCritRating    float64
	CastTimeMultiplier float64

	BaseDamageMultiplierAdditive     float64 // Applies an additive multiplier to spell base damage
	DamageMultiplier                 float64 // Applies a multiplicative multiplier to full spell damage
	DamageMultiplierAdditive         float64 // Applies an additive multiplier to full spell damage
	ImpactDamageMultiplierAdditive   float64 // Applies an additive multiplier to full non-periodic spell damage
	PeriodicDamageMultiplierAdditive float64 // Applies an additive multiplier to full spell periodic damage

	BonusDamage      float64 // Bonus scaling power e.g. Idol of the Moon "Increases the damage of X spell by N" https://www.wowhead.com/classic/item=23197/idol-of-the-moon
	BonusCoefficient float64 // EffectBonusCoefficient in SpellEffect client DB table, "SP mod" on Wowhead (not necessarily shown there even if > 0)
	// TakenBonusCoefficient, when above 0, is the coefficient a direct hit takes the target's flat
	// school bonus damage taken at (Judgement of the Crusader), after the done multipliers, in place
	// of BonusCoefficient. Forever's Holy Strike takes the whole 42.9% though its own spell power goes
	// through the weapon percent (user ruling 2026-12-23, Forever's Warcraft Logs).
	TakenBonusCoefficient float64

	CritDamageBonus float64

	// Multiplier for all threat generated by this effect.
	ThreatMultiplier float64

	// Adds a fixed amount of threat to this spell, before multipliers.
	FlatThreatBonus float64

	// Chance to avoid interruption caused by damage while casting spell
	// Apply Aura: Modifies Pushback Reduction (9)
	PushbackReduction float64

	resultCache SpellResult

	dots   DotArray
	aoeDot *Dot

	shields    ShieldArray
	selfShield *Shield

	// Per-target auras that are related to this spell, usually buffs or debuffs applied by the spell.
	RelatedAuras []AuraArray

	// Reference to a spell to be considered as the CD
	// Defaults to this spell (Used for Next Melee spells)
	CdSpell *Spell

	// SpellConfig.ExpectedHealing (heal_comm.go).
	expectedHealing func(target *Unit) float64
}

func (unit *Unit) OnSpellRegistered(handler SpellRegisteredHandler) {
	for _, spell := range unit.Spellbook {
		handler(spell)
	}
	unit.spellRegistrationHandlers = append(unit.spellRegistrationHandlers, handler)
}

// Registers a new spell to the unit. Returns the newly created spell.
func (unit *Unit) RegisterSpell(config SpellConfig) *Spell {
	if len(unit.Spellbook) > 400 {
		panic(fmt.Sprintf("Over 400 registered spells when registering %s! There is probably a spell being registered every iteration.", config.ActionID))
	}

	if config.BaseDamageMultiplierAdditive == 0 {
		config.BaseDamageMultiplierAdditive = 1
	}

	// Default the other damage multiplier to 1 if only one or the other is set.
	if config.DamageMultiplier != 0 && config.DamageMultiplierAdditive == 0 {
		config.DamageMultiplierAdditive = 1
	} else if config.DamageMultiplierAdditive != 0 && config.DamageMultiplier == 0 {
		config.DamageMultiplier = 1
	}
	if config.ImpactDamageMultiplierAdditive == 0 {
		config.ImpactDamageMultiplierAdditive = 1
	}
	if config.PeriodicDamageMultiplierAdditive == 0 {
		config.PeriodicDamageMultiplierAdditive = 1
	}

	unit.applyDownrank(&config)

	// The client's Suppress Caster Procs and ability attributes, read from its rows
	// (client_spell_attributes.go; user ruling 2026-12-01).
	if unit.Env != nil && unit.Env.IsForever() {
		config.Flags |= clientSpellFlags(config.ActionID.SpellID)
	}

	// Default CastSlot to mainhand
	if config.CastType == proto.CastType_CastTypeUnknown {
		config.CastType = proto.CastType_CastTypeMainHand
	}

	if (config.DamageMultiplier != 0 || config.ThreatMultiplier != 0) && config.ProcMask == ProcMaskUnknown {
		panic("ProcMask for spell " + config.ActionID.String() + " not set")
	}

	if (config.DamageMultiplier != 0 || config.ThreatMultiplier != 0) && config.SpellSchool == SpellSchoolNone {
		panic("SpellSchool for spell " + config.ActionID.String() + " not set")
	}

	if config.Cast.CD.Timer != nil && config.Cast.CD.Duration == 0 {
		panic("Cast.CD w/o Duration specified for spell " + config.ActionID.String())
	}

	if config.Cast.SharedCD.Timer != nil && config.Cast.SharedCD.Duration == 0 {
		panic("Cast.SharedCD w/o Duration specified for spell " + config.ActionID.String())
	}

	if config.Cast.CastTime == nil {
		config.Cast.CastTime = func(spell *Spell) time.Duration {
			return spell.Unit.ApplyCastSpeedForSpell(spell.DefaultCast.CastTime, spell)
		}
	}

	spell := &Spell{
		ActionID:     config.ActionID,
		SpellCode:    config.SpellCode,
		DefenseType:  config.DefenseType,
		Unit:         unit,
		ProcMask:     config.ProcMask,
		Flags:        config.Flags,
		CastType:     config.CastType,
		MissileSpeed: config.MissileSpeed,
		MaxRange:     config.MaxRange,

		SpellSchool:       config.SpellSchool,
		SchoolIndex:       config.SpellSchool.GetSchoolIndex(),
		SchoolBaseIndices: config.SpellSchool.GetBaseIndices(),

		DefaultCast:        config.Cast.DefaultCast,
		CD:                 config.Cast.CD,
		SharedCD:           config.Cast.SharedCD,
		ExtraCastCondition: config.ExtraCastCondition,
		expectedHealing:    config.ExpectedHealing,

		extraCastConditionNeedsEvent: config.ExtraCastConditionNeedsEvent,

		castTimeFn: config.Cast.CastTime,

		ApplyEffects: config.ApplyEffects,

		expectedInitialDamageInternal: config.ExpectedInitialDamage,
		expectedTickDamageInternal:    config.ExpectedTickDamage,

		BonusHitRating:     config.BonusHitRating,
		BonusCritRating:    config.BonusCritRating,
		CastTimeMultiplier: 1,

		CritDamageBonus: 1 + config.CritDamageBonus,

		BaseDamageMultiplierAdditive:     config.BaseDamageMultiplierAdditive,
		DamageMultiplier:                 config.DamageMultiplier,
		DamageMultiplierAdditive:         config.DamageMultiplierAdditive,
		ImpactDamageMultiplierAdditive:   config.ImpactDamageMultiplierAdditive,
		PeriodicDamageMultiplierAdditive: config.PeriodicDamageMultiplierAdditive,

		BonusCoefficient:      config.BonusCoefficient,
		TakenBonusCoefficient: config.TakenBonusCoefficient,

		ThreatMultiplier: config.ThreatMultiplier,
		FlatThreatBonus:  config.FlatThreatBonus,

		PushbackReduction: config.PushbackReduction,

		splitSpellMetrics: make([][]SpellMetrics, max(1, config.MetricSplits)),
		splitTags:         make([]int32, max(1, config.MetricSplits)),

		RelatedAuras: config.RelatedAuras,
	}

	spell.Rank = config.Rank
	spell.RequiredLevel = config.RequiredLevel

	spell.CdSpell = spell

	if config.ManaCost.BaseCost != 0 || config.ManaCost.FlatCost != 0 {
		spell.Cost = newManaCost(spell, config.ManaCost)
	} else if config.EnergyCost.Cost != 0 {
		spell.Cost = newEnergyCost(spell, config.EnergyCost)
	} else if config.RageCost.Cost != 0 {
		spell.Cost = newRageCost(spell, config.RageCost)
	} else if config.FocusCost.Cost != 0 {
		spell.Cost = newFocusCost(spell, config.FocusCost)
	}

	if spell.Cost != nil {
		spell.DefaultCast.Cost = spell.Cost.BaseCost
	}

	spell.createDots(config.Dot, false)
	spell.createDots(config.Hot, true)
	spell.createShields(config.Shield)

	var emptyCast Cast

	if spell.DefaultCast == emptyCast && spell.Cost != nil {
		panic("Empty DefaultCast with a cost for spell " + config.ActionID.String())
	}

	if spell.DefaultCast.GCD == 0 && spell.DefaultCast.CastTime == 0 {
		config.Cast.IgnoreHaste = true
	}

	if spell.DefaultCast == emptyCast {
		if config.ExtraCastCondition == nil && config.Cast.CD.Timer == nil && config.Cast.SharedCD.Timer == nil {
			spell.castFn = spell.makeCastFuncAutosOrProcs()
		} else {
			spell.castFn = spell.makeCastFuncSimple()
		}
	} else {
		spell.castFn = spell.makeCastFunc(config.Cast)
	}

	if spell.ApplyEffects == nil {
		spell.ApplyEffects = func(*Simulation, *Unit, *Spell) {}
	}

	unit.Spellbook = append(unit.Spellbook, spell)

	for _, handler := range unit.spellRegistrationHandlers {
		handler(spell)
	}

	if unit.Env != nil && unit.Env.IsFinalized() {
		spell.finalize()
	}

	return spell
}

// Returns the first registered spell with the given ID, or nil if there are none.
func (unit *Unit) GetSpell(actionID ActionID) *Spell {
	for _, spell := range unit.Spellbook {
		if spell.ActionID.SameAction(actionID) {
			return spell
		}
	}
	return nil
}

// Retrieves an existing spell with the same ID as the config uses, or registers it if there is none.
func (unit *Unit) GetOrRegisterSpell(config SpellConfig) *Spell {
	registered := unit.GetSpell(config.ActionID)
	if registered == nil {
		return unit.RegisterSpell(config)
	} else {
		return registered
	}
}

func (spell *Spell) Dots() []*Dot {
	return spell.dots
}
func (spell *Spell) Dot(target *Unit) *Dot {
	return spell.dots.Get(target)
}
func (spell *Spell) CurDot() *Dot {
	return spell.dots.Get(spell.Unit.CurrentTarget)
}
func (spell *Spell) AOEDot() *Dot {
	return spell.aoeDot
}
func (spell *Spell) DotOrAOEDot(target *Unit) *Dot {
	if spell.aoeDot != nil {
		return spell.aoeDot
	}
	return spell.dots.Get(target)
}
func (spell *Spell) Hot(target *Unit) *Dot {
	return spell.dots.Get(target)
}
func (spell *Spell) CurHot() *Dot {
	return spell.dots.Get(spell.Unit.CurrentTarget)
}
func (spell *Spell) AOEHot() *Dot {
	return spell.aoeDot
}
func (spell *Spell) SelfHot() *Dot {
	return spell.aoeDot
}
func (spell *Spell) Shield(target *Unit) *Shield {
	return spell.shields.Get(target)
}
func (spell *Spell) SelfShield() *Shield {
	return spell.selfShield
}

// Metrics for the current iteration
func (spell *Spell) CurDamagePerCast() float64 {
	if spell.SpellMetrics()[0].Casts == 0 {
		return 0
	} else {
		casts := int32(0)
		damage := 0.0
		for _, opponent := range spell.Unit.GetOpponents() {
			casts += spell.SpellMetrics()[opponent.UnitIndex].Casts
			damage += spell.SpellMetrics()[opponent.UnitIndex].TotalDamage
		}
		return damage / float64(casts)
	}
}

// Current casts per minute
func (spell *Spell) CurCPM(sim *Simulation) float64 {
	if sim.CurrentTime <= 0 {
		return 0
	}
	casts := float64(spell.casts)
	minutes := float64(sim.CurrentTime) / float64(time.Minute)
	return casts / minutes
}

func (spell *Spell) finalize() {
	spell.splitTags[0] = spell.Tag
	for i := range spell.splitSpellMetrics {
		spell.splitSpellMetrics[i] = make([]SpellMetrics, len(spell.Unit.Env.AllUnits))
		if spell.splitTags[i] == 0 {
			spell.splitTags[i] = int32(i) // default to tag = splitIndex
		}
	}

	spell.metrics = spell.splitSpellMetrics[0]

	// Set the "static" "default" cost here
	if spell.Cost != nil {
		spell.DefaultCast.Cost = spell.Cost.GetCurrentCost()
	}
}

// SpellMetrics is the spell's metrics this iteration, by target (Unit.UnitIndex), in the split
// we're in (SetMetricsSplit). Everything that reads or writes them takes them here, which marks
// them taken: metrics nothing took since the last reset are still all zero, and the iteration's
// end and the next reset skip them (most spells touch nothing in an iteration).
func (spell *Spell) SpellMetrics() []SpellMetrics {
	spell.metricsTaken = true
	return spell.metrics
}

func (spell *Spell) reset(_ *Simulation) {
	if spell.metricsTaken {
		// Reading what's still all zero is cheaper than writing it again.
		for i := range spell.splitSpellMetrics {
			if m := spell.splitSpellMetrics[i][:len(spell.metrics)]; !allZeroBytes(m) {
				clear(m)
			}
		}
		spell.metricsTaken = false
	}
	spell.casts = 0
	spell.LastCastAt = 0
}

func (spell *Spell) SetMetricsSplit(splitIdx int32) {
	spell.metrics = spell.splitSpellMetrics[splitIdx]
	spell.Tag = spell.splitTags[splitIdx]
}

// TagSplitMetric allows to override the default tag for a given splitIdx. Use after spell registration.
func (spell *Spell) TagSplitMetric(splitIdx int32, tag int32) {
	spell.splitTags[splitIdx] = tag
}

func (spell *Spell) doneIteration() {
	// Metrics nothing took since the reset are all zero, which add nothing (addSpellMetrics).
	if spell.Flags.Matches(SpellFlagNoMetrics) || !spell.metricsTaken {
		return
	}

	for i, spellMetrics := range spell.splitSpellMetrics {
		spell.Unit.Metrics.addSpellMetrics(spell, spell.ActionID.WithTag(spell.splitTags[i]), spellMetrics)
	}
}

func (spell *Spell) HealthMetrics(target *Unit) *ResourceMetrics {
	if spell.healthMetrics == nil {
		spell.healthMetrics = make([]*ResourceMetrics, len(spell.Unit.AttackTables))
	}
	if spell.healthMetrics[target.UnitIndex] == nil {
		spell.healthMetrics[target.UnitIndex] = target.NewHealthMetrics(spell.ActionID)
	}
	return spell.healthMetrics[target.UnitIndex]
}

func (spell *Spell) ReadyAt() time.Duration {
	return BothTimersReadyAt(spell.CdSpell.CD.Timer, spell.CdSpell.SharedCD.Timer)
}

func (spell *Spell) IsReady(sim *Simulation) bool {
	if spell == nil {
		return false
	}

	return BothTimersReady(spell.CdSpell.CD.Timer, spell.CdSpell.SharedCD.Timer, sim)
}

func (spell *Spell) TimeToReady(sim *Simulation) time.Duration {
	return MaxTimeToReady(spell.CdSpell.CD.Timer, spell.CdSpell.SharedCD.Timer, sim)
}

// Returns whether a call to Cast() would be successful, without actually doing a cast.
func (spell *Spell) CanCast(sim *Simulation, target *Unit) bool {
	if spell == nil {
		return false
	}

	if spell.ExtraCastCondition != nil && !spell.ExtraCastCondition(sim, target) {
		//if sim.Log != nil {
		//	sim.Log("Cant cast because of extra condition")
		//}
		return false
	}

	if spell.outOfPvPRange() {
		return false
	}

	// No attack at a mob that died, or one a leveling session hasn't found yet. A spell
	// that doesn't hit the target (a totem, a shield, a buff) still goes, as when we search
	// for the next mob with a corpse as our target.
	if target != nil && target.dead && spell.attacksTarget() {
		return false
	}

	// In a healing fight a dead player does nothing, and a heal or buff can't reach one
	// (player_death.go).
	if spell.Unit.dead && spell.Unit.Type != EnemyUnit {
		return false
	}
	if target != nil && target.dead && target.Type != EnemyUnit {
		return false
	}

	// Sitting, bandaging or dead in a leveling session, we do nothing else (leveling_rest.go).
	if leveling := spell.Unit.Env.Encounter.leveling; leveling != nil && leveling.blocksCast(spell, target) {
		return false
	}

	if spell.MaxRange > 0 && spell.Unit.Env.Encounter.LevelingDistance(sim, target) > spell.MaxRange+levelingYardTolerance {
		return false
	}

	// While moving only instant casts are possible
	if spell.DefaultCast.CastTime > 0 && spell.Unit.IsMoving() {
		//if sim.Log != nil {
		//	sim.Log("Cant cast because moving")
		//}
		return false
	}

	// While casting no other action is possible except rare cast-while-casting spells
	if spell.Unit.IsCasting(sim) && !spell.Flags.Matches(SpellFlagCastWhileCasting) && !spell.Unit.swingingThroughCast {
		//if sim.Log != nil {
		//	sim.Log("Cant cast because already casting")
		//}
		return false
	}

	// While channeling no other action is possible except rare cast-while-channeling spells
	if spell.Unit.IsChanneling(sim) && !spell.Unit.swingingThroughCast {
		//if sim.Log != nil {
		//	sim.Log("Cant cast because already channeling")
		//}
		return false
	}

	if spell.DefaultCast.GCD > 0 && !spell.Unit.GCD.IsReady(sim) {
		//if sim.Log != nil {
		//	sim.Log("Cant cast because of GCD")
		//}
		return false
	}

	if !BothTimersReady(spell.CD.Timer, spell.SharedCD.Timer, sim) {
		//if sim.Log != nil {
		//	sim.Log("Cant cast because of CDs")
		//}
		return false
	}

	if spell.Cost != nil {
		if !spell.Cost.MeetsRequirement(sim, spell) {
			//if sim.Log != nil {
			//	sim.Log("Cant cast because of resource cost")
			//}
			return false
		}
	}

	return true
}

func (spell *Spell) Cast(sim *Simulation, target *Unit) bool {
	if target == nil {
		target = spell.Unit.CurrentTarget
	}
	// A player that died in a healing fight casts nothing more (player_death.go).
	if spell.Unit.dead && spell.Unit.Type != EnemyUnit {
		return false
	}
	return spell.castFn(sim, target)
}

// attacksTarget is whether the spell hits its target: not a heal or buff, and not a spell
// like a totem or a shield that is cast "at" the target but doesn't touch it.
func (spell *Spell) attacksTarget() bool {
	return !spell.Flags.Matches(SpellFlagHelpful) && spell.ProcMask != ProcMaskEmpty && spell.ProcMask != ProcMaskUnknown
}

func (spell *Spell) applyEffects(sim *Simulation, target *Unit) {
	spell.SpellMetrics()[target.UnitIndex].Casts++
	spell.casts++

	if leveling := sim.Encounter.leveling; leveling != nil && target.Type == EnemyUnit {
		leveling.onCast(sim, target, spell)
	}
	spell.ApplyEffects(sim, target, spell)
}

func (spell *Spell) ApplyAOEThreatIgnoreMultipliers(threatAmount float64) {
	numTargets := spell.Unit.Env.GetNumTargets()
	for i := int32(0); i < numTargets; i++ {
		spell.SpellMetrics()[i].TotalThreat += threatAmount
	}
}
func (spell *Spell) ApplyAOEThreat(threatAmount float64) {
	spell.ApplyAOEThreatIgnoreMultipliers(threatAmount * spell.Unit.PseudoStats.ThreatMultiplier)
}

func (spell *Spell) finalizeExpectedDamage(result *SpellResult) {
	// Under Forever the resist already took its average.
	if !spell.SpellSchool.Matches(SpellSchoolPhysical) && !spell.Unit.foreverResists() {
		result.Damage /= result.ResistanceMultiplier
		averagePartialResistMultiplier := 1.0 - spell.Unit.partialResistPerLevel()*float64(result.Target.Level-spell.Unit.Level)
		result.Damage *= averagePartialResistMultiplier
		result.ResistanceMultiplier = averagePartialResistMultiplier
	}
	result.inUse = false
}
func (spell *Spell) expectedDamage(sim *Simulation, target *Unit, calculator ExpectedDamageCalculator, useSnapshot bool) float64 {
	spell.expecting = true
	result := calculator(sim, target, spell, useSnapshot)
	spell.expecting = false
	spell.finalizeExpectedDamage(result)
	return result.Damage
}
func (spell *Spell) ExpectedInitialDamage(sim *Simulation, target *Unit) float64 {
	return spell.expectedDamage(sim, target, spell.expectedInitialDamageInternal, false)
}
func (spell *Spell) ExpectedTickDamage(sim *Simulation, target *Unit) float64 {
	return spell.expectedDamage(sim, target, spell.expectedTickDamageInternal, false)
}
func (spell *Spell) ExpectedTickDamageFromCurrentSnapshot(sim *Simulation, target *Unit) float64 {
	return spell.expectedDamage(sim, target, spell.expectedTickDamageInternal, true)
}

// Time until either the cast is finished or GCD is ready again, whichever is longer
func (spell *Spell) EffectiveCastTime() time.Duration {
	// TODO: this is wrong for spells like shadowfury, that have a GCD of less than 1s
	return max(spell.Unit.SpellGCD(),
		spell.Unit.ApplyCastSpeedForSpell(spell.DefaultCast.EffectiveTime(), spell))
}

// Time until the cast is finished (ignoring GCD)
func (spell *Spell) CastTime() time.Duration {
	return spell.castTimeFn(spell)
}

func (spell *Spell) TravelTime() time.Duration {
	if spell.MissileSpeed == 0 {
		return 0
	} else {
		return time.Duration(float64(time.Second) * spell.Unit.DistanceFromTarget / spell.MissileSpeed)
	}
}

type CostType uint8

const (
	CostTypeUnknown CostType = iota

	CostTypeMana
	CostTypeEnergy
	// CostTypeComboPoints
	CostTypeRage
	CostTypeFocus
)

// Handles computing the cost of spells and checking whether the Unit
// meets them.
type SpellCostFunctions interface {
	// Get the type of resource used to cast the spell
	CostType() CostType

	// Whether the Unit associated with the spell meets the resource cost
	// requirements to cast the spell.
	MeetsRequirement(*Simulation, *Spell) bool

	// Returns a message for when the cast fails due to lack of resources.
	CostFailureReason(*Simulation, *Spell) string

	// Subtracts the resources used from a cast from the Unit.
	SpendCost(*Simulation, *Spell)

	// Space for handling refund mechanics. Not all spells provide refunds.
	IssueRefund(*Simulation, *Spell)
}

type SpellCost struct {
	BaseCost     float64 // The base power cost before all modifiers.
	FlatModifier int32   // Flat value added to base cost before pct mods
	Multiplier   int32   // Multiplier for cost, stored as an int, e.g. 0.5 is stored as 50
	Factor       float64 // Multiplies the cost after Multiplier, for cost modifiers that multiply each other. 1 by default.
	spell        *Spell
	SpellCostFunctions
}

func (sc *SpellCost) ApplyCostModifiers(cost float64) float64 {
	spell := sc.spell
	cost = max(0, cost+float64(sc.FlatModifier))
	cost = max(0, cost*float64(spell.Unit.GetSchoolCostModifier(spell))/100)
	return max(0, cost*float64(sc.Multiplier)/100*sc.Factor)
}

// Get power cost after all modifiers.
func (sc *SpellCost) GetCurrentCost() float64 {
	return sc.ApplyCostModifiers(sc.BaseCost)
}

func (spell *Spell) IssueRefund(sim *Simulation) {
	spell.Cost.IssueRefund(sim, spell)
}
