package core

import (
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

type healthBar struct {
	unit *Unit

	currentHealth float64

	DamageTakenHealthMetrics *ResourceMetrics

	// In a healing fight, the health before each recent change, for healers who see it a reaction
	// time late (heal_comm.go). A ring: history[next] is the oldest.
	history [healthHistorySize]healthChange
	next    int
}

const healthHistorySize = 32

type healthChange struct {
	at     time.Duration
	before float64
	set    bool
}

func (unit *Unit) EnableHealthBar() {
	unit.healthBar = healthBar{
		unit:                     unit,
		DamageTakenHealthMetrics: unit.NewHealthMetrics(ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken}),
	}
}

func (unit *Unit) HasHealthBar() bool {
	return unit.healthBar.unit != nil
}

func (hb *healthBar) reset(_ *Simulation) {
	if hb.unit == nil {
		return
	}
	hb.currentHealth = hb.MaxHealth()
	hb.history = [healthHistorySize]healthChange{}
	hb.next = 0
}

// record keeps the health before a change, in a healing fight.
func (hb *healthBar) record(sim *Simulation, before float64) {
	if !sim.Encounter.TrackHealth {
		return
	}
	hb.history[hb.next] = healthChange{at: sim.CurrentTime, before: before, set: true}
	hb.next = (hb.next + 1) % healthHistorySize
}

// healthAt is the health at t, from the recent changes: the health before the first change after
// t. Changes older than the ring read as the oldest one kept.
//
// The changes kept, newest first, are those after t and then the rest (the ring is in time order and
// fills from its start), so a binary search finds the first change after t.
func (hb *healthBar) healthAt(t time.Duration) float64 {
	// The newest change: none after t is the usual case.
	newest := hb.next - 1
	if newest < 0 {
		newest += healthHistorySize
	}
	if c := &hb.history[newest]; !c.set || c.at <= t {
		return hb.currentHealth
	}
	// k changes back from the newest, for k in [lo, hi): changes 1..lo are after t, change hi isn't
	// (or doesn't exist).
	lo, hi := 1, healthHistorySize+1
	for hi-lo > 1 {
		mid := int(uint(lo+hi) >> 1)
		i := hb.next - mid
		if i < 0 {
			i += healthHistorySize
		}
		if c := &hb.history[i]; c.set && c.at > t {
			lo = mid
		} else {
			hi = mid
		}
	}
	i := hb.next - lo
	if i < 0 {
		i += healthHistorySize
	}
	return hb.history[i].before
}

// KeepHealthShare runs change, which moves the unit's max health, and keeps the unit's health at
// the share of the max it had before, as a druid's shapeshift does: a bear at full health is at full
// health in the form, and one at half health keeps half of the bigger pool (the shift kept the share
// in this sim's first bear form, sim/druid/forms.go, and the form isn't a heal: no metrics, and no
// tank score heal). While the stats are only measured there is no health to keep.
func (unit *Unit) KeepHealthShare(sim *Simulation, change func()) {
	hb := &unit.healthBar
	if hb.unit == nil || unit.Env == nil || unit.Env.MeasuringStats || hb.MaxHealth() <= 0 {
		change()
		return
	}
	share := hb.currentHealth / hb.MaxHealth()
	change()
	if health := share * hb.MaxHealth(); health != hb.currentHealth {
		hb.record(sim, hb.currentHealth)
		hb.currentHealth = health
		sim.sightEpoch++
	}
}

func (hb *healthBar) MaxHealth() float64 {
	return hb.unit.stats[stats.Health]
}

func (hb *healthBar) CurrentHealth() float64 {
	return hb.currentHealth
}

func (hb *healthBar) CurrentHealthPercent() float64 {
	return hb.currentHealth / hb.unit.stats[stats.Health]
}

// GainMaxHealth raises the max health for a while, and current health by as much.
func (unit *Unit) GainMaxHealth(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	old := unit.MaxHealth()
	unit.AddStatDynamic(sim, stats.Health, amount)
	unit.GainHealth(sim, unit.MaxHealth()-old, metrics)
}

