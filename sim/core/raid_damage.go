package core

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
)

// The boss's abilities on the raid in a healing fight (Encounter.raid_damage,
// docs/healing_sim.md): who each one hits, when, how hard, and whether it ticks on.
//
// Each event is a spell of its boss that always lands: physical hits go through the player's
// armor (its ticks too under Forever, SpellFlagArmoredTicks), the others through its resistances,
// and both through its damage taken modifiers. Only
// living players are picked, and a dead boss casts nothing more. Unlike raid_hits.go's hits, which
// only feed procs in the DPS Report, these are meant to be healed, so they belong in a fight with
// Encounter.track_health.
func (env *Environment) registerRaidDamage() {
	for i, event := range env.Encounter.RaidDamage {
		if event.MaxDamage <= 0 && event.MinDamage <= 0 {
			continue
		}
		if event.TargetIndex < 0 || int(event.TargetIndex) >= len(env.Encounter.TargetUnits) {
			continue
		}
		// An event on the non-tanks in a raid of tanks only (the tank bench's) hits nobody, and its
		// timer's rolls would only move the other rolls.
		if event.Who == proto.RaidDamageEvent_NotTanks && len(env.Raid.AllPlayerUnits) <= len(env.RaidTanks) {
			continue
		}
		env.registerRaidDamageEvent(i, event, env.Encounter.TargetUnits[event.TargetIndex])
	}
}

