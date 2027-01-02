package core

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// PetSwingBaseCritRating is the 5% crit of its own that a pet's white swing has under Forever, on top
// of what it inherits. It goes on the swing (AutoAttacks.MHConfig().BonusCritRating), not on the
// pet's crit, since its abilities don't have it. The swing still takes the whole level cut, 4.8 at 63.
// User ruling 2027-01-02, two checks of Forever's Warcraft Logs, the second on 53 level 60 hunters in
// 21 reports of Dec 12 to 30: at level 63, with this 5 and the cut, 66,521 tamed pets' swings crit
// -0.25 points off the rule [-1.5, +0.9], 34,774 hawks' -0.3 [-1.1, +0.8]. It is there since about
// Dec 2: before, swings had none of their own. The warlock's demons have it too (sim/warlock/pet.go has
// their numbers), and not the Infernal or other guardians. wowsims/forever has none.
const PetSwingBaseCritRating = 5 * CritRatingPerCritChance

// Extension of Agent interface, for Pets.
type PetAgent interface {
	Agent

	// The Pet controlled by this PetAgent.
	GetPet() *Pet
}

type OnPetEnable func(sim *Simulation)
type OnPetDisable func(sim *Simulation)

type PetStatInheritance func(ownerStats stats.Stats) stats.Stats
type PetMeleeSpeedInheritance func(sim *Simulation, amount float64)

// Pet is an extension of Character, for any entity created by a player that can
// take actions on its own.
type Pet struct {
	Character

	Owner *Character

	isGuardian     bool
	enabledOnStart bool

	// Takes no buffs from players under the Forever ruleset (hunter pets). Set at construction, the
	// buffs go on before Initialize.
	IgnoresPlayerBuffs bool

	// A guardian the raid buffs one by one before the pull, like Inferno's Infernal. It takes the
	// single-target forms of the raid's buffs (applyPetBuffEffects). Set at construction.
	TakesSingleTargetBuffs bool

	OnPetEnable  OnPetEnable
	OnPetDisable OnPetDisable

	// Calculates inherited stats based on owner stats or stat changes.
	statInheritance        PetStatInheritance
	dynamicStatInheritance PetStatInheritance
	inheritedStats         stats.Stats

	// Takes each change to its owner's melee and attack speed while it is out.
	dynamicMeleeSpeedInheritance PetMeleeSpeedInheritance

	// The pet swings at its owner's melee speed on top of its own while it is out (the hunter's pet
	// under Forever): what changes the owner's melee or attack speed changes the pet's, its ranged
	// speed does not. The warlock's melee demons too. Set before the pet is first enabled.
	FollowsOwnerMeleeSpeed bool
	inheritedMeleeSpeed    float64

	// The pet casts at its owner's cast speed on top of its own while it is out (the warlock's demons
	// under Forever): the owner's cast speed as it stands when the pet comes out, and each change to
	// it after (Unit.MultiplyCastSpeed, which every casting speed effect goes through). Set before
	// the pet is first enabled.
	FollowsOwnerCastSpeed bool
	inheritedCastSpeed    float64

	// The pet swings at its owner's ranged speed while it is out, without what the owner's attack
	// speed effects add (the Summon Hawk hawks). Set at construction.
	FollowsOwnerRangedSpeed bool
	inheritedRangedSpeed    float64

	isReset bool

	// Some pets expire after a certain duration. This is the pending action that disables
	// the pet on expiration.
	timeoutAction *PendingAction
}