// LoseMaxHealth takes a raise of the max health off again, and as much off current health, down to 1
// at the least. Last Stand's fade does that in Forever's logs (wowsims/forever's EV-0235: 74 of 77
// fades). It's no damage taken, so DTPS and TMI don't count it.
func (unit *Unit) LoseMaxHealth(sim *Simulation, amount float64) {
	hb := &unit.healthBar
	oldMax, oldHealth := unit.MaxHealth(), hb.currentHealth
	unit.AddStatDynamic(sim, stats.Health, -amount)
	lost := oldMax - unit.MaxHealth()
	newHealth := afterMaxHealthLoss(oldHealth, lost)
	if ts := unit.tankScore; ts != nil {
		ts.maxHealthLost(sim, unit, lost)
	}
	if newHealth != oldHealth {
		hb.record(sim, oldHealth)
	}
	hb.currentHealth = newHealth
	sim.sightEpoch++
}

func afterMaxHealthLoss(health, lost float64) float64 {
	return min(health, max(1, health-lost))
}

// effectiveHealing is the part of a heal of amount that the unit is missing, the rest being
// overhealing. A unit without a health bar (a target dummy) takes all of it.
func (unit *Unit) effectiveHealing(amount float64) float64 {
	if !unit.HasHealthBar() {
		return amount
	}
	if unit.dead {
		return 0
	}
	return max(0, min(amount, unit.MaxHealth()-unit.CurrentHealth()))
}

func (hb *healthBar) GainHealth(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to gain negative health!")
	}
	// A player that died in a healing fight stays dead (player_death.go).
	if hb.unit.dead {
		metrics.AddEvent(amount, 0)
		return
	}

	if ts := hb.unit.tankScore; ts != nil {
		ts.healTaken(sim, hb.unit, amount, metrics)
	}

	oldHealth := hb.currentHealth
	newHealth := min(oldHealth+amount, hb.unit.MaxHealth())
	metrics.AddEvent(amount, newHealth-oldHealth)
	if newHealth != oldHealth {
		hb.record(sim, oldHealth)
	}

	if sim.Log != nil {
		hb.unit.Log(sim, "Gained %0.3f health from %s (%0.3f --> %0.3f).", amount, metrics.ActionID, oldHealth, newHealth)
	}

	hb.currentHealth = newHealth
	sim.sightEpoch++

	if m := &hb.unit.Metrics.CharacterIterationMetrics; m.scareOpen && newHealth >= scareEndPercent*hb.MaxHealth() {
		m.scareOpen = false
	}
}

// A scare is a dip under scarePercent of our health that we live through, which ends when we're
// back over scareEndPercent (docs/healing_sim.md).
const (
	scarePercent    = 0.2
	scareEndPercent = 0.5
)

func (hb *healthBar) RemoveHealth(sim *Simulation, amount float64) {
	hb.removeHealth(sim, amount, true)
}

// PayHealthCost takes a cost the unit pays in its own health (a warrior's Bloodrage or Reckless
// Swings). It counts as damage taken for the tank score, since a healer has to put it back, but not
// for TMI, which measures the boss's damage spikes. DTPS, which only counts damage dealt by spells,
// never sees it either.
func (hb *healthBar) PayHealthCost(sim *Simulation, amount float64) {
	hb.removeHealth(sim, amount, false)
}