func (env *Environment) registerRaidDamageEvent(index int, event *proto.RaidDamageEvent, boss *Unit) {
	actionID := ActionID{SpellID: event.SpellId}
	if event.SpellId == 0 {
		actionID = ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken, Tag: int32(index + 1)}
	}
	school := SpellSchoolFromProto(event.School)
	defenseType := DefenseTypeMagic
	if school == SpellSchoolPhysical {
		defenseType = DefenseTypeMelee
	}
	minDamage, maxDamage := event.MinDamage, max(event.MaxDamage, event.MinDamage)
	roll := func(sim *Simulation) float64 {
		return sim.RollWithLabel(minDamage, maxDamage, "Raid Damage")
	}

	// A melee ability rolls the player's avoidance and block, and is a melee hit for its procs
	// (Holy Shield, Shield Block's charges).
	// A ticking event is never a melee hit: it lands and ticks, and its debuff comes with it. But a
	// melee hit can leave a DoT where it lands (dot_min_damage, Vicious Bite's bleed).
	tickDefense := defenseType
	dotOnHit := event.Melee && event.Ticks > 0 && event.TickSeconds > 0 && max(event.DotMinDamage, event.DotMaxDamage) > 0
	procMask := ProcMaskSpellDamage
	if event.Melee && (event.Ticks == 0 || dotOnHit) {
		procMask = ProcMaskMeleeMHSpecial
		defenseType = DefenseTypeMelee
	}

	// What a landed hit leaves on its target, one aura a player.
	var debuffs map[*Unit]*Aura
	if m := event.HealingTakenMultiplier; m > 0 && m != 1 && event.DebuffSeconds > 0 {
		debuffs = map[*Unit]*Aura{}
		for _, player := range env.Raid.AllPlayerUnits {
			debuffs[player] = player.RegisterAura(Aura{
				Label:    "Raid Damage Debuff " + strconv.Itoa(index+1),
				ActionID: actionID,
				Duration: DurationFromSeconds(event.DebuffSeconds),
				OnGain: func(aura *Aura, sim *Simulation) {
					aura.Unit.PseudoStats.HealingTakenMultiplier *= m
				},
				OnExpire: func(aura *Aura, sim *Simulation) {
					aura.Unit.PseudoStats.HealingTakenMultiplier /= m
				},
			})
		}
	}
	// A landed hit's stacks on each player (stack_multiplier), for the rest of the fight.
	var stacks map[*Unit]int32
	// The virtual partner's stacks (tank_swap_partner.go).
	var partnerStacks int32
	if event.StackMultiplier > 0 {
		stacks = map[*Unit]int32{}
		boss.RegisterResetEffect(func(sim *Simulation) {
			clear(stacks)
			partnerStacks = 0
		})
	}
	var dotSpell *Spell
	deal := func(sim *Simulation, target *Unit, spell *Spell) {
		outcome := spell.OutcomeAlwaysHit
		if event.Melee {
			outcome = spell.OutcomeEnemyMeleeSpecial
		}
		damage := roll(sim)
		if stacks != nil {
			damage *= 1 + event.StackMultiplier*float64(stacks[target])
		}
		result := spell.CalcAndDealDamage(sim, target, damage, outcome)
		if stacks != nil && result.Landed() && (event.MaxStacks <= 0 || stacks[target] < event.MaxStacks) {
			stacks[target]++
		}
		if aura := debuffs[target]; aura != nil && result.Landed() {
			aura.Activate(sim)
		}
		if dotSpell != nil && result.Landed() {
			dotSpell.Cast(sim, target)
		}
	}

	config := SpellConfig{
		ActionID:    actionID,
		SpellSchool: school,
		DefenseType: defenseType,
		ProcMask:    procMask,
		Flags:       SpellFlagNoOnCastComplete | SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
	}
	dotConfig := func(roll func(sim *Simulation) float64) DotConfig {
		return DotConfig{
			Aura:          Aura{Label: "Raid Damage " + strconv.Itoa(index+1)},
			NumberOfTicks: event.Ticks,
			TickLength:    DurationFromSeconds(event.TickSeconds),
			OnSnapshot: func(sim *Simulation, target *Unit, dot *Dot, isRollover bool) {
				dot.Snapshot(target, roll(sim), isRollover)
			},
			OnTick: func(sim *Simulation, target *Unit, dot *Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		}
	}
	// Under Forever a boss's physical ticks go through armor, as its hits do.
	var tickFlags SpellFlag
	if env.IsForever() {
		tickFlags = SpellFlagArmoredTicks
	}
	if dotOnHit {
		dotMin, dotMax := event.DotMinDamage, max(event.DotMaxDamage, event.DotMinDamage)
		dotSpell = boss.RegisterSpell(SpellConfig{
			ActionID:         actionID.WithTag(1),
			SpellSchool:      school,
			DefenseType:      tickDefense,
			ProcMask:         ProcMaskSpellDamage,
			Flags:            SpellFlagNoOnCastComplete | SpellFlagPassiveSpell | tickFlags,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			Dot: dotConfig(func(sim *Simulation) float64 {
				return sim.RollWithLabel(dotMin, dotMax, "Raid Damage")
			}),
			ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
				spell.Dot(target).Apply(sim)
			},
		})
		config.ApplyEffects = deal
	} else if event.Ticks > 0 && event.TickSeconds > 0 {
		config.Flags |= tickFlags
		config.Dot = dotConfig(roll)
		config.ApplyEffects = func(sim *Simulation, target *Unit, spell *Spell) {
			spell.Dot(target).Apply(sim)
			if aura := debuffs[target]; aura != nil {
				aura.Activate(sim)
			}
		}
	} else {
		config.ApplyEffects = deal
	}
	spell := boss.RegisterSpell(config)

	// How a virtual swap partner takes this event (tank_swap_partner.go): what lands on every tank the
	// same as the scored tank, a stacking event live with its own stacks, the rest from the tape.
	if env.partnerKinds == nil {
		env.partnerKinds = map[*Spell]partnerKind{}
	}
	kind := partnerLive
	if event.Who == proto.RaidDamageEvent_Tanks || event.Who == proto.RaidDamageEvent_Everyone {
		kind = partnerMirror
	}
	env.partnerKinds[spell] = kind
	if dotSpell != nil {
		env.partnerKinds[dotSpell] = kind
	}
	// dealPartner is this event's hit on the partner: the scored tank's mitigation, the partner's
	// stacks, and its dot on the partner.
	dealPartner := func(sim *Simulation, p *swapPartner) {
		damage := roll(sim) * (1 + event.StackMultiplier*float64(partnerStacks))
		if !dotOnHit && event.Ticks > 0 && event.TickSeconds > 0 {
			// A dot of its own: it lands and ticks.
			p.startDot(sim, index, spell, damage, event.Ticks, DurationFromSeconds(event.TickSeconds))
			return
		}
		outcome := spell.OutcomeAlwaysHit
		if event.Melee {
			outcome = spell.OutcomeEnemyMeleeSpecial
		}
		landed := p.liveHit(sim, spell, damage, outcome)
		if stacks != nil && landed && (event.MaxStacks <= 0 || partnerStacks < event.MaxStacks) {
			partnerStacks++
		}
		if dotSpell != nil && landed {
			p.startDot(sim, index, dotSpell, sim.RollWithLabel(event.DotMinDamage, max(event.DotMaxDamage, event.DotMinDamage), "Raid Damage"), event.Ticks, DurationFromSeconds(event.TickSeconds))
		}
	}

	every := DurationFromSeconds(max(event.EverySeconds, 0))
	spread := DurationFromSeconds(max(event.SpreadSeconds, 0))
	wait := func(sim *Simulation) time.Duration {
		if event.RandomTiming {
			return time.Duration(sim.RandomExpFloat("Raid Damage Wait") * float64(every))
		}
		if spread == 0 {
			return every
		}
		return every - spread + time.Duration(sim.RandomFloat("Raid Damage Wait")*float64(2*spread))
	}

	boss.RegisterResetEffect(func(sim *Simulation) {
		pa := &PendingAction{NextActionAt: DurationFromSeconds(max(event.FirstAt, 0))}
		pa.OnAction = func(sim *Simulation) {
			if boss.dead {
				return
			}
			gap := env.swapGap[boss]
			p := env.swapPartner
			if p != nil && p.boss != boss {
				p = nil
			}
			if p.holdsFor(event, gap) {
				// The partner's, dealt to it live (in a gap a stacking one goes to the scored tank if
				// it has fewer stacks).
				if event.Share <= 0 || event.Share >= 1 || sim.RandomFloat("Raid Damage Share") < event.Share {
					if gap && event.InGapsFewestStacks && !p.tank.dead && stacks[p.tank] < partnerStacks {
						spell.Cast(sim, p.tank)
					} else {
						dealPartner(sim, p)
					}
				}
			} else {
				for _, target := range env.raidDamageTargets(sim, event, boss) {
					if event.InGapsFewestStacks && stacks != nil && gap {
						target = env.fewestStacks(target, stacks)
						if p != nil && target == p.tank && partnerStacks < stacks[target] {
							dealPartner(sim, p)
							continue
						}
					}
					spell.Cast(sim, target)
				}
			}
			if every <= 0 {
				return
			}
			pa.NextActionAt = sim.CurrentTime + max(wait(sim), time.Millisecond)
			sim.AddPendingAction(pa)
		}
		sim.AddPendingAction(pa)
	})
}