func NewPet(name string, owner *Character, baseStats stats.Stats, statInheritance PetStatInheritance, enabledOnStart bool, isGuardian bool) Pet {
	pet := Pet{
		Character: Character{
			Unit: Unit{
				Type:        PetUnit,
				Index:       owner.Party.Raid.getNextPetIndex(),
				Label:       fmt.Sprintf("%s - %s", owner.Label, name),
				Level:       owner.Level,
				PseudoStats: stats.NewPseudoStats(),
				auraTracker: newAuraTracker(),
				Metrics:     NewUnitMetrics(),

				StatDependencyManager: stats.NewStatDependencyManager(),
			},
			Name:       name,
			Party:      owner.Party,
			PartyIndex: owner.PartyIndex,
			baseStats:  baseStats,
		},
		OnPetEnable:     func(sim *Simulation) {},
		OnPetDisable:    func(sim *Simulation) {},
		Owner:           owner,
		statInheritance: statInheritance,
		enabledOnStart:  enabledOnStart,
		isGuardian:      isGuardian,
	}
	pet.GCD = pet.NewTimer()

	pet.AddStats(baseStats)
	pet.addUniversalStatDependencies()

	// Pets can be behind even when the owner is not
	pet.PseudoStats.InFrontOfTarget = false

	return pet
}

// Updates the stats for this pet in response to a stat change on the owner. The inheritance is
// worked out again from the owner's new totals and the pet takes the difference, as wowsims/forever
// does (af11e5e9ff, RefreshInheritedStats): an inheritance that isn't linear, like the demons' larger
// of Fire and Shadow power, can't be applied to the change alone.
func (pet *Pet) addOwnerStats(sim *Simulation, _ stats.Stats) {
	inherited := pet.dynamicStatInheritance(pet.Owner.GetStats())
	inheritedChange := inherited.Subtract(pet.inheritedStats)
	if inheritedChange == (stats.Stats{}) {
		return
	}

	pet.inheritedStats = inherited
	pet.AddStatsDynamic(sim, inheritedChange)
}

func (pet *Pet) reset(sim *Simulation, agent PetAgent) {
	if pet.isReset {
		return
	}
	pet.isReset = true

	pet.Character.reset(sim, agent)

	pet.CancelGCDTimer(sim)
	pet.AutoAttacks.CancelAutoSwing(sim)

	pet.enabled = false
	if pet.enabledOnStart {
		pet.Enable(sim, agent)
	}
}
func (pet *Pet) doneIteration(sim *Simulation) {
	pet.Character.doneIteration(sim)
	pet.Disable(sim)
	pet.isReset = false
}

func (pet *Pet) IsGuardian() bool {
	return pet.isGuardian
}

// petAgent should be the PetAgent which embeds this Pet.
func (pet *Pet) Enable(sim *Simulation, petAgent PetAgent) {
	if pet.enabled {
		if sim.Log != nil {
			pet.Log(sim, "Pet already summoned")
		}
		return
	}

	// In case of Pre-pull guardian summoning we need to reset
	// TODO: Check if this has side effects
	if !pet.isReset {
		pet.reset(sim, petAgent)
	}

	pet.inheritedStats = pet.statInheritance(pet.Owner.GetStats())
	pet.AddStatsDynamic(sim, pet.inheritedStats)

	if !pet.isGuardian {
		pet.Owner.DynamicStatsPets = append(pet.Owner.DynamicStatsPets, pet)
		pet.dynamicStatInheritance = pet.statInheritance
	}

	//reset current mana after applying stats
	pet.manaBar.reset(sim)

	if pet.FollowsOwnerRangedSpeed {
		pet.inheritedRangedSpeed = 1
		pet.dynamicRangedSpeedInheritance(sim, pet.Owner.PseudoStats.RangedSpeedMultiplier/pet.Owner.PseudoStats.AttackSpeedMultiplier)
		pet.Owner.DynamicRangedSpeedPets = append(pet.Owner.DynamicRangedSpeedPets, pet)
	}
	if pet.FollowsOwnerMeleeSpeed {
		pet.enableDynamicMeleeSpeed(sim)
	}
	if pet.FollowsOwnerCastSpeed {
		pet.inheritedCastSpeed = 1
		pet.dynamicCastSpeedInheritance(pet.Owner.PseudoStats.CastSpeedMultiplier)
		pet.Owner.DynamicCastSpeedPets = append(pet.Owner.DynamicCastSpeedPets, pet)
	}

	// Call onEnable callbacks before enabling auto swing
	// to not have to reorder PAs multiple times
	pet.enabled = true

	pet.OnPetEnable(sim)

	pet.SetGCDTimer(sim, max(0, sim.CurrentTime))
	if sim.CurrentTime >= 0 {
		pet.AutoAttacks.EnableAutoSwing(sim)
	} else {
		sim.AddPendingAction(&PendingAction{
			NextActionAt: 0,
			OnAction:     pet.AutoAttacks.EnableAutoSwing,
		})
	}

	if sim.Log != nil {
		pet.Log(sim, "Pet stats: %s", pet.GetStats().FlatString())
		pet.Log(sim, "Pet inherited stats: %s", pet.ApplyStatDependencies(pet.inheritedStats).FlatString())
		pet.Log(sim, "Pet summoned")
	}

	sim.addTracker(&pet.auraTracker)

	if pet.HasFocusBar() {
		pet.focusBar.enable(sim)
	}
}

