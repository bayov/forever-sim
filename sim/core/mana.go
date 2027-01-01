package core

import (
	"fmt"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

const ThreatPerManaGained = 0.5

type SpiritManaRegenPerSecond func() float64

type manaBar struct {
	unit                     *Unit
	SpiritManaRegenPerSecond SpiritManaRegenPerSecond

	BaseMana float64

	currentMana           float64
	manaCastingMetrics    *ResourceMetrics
	manaNotCastingMetrics *ResourceMetrics
	JowManaMetrics        *ResourceMetrics
	VtManaMetrics         *ResourceMetrics
	JowiseManaMetrics     *ResourceMetrics

	ReplenishmentAura *Aura

	manaGainSpell *Spell // Holds the threat from mana gains.

	// Forever regen is a rate rather than a 2 sec tick. Mana is settled up to the current
	// time in Simulation.advance, so currentMana is always exact when anyone reads it.
	// The 5 second rule still applies: the stretch of time before
	// FiveSecondRuleRefreshTime accrues at the casting rate, the rest at the full rate.
	continuous               bool
	lastRegenAt              time.Duration
	regenPerSecondCasting    float64
	regenPerSecondNotCasting float64

	// For keeping track of OOM status.
	waitingForMana          float64
	waitingForManaStartTime time.Duration
}

// EnableManaBar will setup caster stat dependencies (int->mana and int->spellcrit)
// as well as enable the mana gain action to regenerate mana.
// It will then enable mana gain metrics for reporting.
func (character *Character) EnableManaBar() {
	character.EnableManaBarWithModifier(1.0)
	character.Unit.SetCurrentPowerBar(ManaBar)
}

func (character *Character) EnableManaBarWithModifier(modifier float64) {
	// Assumes all units have >= 20 intellect.
	// See https://wowwiki-archive.fandom.com/wiki/Base_mana.
	// Subtract out the non-linear part of the formula separately, so that weird
	// mana values are not included when using the stat dependency manager.
	character.AddStat(stats.Mana, 20-15*20*modifier)
	character.AddStatDependency(stats.Intellect, stats.Mana, 15*modifier)

	// Not a real spell, just holds metrics from mana gain threat.
	character.manaGainSpell = character.RegisterSpell(SpellConfig{
		ActionID: ActionID{OtherID: proto.OtherAction_OtherActionManaGain},
	})

	character.manaCastingMetrics = character.NewManaMetrics(ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 1})
	character.manaNotCastingMetrics = character.NewManaMetrics(ActionID{OtherID: proto.OtherAction_OtherActionManaRegen, Tag: 2})

	character.BaseMana = character.GetBaseStats()[stats.Mana]
	character.Unit.manaBar.unit = &character.Unit
}

func (unit *Unit) HasManaBar() bool {
	return unit.manaBar.unit != nil
}

// Gets the Maxiumum mana including bonus and temporary affects that would increase your mana pool.
func (unit *Unit) MaxMana() float64 {
	return unit.stats[stats.Mana]
}
func (unit *Unit) CurrentMana() float64 {
	return unit.currentMana
}
func (unit *Unit) CurrentManaPercent() float64 {
	return unit.CurrentMana() / unit.MaxMana()
}

func (unit *Unit) AddMana(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to add negative mana!")
	}

	oldMana := unit.CurrentMana()
	newMana := min(oldMana+amount, unit.MaxMana())
	metrics.AddEvent(amount, newMana-oldMana)

	if sim.Log != nil {
		unit.Log(sim, "Gained %0.3f mana from %s (%0.3f --> %0.3f).", amount, metrics.ActionID, oldMana, newMana)
	}

	unit.currentMana = newMana
	unit.Metrics.ManaGained += newMana - oldMana

	if gain := newMana - oldMana; gain > 0 && sim.IsForever() && unit.manaBar.gainMakesThreat(metrics) {
		unit.manaBar.manaGainThreat(sim, gain)
	}
}

// gainMakesThreat says whether mana from this source makes threat. Regeneration doesn't, a source
// marked NoThreat (a spell with the no threat attribute) doesn't, and Vampiric Touch's mana threat
// is the priest's.
func (mb *manaBar) gainMakesThreat(metrics *ResourceMetrics) bool {
	if mb.manaGainSpell == nil || metrics.NoThreat {
		return false
	}
	return !metrics.ActionID.SameActionIgnoreTag(ActionID{OtherID: proto.OtherAction_OtherActionManaRegen}) &&
		!metrics.ActionID.SameActionIgnoreTag(ActionID{SpellID: 34917})
}