func (hb *healthBar) removeHealth(sim *Simulation, amount float64, tmi bool) {
	if amount < 0 {
		panic("Trying to remove negative health!")
	}

	oldHealth := hb.currentHealth
	newHealth := max(oldHealth-amount, 0)
	if newHealth != oldHealth {
		hb.record(sim, oldHealth)
	}
	metrics := hb.DamageTakenHealthMetrics
	metrics.AddEvent(-amount, newHealth-oldHealth)

	if ts := hb.unit.tankScore; ts != nil {
		ts.damageTaken(sim, hb.unit, amount)
	}

	// TMI calculations need timestamps and Max HP information for each damage taken event
	if tmi && hb.unit.Metrics.isTanking {
		entry := tmiListItem{
			Timestamp:      sim.CurrentTime,
			WeightedDamage: amount / hb.MaxHealth(),
		}
		hb.unit.Metrics.tmiList = append(hb.unit.Metrics.tmiList, entry)
	}

	if sim.Log != nil {
		hb.unit.Log(sim, "Spent %0.3f health from %s (%0.3f --> %0.3f).", amount, metrics.ActionID, oldHealth, newHealth)
	}

	hb.currentHealth = newHealth
	sim.sightEpoch++

	if m := &hb.unit.Metrics.CharacterIterationMetrics; hb.unit.Type == PlayerUnit && !m.scareOpen && newHealth > 0 && newHealth < scarePercent*hb.MaxHealth() {
		m.scareOpen = true
		m.Scares++
	}
	for _, f := range hb.unit.swapDamaged {
		f(sim, amount)
	}
}

var ChanceOfDeathAuraLabel = "Chance of Death"

func (character *Character) trackChanceOfDeath(healingModel *proto.HealingModel) {
	character.Unit.Metrics.isTanking = false
	for _, target := range character.Env.Encounter.TargetUnits {
		if target.CurrentTarget == &character.Unit {
			character.Unit.Metrics.isTanking = true
		}
	}
	// In a healing fight every player's health is tracked, and a tank is tanking even when a
	// swap gives it the boss later.
	trackHealth := character.Env.Encounter.TrackHealth && character.Env.Encounter.leveling == nil
	if trackHealth {
		for _, tank := range character.Env.RaidTanks {
			if tank == &character.Unit {
				character.Unit.Metrics.isTanking = true
			}
		}
	}
	if !character.Unit.Metrics.isTanking && !trackHealth {
		return
	}

	// Without a healing model, a fight that ends when the mobs die (a health fight) still
	// takes our health and can kill us, as when we solo mobs while leveling. A timed fight
	// without one keeps us at full health, as the DPS presets that let a boss hit us (for
	// Lightning Shield, rage and the like) have always had it.
	if healingModel == nil && character.Env.Encounter.EndFightAtHealth == 0 && character.Env.Encounter.leveling == nil && !trackHealth {
		return
	}
	if healingModel != nil {
		character.Unit.Metrics.tmiBin = healingModel.BurstWindow
	}

	character.RegisterAura(Aura{
		Label:    ChanceOfDeathAuraLabel,
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if result.Damage > 0 {
				if ts := aura.Unit.tankScore; ts != nil {
					ts.bossHit(spell, result)
				}
				aura.Unit.RemoveHealth(sim, result.Damage)

				if aura.Unit.CurrentHealth() <= 0 {
					character.died(sim)
				}
			}
		},
		OnPeriodicDamageTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if result.Damage > 0 {
				if ts := aura.Unit.tankScore; ts != nil {
					ts.bossHit(spell, result)
				}
				aura.Unit.RemoveHealth(sim, result.Damage)

				if aura.Unit.CurrentHealth() <= 0 {
					character.died(sim)
				}
			}
		},
	})

	if healingModel != nil && healingModel.Hps != 0 {
		character.applyHealingModel(healingModel)
	}
}

// RegisterLevelingDeathEffect runs effect when we die in a leveling session (leveling.go),
// as a shaman's totems vanish. Only a session goes on after a death.
func (character *Character) RegisterLevelingDeathEffect(effect func(sim *Simulation)) {
	character.levelingDeathEffects = append(character.levelingDeathEffects, effect)
}