func (pet *Pet) ApplyOnPetEnable(newOnPetEnable OnPetEnable) {
	oldOnPetEnable := pet.OnPetEnable
	if oldOnPetEnable == nil {
		pet.OnPetEnable = oldOnPetEnable
	} else {
		pet.OnPetEnable = func(sim *Simulation) {
			oldOnPetEnable(sim)
			newOnPetEnable(sim)
		}
	}
}

// Helper for enabling a pet that will expire after a certain duration.
func (pet *Pet) EnableWithTimeout(sim *Simulation, petAgent PetAgent, petDuration time.Duration) {
	pet.Enable(sim, petAgent)

	pet.timeoutAction = &PendingAction{
		NextActionAt: sim.CurrentTime + petDuration,
		OnAction: func(sim *Simulation) {
			pet.Disable(sim)
		},
	}
	sim.AddPendingAction(pet.timeoutAction)
}

// Enables and possibly updates how the pet inherits its owner's stats. DK use only.
func (pet *Pet) EnableDynamicStats(inheritance PetStatInheritance) {
	if !slices.Contains(pet.Owner.DynamicStatsPets, pet) {
		pet.Owner.DynamicStatsPets = append(pet.Owner.DynamicStatsPets, pet)
	}
	pet.dynamicStatInheritance = inheritance
}

// Starts the pet on its owner's melee speed: the pet's melee speed is multiplied by the owner's
// as it stands, and by each change to it after.
func (pet *Pet) enableDynamicMeleeSpeed(sim *Simulation) {
	pet.inheritedMeleeSpeed = 1
	pet.dynamicMeleeSpeedInheritance = func(sim *Simulation, amount float64) {
		pet.inheritedMeleeSpeed *= amount
		pet.MultiplyMeleeSpeed(sim, amount)
	}
	pet.dynamicMeleeSpeedInheritance(sim, pet.Owner.PseudoStats.MeleeSpeedMultiplier)
	pet.Owner.DynamicMeleeSpeedPets = append(pet.Owner.DynamicMeleeSpeedPets, pet)
}

// Multiplies the pet's cast speed by a change in its owner's cast speed.
func (pet *Pet) dynamicCastSpeedInheritance(amount float64) {
	pet.inheritedCastSpeed *= amount
	pet.MultiplyCastSpeed(amount)
}

// Multiplies the pet's melee speed by a change in its owner's ranged speed.
func (pet *Pet) dynamicRangedSpeedInheritance(sim *Simulation, amount float64) {
	pet.inheritedRangedSpeed *= amount
	pet.MultiplyMeleeSpeed(sim, amount)
}