// manaGainThreat books a mana gain's threat under Forever: half a threat a mana, split between the
// enemies in combat, when the mana comes. Classic gives it in full to every enemy at the end of the
// iteration (doneIteration).
//
// To verify (standards 40): no threat multiplier. Classic leaves resource-gain threat from mana
// unmultiplied, as does wowsims/forever (its mana.go books gain*ThreatPerManaGained with no
// multiplier), and nothing measures mana under Forever. The Rage rule (foreverRageGainThreat)
// multiplies, from wowsims/forever's in-game Rage measurements, but those say nothing about mana.
// Keep it unmultiplied unless a Forever log (a bear's or paladin's threat on a Judgement of Wisdom
// mana gain) shows otherwise.
func (mb *manaBar) manaGainThreat(sim *Simulation, gain float64) {
	mb.manaGainSpell.BookSplitThreat(sim, gain*ThreatPerManaGained)
	mb.manaGainSpell.SpellMetrics()[0].Casts++
}

func (unit *Unit) SpendMana(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to spend negative mana!")
	}

	newMana := unit.CurrentMana() - amount
	metrics.AddEvent(-amount, -amount)

	if sim.Log != nil {
		unit.Log(sim, "Spent %0.3f mana from %s (%0.3f --> %0.3f).", amount, metrics.ActionID, unit.CurrentMana(), newMana)
	}

	unit.currentMana = newMana
	unit.Metrics.ManaSpent += amount
}

func (mb *manaBar) doneIteration(sim *Simulation) {
	if mb.unit == nil {
		return
	}

	if mb.waitingForMana != 0 {
		mb.unit.Metrics.AddOOMTime(sim, sim.CurrentTime-mb.waitingForManaStartTime)
	}

	if sim.IsForever() {
		return
	}

	manaGainSpell := mb.unit.GetSpell(ActionID{OtherID: proto.OtherAction_OtherActionManaGain})

	for _, resourceMetrics := range mb.unit.Metrics.resources {
		if resourceMetrics.Type != proto.ResourceType_ResourceTypeMana {
			continue
		}
		if resourceMetrics.ActionID.SameActionIgnoreTag(ActionID{OtherID: proto.OtherAction_OtherActionManaRegen}) {
			continue
		}
		if resourceMetrics.ActionID.SameActionIgnoreTag(ActionID{SpellID: 34917}) {
			// Vampiric Touch mana threat goes to the priest, so it's handled in the priest code.
			continue
		}
		if resourceMetrics.ActualGainForCurrentIteration() <= 0 {
			continue
		}

		manaGainSpell.SpellMetrics()[0].Casts += resourceMetrics.EventsForCurrentIteration()
		manaGainSpell.ApplyAOEThreatIgnoreMultipliers(resourceMetrics.ActualGainForCurrentIteration() * ThreatPerManaGained * mb.unit.PseudoStats.ThreatMultiplier)
	}
}

// Returns the rate of mana regen per second from mp5.
func (unit *Unit) MP5ManaRegenPerSecond() float64 {
	return unit.stats[stats.MP5] / 5.0
}

// The MP5's regen with Innervate's, Evocation's or Energized's multiplier on it. A periodic energize aura
// (Blessing of Wisdom, Mana Spring) ticks the same amount under Innervate as outside it, so its
// share stays unscaled. Adding only the surplus keeps a multiplier of 1 bit-exact.
func (unit *Unit) scaledMP5ManaRegenPerSecond() float64 {
	regen := unit.MP5ManaRegenPerSecond()
	if extra := unit.PseudoStats.MP5RegenMultiplier - 1; extra != 0 {
		regen += (unit.stats[stats.MP5] - unit.PseudoStats.EnergizeMP5) / 5.0 * extra
	}
	return regen
}

// Returns the rate of mana regen per second from spirit.
// All classes except Priest and Mage use this.
func (unit *Unit) SpiritManaRegenPerSecondDefault() float64 {
	if unit.Env != nil && unit.Env.IsForever() {
		return ForeverSpiritManaRegenPerSecond(unit.stats[stats.Spirit])
	}
	// 15 + Spirit/5 every 2s tick
	return 7.5 + unit.stats[stats.Spirit]/10
}