// died is our health running out: recorded for the chance of death, and in a leveling
// session the corpse run (leveling.go), which can happen again later in the session.
func (character *Character) died(sim *Simulation) {
	if !character.Metrics.Died {
		character.Metrics.Died = true
		character.Metrics.DeathTime = sim.CurrentTime
		if sim.Log != nil {
			character.Log(sim, "Dead")
		}
	}
	if m := &character.Metrics.CharacterIterationMetrics; m.scareOpen {
		// The dip we were in ended in death, not a scare.
		m.scareOpen = false
		m.Scares--
	}
	if session := character.Env.Encounter.leveling; session != nil {
		session.onPlayerDeath(sim)
	} else if replay := character.Env.Encounter.replay; replay != nil {
		replay.onDeath(sim, &character.Unit)
	} else if character.Env.Encounter.TrackHealth {
		character.Env.killPlayer(sim, &character.Unit)
	}
}

func (character *Character) applyHealingModel(healingModel *proto.HealingModel) {
	// Store variance parameters for healing cadence. Note that low rolls on
	// cadence are special cased here so that the model is still well-behaved
	// when CadenceVariation exceeds CadenceSeconds.
	medianCadence := healingModel.CadenceSeconds
	if medianCadence == 0 {
		medianCadence = 2.0
	}
	minCadence := max(0.0, medianCadence-healingModel.CadenceVariation)
	cadenceVariationLow := medianCadence - minCadence

	healthMetrics := character.NewHealthMetrics(ActionID{OtherID: proto.OtherAction_OtherActionHealingModel})
	character.healingModelMetrics = healthMetrics

	// Dummy spell for healing callback
	healingModelSpell := character.RegisterSpell(SpellConfig{
		ActionID: ActionID{OtherID: proto.OtherAction_OtherActionHealingModel},
	})

	character.RegisterResetEffect(func(sim *Simulation) {

		// Initialize randomized cadence model
		timeToNextHeal := DurationFromSeconds(0.0)
		healPerTick := 0.0
		pa := &PendingAction{
			NextActionAt: timeToNextHeal,
		}

		pa.OnAction = func(sim *Simulation) {
			// Use modeled HPS to scale heal per tick based on random cadence
			healPerTick = healingModel.Hps * (float64(timeToNextHeal) / float64(time.Second))
			totalHeal := healPerTick * character.PseudoStats.HealingTakenMultiplier
			// Execute the heal
			character.GainHealth(sim, totalHeal, healthMetrics)

			// Callback that can be used by tank specs
			result := healingModelSpell.NewResult(&character.Unit)
			result.Damage = totalHeal
			character.OnHealTaken(sim, healingModelSpell, result)
			healingModelSpell.DisposeResult(result)

			// Random roll for time to next heal. In the case where CadenceVariation exceeds CadenceSeconds, then
			// CadenceSeconds is treated as the median, with two separate uniform distributions to the left and right
			// of it.
			signRoll := sim.RandomFloat("Healing Cadence Variation Sign")
			magnitudeRoll := sim.RandomFloat("Healing Cadence Variation Magnitude")

			if signRoll < 0.5 {
				timeToNextHeal = DurationFromSeconds(minCadence + magnitudeRoll*cadenceVariationLow)
			} else {
				timeToNextHeal = DurationFromSeconds(medianCadence + magnitudeRoll*healingModel.CadenceVariation)
			}

			// Refresh action
			pa.NextActionAt = sim.CurrentTime + timeToNextHeal
			sim.AddPendingAction(pa)
		}

		sim.AddPendingAction(pa)
	})
}

func (character *Character) GetPresimOptions(playerConfig *proto.Player) *PresimOptions {
	healingModel := playerConfig.HealingModel
	if healingModel == nil || healingModel.Hps != 0 || healingModel.CadenceSeconds == 0 {
		// If Hps is not 0, then we don't need to run the presim.
		// Tank sims should always have nonzero Cadence set, even if disabled
		return nil
	}
	return &PresimOptions{
		SetPresimPlayerOptions: func(player *proto.Player) {
			player.HealingModel = nil
		},
		OnPresimResult: func(presimResult *proto.UnitMetrics, iterations int32, duration time.Duration) bool {
			character.applyHealingModel(&proto.HealingModel{
				Hps:            presimResult.Dtps.Avg * 1.50,
				CadenceSeconds: healingModel.CadenceSeconds,
			})
			return true
		},
	}
}