func (pet *Pet) Disable(sim *Simulation) {
	if !pet.enabled {
		if sim.Log != nil {
			pet.Log(sim, "No pet summoned")
		}
		return
	}

	pet.AddStatsDynamic(sim, pet.inheritedStats.Invert())
	pet.inheritedStats = stats.Stats{}

	if pet.dynamicStatInheritance != nil {
		if idx := slices.Index(pet.Owner.DynamicStatsPets, pet); idx != -1 {
			pet.Owner.DynamicStatsPets = removeBySwappingToBack(pet.Owner.DynamicStatsPets, idx)
		}
		pet.dynamicStatInheritance = nil
	}

	if pet.dynamicMeleeSpeedInheritance != nil {
		if idx := slices.Index(pet.Owner.DynamicMeleeSpeedPets, pet); idx != -1 {
			pet.Owner.DynamicMeleeSpeedPets = removeBySwappingToBack(pet.Owner.DynamicMeleeSpeedPets, idx)
		}
		pet.dynamicMeleeSpeedInheritance(sim, 1/pet.inheritedMeleeSpeed)
		pet.dynamicMeleeSpeedInheritance = nil
	}

	pet.CancelGCDTimer(sim)
	pet.AutoAttacks.CancelAutoSwing(sim)
	pet.focusBar.disable(sim)
	pet.enabled = false

	if pet.FollowsOwnerCastSpeed {
		if idx := slices.Index(pet.Owner.DynamicCastSpeedPets, pet); idx != -1 {
			pet.Owner.DynamicCastSpeedPets = removeBySwappingToBack(pet.Owner.DynamicCastSpeedPets, idx)
		}
		pet.dynamicCastSpeedInheritance(1 / pet.inheritedCastSpeed)
	}

	if pet.FollowsOwnerRangedSpeed {
		if idx := slices.Index(pet.Owner.DynamicRangedSpeedPets, pet); idx != -1 {
			pet.Owner.DynamicRangedSpeedPets = removeBySwappingToBack(pet.Owner.DynamicRangedSpeedPets, idx)
		}
		pet.dynamicRangedSpeedInheritance(sim, 1/pet.inheritedRangedSpeed)
	}

	// If a pet is immediately re-summoned it might try to use GCD, so we need to clear it.
	pet.Hardcast = Hardcast{}
	sim.sightEpoch++

	if pet.timeoutAction != nil {
		pet.timeoutAction.Cancel(sim)
		pet.timeoutAction = nil
	}

	if pet.OnPetDisable != nil {
		pet.OnPetDisable(sim)
	}

	pet.auraTracker.expireAll(sim)

	sim.removeTracker(&pet.auraTracker)

	if sim.Log != nil {
		pet.Log(sim, "Pet dismissed")
		pet.Log(sim, pet.GetStats().FlatString())
	}
}

func (pet *Pet) ApplyOnPetDisable(newOnPetDisable OnPetDisable) {
	oldOnPetDisable := pet.OnPetDisable
	if oldOnPetDisable == nil {
		pet.OnPetDisable = oldOnPetDisable
	} else {
		pet.OnPetDisable = func(sim *Simulation) {
			oldOnPetDisable(sim)
			newOnPetDisable(sim)
		}
	}
}

func (pet *Pet) UpdateStatInheritance(newStatInheritance PetStatInheritance) {
	pet.statInheritance = newStatInheritance
}

// InheritedStats is what the pet takes from its owner right now.
func (pet *Pet) InheritedStats() stats.Stats {
	return pet.inheritedStats
}

func (pet *Pet) GetStatInheritance() PetStatInheritance {
	return pet.statInheritance
}

// Default implementations for some Agent functions which most Pets don't need.
func (pet *Pet) GetCharacter() *Character {
	return &pet.Character
}
func (pet *Pet) AddRaidBuffs(_ *proto.RaidBuffs)   {}
func (pet *Pet) AddPartyBuffs(_ *proto.PartyBuffs) {}
func (pet *Pet) ApplyTalents()                     {}
func (pet *Pet) OnGCDReady(_ *Simulation)          {}