// Forever gives every class one Spirit regen formula. Each of the first 50 Spirit gives
// 0.25 mana a second and each point past 50 gives 0.125.
//
// We measured it on the beta with GetManaRegen (2026-10-07): an Orc shaman at level 1 and
// 30 and an Undead paladin at level 20, at Spirit from 22 to 69, fit it exactly. Intellect
// and level play no part. Past 50 Spirit it is the 1.12 priest and mage formula (12.5 +
// Spirit/4 every 2s tick), so those two classes get the same numbers either way.
func ForeverSpiritManaRegenPerSecond(spirit float64) float64 {
	return 0.25*min(spirit, 50) + 0.125*max(spirit-50, 0)
}

// Returns the rate of mana regen per second from spirit, with the class's own formula when
// it has one. Under Forever the players all use the default, and only pets keep theirs.
func (unit *Unit) spiritManaRegenPerSecond() float64 {
	if unit.SpiritManaRegenPerSecond != nil && !(unit.Type == PlayerUnit && unit.Env != nil && unit.Env.IsForever()) {
		return unit.SpiritManaRegenPerSecond()
	}
	return unit.SpiritManaRegenPerSecondDefault()
}

// Returns the rate of mana regen per second, assuming this unit is
// considered to be casting.
func (unit *Unit) ManaRegenPerSecondWhileCasting() float64 {
	regenRate := unit.scaledMP5ManaRegenPerSecond()

	spiritRegen := unit.spiritManaRegenPerSecond()
	spiritRegenRate := 0.0
	if unit.PseudoStats.SpiritRegenRateCasting != 0 || unit.PseudoStats.ForceFullSpiritRegen {
		spiritRegenRate = spiritRegen * unit.PseudoStats.SpiritRegenMultiplier
		if !unit.PseudoStats.ForceFullSpiritRegen {
			// The server caps the share at 100% (cmangos Player::UpdateManaRegen).
			//
			// A level 60 shaman with Mindfulness 3/3, Improved Stormstrike and Polished
			// Driftwood Icon adds up to 108%. That regens the same as not casting.
			spiritRegenRate *= min(unit.PseudoStats.SpiritRegenRateCasting, 1)
		}
	}
	regenRate += spiritRegenRate

	return regenRate
}

// Returns the rate of mana regen per second, assuming this unit is
// considered to be not casting.
func (unit *Unit) ManaRegenPerSecondWhileNotCasting() float64 {
	regenRate := unit.scaledMP5ManaRegenPerSecond()

	spiritRegen := unit.spiritManaRegenPerSecond()
	regenRate += spiritRegen * unit.PseudoStats.SpiritRegenMultiplier

	return regenRate
}

func (unit *Unit) UpdateManaRegenRates() {
	unit.manaBar.regenPerSecondCasting = unit.ManaRegenPerSecondWhileCasting()
	unit.manaBar.regenPerSecondNotCasting = unit.ManaRegenPerSecondWhileNotCasting()
	unit.manaTickWhileCasting = unit.manaBar.regenPerSecondCasting * 2
	unit.manaTickWhileNotCasting = unit.manaBar.regenPerSecondNotCasting * 2
}

// Adds the mana accrued since the last settle, split at the 5 second rule boundary.
func (mb *manaBar) settle(sim *Simulation) {
	from, to := mb.lastRegenAt, sim.CurrentTime
	mb.lastRegenAt = to
	// A player that died in a healing fight gains nothing more (player_death.go).
	if to <= from || !mb.unit.IsEnabled() || mb.unit.dead {
		return
	}
	fsr := mb.unit.PseudoStats.FiveSecondRuleRefreshTime
	if casting := min(fsr, to) - from; casting > 0 {
		mb.unit.AddMana(sim, max(0, mb.regenPerSecondCasting*casting.Seconds()), mb.manaCastingMetrics)
	}
	if notCasting := to - max(fsr, from); notCasting > 0 {
		mb.unit.AddMana(sim, max(0, mb.regenPerSecondNotCasting*notCasting.Seconds()), mb.manaNotCastingMetrics)
	}
}