// fewestStacks is the living raid tank with the fewest of an event's stacks, holder (the tank the
// boss last meleed) on a tie (RaidDamageEvent.in_gaps_fewest_stacks).
func (env *Environment) fewestStacks(holder *Unit, stacks map[*Unit]int32) *Unit {
	best := holder
	for _, tank := range env.RaidTanks {
		if tank != nil && !tank.dead && (best == nil || stacks[tank] < stacks[best]) {
			best = tank
		}
	}
	return best
}

// raidDamageTargets picks the living players an event hits this time.
func (env *Environment) raidDamageTargets(sim *Simulation, event *proto.RaidDamageEvent, boss *Unit) []*Unit {
	isTank := func(unit *Unit) bool {
		for _, tank := range env.RaidTanks {
			if tank == unit {
				return true
			}
		}
		return false
	}

	// In a gap between stretches the boss melees nobody, and what it does to its tanks waits with
	// its melee: their rates are a second of tanking (registerSwapStretches). A spell he casts in the
	// gaps too (in_gaps) lands on the tank he last meleed, his current target.
	if event.Who != proto.RaidDamageEvent_NotTanks && !event.InGaps && env.swapGap[boss] {
		return nil
	}

	var group []*Unit
	switch event.Who {
	case proto.RaidDamageEvent_BossTarget:
		if t := boss.CurrentTarget; t != nil && t.Type != EnemyUnit && !t.dead {
			group = append(group, t)
		}
	default:
		for _, player := range env.Raid.AllPlayerUnits {
			if player.dead {
				continue
			}
			switch event.Who {
			case proto.RaidDamageEvent_Tanks:
				if !isTank(player) {
					continue
				}
			case proto.RaidDamageEvent_NotTanks:
				if isTank(player) {
					continue
				}
			}
			group = append(group, player)
		}
	}

	count := int(event.Count)
	if event.Share > 0 {
		n := event.Share * float64(len(group))
		count = int(n)
		if sim.RandomFloat("Raid Damage Share") < n-float64(count) {
			count++
		}
		// A share under one player hits one player that often and nobody otherwise, so the
		// event lands its share of the damage in any raid size (healer_mechanics-20261104-1).
		if count == 0 {
			return nil
		}
	}
	if count <= 0 || count >= len(group) {
		return group
	}
	// count random ones, each as likely: a partial Fisher-Yates shuffle of a copy.
	picked := append([]*Unit(nil), group...)
	for i := 0; i < count; i++ {
		j := i + int(sim.RandomFloat("Raid Damage Target")*float64(len(picked)-i))
		picked[i], picked[j] = picked[j], picked[i]
	}
	return picked[:count]
}