func (unit *Unit) GetManaNotCastingMetrics() *ResourceMetrics {
	return unit.manaNotCastingMetrics
}

// Applies 1 'tick' of mana regen, which worth 2s of regeneration based on mp5/int/spirit/etc.
func (unit *Unit) ManaTick(sim *Simulation) {
	if unit.dead {
		return
	}
	if sim.CurrentTime < unit.PseudoStats.FiveSecondRuleRefreshTime {
		regen := unit.manaTickWhileCasting
		unit.AddMana(sim, max(0, regen), unit.manaCastingMetrics)
	} else {
		regen := unit.manaTickWhileNotCasting
		unit.AddMana(sim, max(0, regen), unit.manaNotCastingMetrics)
	}
}

// Returns the amount of time this Unit would need to wait in order to reach
// the desired amount of mana, via mana regen.
//
// Assumes that desiredMana > currentMana. Calculation assumes the Unit
// will not take any actions during this period that would reset the 5-second rule.
func (unit *Unit) TimeUntilManaRegen(desiredMana float64) time.Duration {
	// +1 at the end is to deal with floating point math rounding errors.
	manaNeeded := desiredMana - unit.CurrentMana()
	regenTime := NeverExpires

	regenWhileCasting := unit.ManaRegenPerSecondWhileCasting()
	if regenWhileCasting != 0 {
		regenTime = DurationFromSeconds(manaNeeded/regenWhileCasting) + 1
	}

	// TODO: this needs to have access to the sim to see current time vs unit.PseudoStats.FiveSecondRule.
	//  it is possible that we have been waiting.
	//  In practice this function is always used right after a previous cast so no big deal for now.
	if regenTime > time.Second*5 {
		regenTime = time.Second * 5
		manaNeeded -= regenWhileCasting * 5
		// now we move into spirit based regen.
		regenTime += DurationFromSeconds(manaNeeded / unit.ManaRegenPerSecondWhileNotCasting())
	}

	return regenTime
}

// Under Forever the mana bars settle continuously. Under Classic they tick every 2 sec.
func (sim *Simulation) initManaRegen() {
	var unitsWithManaBars []*Unit

	for _, party := range sim.Raid.Parties {
		for _, player := range party.Players {
			character := player.GetCharacter()
			if character.HasManaBar() {
				unitsWithManaBars = append(unitsWithManaBars, &player.GetCharacter().Unit)
			}

			for _, petAgent := range character.PetAgents {
				if petAgent.GetPet().HasManaBar() {
					unitsWithManaBars = append(unitsWithManaBars, &petAgent.GetCharacter().Unit)
				}
			}
		}
	}

	if len(unitsWithManaBars) == 0 {
		return
	}

	if sim.IsForever() {
		for _, unit := range unitsWithManaBars {
			unit.manaBar.continuous = true
			sim.addContinuousRegen(&unit.manaBar)
		}
		return
	}

	interval := time.Second * 2
	pa := &PendingAction{
		NextActionAt: sim.Environment.PrepullStartTime() + interval,
		Priority:     ActionPriorityRegen,
	}
	pa.OnAction = func(sim *Simulation) {
		for _, unit := range unitsWithManaBars {
			if unit.IsEnabled() {
				unit.ManaTick(sim)
			}
		}

		pa.NextActionAt = sim.CurrentTime + interval
		sim.AddPendingAction(pa)
	}
	sim.AddPendingAction(pa)
}

func (mb *manaBar) reset(sim *Simulation) {
	if mb.unit == nil {
		return
	}

	// Players regenerate through the prepull. A pet enabled mid fight starts from then.
	mb.lastRegenAt = sim.CurrentTime
	if mb.unit.Type != PetUnit {
		mb.lastRegenAt = sim.Environment.PrepullStartTime()
	}
	mb.currentMana = mb.unit.MaxMana()
	mb.waitingForMana = 0
	mb.waitingForManaStartTime = 0
}

func (mb *manaBar) IsOOM() bool {
	return mb.waitingForMana != 0
}

func (mb *manaBar) StartOOMEvent(sim *Simulation, requiredMana float64) {
	mb.waitingForManaStartTime = sim.CurrentTime
	mb.waitingForMana = requiredMana
	mb.unit.Metrics.MarkOOM(sim)
}

func (mb *manaBar) EndOOMEvent(sim *Simulation) {
	eventDuration := sim.CurrentTime - mb.waitingForManaStartTime
	mb.unit.Metrics.AddOOMTime(sim, eventDuration)
	mb.waitingForManaStartTime = 0
	mb.waitingForMana = 0
}

type ManaCostOptions struct {
	BaseCost   float64
	FlatCost   float64 // Alternative to BaseCost for giving a flat value.
	Multiplier int32   // Will default to 100. Multiplier stored as an int, e.g. 0.6 is 60.
	Factor     float64 // Will default to 1. Cost modifiers that multiply each other, e.g. 0.9 * 0.55.
}
type ManaCost struct {
	ResourceMetrics *ResourceMetrics
}

func newManaCost(spell *Spell, options ManaCostOptions) *SpellCost {
	return &SpellCost{
		spell:      spell,
		BaseCost:   TernaryFloat64(options.FlatCost > 0, options.FlatCost, options.BaseCost*spell.Unit.BaseMana),
		Multiplier: TernaryInt32(options.Multiplier == 0, 100, options.Multiplier),
		Factor:     TernaryFloat64(options.Factor == 0, 1, options.Factor),
		SpellCostFunctions: &ManaCost{
			ResourceMetrics: spell.Unit.NewManaMetrics(spell.ActionID),
		},
	}
}

func (mc *ManaCost) CostType() CostType {
	return CostTypeMana
}

func (mc *ManaCost) MeetsRequirement(sim *Simulation, spell *Spell) bool {
	spell.CurCast.Cost = spell.Cost.GetCurrentCost()
	meetsRequirement := spell.Unit.CurrentMana() >= spell.CurCast.Cost

	if spell.CurCast.Cost > 0 {
		if meetsRequirement {
			if spell.Unit.IsOOM() {
				spell.Unit.EndOOMEvent(sim)
			}
		} else {
			if spell.Unit.IsOOM() {
				// Continuation of OOM event.
				spell.Unit.waitingForMana = min(spell.Unit.waitingForMana, spell.CurCast.Cost)
			} else {
				spell.Unit.StartOOMEvent(sim, spell.CurCast.Cost)
			}
		}
	}

	return meetsRequirement
}

func (mc *ManaCost) CostFailureReason(sim *Simulation, spell *Spell) string {
	return fmt.Sprintf("not enough mana (Current Mana = %0.03f, Mana Cost = %0.03f)", spell.Unit.CurrentMana(), spell.CurCast.Cost)
}
func (mc *ManaCost) SpendCost(sim *Simulation, spell *Spell) {
	if spell.CurCast.Cost > 0 {
		spell.Unit.SpendMana(sim, spell.CurCast.Cost, mc.ResourceMetrics)
		spell.Unit.PseudoStats.FiveSecondRuleRefreshTime = max(sim.CurrentTime+time.Second*5, spell.Unit.Hardcast.Expires)
	}
}
func (mc *ManaCost) IssueRefund(_ *Simulation, _ *Spell) {}

// Under Forever, regen stays at the casting rate until a channel the unit paid mana for ends, however it
// ends, as wowsims/forever has it (PR #249). The cost started the five second rule at the channel's start.
// The channel holds it to its end, and a channel that ends early leaves the rule at the later of the two.
func (unit *Unit) holdFiveSecondRule(sim *Simulation, dot *Dot) {
	if !sim.IsForever() || dot.Spell.CurCast.Cost <= 0 || dot.Spell.Cost == nil {
		return
	}
	if _, ok := dot.Spell.Cost.SpellCostFunctions.(*ManaCost); !ok {
		return
	}
	unit.channelHoldsFSR = true
	unit.fsrBeforeChannel = unit.PseudoStats.FiveSecondRuleRefreshTime
	unit.PseudoStats.FiveSecondRuleRefreshTime = max(unit.fsrBeforeChannel, dot.ExpiresAt())
}

func (unit *Unit) releaseFiveSecondRule(sim *Simulation, dot *Dot) {
	if !unit.channelHoldsFSR {
		return
	}
	// An aura can expire lazily, after its end, so the channel ended at the earlier of the two.
	unit.PseudoStats.FiveSecondRuleRefreshTime = max(unit.fsrBeforeChannel, min(sim.CurrentTime, dot.ExpiresAt()))
	unit.channelHoldsFSR = false
}
